// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::String;
use alloc::vec;

use super::*;

fn s(text: &str) -> Json {
    Json::Str(text.into())
}

fn n(text: &str) -> Json {
    Json::Number(text.into())
}

#[test]
fn scalars_parse() {
    assert_eq!(parse("null"), Some(Json::Null));
    assert_eq!(parse(" true "), Some(Json::Bool(true)));
    assert_eq!(parse("\tfalse\r\n"), Some(Json::Bool(false)));
    assert_eq!(parse("0"), Some(n("0")));
    assert_eq!(parse("-12.5e+3"), Some(n("-12.5e+3")));
    assert_eq!(parse("1E-2"), Some(n("1E-2")));
    assert_eq!(parse("7e2"), Some(n("7e2")));
}

#[test]
fn malformed_text_is_none() {
    for bad in [
        "",
        "nul",
        "nulls",
        "tru",
        "x",
        "-",
        "01",
        "1.",
        "1e",
        "1e+",
        "-a",
        "\"open",
        "\"\\x\"",
        "\"\u{1}\"",
        "[1,]",
        "[1 2]",
        "{1:2}",
        "{\"a\" 1}",
        "{\"a\":}",
        "{\"a\":1,}",
        "{",
        "[",
        "\"\\u12\"",
        "\"\\u12g4\"",
        "\"\\ud800\"",
        "\"\\ud800\\u0041\"",
        "\"\\ud800x\"",
        "\"\\u+041\"",
        "\"\\",
        "\"\\udc00\"",
        "[1",
        "[1}",
        "nope",
        "\"\\ud800xxdc00\"",
        "{\"a\":1]",
        "{\"a",
        "{\"a\"",
        "{\"a\":1",
        "{\"a\":1,",
        "{\"a\":1 \"b\":2}",
        "\"\\u12",
        "\"\\ud800\\u12\"",
    ] {
        assert_eq!(parse(bad), None, "{bad:?}");
    }
}

#[test]
fn strings_unescape() {
    assert_eq!(
        parse(r#""a\"\\\/\b\f\n\r\t\u00e9\ud83d\ude00""#),
        Some(s("a\"\\/\u{8}\u{c}\n\r\t\u{e9}\u{1f600}"))
    );
    assert_eq!(parse("\"\u{e9}\""), Some(s("\u{e9}")));
}

#[test]
fn arrays_and_objects_keep_their_order() {
    assert_eq!(parse("[]"), Some(Json::Array(vec![])));
    assert_eq!(parse("{ }"), Some(Json::Object(vec![])));
    assert_eq!(
        parse(r#"[ 1 , "a", [null], {"b": false} ]"#),
        Some(Json::Array(vec![
            n("1"),
            s("a"),
            Json::Array(vec![Json::Null]),
            Json::Object(vec![("b".into(), Json::Bool(false))]),
        ]))
    );
    assert_eq!(
        parse(r#"{"z":1, "a":2}"#),
        Some(Json::Object(vec![
            ("z".into(), n("1")),
            ("a".into(), n("2"))
        ]))
    );
}

#[test]
fn nesting_is_bounded() {
    let arrays = |depth: usize| {
        let mut text = String::new();
        text.extend(core::iter::repeat_n('[', depth));
        text.extend(core::iter::repeat_n(']', depth));
        text
    };
    assert!(parse(&arrays(DEPTH)).is_some());
    assert_eq!(parse(&arrays(DEPTH + 1)), None);
    let objects = |depth: usize| {
        let mut text = String::new();
        text.extend(core::iter::repeat_n("{\"a\":", depth));
        text.push('1');
        text.extend(core::iter::repeat_n('}', depth));
        text
    };
    assert!(parse(&objects(DEPTH)).is_some());
    assert_eq!(parse(&objects(DEPTH + 1)), None);
}
