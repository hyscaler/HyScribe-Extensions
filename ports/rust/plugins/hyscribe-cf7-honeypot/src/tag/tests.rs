// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::String;
use alloc::vec::Vec;

use super::{Pattern, Tag, first, timecheck_enabled, timecheck_live};
use crate::php::Val;

fn json(text: &str) -> Val {
    Val::parse_json(text).unwrap_or(Val::Null)
}

fn tag(options: &[&str]) -> Tag {
    Tag {
        kind: "honeypot".into(),
        name: "hp".into(),
        options: options.iter().map(|option| String::from(*option)).collect(),
        values: Vec::new(),
    }
}

#[test]
fn options_match_as_get_option_matches_them() {
    let tag = tag(&[
        "ID:Up",
        "id:bad!",
        "id:",
        "idx:no",
        "id",
        "wrapper-id:w 1",
        "class:a\nb",
        "é:x",
    ]);
    assert_eq!(tag.option("id", Pattern::Id), ["Up"]);
    assert_eq!(tag.option("id", Pattern::Any), ["Up", "bad!"]);
    assert_eq!(tag.option("wrapper-id", Pattern::Any), ["w 1"]);
    assert!(tag.option("class", Pattern::Any).is_empty());
    assert!(tag.option("nothing", Pattern::Any).is_empty());
    assert!(tag.option("é", Pattern::Any).len() == 1);
}

#[test]
fn classes_are_sanitized_once_each() {
    let tag = tag(&["class:b", "class:a", "class:%41!", "class:b"]);
    assert_eq!(tag.class_option("a  b"), "a b");
    assert_eq!(tag.class_option(""), "b a");
}

#[test]
fn the_first_entry_is_php_s_offset_zero() {
    assert_eq!(first(&json(r#"["x"]"#)), Val::str("x"));
    assert_eq!(first(&json(r#"{"1":"x"}"#)), Val::Null);
    assert_eq!(first(&Val::str("true")), Val::str("t"));
    assert_eq!(first(&Val::str("")), Val::str(""));
    assert_eq!(first(&Val::Int(1)), Val::Null);
}

#[test]
fn the_time_check_is_on_as_php_reads_it() {
    let cases = [
        ("null", false),
        ("[]", false),
        (r#"["true"]"#, true),
        (r#"["on"]"#, true),
        (r#"["false"]"#, false),
        (r#"[null, "x"]"#, false),
        (r#"{"1":"true"}"#, false),
        (r#""FALSE""#, false),
        (r#""yes""#, true),
        ("1", true),
        ("0", false),
    ];
    for (value, on) in cases {
        assert_eq!(timecheck_enabled(&json(value)), on, "{value}");
    }
    let config = json(r#"{"timecheck_enabled":["true"]}"#);
    assert!(timecheck_live(&tag(&[]), &config));
    assert!(!timecheck_live(&tag(&["timecheck_enabled:no"]), &config));
    assert!(!timecheck_live(
        &tag(&[]),
        &json(r#"{"timecheck_enabled":null}"#)
    ));
    assert!(!timecheck_live(&tag(&[]), &json("{}")));
}

#[test]
fn a_tag_reads_from_json() {
    let tag = Tag::of(&json(
        r#"{"type":"honeypot","name":"n","options":["a:b",1],"values":["v"]}"#,
    ));
    assert_eq!((tag.kind.as_str(), tag.name.as_str()), ("honeypot", "n"));
    assert_eq!(tag.options, ["a:b", "1"]);
    assert_eq!(tag.values, ["v"]);
    let empty = Tag::of(&Val::Null);
    assert!(empty.name.is_empty() && empty.options.is_empty());
}
