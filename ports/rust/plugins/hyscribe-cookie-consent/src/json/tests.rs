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
    assert_eq!(json.get("l").unwrap().entries().len(), 2);
    assert_eq!(json.get("l").unwrap().entries()[1].0, "1");
    assert_eq!(json.get("a").unwrap().entries().len(), 1);
    assert!(Json::Null.entries().is_empty());
    assert!(json.is_array() && !Json::Null.is_array());
    assert!(json.get("a").unwrap().is_set() && !json.get("n").unwrap().is_set());
    assert_eq!(json.at(&["a", "b"]).unwrap().str(), Some("7"));
    assert_eq!(Json::Null.str(), None);

    assert_eq!(Json::Null.scalar_text().as_deref(), Some(""));
    assert_eq!(Json::Bool(false).scalar_text().as_deref(), Some(""));
    assert_eq!(Json::Bool(true).scalar_text().as_deref(), Some("1"));
    assert_eq!(num("916").scalar_text().as_deref(), Some("916"));
    assert_eq!(Json::Str("s".into()).scalar_text().as_deref(), Some("s"));
    assert_eq!(Json::List(vec![]).scalar_text(), None);
    assert_eq!(Json::Map(vec![]).scalar_text(), None);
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

#[test]
fn numbers_are_written_as_php_writes_floats_and_integers() {
    for (text, written) in [
        ("5", "5"),
        ("-5", "-5"),
        ("1.5", "1.5"),
        ("2.0", "2.0"),
        ("0.0", "0.0"),
        ("1e3", "1000.0"),
        ("1E3", "1000.0"),
        ("0.0001", "0.0001"),
        ("1e-5", "1.0e-5"),
        ("-2.5e-7", "-2.5e-7"),
        ("999999999999999.0", "999999999999999.0"),
        ("1e15", "1.0e+15"),
        ("1e20", "1.0e+20"),
        ("1.5e25", "1.5e+25"),
        ("-1e20", "-1.0e+20"),
        ("1e999", "0"),
        ("-1e999", "0"),
    ] {
        assert_eq!(num(text).encode(false, true), written, "{text}");
    }
}

#[test]
fn strings_are_written_as_json_encode_writes_them() {
    let text = Json::Str("a/b<c>d\"e\\f\u{8}\u{c}\n\r\t\u{1}\u{7f}é😀".into());
    assert_eq!(
        text.encode(false, true),
        "\"a/b<c>d\\\"e\\\\f\\b\\f\\n\\r\\t\\u0001\u{7f}\\u00e9\\ud83d\\ude00\""
    );
    assert_eq!(
        text.encode(true, false),
        "\"a\\/b\\u003Cc\\u003Ed\\\"e\\\\f\\b\\f\\n\\r\\t\\u0001\u{7f}\\u00e9\\ud83d\\ude00\""
    );
    assert_eq!(Json::Str("</p>".into()).encode(false, false), "\"<\\/p>\"");
}

#[test]
fn arrays_are_lists_only_when_their_keys_run_from_zero() {
    let map = |keys: &[&str]| Json::Map(keys.iter().map(|k| (k.to_string(), Json::Null)).collect());
    assert_eq!(map(&[]).encode(false, true), "[]");
    assert_eq!(map(&["0", "1"]).encode(false, true), "[null,null]");
    assert_eq!(
        map(&["1", "0"]).encode(false, true),
        "{\"1\":null,\"0\":null}"
    );
    assert_eq!(
        map(&["0", "x"]).encode(false, true),
        "{\"0\":null,\"x\":null}"
    );
    assert_eq!(Json::List(vec![]).encode(false, true), "[]");
    assert_eq!(
        Json::List(vec![Json::Bool(true), Json::Bool(false), Json::Null]).encode(false, true),
        "[true,false,null]"
    );
}
