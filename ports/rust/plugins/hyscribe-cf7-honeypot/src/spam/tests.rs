// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use super::{Caught, caught, check, on_silent, on_spam};
use crate::php::Val;
use crate::tests::host;

fn json(text: &str) -> Val {
    Val::parse_json(text).unwrap_or(Val::Null)
}

const FORM: &str = r#"{"id":4,"form_tags":[{"type":"text","name":"t"},{"type":"honeypot","name":"hp","options":["timecheck_enabled:true"]},{"type":"honeypot","name":"two"}]}"#;

#[test]
fn each_honeypot_is_checked_in_order() {
    let form = json(FORM);
    let config = json(r#"{"timecheck_value":null}"#);
    let cases: [(&str, Option<Caught>); 8] = [
        ("{}", None),
        (r#"{"t":"x","hp":""}"#, None),
        (r#"{"hp":["a"]}"#, Some(Caught::Stuck("hp".into()))),
        (r#"{"two":"\u0000"}"#, None),
        (r#"{"two":"y"}"#, Some(Caught::Stuck("two".into()))),
        (
            r#"{"hp-time-start":"98"}"#,
            Some(Caught::TooFast(2, "hp".into(), 4)),
        ),
        (
            r#"{"hp-time-start":"-9223372036854775808","hp-time-check":"9223372036854775807"}"#,
            None,
        ),
        (
            r#"{"hp-time-start":"100","hp-time-check":[1]}"#,
            Some(Caught::TooFast(0, "hp".into(), 1)),
        ),
    ];
    for (post, expected) in cases {
        assert_eq!(check(&form, &json(post), &config, 100), expected, "{post}");
    }
    let reasons = [
        (
            Caught::TooFast(-3, "hp".into(), 5),
            "Honeypot detected form submitted too fast (-3 seconds, required: 5 seconds). Field ID = hp",
        ),
        (
            Caught::Stuck("hp".into()),
            "Something is stuck in the honey. Field ID = hp",
        ),
    ];
    for (caught, reason) in reasons {
        assert_eq!(caught.reason(), reason);
    }
}

fn spam(args: Vec<Value>) -> Value {
    on_spam(args).unwrap_or(Value::Text("failed".into()))
}

#[test]
fn spam_passes_through_where_the_check_does_not_run() {
    let host = host();
    host.state(|s| s.post = r#"{"hp":"x"}"#.into());
    let form = Value::Json(FORM.into());
    assert_eq!(spam(Vec::new()), Value::Bool(false));
    assert_eq!(
        spam(Vec::from([Value::Int(1), Value::Null, form.clone()])),
        Value::Int(1)
    );
    let other = Value::Json(r#"{"form_tags":[{"type":"text","name":"hp"}]}"#.into());
    assert_eq!(
        spam(Vec::from([Value::Int(0), Value::Null, other])),
        Value::Int(0)
    );
    let off = json(r#"{"honeypot":{"is_enabled":0}}"#);
    host.state(|s| {
        s.options
            .insert(crate::config::SETTINGS.into(), off.value())
    });
    assert_eq!(
        spam(Vec::from([Value::Int(0), Value::Null, form.clone()])),
        Value::Int(0)
    );
    host.state(|s| s.options.remove(crate::config::SETTINGS));
    host.state(|s| s.post = "not json".into());
    assert_eq!(
        spam(Vec::from([Value::Int(0), Value::Null, form.clone()])),
        Value::Int(0)
    );
    for call in [
        "options.get",
        "superglobals.post",
        "clock.time",
        "options.update",
    ] {
        host.state(|s| {
            s.post = r#"{"hp":"x"}"#.into();
            s.options.remove(crate::config::LEGACY);
            s.fails.insert(call);
        });
        assert!(
            on_spam(Vec::from([Value::Int(0), Value::Null, form.clone()])).is_err(),
            "{call}"
        );
        host.state(|s| s.fails.clear());
    }
}

#[test]
fn the_silent_answer_needs_all_it_reads() {
    let host = host();
    let items =
        Value::Json(r#"{"status":"spam","message":"m","honeypot":{"a":1},"into":"x"}"#.into());
    let spam = Value::Json(r#"{"status":"spam"}"#.into());
    let form = Value::Json(FORM.into());
    let answer = |args: Vec<Value>| on_silent(args).unwrap_or(Value::Text("failed".into()));
    assert_eq!(answer(Vec::new()), Value::Null);
    let odd = Vec::from([Value::Text("x".into()), spam.clone(), form.clone()]);
    assert_eq!(answer(odd), Value::Text("x".into()));
    let odd = Vec::from([items.clone(), Value::Text("x".into()), form.clone()]);
    assert_eq!(answer(odd), items);
    let sent = Value::Json(r#"{"status":"mail_sent"}"#.into());
    assert_eq!(
        answer(Vec::from([items.clone(), sent, form.clone()])),
        items
    );
    caught::set(true);
    assert_eq!(
        answer(Vec::from([items.clone(), spam.clone(), form.clone()])),
        items
    );
    let legacy = json(r#"{"silent_spam_response":1}"#);
    host.state(|s| {
        s.options
            .insert(crate::config::LEGACY.into(), legacy.value())
    });
    assert_eq!(
        answer(Vec::from([items.clone(), spam.clone(), Value::Null])),
        items
    );
    caught::set(false);
    assert_eq!(
        answer(Vec::from([items.clone(), spam.clone(), form.clone()])),
        items
    );
    caught::set(true);
    host.state(|s| {
        let key = "wp_strip_all_tags[Text(\"\"), Bool(false)]";
        s.values.insert(key.into(), Value::Text(String::new()));
    });
    let quiet = json(r#"{"status":"mail_sent","message":"","into":"x"}"#);
    assert_eq!(
        answer(Vec::from([items.clone(), spam.clone(), form.clone()])),
        quiet.value()
    );
    for call in ["meta.get", "context.get"] {
        host.state(|s| s.fails.insert(call));
        assert!(
            on_silent(Vec::from([items.clone(), spam.clone(), form.clone()])).is_err(),
            "{call}"
        );
        host.state(|s| s.fails.clear());
    }
    host.state(|s| s.fails.insert("options.get"));
    assert!(on_silent(Vec::from([items.clone(), spam.clone(), form.clone()])).is_err());
    caught::set(false);
}
