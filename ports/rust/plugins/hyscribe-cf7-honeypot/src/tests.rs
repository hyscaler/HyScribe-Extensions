// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against PHP's goldens: the markup of each form-tag in each
//! settings state (`tests/golden/markup.tsv`) and each submission's spam
//! check, answer and options after (`tests/golden/submit.tsv`), both
//! recorded by `reference/golden.sh` from Contact Form 7 6.2.6 and CF7
//! Apps 3.10.0; and the plugin's lifecycle.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::assets::AssetKind;
use hyscribe_sdk::test::Host;
use hyscribe_sdk::{ObjectKind, Value};

use crate::Honeypot;
use crate::php::Val;
use crate::spam::check;

/// The test host's clock and `microtime()`.
pub(crate) const NOW_FOR_TESTS: i64 = 1_798_693_322;
const NOW: i64 = NOW_FOR_TESTS;

/// A field of a golden line, from hex.
fn hex(field: &str) -> String {
    let bytes: Vec<u8> = (0..field.len())
        .step_by(2)
        .map(|at| {
            u8::from_str_radix(field.get(at..at + 2).unwrap_or_default(), 16).unwrap_or_default()
        })
        .collect();
    String::from_utf8(bytes).unwrap_or_default()
}

fn json(text: &str) -> Val {
    Val::parse_json(text).unwrap_or(Val::Null)
}

/// A host with the plugin's hooks added and the clock set.
pub(crate) fn host() -> Host<Honeypot> {
    let host = Host::<Honeypot>::new();
    assert_eq!(host.init(), Ok(()));
    host.state(|state| {
        state.now = NOW;
        let today = (
            "wp_date(\"Y-m-d N\", None)".to_string(),
            "2026-12-31 4".to_string(),
        );
        state.dates.insert(today.0, today.1);
    });
    host
}

/// The options of a state of `reference/states.php`: `[settings, legacy]`.
pub(crate) fn set_state(host: &Host<Honeypot>, state: &Val) {
    host.state(|s| {
        for (n, name) in [crate::config::SETTINGS, crate::config::LEGACY]
            .into_iter()
            .enumerate()
        {
            match state.at(&n.to_string()) {
                Val::Null => s.options.remove(name),
                value => s.options.insert(name.into(), value.value()),
            };
        }
        s.options.remove(crate::config::WEEKLY);
    });
}

/// `uniqid()`'s ids and the clock as the goldens mask them.
fn mask(html: &str) -> String {
    let uniq = alloc::format!("wpcf7-{NOW:08x}00000");
    html.replace(&uniq, "%uniq%").replace(
        &alloc::format!("-time-start\" value=\"{NOW}\""),
        "-time-start\" value=\"%time%\"",
    )
}

/// The styles a render registered: each handle, masked, with its source,
/// whether it is enqueued and its inline code.
fn styles(host: &Host<Honeypot>) -> Val {
    host.state(|s| {
        let mut found = Val::Arr(Vec::new());
        for asset in s.assets.drain(..) {
            let enqueued = s
                .enqueued
                .iter()
                .any(|(kind, handle)| *kind == AssetKind::Style && *handle == asset.handle);
            let code: Vec<String> = s
                .inline
                .iter()
                .filter(|(_, handle, _, _)| *handle == asset.handle)
                .map(|(_, _, code, _)| mask(code))
                .collect();
            let src = match asset.src.is_empty() {
                true => Val::Bool(false),
                false => Val::str(&asset.src),
            };
            let entry = Val::Arr(Vec::from([
                (crate::php::Key::Int(0), src),
                (crate::php::Key::Int(1), Val::Bool(enqueued)),
                (crate::php::Key::Int(2), Val::str(&code.join("\n"))),
            ]));
            found.set(&mask(&asset.handle), entry);
        }
        s.enqueued.clear();
        s.inline.clear();
        found
    })
}

/// The filters the `filters` state adds, as `reference/markup-golden.php`
/// adds them.
fn add_filters(host: &Host<Honeypot>) {
    host.add("wpcf7_honeypot_accessibility_message", 10, |args| {
        Value::Text(alloc::format!("[{}]", Val::of(&args[0]).text()))
    });
    host.add("wpcf7_honeypot_container_css", 10, |_| {
        Value::Text("display:none;".into())
    });
    host.add("wpcf7_honeypot_html_output", 10, |args| {
        let atts = Val::of(&args[1]);
        let note = alloc::format!(
            "<!-- {} {} {} -->",
            atts.at("name").text(),
            atts.at("css").text(),
            atts.at("placeholder").text()
        );
        Value::Text(alloc::format!("{}{note}", Val::of(&args[0]).text()))
    });
}

