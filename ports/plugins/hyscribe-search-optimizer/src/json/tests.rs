// SPDX-License-Identifier: AGPL-3.0-or-later

//! The encoder against `wp_json_encode()`'s habits, the cleaner against
//! `cleanAndParseData()`, and the reader against JSON.

use super::*;

fn same(text: &str) -> String {
    String::from(text)
}

#[test]
fn strings_are_escaped_as_wp_json_encode_does() {
    let text = Json::from("a/b \"q\" \\ \u{8}\u{c}\n\r\t\u{1} é \u{1f600} <&'>");
    assert_eq!(
        text.encode(),
        r#""a\/b \"q\" \\ \b\f\n\r\t\u0001 \u00e9 \ud83d\ude00 <&'>""#
    );
    assert_eq!(Json::Int(7).encode(), "7");
    assert_eq!(id("u#x").encode(), r##"{"@id":"u#x"}"##);
}

#[test]
fn containers_encode_with_their_keys() {
    let list = Json::List(vec![Json::from("a"), Json::Int(1)]);
    assert_eq!(list.encode(), r#"["a",1]"#);
    let map = Json::Map(vec![("k", list), ("e", Json::List(vec![]))]);
    assert_eq!(map.encode(), r#"{"k":["a",1],"e":[]}"#);
    let gaps = Json::Indexed(vec![(1, Json::Int(2)), (3, Json::from("x"))]);
    assert_eq!(gaps.encode(), r#"{"1":2,"3":"x"}"#);
}

#[test]
fn cleaning_drops_what_is_empty() {
    let mut strip = |text: &str| same(text.trim());
    let graph = Json::Map(vec![
        ("a", Json::from(" x ")),
        ("b", Json::from("")),
        ("c", Json::from("0")),
        ("d", Json::Int(0)),
        ("e", Json::Int(3)),
        ("f", Json::Map(vec![("g", Json::from(" "))])),
        ("h", Json::List(vec![Json::from("p"), Json::from("")])),
        ("i", Json::List(vec![Json::from(""), Json::from("q")])),
        ("j", Json::List(vec![Json::from("r"), Json::from("s")])),
        ("k", Json::List(vec![])),
        (
            "l",
            Json::Indexed(vec![(2, Json::from("t")), (4, Json::from(""))]),
        ),
        ("m", Json::Indexed(vec![(2, Json::from(""))])),
    ]);
    let cleaned = graph.clean(&mut strip).unwrap();
    assert_eq!(
        cleaned.encode(),
        r#"{"a":"x","e":3,"h":{"0":"p"},"i":{"1":"q"},"j":["r","s"],"l":{"2":"t"}}"#
    );
    assert_eq!(
        Json::Map(vec![("b", Json::from(""))]).clean(&mut strip),
        None
    );
    assert_eq!(Json::from("").clean(&mut strip), None);
}

#[test]
fn json_is_read_as_php_reads_it() {
    let text = r#" {"a":{"b":[1,-2.5e3,true,false,null,"x\u00e9\ud83d\ude00\n\/"]},"c":"","d":0} "#;
    let parsed = parse(text).unwrap();
    assert_eq!(
        parsed.at("a.b"),
        Some(&Parsed::List(vec![
            Parsed::Number(same("1")),
            Parsed::Number(same("-2.5e3")),
            Parsed::Bool(true),
            Parsed::Bool(false),
            Parsed::Null,
            Parsed::Str(same("x\u{e9}\u{1f600}\n/")),
        ]))
    );
    assert_eq!(parsed.at("a.x"), None);
    assert_eq!(parsed.at("c").map(Parsed::is_empty), Some(true));
    assert_eq!(parsed.at("d").map(Parsed::is_empty), Some(true));
    assert_eq!(parsed.get("a").map(Parsed::is_empty), Some(false));
    assert_eq!(Parsed::Null.get("a"), None);
    assert!(Parsed::Bool(false).is_empty() && !Parsed::Bool(true).is_empty());
    assert!(Parsed::List(vec![]).is_empty() && Parsed::Map(vec![]).is_empty());
    assert!(!Parsed::Number(same("1")).is_empty() && !Parsed::Str(same("a")).is_empty());
    assert!(Parsed::Null.is_empty());
    assert_eq!(
        parse("\"\\b\\f\\r\\t\""),
        Some(Parsed::Str(same("\u{8}\u{c}\r\t")))
    );
    assert_eq!(parse("[]"), Some(Parsed::List(vec![])));
    assert_eq!(parse("{}"), Some(Parsed::Map(vec![])));
}

#[test]
fn text_that_is_not_json_is_refused() {
    for bad in [
        "",
        "x",
        "nul",
        "tru",
        "[1,]",
        "[1 2]",
        "[1",
        "{\"a\"}",
        "{\"a\":1,}",
        "{\"a\" 1}",
        "{1:2}",
        "{\"a\":1",
        "\"abc",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\u12g4\"",
        "\"\\ud800\"",
        "\"\\ud800\\u0041\"",
        "\"\\udc00\"",
        "\"a\u{1}\"",
        "1.2.3",
        "--1",
        "[1] x",
        "{\"a\":[}",
        "\"\\",
        "\"\\ud800\\ud800\"",
        "\"\\ud800\\uzzzz\"",
        "\"\\ud800\\ue000\"",
        "\"\\u123\u{e9}\"",
        "{\"a\":1 \"b\":2}",
    ] {
        assert_eq!(parse(bad), None, "{bad:?}");
    }
    let nested = |depth: usize| format!("{}{}", "[".repeat(depth), "]".repeat(depth));
    assert!(parse(&nested(DEPTH + 1)).is_some());
    assert_eq!(parse(&nested(DEPTH + 2)), None);
    let objects = format!("{}1{}", "{\"a\":".repeat(DEPTH + 2), "}".repeat(DEPTH + 2));
    assert_eq!(parse(&objects), None);
}
