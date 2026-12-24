// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::{Answer as Sent, Host};

use super::*;
use crate::rest::tests::{forms_of, posted};
use crate::tests::{page_of_the_golden, unhex};
use crate::{Cb, ContactForm7, found_items};
use hyscribe_sdk::Plugin;

/// PHP's forms posted without JavaScript, `reference/posted-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/posted.tsv");

/// The status held, empty when no submission was made.
fn held_status() -> String {
    let kept = Json::parse(&held(Held::get));
    kept.and_then(|kept| kept.get("status").map(Json::string))
        .unwrap_or_default()
}

/// The request of a golden case, on the test host.
fn request(host: &Host<ContactForm7>, agent: &str, flat: &Json) {
    page_of_the_golden(host, false);
    host.state(|state| {
        state.post = posted(flat).encode();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(agent.as_bytes().to_vec())),
        ]
        .into();
        state.mails.clear();
        state.answer = None;
    });
    found_items(|found| *found = 0);
}

#[test]
fn forms_posted_without_javascript_show_as_php_s() {
    let host = Host::<ContactForm7>::new();
    let forms = forms_of(&host, GOLDEN);
    host.state(|state| {
        state
            .values
            .insert("wp_hash".into(), Value::Text("%hash%".into()));
        state.now = 1_764_500_000;
    });
    let mut cases = 0;
    for line in GOLDEN.lines().filter(|line| line.starts_with("case\t")) {
        let f: Vec<&str> = line.split('\t').collect();
        let id = forms.iter().find(|(key, _)| key == f[1]).unwrap().1;
        let flat = Json::parse(&unhex(f[3])).unwrap();
        request(&host, &unhex(f[2]), &flat);
        assert_eq!(control(Vec::new()), Ok(Value::Null), "{line}");
        let (answer, mails) = host.state(|state| (state.answer.take(), state.mails.len()));
        if f[1] == "number" {
            // The number form-tag's submission is not ported.
            let Some(Sent::Sent(501, headers, body)) = answer else {
                panic!("{answer:?}")
            };
            assert_eq!(headers[0].1, "text/plain; charset=UTF-8");
            assert!(String::from_utf8(body).unwrap().contains("not ported"));
            cases += 1;
            continue;
        }
        assert_eq!(answer, None);
        assert_eq!(held_status(), f[4], "{}", unhex(f[3]));
        assert_eq!(mails.to_string(), f[5], "{}", unhex(f[3]));
        let atts = Value::Json(format!("{{\"id\":\"{id}\"}}"));
        let html = ContactForm7::invoke(Cb::Shortcode as u32, Vec::from([atts]));
        assert_eq!(html, Ok(Value::Text(unhex(f[6]))), "{}", unhex(f[3]));
        if f[4] == "validation_failed" {
            // The posted values are read again for the form posted.
            found_items(|found| *found = 0);
            host.state(|state| state.fails.insert("superglobals.post"));
            let atts = Value::Json(format!("{{\"id\":\"{id}\"}}"));
            let html = ContactForm7::invoke(Cb::Shortcode as u32, Vec::from([atts]));
            assert!(html.is_err());
        }
        cases += 1;
    }
    assert_eq!(cases, 15);
}

#[test]
fn a_failing_call_fails_the_control() {
    let host = Host::<ContactForm7>::new();
    let form = "[number n]";
    let flat = Json::map(Vec::from([("_wpcf7", Json::text("5"))]));
    request(&host, "x", &flat);
    host.state(|state| {
        state.posts.push(hyscribe_sdk::query::Post {
            id: 5,
            post_type: "wpcf7_contact_form".into(),
            ..Default::default()
        });
        let key = (hyscribe_sdk::ObjectKind::Post, 5, String::from("_form"));
        state
            .meta
            .insert(key, Vec::from([Value::Text(form.into())]));
        state.fails.insert("rewrite.respond");
    });
    assert!(control(Vec::new()).is_err());
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(control(Vec::new()).is_err());
    host.state(|state| state.fails.insert("superglobals.post"));
    assert!(control(Vec::new()).is_err());
}

#[test]
fn what_is_held_is_bounded() {
    let small = Held::<4>::new();
    assert_eq!(small.get(), "");
    assert_eq!(small.put("abcd"), Ok(()));
    assert_eq!(small.get(), "abcd");
    assert!(small.put("abcde").is_err());
    assert_eq!(small.put("é"), Ok(()));
    assert_eq!(small.get(), "é");
}

#[test]
fn a_submission_too_long_to_hold_fails_the_control() {
    let host = Host::<ContactForm7>::new();
    let flat = Json::map(Vec::from([("_wpcf7", Json::text("5"))]));
    request(&host, "x", &flat);
    let reason = "x".repeat(ROOM);
    let messages = Json::map(Vec::from([("invalid_required", Json::text(&reason))]));
    host.state(|state| {
        state.posts.push(hyscribe_sdk::query::Post {
            id: 5,
            post_type: "wpcf7_contact_form".into(),
            ..Default::default()
        });
        let key = |key: &str| (hyscribe_sdk::ObjectKind::Post, 5, String::from(key));
        let form = Value::Text("[text* t]".into());
        state.meta.insert(key("_form"), Vec::from([form]));
        let messages = Value::Json(messages.encode());
        state.meta.insert(key("_messages"), Vec::from([messages]));
        let hash = Value::Text("%hash%".into());
        state.values.insert("wp_hash".into(), hash);
    });
    let answer = control(Vec::new());
    assert!(answer.is_err_and(|why| why.contains("is not held")));
}

#[test]
fn statuses_are_classes_as_php_names_them() {
    let class = |status: &str| {
        let posted = Posted {
            status: status.into(),
            ..Posted::default()
        };
        posted.status_class()
    };
    let statuses = [
        ("init", "init"),
        ("validation_failed", "invalid"),
        ("acceptance_missing", "unaccepted"),
        ("spam", "spam"),
        ("aborted", "aborted"),
        ("mail_sent", "sent"),
        ("mail_failed", "failed"),
        ("my status!!x", "custom-my-status-x"),
        ("--", "custom--"),
    ];
    for (status, expected) in statuses {
        assert_eq!(class(status), expected);
    }
}