#[test]
fn markup_matches_php() {
    let golden = include_str!("../tests/golden/markup.tsv");
    let mut host: Option<Host<Honeypot>> = None;
    let mut filtered = false;
    let mut cases = 0;
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        match fields.as_slice() {
            ["state", _, state] => {
                // A host's drop clears the thread's site, so the last goes first.
                drop(host.take());
                let fresh = self::host();
                set_state(&fresh, &json(&hex(state)));
                host = Some(fresh);
            }
            ["type", state, features] => {
                let host = host.as_ref().unwrap_or_else(|| unreachable!());
                let types = host.filter(
                    "hyscribe_wpcf7_form_tag_types",
                    Value::Json("{}".into()),
                    &[],
                );
                let types = Val::of(&types);
                let on: Vec<&str> = ["name-attr", "not-for-mail", "do-not-store"]
                    .into_iter()
                    .filter(|feature| types.at("honeypot").at(feature).truthy())
                    .collect();
                assert_eq!(on.join(","), *features, "{state}");
            }
            ["case", state, text, tag, html, inline] => {
                let host = host.as_ref().unwrap_or_else(|| unreachable!());
                if *state == "filters" && !filtered {
                    add_filters(host);
                    filtered = true;
                }
                let args = [
                    Value::Json(hex(tag)),
                    Value::Json("{}".into()),
                    Value::Text(String::new()),
                ];
                let answer = host.filter(
                    "hyscribe_wpcf7_form_tag_html",
                    Value::Text(String::new()),
                    &args,
                );
                assert_eq!(
                    mask(&Val::of(&answer).text()),
                    hex(html),
                    "{state} {}",
                    hex(text)
                );
                assert_eq!(styles(host), json(&hex(inline)), "{state} {}", hex(text));
                cases += 1;
            }
            _ => unreachable!("{line}"),
        }
    }
    assert_eq!(cases, 65);
}

/// A golden form: its id, form-tags and messages.
struct Form {
    id: u64,
    json: Val,
    messages: Val,
}

#[test]
fn submissions_match_php() {
    let golden = include_str!("../tests/golden/submit.tsv");
    let mut forms: Vec<(String, Form)> = Vec::new();
    let mut cases = 0;
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        match fields.as_slice() {
            ["form", key, id, form] => {
                let form = json(&hex(form));
                let id: u64 = id.parse().unwrap_or_default();
                let id_val = Val::Int(i64::try_from(id).unwrap_or_default());
                let json = Val::map(Vec::from([
                    ("id", id_val),
                    ("form_tags", form.at("tags").clone()),
                ]));
                let messages = form.at("messages").clone();
                forms.push(((*key).into(), Form { id, json, messages }));
            }
            ["case", state, key, post, answer, _mails, hooks, after] => {
                let form = forms.iter().find(|(k, _)| k == key).map(|(_, form)| form);
                let form = form.unwrap_or_else(|| unreachable!());
                let host = self::host();
                set_state(&host, &json(&states(state)));
                host.state(|s| {
                    s.post = hex(post);
                    let sent = form.messages.at("mail_sent_ok").text();
                    let key = alloc::format!("wp_strip_all_tags[Text({sent:?}), Bool(false)]");
                    s.values.insert(key, Value::Text(sent));
                    s.meta.insert(
                        (ObjectKind::Post, form.id, "_messages".into()),
                        Vec::from([form.messages.value()]),
                    );
                });
                let answer = json(&hex(answer));
                let hooks = hex(hooks);
                let spam_line = hooks.lines().next().map(json);
                // The clock and day PHP's submission ran at.
                let time = spam_line.as_ref().map_or(NOW, |line| line.at("3").int());
                host.state(|s| {
                    s.now = time;
                    let day = spam_line.as_ref().map(|line| line.at("4").text());
                    let today = "wp_date(\"Y-m-d N\", None)".to_string();
                    s.dates
                        .insert(today, day.unwrap_or_else(|| "2026-12-31 4".into()));
                });
                let mut status = answer.at("status").clone();
                if let Some(spam_line) = spam_line {
                    let args = [Value::Json("{}".into()), form.json.value()];
                    let spam = Val::of(&host.filter("wpcf7_spam", Value::Bool(false), &args));
                    assert_eq!(spam, *spam_line.at("1"), "{line}");
                    let log = spam_line.at("2").at("0").at("reason").text();
                    let config = crate::config::config(
                        &crate::config::option(crate::config::SETTINGS).unwrap_or(Val::Null),
                    );
                    let post = json(&hex(post));
                    let caught = check(&form.json, &post, &config.unwrap_or(Val::Null), time);
                    let enabled = crate::config::enabled(
                        &crate::config::option(crate::config::SETTINGS).unwrap_or(Val::Null),
                    );
                    match caught.filter(|_| enabled) {
                        Some(caught) => assert_eq!(caught.reason(), log, "{line}"),
                        None => assert_eq!(log, "", "{line}"),
                    }
                    if spam.truthy() {
                        status = Val::str("spam");
                    }
                }
                let mut items = answer.clone();
                if status == Val::str("spam") {
                    items.set("status", Val::str("spam"));
                    items.set("message", form.messages.at("spam").clone());
                }
                let result = Val::map(Vec::from([("status", status)]));
                let args = [result.value(), form.json.value()];
                let silent = host.filter("wpcf7_feedback_response", items.value(), &args);
                assert_eq!(Val::of(&silent), answer, "{line}");
                let after = json(&hex(after));
                host.state(|s| {
                    for name in [
                        crate::config::SETTINGS,
                        crate::config::LEGACY,
                        crate::config::WEEKLY,
                    ] {
                        let kept = s.options.get(name).map_or(Val::Null, Val::of);
                        assert_eq!(kept, *after.at(name), "{name} {line}");
                    }
                });
                cases += 1;
            }
            _ => unreachable!("{line}"),
        }
    }
    assert_eq!(cases, 22);
}

