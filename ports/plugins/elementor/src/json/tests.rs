// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::php::tests::golden;

#[test]
fn texts_decode_and_encode_as_php_does() {
    let cases = golden("decode");
    assert_eq!(cases.len(), 36);
    for (text, answer) in cases {
        let found = match decode(&text) {
            Ok(value) => encode(&value).unwrap_or_else(|| String::from("false")),
            Err(error) => {
                assert_eq!(error, Error::Syntax, "{text}");
                String::from("error")
            }
        };
        assert_eq!(found, answer, "{text}");
    }
}

#[test]
fn texts_past_the_bounds_are_refused() {
    let long = format!("\"{}\"", "a".repeat(MAX_BYTES));
    assert_eq!(decode(&long), Err(Error::TooLong));
    let fits = format!("{}{}", "[".repeat(MAX_DEPTH), "]".repeat(MAX_DEPTH));
    assert!(decode(&fits).is_ok());
    assert_eq!(decode(&"[".repeat(MAX_DEPTH + 1)), Err(Error::TooDeep));
    let objects = format!(
        "{}1{}",
        r#"{"a":"#.repeat(MAX_DEPTH + 1),
        "}".repeat(MAX_DEPTH + 1)
    );
    assert_eq!(decode(&objects), Err(Error::TooDeep));
}

#[test]
fn every_escape_and_number_form_is_read() {
    assert_eq!(decode(r#""\u00e9\u20ac\"""#).unwrap(), Value::from("é€\""));
    assert_eq!(decode("-12").unwrap(), Value::Int(-12));
    assert_eq!(decode("2.5e+1").unwrap(), Value::Float(25.0));
    assert_eq!(decode("1E-1").unwrap(), Value::Float(0.1));
    for bad in [
        "1e",
        "1e+",
        "-a",
        "\"\\u12G4\"",
        "\"abc",
        "\"\\",
        "{\"a\" 1}",
        "{\"a\":1,}",
        "[1",
        "\"\\ud800\\x\"",
        "\u{0}",
    ] {
        assert_eq!(decode(bad), Err(Error::Syntax), "{bad}");
    }
    assert_eq!(decode("\"\u{1f600}\"").unwrap(), Value::from("\u{1f600}"));
}

#[test]
fn lists_and_objects_encode_by_their_keys() {
    assert_eq!(
        encode(&decode(r#"{"0":"a","1":"b"}"#).unwrap()).unwrap(),
        r#"["a","b"]"#
    );
    assert_eq!(
        encode(&decode(r#"{"x":[1,{"y":null}]}"#).unwrap()).unwrap(),
        r#"{"x":[1,{"y":null}]}"#
    );
    assert_eq!(encode(&decode(r#"[[1e400]]"#).unwrap()), None);
    assert_eq!(encode(&decode(r#"{"a":1e400}"#).unwrap()), None);
    assert_eq!(
        encode(&Value::from("\u{1f}\u{7f}")).unwrap(),
        "\"\\u001f\u{7f}\""
    );
}

#[test]
fn text_after_the_value_is_not_json() {
    assert_eq!(decode("[] ]"), Err(Error::Syntax));
    assert_eq!(decode(" 1 "), Ok(Value::Int(1)));
}

#[test]
fn broken_escapes_and_keys_are_not_json() {
    for bad in [
        "{\"\\x\":1}",
        "\"\\u12",
        "\"\\u00\u{20ac}\"",
        "\"\\ud800\\u12G4\"",
    ] {
        assert_eq!(decode(bad), Err(Error::Syntax), "{bad}");
    }
}

#[test]
fn texts_at_the_bounds_are_read() {
    let longest = format!("\"{}\"", "a".repeat(MAX_BYTES - 2));
    assert!(decode(&longest).is_ok());
    let objects = format!("{}1{}", r#"{"a":"#.repeat(MAX_DEPTH), "}".repeat(MAX_DEPTH));
    assert!(decode(&objects).is_ok());
    assert_eq!(encode(&Value::from(" ~")).unwrap(), "\" ~\"");
}
