// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn s(text: &str) -> Json {
    Json::Str(text.to_string())
}

fn n(text: &str) -> Json {
    Json::Number(text.to_string())
}

#[test]
fn reads_each_kind_of_value() {
    let parsed =
        parse(r#" {"a": [1, -2.5e3, "x", true, false, null], "b": {}, "c": []} "#).unwrap();
    let list = parsed.get("a").unwrap();
    let expected = Json::List(vec![
        n("1"),
        n("-2.5e3"),
        s("x"),
        Json::Bool(true),
        Json::Bool(false),
        Json::Null,
    ]);
    assert_eq!(list, &expected);
    assert_eq!(parsed.get("b"), Some(&Json::Map(vec![])));
    assert_eq!(parsed.get("c"), Some(&Json::List(vec![])));
    assert_eq!(parsed.get("d"), None);
    assert_eq!(n("1").get("a"), None);
}

#[test]
fn a_repeated_key_gives_its_last_value() {
    assert_eq!(parse(r#"{"a":1,"a":2}"#).unwrap().get("a"), Some(&n("2")));
}

#[test]
fn reads_escapes() {
    let parsed = parse(r#""\"\\\/\b\f\n\r\t\u00e9\ud83d\ude00""#).unwrap();
    assert_eq!(parsed, s("\"\\/\u{8}\u{c}\n\r\t\u{e9}\u{1f600}"));
}

#[test]
fn refuses_what_is_not_json() {
    for text in [
        "",
        "{",
        "[",
        "[1",
        "[1,",
        "[1 2]",
        "{\"a\"",
        "{\"a\":",
        "{\"a\":1",
        "{\"a\":1,",
        "{1:2}",
        "{\"a\" 1}",
        "\"abc",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\ud83d\"",
        "\"\\ud83dx\"",
        "\"\\ud83d\\u0041\"",
        "\"\\udc00\"",
        "\"\u{1}\"",
        "tru",
        "nul",
        "fals",
        "1 2",
        "-",
        "+",
        "1..2",
        "\"\\",
        "\"\\u00zz\"",
    ] {
        assert_eq!(parse(text), None, "{text:?}");
    }
}

#[test]
fn a_surrogate_pair_must_be_whole() {
    for text in [r#""\ud800""#, r#""\ud800\u12""#, r#""\ud800\u0041""#] {
        assert_eq!(parse(text), None, "{text}");
    }
    assert_eq!(parse(r#""\ud83d\ude00""#), Some(s("\u{1f600}")));
}

#[test]
fn nesting_stops_at_a_depth() {
    let deep = format!("{}{}", "[".repeat(40), "]".repeat(40));
    assert_eq!(parse(&deep), None);
    let shallow = format!("{}{}", "[".repeat(30), "]".repeat(30));
    assert!(parse(&shallow).is_some());
}

#[test]
fn truth_follows_php() {
    for (value, truth) in [
        (Json::Null, false),
        (Json::Bool(true), true),
        (Json::Bool(false), false),
        (n("0"), false),
        (n("0.0"), false),
        (n("2"), true),
        (s(""), false),
        (s("0"), false),
        (s("a"), true),
        (Json::List(vec![]), false),
        (Json::List(vec![Json::Null]), true),
        (Json::Map(vec![]), false),
        (Json::Map(vec![("a".into(), Json::Null)]), true),
    ] {
        assert_eq!(value.truthy(), truth, "{value:?}");
    }
}

#[test]
fn values_cast_to_an_array() {
    assert_eq!(Json::List(vec![n("1")]).values(), vec![&n("1")]);
    assert_eq!(
        Json::Map(vec![("k".into(), n("2"))]).values(),
        vec![&n("2")]
    );
    assert!(Json::Null.values().is_empty());
    assert_eq!(s("a").values(), vec![&s("a")]);
}

#[test]
fn nesting_is_allowed_to_the_limit_and_no_further() {
    let nested = |depth: usize, open: &str, close: &str| {
        format!("{}1{}", open.repeat(depth), close.repeat(depth))
    };
    let object = |depth: usize| {
        let mut text = "1".to_string();
        for _ in 0..depth {
            text = format!("{{\"a\":{text}}}");
        }
        text
    };
    assert!(parse(&nested(32, "[", "]")).is_some());
    assert_eq!(parse(&nested(33, "[", "]")), None);
    assert!(parse(&object(32)).is_some());
    assert_eq!(parse(&object(33)), None);
}

#[test]
fn a_space_is_allowed_in_a_string_and_a_control_is_not() {
    assert_eq!(parse("\"a b\""), Some(s("a b")));
    assert_eq!(parse("\"a\u{1f}b\""), None);
}