/// The JSON of a state as `reference/markup-golden.php` prints it, from
/// the markup golden's `state` lines.
fn states(name: &str) -> String {
    let golden = include_str!("../tests/golden/markup.tsv");
    let line = golden
        .lines()
        .find(|line| line.starts_with(&alloc::format!("state\t{name}\t")));
    hex(line
        .and_then(|line| line.split('\t').nth(2))
        .unwrap_or_default())
}

#[test]
fn activation_saves_the_defaults_once() {
    let host = host();
    assert_eq!(host.activate(), Ok(()));
    let saved = host.state(|s| s.options.get(crate::config::SETTINGS).map(Val::of));
    let defaults = json(&states("defaults")).at("0").clone();
    let mut expected = defaults;
    if let Val::Arr(apps) = &mut expected
        && let Some((_, app)) = apps.first_mut()
    {
        app.set("honeypot_install_date", Val::Int(NOW));
    }
    assert_eq!(saved, Some(expected.clone()));
    host.state(|s| s.now = NOW + 1);
    assert_eq!(host.activate(), Ok(()));
    let again = host.state(|s| s.options.get(crate::config::SETTINGS).map(Val::of));
    assert_eq!(again, Some(expected));
}

#[test]
fn activation_moves_the_older_settings() {
    let host = host();
    set_state(&host, &json(&states("legacy")));
    host.state(|s| {
        let other = Val::map(Vec::from([(
            "other",
            Val::map(Vec::from([("on", Val::Int(1))])),
        )]));
        s.options
            .insert(crate::config::SETTINGS.into(), other.value());
    });
    assert_eq!(host.activate(), Ok(()));
    let saved = host.state(|s| s.options.get(crate::config::SETTINGS).map(Val::of));
    let expected = r#"{"other":{"on":1},"honeypot":{"is_enabled":1,"store_value":"","global_placeholder":"Old","accessibility_msg":"","inline_css":0,"enable_time_check":1,"time_check":3,"standard_auto_complete":0,"accessibility_label":1,"silent_spam_response":0,"honeypot_count":2,"honeypot_install_date":1767225600,"honeypot_cf7_req_msg_dismissed":0,"honeypot4cf7_version":"3.10.0","enable_dynamic_honeypot":0}}"#;
    assert_eq!(saved, Some(json(expected)));
    assert!(host.state(|s| !s.options.contains_key(crate::config::LEGACY)));
}

#[test]
fn uninstall_deletes_the_older_settings() {
    let host = host();
    set_state(&host, &json(&states("legacy")));
    assert_eq!(host.uninstall(), Ok(()));
    assert!(host.state(|s| !s.options.contains_key(crate::config::LEGACY)));
    assert_eq!(host.deactivate(), Ok(()));
    host.state(|s| s.fails.insert("options.delete"));
    assert!(host.uninstall().is_err());
}

