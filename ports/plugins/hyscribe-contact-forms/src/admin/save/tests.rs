// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, forms, saves};
use crate::admin::request;

/// The ID a test gives a new form, which the golden masks.
const NEW: u64 = 9_999_999;

/// A plan checked against PHP's answer: its redirect or `wp_die()`, and
/// the rows of each form after it.
fn compare(plan: &Plan, php: &Json, name: &str) {
    let rows = php.get("rows").unwrap();
    match plan {
        Plan::Die(message, status) => {
            assert_eq!(php.get("die"), Some(&Json::Text(message.clone())), "{name}");
            assert_eq!(
                php.get("status").unwrap().string(),
                status.to_string(),
                "{name}"
            );
        }
        Plan::Redirect(url) => {
            assert_eq!(
                php.get("redirect"),
                Some(&Json::Text(url.clone())),
                "{name}"
            );
        }
        Plan::Write(write, then) => {
            let (key, id) = match write.id {
                Some(id) => (format!("post {id}"), id),
                None => (String::from("post %new%"), NEW),
            };
            let row = rows.get(&key).unwrap();
            assert_eq!(
                row.get("post_title").unwrap().string(),
                write.title,
                "{name}"
            );
            assert_eq!(
                row.get("post_content").unwrap().string(),
                write.content,
                "{name}"
            );
            let stored: Vec<(String, Json)> = row
                .get("meta")
                .unwrap()
                .items()
                .iter()
                .map(|pair| (pair.items()[0].string(), pair.items()[1].clone()))
                .filter(|(key, _)| !["_hash", "_config_validation"].contains(&key.as_str()))
                .collect();
            for (key, value) in &write.meta {
                let found = stored.iter().find(|(held, _)| held == key);
                let value = Json::parse(value).unwrap();
                assert_eq!(found.map(|(_, value)| value), Some(&value), "{name} {key}");
            }
            assert_eq!(stored.len(), write.meta.len(), "{name}");
            assert_eq!(kept(row), write.validation.clone().flatten(), "{name}");
            let url = redirect(then, id).replace(&NEW.to_string(), "%new%");
            assert_eq!(php.get("redirect"), Some(&Json::Text(url)), "{name}");
        }
        Plan::Validate(url) => {
            assert_eq!(
                php.get("redirect"),
                Some(&Json::Text(url.clone())),
                "{name}"
            );
            let site = Golden::new(&saves().remove(0));
            let all: Vec<ContactForm> = forms().into_iter().map(|form| form.form).collect();
            let (validated, option) = bulk(&site, &all, &Json::Null, 1).unwrap();
            for (id, errors) in validated {
                let row = rows.get(&format!("post {id}")).unwrap();
                assert_eq!(kept(row), errors, "{name} {id}");
            }
            let mut result = option.get("bulk_validate").unwrap().clone();
            if let Json::Map(entries) = &mut result {
                entries[0].1 = Json::text("%now%");
            }
            let php_result = php.get("option").unwrap().get("bulk_validate");
            assert_eq!(php_result, Some(&result), "{name}");
        }
        Plan::Delete(ids, then) => {
            for form in forms() {
                let row = rows.get(&format!("post {}", form.form.id));
                let gone = row == Some(&Json::Null);
                assert_eq!(gone, ids.contains(&form.form.id), "{name} {}", form.form.id);
            }
            compare(then, php, name);
        }
    }
}

/// A row's `_config_validation`.
fn kept(row: &Json) -> Option<Json> {
    let meta = row.get("meta").unwrap().items();
    let found = meta
        .iter()
        .find(|pair| pair.items()[0].string() == "_config_validation");
    found.map(|pair| pair.items()[1].clone())
}

#[test]
fn saves_are_php_s() {
    let all = forms();
    let find = |id: u64| {
        let form = all.iter().find(|form| form.form.id == id);
        form.map(|form| form.form.clone())
    };
    let mut seen = 0;
    for case in saves() {
        let site = Golden::new(&case);
        let action = request(&site, "action");
        let planned = plan(&site, &action, &find);
        if case.filtered {
            let refused = "wpcf7_kses() for a user without unfiltered_html is not ported";
            assert_eq!(planned, Err(refused.into()), "{}", case.name);
            continue;
        }
        let php = Json::parse(&case.answer).unwrap();
        compare(&planned.unwrap().unwrap(), &php, &case.name);
        seen += 1;
    }
    assert_eq!(seen, 31);
}

#[test]
fn names_are_canonicalized_as_cf7_does() {
    assert_eq!(canonicalize_name("Mail Panel!"), "Mail-Panel-");
    assert_eq!(canonicalize_name("--a  b--"), "-a-b-");
    assert_eq!(canonicalize_name(""), "");
}

