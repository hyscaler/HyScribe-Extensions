// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn map(entries: Vec<(&'static str, Json)>) -> Json {
    Json::Map(entries)
}

fn encoded(text: &str) -> String {
    encode(&Json::from(text))
}

#[test]
fn encode_writes_strings_lists_and_maps() {
    assert_eq!(encoded("plain/slash"), "\"plain/slash\"");
    assert_eq!(encode(&Json::List(vec![])), "[]");
    assert_eq!(encode(&map(vec![])), "{}");
    let value = map(vec![
        ("a", "x".into()),
        ("b", Json::List(vec!["1".into(), String::from("2").into()])),
        ("c", id("http://x/#id")),
    ]);
    assert_eq!(
        encode(&value),
        "{\"a\":\"x\",\"b\":[\"1\",\"2\"],\"c\":{\"@id\":\"http://x/#id\"}}"
    );
}

#[test]
fn encode_escapes_like_php() {
    assert_eq!(encoded("a\"b\\c"), "\"a\\\"b\\\\c\"");
    assert_eq!(encoded("\u{8}\u{c}\n\r\t"), "\"\\b\\f\\n\\r\\t\"");
    assert_eq!(encoded("\u{1}\u{1f}"), "\"\\u0001\\u001f\"");
    assert_eq!(encoded(" ~\u{7f}"), "\" ~\u{7f}\"");
    assert_eq!(encoded("\u{80}é"), "\"\\u0080\\u00e9\"");
    assert_eq!(encoded("😀"), "\"\\ud83d\\ude00\"");
}

#[test]
fn encode_cannot_close_the_script_it_is_printed_in() {
    assert_eq!(encoded("</script>"), "\"\\u003C/script>\"");
    assert_eq!(encoded("<!--"), "\"\\u003C!--\"");
}

#[test]
fn encode_normalizes_ampersands_as_kses_does() {
    assert_eq!(encoded("a & b"), "\"a &amp; b\"");
    assert_eq!(encoded("&"), "\"&amp;\"");
    assert_eq!(
        encoded("&amp; &lt; &#38; &#8217;"),
        "\"&amp; &lt; &#38; &#8217;\""
    );
    assert_eq!(encoded("&;"), "\"&amp;;\"");
    assert_eq!(encoded("&#;"), "\"&amp;#;\"");
    assert_eq!(encoded("&#x26;"), "\"&amp;#x26;\"");
    assert_eq!(encoded("&abc"), "\"&amp;abc\"");
    assert_eq!(encoded("&#12"), "\"&amp;#12\"");
    assert_eq!(encoded("&&amp;"), "\"&amp;&amp;\"");
}

#[test]
fn parse_reads_every_kind_of_value() {
    assert_eq!(parse("null"), Some(Parsed::Null));
    assert_eq!(parse("true"), Some(Parsed::Bool(true)));
    assert_eq!(parse("false"), Some(Parsed::Bool(false)));
    assert_eq!(parse("-1.5e+3"), Some(Parsed::Number("-1.5e+3".into())));
    assert_eq!(parse("12"), Some(Parsed::Number("12".into())));
    assert_eq!(parse("\"a\""), Some(Parsed::Str("a".into())));
    assert_eq!(parse("[]"), Some(Parsed::List(vec![])));
    assert_eq!(parse("{}"), Some(Parsed::Map(vec![])));
    assert_eq!(
        parse(" [ 1 , \"x\" ,\n[ null ] ]\t"),
        Some(Parsed::List(vec![
            Parsed::Number("1".into()),
            Parsed::Str("x".into()),
            Parsed::List(vec![Parsed::Null]),
        ]))
    );
    assert_eq!(
        parse("{ \"a\" : 1 , \"b\":{\"c\":[]}}"),
        Some(Parsed::Map(vec![
            ("a".into(), Parsed::Number("1".into())),
            (
                "b".into(),
                Parsed::Map(vec![("c".into(), Parsed::List(vec![]))])
            ),
        ]))
    );
}

#[test]
fn parse_reads_string_escapes() {
    let got = parse("\"\\n\\t\\r\\b\\f\\/\\\\\\\"\\u00e9é\"");
    assert_eq!(
        got,
        Some(Parsed::Str("\n\t\r\u{8}\u{c}/\\\"éé".to_string()))
    );
}

#[test]
fn parse_refuses_what_is_not_json() {
    for text in [
        "",
        " ",
        "x",
        "nul",
        "tru",
        "fals",
        "[1,",
        "[",
        "[1 2]",
        "[,]",
        "{",
        "{1:2}",
        "{\"a\"}",
        "{\"a\":}",
        "{\"a\" 1}",
        "{\"a\":1 2}",
        "{\"a\":1,}",
        "\"abc",
        "\"\\",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\uzzzz\"",
        "\"\\ud83d\"",
        "1 x",
        "null null",
    ] {
        assert_eq!(parse(text), None, "{text:?}");
    }
}

#[test]
fn parse_limits_the_depth() {
    let nested = |n: usize| format!("{}1{}", "[".repeat(n), "]".repeat(n));
    assert!(parse(&nested(32)).is_some());
    assert!(parse(&nested(33)).is_none());
    let maps = |n: usize| format!("{}1{}", "{\"a\":".repeat(n), "}".repeat(n));
    assert!(parse(&maps(32)).is_some());
    assert!(parse(&maps(33)).is_none());
}

#[test]
fn get_reads_a_key_of_an_object() {
    let object = parse("{\"a\":\"x\",\"b\":2}").unwrap();
    assert_eq!(object.get("a"), Some(&Parsed::Str("x".into())));
    assert_eq!(object.get("b"), Some(&Parsed::Number("2".into())));
    assert_eq!(object.get("c"), None);
    assert_eq!(Parsed::Null.get("a"), None);
    assert_eq!(parse("[1]").unwrap().get("a"), None);
}

#[test]
fn text_is_a_string_or_a_number() {
    assert_eq!(Parsed::Str("a".into()).text(), Some("a"));
    assert_eq!(Parsed::Number("1".into()).text(), Some("1"));
    assert_eq!(Parsed::Null.text(), None);
    assert_eq!(Parsed::Bool(true).text(), None);
    assert_eq!(Parsed::List(vec![]).text(), None);
}

#[test]
fn is_empty_follows_php() {
    let empty = [
        Parsed::Null,
        Parsed::Bool(false),
        Parsed::Number("0".into()),
        Parsed::Str(String::new()),
        Parsed::Str("0".into()),
        Parsed::List(vec![]),
        Parsed::Map(vec![]),
    ];
    for value in empty {
        assert!(value.is_empty(), "{value:?}");
    }
    let full = [
        Parsed::Bool(true),
        Parsed::Number("1".into()),
        Parsed::Number("0.0".into()),
        Parsed::Str("a".into()),
        Parsed::List(vec![Parsed::Null]),
        Parsed::Map(vec![("a".into(), Parsed::Null)]),
    ];
    for value in full {
        assert!(!value.is_empty(), "{value:?}");
    }
}
