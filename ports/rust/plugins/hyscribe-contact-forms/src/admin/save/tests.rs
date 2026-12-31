// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Case, Golden, addon_saves, forms, saves};
use crate::admin::request;

/// The ID a test gives a new form, which the golden masks.
const NEW: u64 = 9_999_999;

/// A plan checked against PHP's answer: its redirect or `wp_die()`, and
/// the rows of each form after it.
fn compare(plan: &Plan, php: &Json, (name, filtered): (&str, bool)) {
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
        Plan::Update(..) => panic!("{name}: no form save updates the option"),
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
            // The host's save takes what else kses takes from these two.
            let post = |text: &str| match filtered {
                true => text
                    .replace("New & ", "New &amp; ")
                    .replace(" <form>", "")
                    .replace("Site <admin@default-install.test>", "Site "),
                false => text.into(),
            };
            let stored = |key: &str| row.get(key).unwrap().string();
            assert_eq!(stored("post_title"), post(&write.title), "{name}");
            assert_eq!(stored("post_content"), post(&write.content), "{name}");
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
            let url = redirect(then, id).replace(&NEW.to_string(), "%new%");
            assert_eq!(php.get("redirect"), Some(&Json::Text(url)), "{name}");
        }
        Plan::Delete(ids, then) => {
            for form in forms() {
                let row = rows.get(&format!("post {}", form.form.id));
                let gone = row == Some(&Json::Null);
                assert_eq!(gone, ids.contains(&form.form.id), "{name} {}", form.form.id);
            }
            compare(then, php, (name, filtered));
        }
    }
}

/// The hooks a written form fires once it is, as the test add-on logs
/// them, the new form's ID masked.
fn fired(plan: &Plan) -> Vec<String> {
    let Plan::Write(write, then) = plan else {
        return Vec::new();
    };
    let mut form = write.form.clone();
    form.id = write.id.unwrap_or(NEW);
    let json = crate::form::admin_json(&form).encode();
    let hooks = after(then).map(|hook| format!("[\"{hook}\",{json}]"));
    hooks
        .map(|hook| hook.replace(&NEW.to_string(), "%new%"))
        .into()
}

/// The saves of `cases`, each checked against PHP's rows and, with the
/// test add-on, the hooks it logged: how many there were.
fn checked(cases: Vec<Case>) -> usize {
    let all = forms();
    let find = |id: u64| {
        let form = all.iter().find(|form| form.form.id == id);
        form.map(|form| form.form.clone())
    };
    let mut seen = 0;
    for case in cases {
        let site = Golden::new(&case);
        let action = request(&site, "action");
        let planned = plan(&site, &action, &find);
        let php = Json::parse(&case.answer).unwrap();
        let planned = planned.unwrap().unwrap();
        compare(&planned, &php, (&case.name, case.filtered));
        if let Some(hooks) = &case.hooks {
            let mut logged = site.log.borrow().clone();
            logged.extend(fired(&planned));
            assert_eq!(logged.join("\n"), *hooks, "{}", case.name);
        }
        seen += 1;
    }
    seen
}

#[test]
fn saves_are_php_s() {
    assert_eq!(checked(saves()), 27);
}

#[test]
fn other_extensions_see_saves_and_change_copies_as_php_lets_them() {
    assert_eq!(checked(addon_saves()), 4);
}

#[test]
fn a_copy_takes_what_wpcf7_copy_answers() {
    let copying = |answer: &str| {
        let mut site = site(1, "", "[]");
        site.copy_answer = Some(answer.into());
        site
    };
    let original = forms().remove(1).form;
    for answer in ["null", "[]", r#"{"title":7,"properties":[]}"#] {
        let copy = copied(&copying(answer), &original);
        assert_eq!(copy.title, format!("{}_copy", original.title), "{answer}");
        assert_eq!((copy.id, &copy.messages), (0, &original.messages));
    }
    let answer = r#"{"title":"Mine","locale":"fr_FR","properties":{"form":"[text b]","mail":[],"mail_2":{"active":true},"additional_settings":"x: y"}}"#;
    let copy = copied(&copying(answer), &original);
    assert_eq!(
        (copy.title.as_str(), copy.locale.as_str()),
        ("Mine", "fr_FR")
    );
    assert_eq!(
        (copy.form.as_str(), copy.additional_settings.as_str()),
        ("[text b]", "x: y")
    );
    assert_eq!(
        (copy.mail.encode(), copy.mail_2.encode()),
        ("[]".into(), "{\"active\":true}".into())
    );
    assert_eq!(copy.messages, original.messages);
}

#[test]
fn a_save_fires_create_or_update_then_save() {
    let list = Url::parse("http://x/a?page=wpcf7").unwrap();
    let saved = |created| Then::Saved {
        list: list.clone(),
        tab: String::new(),
        created,
    };
    assert_eq!(
        after(&saved(true)),
        ["wpcf7_after_create", "wpcf7_after_save"]
    );
    assert_eq!(
        after(&saved(false)),
        ["wpcf7_after_update", "wpcf7_after_save"]
    );
    let copied = Then::Copied(list.clone());
    assert_eq!(after(&copied), ["wpcf7_after_create", "wpcf7_after_save"]);
    assert!(fired(&Plan::Redirect(String::new())).is_empty());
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
        filtered: false,
        answer: String::new(),
        hooks: None,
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
    for (posted, context) in [
        ("\"wpcf7-form\":\"%fail%\"", "Form"),
        ("\"wpcf7-mail\":{\"body\":\"%fail%\"}", "Mail"),
        ("\"wpcf7-mail-2\":{\"body\":\"%fail%\"}", "Mail"),
    ] {
        let mut filtered = site(1, "", &format!("{{{nonce},{posted}}}"));
        assert!(plan(&filtered, "save", &none).is_ok());
        filtered.filtered = true;
        let failed = Err(format!("{context} failed"));
        assert_eq!(plan(&filtered, "save", &none), failed);
    }
    let refused = "Contact Form 7's configuration validation is not ported";
    let validate = site(1, "action=validate", "{\"action\":\"validate\"}");
    assert_eq!(plan(&validate, "validate", &none), Err(refused.into()));
    let shown = site(1, "action=validate", "[]");
    assert_eq!(plan(&shown, "validate", &none), Ok(None));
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