#[test]
fn ids_are_read_as_php_casts_them() {
    assert_eq!((intval(" -12x"), intval("+3"), intval("x")), (-12, 3, 0));
    assert_eq!((absint("\t-12"), absint("+3"), absint("")), (12, 3, 0));
}

fn site(user: u64, query: &str, posted: &str) -> Golden {
    Golden::new(&crate::admin::golden::Case {
        name: String::new(),
        user,
        page: "wpcf7".into(),
        query: query.into(),
        posted: posted.into(),
        post: true,
        filtered: false,
        answer: String::new(),
    })
}

fn none(_: u64) -> Option<ContactForm> {
    None
}

#[test]
fn what_is_not_ported_is_refused() {
    let nonce = "\"_wpnonce\":\"%nonce:wpcf7-save-contact-form_-1%\"";
    let plan_of = |posted: &str| {
        plan(
            &site(1, "", &format!("{{{nonce},{posted}}}")),
            "save",
            &none,
        )
    };
    let arrays = "a posted form with arrays where strings are read is not ported";
    for posted in [
        "\"post_title\":[\"x\"]",
        "\"wpcf7-mail\":\"x\"",
        "\"wpcf7-mail-2\":{\"body\":[1]}",
        "\"wpcf7-messages\":7",
        "\"wpcf7-messages\":{\"spam\":{}}",
    ] {
        assert_eq!(plan_of(posted), Err(arrays.into()), "{posted}");
    }
    assert!(plan_of("\"wpcf7-messages\":[]").is_ok());
    let failed = Err("wp_strip_all_tags failed".into());
    assert_eq!(plan_of("\"post_title\":\"%fail%\""), failed);
    let mut filtered = site(
        1,
        "",
        &format!("{{{nonce},\"wpcf7-mail-2\":{{\"body\":\"b\"}}}}"),
    );
    filtered.filtered = true;
    let kses = || Err("wpcf7_kses() for a user without unfiltered_html is not ported".into());
    assert_eq!(plan(&filtered, "save", &none), kses());
    for posted in ["\"wpcf7-form\":\"x\"", "\"wpcf7-mail\":{\"body\":\"b\"}"] {
        let mut filtered = site(1, "", &format!("{{{nonce},{posted}}}"));
        filtered.filtered = true;
        assert_eq!(plan(&filtered, "save", &none), kses());
    }
    let mut filtered = site(1, "", &format!("{{{nonce}}}"));
    filtered.filtered = true;
    assert!(plan(&filtered, "save", &none).is_ok());
    assert_eq!(plan(&site(1, "", "[]"), "edit", &none), Ok(None));
    let mut bracketed = site(1, "", "[]");
    bracketed.admin = "/a?b[]=1".into();
    let refused = "the query argument b[] is not ported";
    assert_eq!(plan(&bracketed, "save", &none), Err(refused.into()));
}

#[test]
fn a_new_form_takes_the_site_s_locale_or_a_valid_one() {
    let nonce = "\"_wpnonce\":\"%nonce:wpcf7-save-contact-form_-1%\"";
    let posted = format!("{{{nonce},\"wpcf7-locale\":\"x y\",\"wpcf7-form\":7}}");
    let Ok(Some(Plan::Write(write, _))) = plan(&site(1, "", &posted), "save", &none) else {
        panic!("not written");
    };
    assert_eq!(write.title, "Untitled");
    assert_eq!(write.meta[0], ("_form".into(), "\"7\"".into()));
    assert_eq!(write.meta[5], ("_locale".into(), "\"en_US\"".into()));
    let posted = format!(
        "{{{nonce},\"post_title\":\" <b></b> \",\"wpcf7-mail\":{{\"active\":false,\"use_html\":0}}}}"
    );
    let Ok(Some(Plan::Write(write, _))) = plan(&site(1, "", &posted), "save", &none) else {
        panic!("not written");
    };
    assert_eq!(write.title, "Untitled");
    let mail = Json::parse(&write.meta[1].1).unwrap();
    assert_eq!(
        (mail.get("active"), mail.get("use_html")),
        (Some(&Json::Bool(true)), Some(&Json::Bool(false)))
    );
}

#[test]
fn a_delete_without_forms_checks_the_bare_nonce() {
    let posted = "{\"_wpnonce\":\"%nonce:wpcf7-delete-contact-form_%\"}";
    let planned = plan(&site(1, "", posted), "delete", &none)
        .unwrap()
        .unwrap();
    let list = "http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7";
    assert_eq!(
        planned,
        Plan::Delete(
            Vec::new(),
            alloc::boxed::Box::new(Plan::Redirect(list.into()))
        )
    );
}