#[test]
fn the_stylesheet_is_the_front_end_s() {
    let host = host();
    host.action("wpcf7_enqueue_scripts", &[]);
    let found = styles(&host);
    let expected = r#"{"cf7apps-honeypot-frontend":["legacy-honeypot/includes/css/honeypot-frontend.css",true,""]}"#;
    assert_eq!(found, json(expected));
    host.state(|s| s.conditionals.insert("is_admin".into()));
    host.action("wpcf7_enqueue_scripts", &[]);
    assert_eq!(styles(&host), Val::Arr(Vec::new()));
}

#[test]
fn other_types_pass_through() {
    let host = host();
    let tag = r#"{"type":"golden","name":"g"}"#;
    let args = [
        Value::Json(tag.into()),
        Value::Json("{}".into()),
        Value::Text(String::new()),
    ];
    let answer = host.filter(
        "hyscribe_wpcf7_form_tag_html",
        Value::Text("kept".into()),
        &args,
    );
    assert_eq!(answer, Value::Text("kept".into()));
    assert_eq!(crate::on_html(Vec::new()), Ok(Value::Text(String::new())));
    let types = host.filter(
        "hyscribe_wpcf7_form_tag_types",
        Value::Text("odd".into()),
        &[],
    );
    let types = Val::of(&types);
    assert_eq!(types.entries().len(), 1);
}

#[test]
fn a_nameless_honeypot_prints_nothing() {
    let host = host();
    let tag = r#"{"type":"honeypot","name":""}"#;
    let args = [
        Value::Json(tag.into()),
        Value::Json("{}".into()),
        Value::Text(String::new()),
    ];
    let answer = host.filter(
        "hyscribe_wpcf7_form_tag_html",
        Value::Text(String::new()),
        &args,
    );
    assert_eq!(answer, Value::Text(String::new()));
}

#[test]
fn a_placeholder_is_escaped() {
    let host = host();
    let tag = r#"{"type":"honeypot","name":"hp","values":["\"><script>x</script>"]}"#;
    let args = [
        Value::Json(tag.into()),
        Value::Json("{}".into()),
        Value::Text("<tip>".into()),
    ];
    let answer = Val::of(&host.filter(
        "hyscribe_wpcf7_form_tag_html",
        Value::Text(String::new()),
        &args,
    ))
    .text();
    assert!(
        answer.contains(" placeholder=\"&quot;&gt;&lt;script&gt;x&lt;/script&gt;\" "),
        "{answer}"
    );
    assert!(answer.ends_with("<tip></span>"), "{answer}");
}

#[test]
fn failures_are_reported() {
    let host = host();
    let tag = crate::tag::Tag::of(&json(
        r#"{"type":"honeypot","name":"hp","options":["move-inline-css:true","timecheck_enabled:true"]}"#,
    ));
    for call in [
        "options.get",
        "clock.time",
        "assets.register",
        "assets.enqueue",
        "assets.add-inline",
    ] {
        host.state(|s| s.fails.insert(call));
        assert!(crate::tag::html(&tag, "").is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
    for call in ["context.conditional", "assets.register", "assets.enqueue"] {
        host.state(|s| s.fails.insert(call));
        assert!(crate::on_style(Vec::new()).is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
    host.state(|s| s.fails.insert("options.get"));
    assert!(crate::on_types(Vec::new()).is_err());
    let args = Vec::from([
        Value::Text(String::new()),
        Value::Json(r#"{"type":"honeypot","name":"hp"}"#.into()),
    ]);
    assert!(crate::on_html(args).is_err());
    host.state(|s| {
        s.fails.clear();
        s.fails.insert("clock.time");
        s.options.remove(crate::config::LEGACY);
    });
    assert!(crate::on_types(Vec::new()).is_err());
    // With the app's settings the configuration needs no clock, the
    // time check's field does.
    set_state(&host, &json(&states("defaults")));
    let clock = Err(String::from(
        "SdkError::Failed(\"clock.time failed in the test host\")",
    ));
    let timed = crate::tag::Tag::of(&json(
        r#"{"type":"honeypot","name":"hp","options":["timecheck_enabled:true"]}"#,
    ));
    assert_eq!(crate::tag::html(&timed, ""), clock);
    let form = r#"{"form_tags":[{"type":"honeypot","name":"hp"}]}"#;
    let args = Vec::from([Value::Bool(false), Value::Null, Value::Json(form.into())]);
    assert_eq!(crate::spam::on_spam(args.clone()).err(), clock.err());
    host.state(|s| {
        s.fails.clear();
        s.fails.insert("options.update");
        s.post = r#"{"hp":"x"}"#.into();
    });
    assert!(crate::spam::on_spam(args).is_err());
    host.state(|s| s.fails.clear());
}
