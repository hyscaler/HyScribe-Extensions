// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings page against PHP's (`tests/golden/settings.tsv`).

use super::support::{Fake, cases, json, rows, text};
use crate::page::{Form, View, accept, redirect_script, render};
use crate::php::intval;
use crate::settings::{Settings, from_form};

const SETTINGS: &str = include_str!("../../tests/golden/settings.tsv");
const NONCE_FIELD: &str = "<input type=\"hidden\" id=\"duplicatepage_nonce_field\" name=\"duplicatepage_nonce_field\" value=\"%nonce%\" /><input type=\"hidden\" name=\"_wp_http_referer\" value=\"/wp-admin/options-general.php?page=duplicate_page_settings\" />";

fn stored(text: &str) -> Settings {
    Settings::parse(text)
}

/// A WordPress where the user can or cannot manage options and the form's
/// nonce is or is not valid.
fn wp(manage: bool, nonce_ok: bool, nonce: &str) -> Fake {
    let mut fake = Fake::default();
    fake.caps.insert(String::from("manage_options"), manage);
    fake.nonce = Some((
        String::from("duplicatepage_action"),
        nonce.to_string(),
        nonce_ok,
    ));
    fake
}

#[test]
fn the_page_and_its_saves_are_php_s() {
    let mut saves = 0;
    for case in cases(SETTINGS)
        .into_iter()
        .filter(|c| !c.starts_with("text-"))
    {
        let rows = rows(SETTINGS, case);
        let kind = |k: &str| rows.iter().find(|r| r.0 == k).unwrap().1;
        let request = json(kind("request"));
        let post = &request["post"];
        let field = |key: &str| post.get(key).map(text);
        let nonce = field("duplicatepage_nonce_field");
        let owned: Vec<Option<String>> = [
            "duplicate_post_editor",
            "duplicate_post_status",
            "duplicate_post_redirect",
            "duplicate_post_suffix",
        ]
        .iter()
        .map(|k| field(k))
        .collect();
        let form = Form {
            submitted: post.get("submit_duplicate_page").is_some(),
            nonce: nonce.as_deref(),
            fields: [
                owned[0].as_deref(),
                owned[1].as_deref(),
                owned[2].as_deref(),
                owned[3].as_deref(),
            ],
        };
        let mut wp = wp(
            request["manage_options"].as_bool().unwrap(),
            request["nonce_ok"].as_bool().unwrap(),
            nonce.as_deref().unwrap_or_default(),
        );
        let before = kind("option");
        let accepted = accept(&mut wp, &form);
        let after = accepted.clone().unwrap_or_else(|| before.to_string());
        assert_eq!(after, kind("saved"), "{case}");
        let script = json(kind("redirect"));
        match &accepted {
            Some(saved) => {
                saves += 1;
                assert_eq!(
                    redirect_script(&mut wp, saved != before),
                    text(&script[1]),
                    "{case}"
                );
            }
            None => assert!(script.is_null(), "{case}"),
        }
        let msg = request["get"]
            .get("msg")
            .map(|m| intval(m.as_str().unwrap()));
        let view = View {
            saving: accepted.is_some(),
            msg,
        };
        if !request["manage_options"].as_bool().unwrap() {
            // The page prints nothing for a user who may not manage options.
            assert_eq!(text(&json(kind("html"))), "", "{case}");
            continue;
        }
        let html = render(&mut wp, &stored(&after), view, NONCE_FIELD);
        assert_eq!(html, text(&json(kind("html"))), "{case}");
    }
    assert_eq!(saves, 4);
}

#[test]
fn form_values_are_sanitized_as_php_sanitizes_them() {
    let mut checked = 0;
    for case in cases(SETTINGS)
        .into_iter()
        .filter(|c| c.starts_with("text-"))
    {
        let rows = rows(SETTINGS, case);
        let request = json(rows.iter().find(|r| r.0 == "request").unwrap().1);
        let value = text(&request["post"]["duplicate_post_suffix"]);
        let ours = from_form(&[Some(&value), Some(&value), Some(&value), Some(&value)]);
        assert_eq!(
            ours,
            rows.iter().find(|r| r.0 == "saved").unwrap().1,
            "{case}"
        );
        checked += 1;
    }
    assert_eq!(checked, 26);
}

#[test]
fn a_nonce_with_a_tag_is_not_a_nonce() {
    let mut wp = wp(true, false, "");
    let form = Form {
        submitted: true,
        nonce: Some("<x>"),
        fields: [None; 4],
    };
    assert_eq!(accept(&mut wp, &form), None);
    let form = Form {
        submitted: true,
        nonce: None,
        fields: [None; 4],
    };
    assert_eq!(accept(&mut wp, &form), None);
    let form = Form {
        submitted: false,
        nonce: None,
        fields: [None; 4],
    };
    assert_eq!(accept(&mut wp, &form), None);
}
