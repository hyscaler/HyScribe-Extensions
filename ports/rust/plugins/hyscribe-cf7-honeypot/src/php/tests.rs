// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use super::{Key, Val, filter_bool, intval, sanitize_html_class, trim};

/// `(int)` of strings, as PHP 8 on 64-bit casts them.
#[test]
fn intval_reads_a_leading_number() {
    let cases = [
        ("", 0),
        ("12", 12),
        (" \t\n12abc", 12),
        ("-7", -7),
        ("+3", 3),
        ("1.9", 1),
        ("-1.9", -1),
        ("1e3", 1000),
        ("1E+2x", 100),
        ("1e", 1),
        ("1e-", 1),
        (".5", 0),
        ("5.", 5),
        (".", 0),
        ("-", 0),
        ("abc", 0),
        ("0x1A", 0),
        ("99999999999999999999", i64::MAX),
        ("-99999999999999999999", i64::MIN),
        ("1e30", i64::MAX),
        ("-1e30", i64::MIN),
        ("1e999", 0),
    ];
    for (text, expected) in cases {
        assert_eq!(intval(text), expected, "{text:?}");
    }
}

#[test]
fn values_cast_as_php_casts() {
    let array = Val::Arr(Vec::from([(Key::Int(0), Val::str("x"))]));
    let cases = [
        (Val::Null, 0, "", false),
        (Val::Bool(false), 0, "", false),
        (Val::Bool(true), 1, "1", true),
        (Val::Int(-4), -4, "-4", true),
        (Val::Float(2.0), 2, "2", true),
        (Val::Float(0.0), 0, "0", false),
        (Val::Float(1.5), 1, "1.5", true),
        (Val::Float(f64::NAN), 0, "NAN", true),
        (Val::Float(f64::INFINITY), 0, "INF", true),
        (Val::Float(f64::NEG_INFINITY), 0, "-INF", true),
        (
            Val::Float(1e15),
            1_000_000_000_000_000,
            "1000000000000000",
            true,
        ),
        (Val::str("0"), 0, "0", false),
        (Val::str("7 days"), 7, "7 days", true),
        (Val::Arr(Vec::new()), 0, "Array", false),
        (array, 1, "Array", true),
    ];
    for (value, int, text, truthy) in cases {
        assert_eq!(value.int(), int, "{value:?}");
        assert_eq!(value.text(), text, "{value:?}");
        assert_eq!(value.truthy(), truthy, "{value:?}");
    }
}

#[test]
fn large_floats_are_zero() {
    assert_eq!(Val::Float(1e300).int(), 0);
    assert_eq!(Val::Float(-1e300).int(), 0);
}

#[test]
fn loose_comparison_and_booleans() {
    let ones = [
        Val::Bool(true),
        Val::Int(1),
        Val::Float(1.0),
        Val::str("1"),
        Val::str(" 1.0 "),
        Val::str("1e0"),
    ];
    for one in ones {
        assert!(one.equals_one(), "{one:?}");
    }
    let others = [
        Val::Null,
        Val::Bool(false),
        Val::Int(2),
        Val::Float(0.5),
        Val::str("1x"),
        Val::str("x"),
        Val::str(""),
        Val::Arr(Vec::new()),
    ];
    for other in others {
        assert!(!other.equals_one(), "{other:?}");
    }
    for text in ["1", "true", " On ", "YES"] {
        assert!(filter_bool(text), "{text}");
        assert!(Val::str(text).filter_bool());
    }
    for text in ["0", "false", "off", "no", "", "2"] {
        assert!(!filter_bool(text), "{text}");
    }
    assert!(
        Val::Bool(true).filter_bool() && Val::Int(1).filter_bool() && Val::Float(1.0).filter_bool()
    );
    assert!(
        !Val::Null.filter_bool()
            && !Val::Int(2).filter_bool()
            && !Val::Arr(Vec::new()).filter_bool()
    );
    assert!(!Val::Bool(false).filter_bool());
}

#[test]
fn json_round_trips_in_order() {
    let text = r#"{"b":1,"a":[true,null,"q\"\\\u0001é"],"5":2.5,"-3":{"x":-1},"big":18446744073709551615}"#;
    let value = Val::parse_json(text).unwrap_or(Val::Null);
    assert_eq!(value.get("5"), Some(&Val::Float(2.5)));
    assert_eq!(
        value.get("-3").and_then(|v| v.get("x")),
        Some(&Val::Int(-1))
    );
    assert_eq!(value.at("big"), &Val::Float(18_446_744_073_709_551_615.0));
    let written = r#"{"b":1,"a":[true,null,"q\"\\\u0001é"],"5":2.5,"-3":{"x":-1},"big":1.8446744073709552e19}"#;
    assert_eq!(value.json(), written);
    assert_eq!(Val::Float(f64::INFINITY).json(), "0");
    assert_eq!(Val::parse_json("{"), None);
    let deep = "[".repeat(40) + &"]".repeat(40);
    assert_eq!(Val::parse_json(&deep), None);
    let deep = "{\"a\":".repeat(40) + "1" + &"}".repeat(40);
    assert_eq!(Val::parse_json(&deep), None);
    let list = Val::Arr(Vec::from([(Key::Int(1), Val::Int(1))]));
    assert_eq!(list.json(), r#"{"1":1}"#);
}

#[test]
fn the_reader_says_what_it_expects() {
    use serde::de::Expected;
    let expected = super::JsonVisitor(0);
    assert_eq!(alloc::format!("{}", &expected as &dyn Expected), "JSON");
}

#[test]
fn values_cross_the_sdk() {
    let array = Val::map(Vec::from([("a", Val::Int(1))]));
    let cases = [
        (Val::Null, Value::Null),
        (Val::Bool(true), Value::Bool(true)),
        (Val::Int(3), Value::Int(3)),
        (Val::Float(0.5), Value::Float(0.5)),
        (Val::str("t"), Value::Text("t".into())),
        (array.clone(), Value::Json(r#"{"a":1}"#.into())),
    ];
    for (val, value) in cases {
        assert_eq!(val.value(), value);
        assert_eq!(Val::of(&value), val);
    }
    assert_eq!(Val::of(&Value::Json("nope".into())), Val::Null);
    let mut array = array;
    array.set("a", Val::Int(2));
    assert_eq!(array.at("a"), &Val::Int(2));
    let mut scalar = Val::Int(1);
    scalar.set("a", Val::Int(2));
    assert_eq!(scalar, Val::Int(1));
    assert_eq!(scalar.get("a"), None);
    assert_eq!(scalar.first(), None);
    assert!(scalar.entries().is_empty());
    assert_eq!(Key::of("007"), Key::Str("007".into()));
    assert_eq!(Key::of("-0"), Key::Str("-0".into()));
    assert_eq!(Key::of("0"), Key::Int(0));
    assert_eq!(
        Key::of("99999999999999999999"),
        Key::Str("99999999999999999999".into())
    );
}

#[test]
fn strings_as_php_cleans_them() {
    assert_eq!(trim("\0 \t x \r\n\x0b"), "x");
    assert_eq!(sanitize_html_class("a%20b!c_d-e%2"), "abc_d-e2");
    assert_eq!(sanitize_html_class("%zz"), "zz");
    assert_eq!(sanitize_html_class(""), String::new());
}
