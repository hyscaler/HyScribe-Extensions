// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn num(n: &str) -> Json {
    Json::Num(n.into())
}

#[test]
fn scalars_lists_and_maps_are_read_in_order() {
    let text = " {\"b\" : [1, -0.5e+3, 2E2, true, false, null, \"x\"], \"a\":{}, \"c\":[] }\n";
    let json = parse(text).unwrap();
    assert_eq!(
        json,
        Json::Map(vec![
            (
                "b".into(),
                Json::List(vec![
                    num("1"),
                    num("-0.5e+3"),
                    num("2E2"),
                    Json::Bool(true),
                    Json::Bool(false),
                    Json::Null,
                    Json::Str("x".into()),
                ])
            ),
            ("a".into(), Json::Map(vec![])),
            ("c".into(), Json::List(vec![])),
        ])
    );
}

#[test]
fn strings_decode_their_escapes() {
    let json = parse("\"\\\"\\\\\\/\\b\\f\\n\\r\\t\\u00e9\\ud83d\\ude00é\"").unwrap();
    assert_eq!(json, Json::Str("\"\\/\u{8}\u{c}\n\r\té😀é".into()));
}

#[test]
fn a_repeated_key_keeps_its_place_and_its_last_value() {
    let json = parse("{\"a\":1,\"b\":2,\"a\":3}").unwrap();
    assert_eq!(
        json,
        Json::Map(vec![("a".into(), num("3")), ("b".into(), num("2"))])
    );
}

#[test]
fn what_is_not_json_is_not_read() {
    for text in [
        "",
        "{",
        "[",
        "[1,",
        "[1 2]",
        "{\"a\"}",
        "{\"a\":}",
        "{\"a\":1 \"b\":2}",
        "{1:2}",
        "\"abc",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\u12zz\"",
        "\"\\ud800\"",
        "\"\\ud800x\"",
        "\"\\ud800\\u0041\"",
        "\"\\udc00\"",
        "\"\n\"",
        "tru",
        "nul",
        "fals",
        "-",
        "1 2",
        "{\"a\":1}x",
        "{\"a\"",
        "{\"a\":1",
        "[1",
        "\"\\",
        "\"\\u",
        "\"\\ud800\\u",
    ] {
        assert_eq!(parse(text), None, "{text:?}");
    }
}

#[test]
fn nesting_is_bounded() {
    let deep = "[".repeat(70) + &"]".repeat(70);
    assert_eq!(parse(&deep), None);
    let fine = "[".repeat(10) + &"]".repeat(10);
    assert!(parse(&fine).is_some());
}

#[test]
fn values_are_read_by_php_s_rules() {
    let json = parse("{\"a\":{\"b\":\"7\"},\"l\":[\"1\",2],\"n\":null}").unwrap();
    assert_eq!(json.at(&["a", "b"]), Some(&Json::Str("7".into())));
    assert_eq!(json.at(&["a", "x"]), None);
    assert_eq!(Json::Null.get("a"), None);
    assert_eq!(json.get("l").unwrap().values().len(), 2);
    assert_eq!(json.get("a").unwrap().values().len(), 1);
    assert!(Json::Null.values().is_empty());

    for empty in [
        Json::Null,
        Json::Bool(false),
        num("0"),
        num("0.0"),
        Json::Str(String::new()),
        Json::Str("0".into()),
        Json::List(vec![]),
        Json::Map(vec![]),
    ] {
        assert!(empty.is_empty(), "{empty:?}");
    }
    for full in [
        Json::Bool(true),
        num("5"),
        Json::Str("a".into()),
        Json::Str("0.0".into()),
        Json::List(vec![Json::Null]),
        Json::Map(vec![("a".into(), Json::Null)]),
    ] {
        assert!(!full.is_empty(), "{full:?}");
    }

    assert_eq!(Json::Null.text(), "");
    assert_eq!(Json::Bool(false).text(), "");
    assert_eq!(Json::Bool(true).text(), "1");
    assert_eq!(num("916").text(), "916");
    assert_eq!(Json::Str("s".into()).text(), "s");
    assert_eq!(Json::List(vec![]).text(), "Array");
    assert_eq!(Json::Map(vec![]).text(), "Array");

    assert!(Json::Bool(true).is_one());
    assert!(!Json::Bool(false).is_one());
    assert!(num("1").is_one());
    assert!(Json::Str("1".into()).is_one());
    assert!(Json::Str("1.0".into()).is_one());
    assert!(!Json::Str("2".into()).is_one());
    assert!(!Json::Str("x".into()).is_one());
    assert!(!Json::Null.is_one());
}

#[test]
fn a_unicode_escape_cut_inside_a_character_is_refused() {
    assert_eq!(parse("\"\\u123\u{e9}\""), None);
    assert_eq!(parse("\"\\u12\u{e9}3\""), None);
}

#[test]
fn nesting_is_allowed_to_the_limit_in_arrays_and_maps() {
    let arrays = |n: usize| "[".repeat(n) + &"]".repeat(n);
    assert!(parse(&arrays(65)).is_some());
    assert_eq!(parse(&arrays(66)), None);
    let maps = |n: usize| "{\"a\":".repeat(n) + "1" + &"}".repeat(n);
    assert!(parse(&maps(64)).is_some());
    assert_eq!(parse(&maps(65)), None);
}
