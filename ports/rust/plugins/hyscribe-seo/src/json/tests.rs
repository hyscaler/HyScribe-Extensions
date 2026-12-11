// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use alloc::vec;

#[test]
fn values_encode_as_wp_json_encode_with_unescaped_unicode() {
    let value = Json::Map(vec![
        (
            "a/b",
            Json::from("</script>\"\\\u{8}\u{c}\n\r\t\u{1}\u{7f}é\u{2028}\u{2029}"),
        ),
        ("n", Json::Int(17)),
        ("t", Json::Bool(true)),
        ("f", Json::Bool(false)),
        (
            "l",
            Json::List(vec![Json::from(String::from("x")), id("y")]),
        ),
    ]);
    assert_eq!(
        value.encode(),
        "{\"a\\/b\":\"<\\/script>\\\"\\\\\\b\\f\\n\\r\\t\\u0001\u{7f}é\\u2028\\u2029\",\"n\":17,\"t\":true,\"f\":false,\"l\":[\"x\",{\"@id\":\"y\"}]}"
    );
}

#[test]
fn json_is_read_as_php_s_json_decode_reads_it() {
    let text = " {\"a\" : [1, -0.5e+3, 2E2, true, false, null], \"b\":{}, \"c\":[], \"s\":\"\\\"\\\\\\/\\b\\f\\n\\r\\t\\u00e9\\ud83d\\ude00é\"}\n";
    let parsed = parse(text).unwrap();
    assert_eq!(
        parsed.get("a"),
        Some(&Parsed::List(vec![
            Parsed::Number("1".into()),
            Parsed::Number("-0.5e+3".into()),
            Parsed::Number("2E2".into()),
            Parsed::Bool(true),
            Parsed::Bool(false),
            Parsed::Null,
        ]))
    );
    assert_eq!(parsed.get("b"), Some(&Parsed::Map(vec![])));
    assert_eq!(parsed.get("c"), Some(&Parsed::List(vec![])));
    let s = "\"\\/\u{8}\u{c}\n\r\té😀é";
    assert_eq!(parsed.get("s"), Some(&Parsed::Str(s.into())));
    assert_eq!(parsed.get("z"), None);
    assert_eq!(Parsed::Null.get("a"), None);
    let twice = parse("{\"k\":1,\"k\":2}").unwrap();
    assert_eq!(twice.get("k"), Some(&Parsed::Number("2".into())));
    assert_eq!(parse("0"), Some(Parsed::Number("0".into())));
    assert_eq!(
        parse("[[]]"),
        Some(Parsed::List(vec![Parsed::List(vec![])]))
    );
}

#[test]
fn what_is_not_json_is_refused() {
    let refused = [
        "",
        " ",
        "{",
        "{\"a\"}",
        "{\"a\":x}",
        "{\"a\":1,}",
        "{\"a\":1 \"b\":2}",
        "{1:2}",
        "[1,]",
        "[1 2]",
        "[",
        "tru",
        "nul",
        "fals",
        "01",
        "-",
        "1.",
        "1e",
        "1e+",
        ".5",
        "+1",
        "\"a",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\u+123\"",
        "\"\\ud800\"",
        "\"\\ud800\\u0041\"",
        "\"\\ud800\\uzz\"",
        "\"\\ud800x\"",
        "\"\\udc00\"",
        "\"\u{1}\"",
        "1 2",
        "\"\\",
    ];
    for text in refused {
        assert_eq!(parse(text), None, "{text:?}");
    }
    let deep = |n: usize| format!("{}{}", "[".repeat(n), "]".repeat(n));
    assert!(parse(&deep(DEPTH + 1)).is_some());
    assert_eq!(parse(&deep(DEPTH + 2)), None);
    let maps = |n: usize| {
        format!("{}{}", "{\"a\":".repeat(n), "}".repeat(n)).replacen("{\"a\":}", "{}", 1)
    };
    assert!(parse(&maps(DEPTH + 1)).is_some());
    assert_eq!(parse(&maps(DEPTH + 2)), None);
    assert_eq!(parse("\" \""), Some(Parsed::Str(" ".into())));
}

#[test]
fn empty_is_php_s() {
    let empty = [
        "null", "false", "0", "-0", "0.0", "0e5", "\"\"", "\"0\"", "[]", "{}",
    ];
    for text in empty {
        assert!(parse(text).unwrap().is_empty(), "{text}");
    }
    let full = ["true", "1", "0.5", "\"a\"", "\"00\"", "[0]", "{\"a\":0}"];
    for text in full {
        assert!(!parse(text).unwrap().is_empty(), "{text}");
    }
}

#[test]
fn a_read_value_is_set_and_written_back() {
    let text = "{\"a\":[1,-0.5e+3,null,true,false],\"b\":{},\"s\":\"\\/é\\\"\"}";
    let mut parsed = parse(text).unwrap();
    assert_eq!(parsed.encode(), text);
    parsed.set("b", Parsed::Bool(false));
    parsed.set("c", Parsed::Str("x".into()));
    let set = "{\"a\":[1,-0.5e+3,null,true,false],\"b\":false,\"s\":\"\\/é\\\"\",\"c\":\"x\"}";
    assert_eq!(parsed.encode(), set);
    assert_eq!(parsed.clone().entries().len(), 4);
    let mut list = parse("[1]").unwrap();
    list.set("a", Parsed::Null);
    assert_eq!(list.encode(), "[1]");
    assert_eq!(list.entries(), Vec::new());
}
