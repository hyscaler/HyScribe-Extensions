// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn p(text: &str) -> Option<Json> {
    parse(text)
}

#[test]
fn scalars_and_containers_read() {
    assert_eq!(p(" null "), Some(Json::Null));
    assert_eq!(p("true"), Some(Json::Bool(true)));
    assert_eq!(p("false"), Some(Json::Bool(false)));
    assert_eq!(p("-12"), Some(Json::Int(-12)));
    assert_eq!(p("1.5"), Some(Json::Float(1.5)));
    assert_eq!(p("1e2"), Some(Json::Float(100.0)));
    assert_eq!(p("[]"), Some(Json::List(vec![])));
    assert_eq!(p("{}"), Some(Json::Map(vec![])));
    assert_eq!(
        p(r#"{"a":[1,"x"],"b":{"c":null}}"#),
        Some(Json::Map(vec![
            (
                "a".into(),
                Json::List(vec![Json::Int(1), Json::Str("x".into())])
            ),
            ("b".into(), Json::Map(vec![("c".into(), Json::Null)])),
        ]))
    );
}

#[test]
fn strings_unescape() {
    assert_eq!(
        p(r#""a\"\\\/\b\f\n\r\t\u00e9""#),
        Some(Json::Str("a\"\\/\u{8}\u{c}\n\r\t\u{e9}".into()))
    );
    assert_eq!(p(r#""\ud83d\ude00""#), Some(Json::Str("\u{1f600}".into())));
    assert_eq!(p("\"caf\u{e9}\""), Some(Json::Str("caf\u{e9}".into())));
}

#[test]
fn bad_text_is_refused() {
    for bad in [
        "",
        "nul",
        "tru",
        "x",
        "[",
        "[1",
        "[1,",
        "[1 2]",
        "{",
        "{1:2}",
        "{\"a\"}",
        "{\"\\q\":1}",
        "\"\\udc00\"",
        "{\"a\":1",
        "{\"a\":1 \"b\":2}",
        "\"a",
        "\"\\q\"",
        "\"\\u12\"",
        "\"\\uzzzz\"",
        "\"\\ud83d\"",
        "\"\\ud83dx\"",
        "\"\\ud83d\\u0041\"",
        "\"\\ud83d\\u",
        "1 2",
        "-",
        "1e",
        "\"\\",
        "{\"a\":",
    ] {
        assert_eq!(p(bad), None, "{bad:?}");
    }
    let deep = "[".repeat(40) + &"]".repeat(40);
    assert_eq!(p(&deep), None);
    let deep_map = "{\"a\":".repeat(40) + "1" + &"}".repeat(40);
    assert_eq!(p(&deep_map), None);
}

#[test]
fn values_and_truth() {
    let map = p(r#"{"a":1,"b":[2]}"#).unwrap();
    assert_eq!(map.get("a"), Some(&Json::Int(1)));
    assert_eq!(map.get("z"), None);
    assert_eq!(Json::Null.get("a"), None);
    assert_eq!(map.values().unwrap().len(), 2);
    assert_eq!(p("[1,2]").unwrap().values().unwrap().len(), 2);
    assert_eq!(Json::Int(1).values(), None);
    for (json, truthy) in [
        (Json::Null, false),
        (Json::Bool(true), true),
        (Json::Bool(false), false),
        (Json::Int(0), false),
        (Json::Int(2), true),
        (Json::Float(0.0), false),
        (Json::Float(0.5), true),
        (Json::Str(String::new()), false),
        (Json::Str("0".into()), false),
        (Json::Str("a".into()), true),
        (Json::List(vec![]), false),
        (Json::List(vec![Json::Null]), true),
        (Json::Map(vec![]), false),
        (Json::Map(vec![("a".into(), Json::Null)]), true),
    ] {
        assert_eq!(json.truthy(), truthy, "{json:?}");
    }
}

#[test]
fn nesting_stops_after_the_depth_limit() {
    let nested = |n: usize| "[".repeat(n) + &"]".repeat(n);
    assert!(p(&nested(32)).is_some());
    assert_eq!(p(&nested(33)), None);
    let maps = |n: usize| "{\"a\":".repeat(n) + "1" + &"}".repeat(n);
    assert!(p(&maps(32)).is_some());
    assert_eq!(p(&maps(33)), None);
}
