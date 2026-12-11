// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's tests and conversions over `json_decode()`'s values.

use serde_json::json;

use super::*;

#[test]
fn empty_is_php_empty() {
    for value in [
        json!(null),
        json!(false),
        json!(0),
        json!(0.0),
        json!(""),
        json!("0"),
        json!([]),
        json!({}),
    ] {
        assert!(empty(&value), "{value}");
    }
    for value in [
        json!(true),
        json!(1),
        json!(-0.5),
        json!("a"),
        json!("0.0"),
        json!(" "),
        json!([0]),
        json!({"a": 0}),
    ] {
        assert!(!empty(&value), "{value}");
    }
}

#[test]
fn numeric_strings_follow_php_8() {
    for text in [
        "1", "-1", "+1", "1.5", ".5", "5.", "1e3", "1E-3", " 1", "1 ", "\t1\n", "0", "00", "-.5e+2",
    ] {
        assert!(is_numeric(&json!(text)), "{text:?}");
    }
    for text in [
        "", " ", ".", "-", "e1", "1e", "1e+", "1.2.3", "1 2", "0x1A", "1a", "a", "--1", "1,5",
    ] {
        assert!(!is_numeric(&json!(text)), "{text:?}");
    }
    assert!(is_numeric(&json!(7)) && is_numeric(&json!(0.5)));
    for value in [json!(null), json!(true), json!([1]), json!({"a": 1})] {
        assert!(!is_numeric(&value));
    }
}

#[test]
fn numbers_are_written_as_php_writes_them() {
    let number = |value: serde_json::Value| match value {
        serde_json::Value::Number(n) => number_text(&n),
        _ => unreachable!(),
    };
    assert_eq!(number(json!(7)).unwrap(), "7");
    assert_eq!(number(json!(-7)).unwrap(), "-7");
    assert_eq!(
        number(json!(18446744073709551615u64)).unwrap(),
        "18446744073709551615"
    );
    assert_eq!(number(json!(1.5)).unwrap(), "1.5");
    assert_eq!(number(json!(20.0)).unwrap(), "20");
    assert_eq!(number(json!(0.0)).unwrap(), "0");
    assert_eq!(number(json!(0.001)).unwrap(), "0.001");
    assert_eq!(number(json!(123456789012345.0)).unwrap(), "123456789012345");
    for refused in [json!(1e15), json!(1e300), json!(0.00001), json!(-1e20)] {
        assert!(number(refused).is_err());
    }
}

#[test]
fn text_is_a_string_cast() {
    assert_eq!(text(&json!(null)).unwrap(), "");
    assert_eq!(text(&json!(false)).unwrap(), "");
    assert_eq!(text(&json!(true)).unwrap(), "1");
    assert_eq!(text(&json!(3)).unwrap(), "3");
    assert_eq!(text(&json!("a b")).unwrap(), "a b");
    assert!(text(&json!([1])).is_err());
    assert!(text(&json!({"a": 1})).is_err());
    assert!(text(&json!(1e30)).is_err());
}

#[test]
fn only_the_integer_zero_is_one() {
    assert!(is_int_zero(&json!(0)));
    for value in [
        json!(0.0),
        json!("0"),
        json!(false),
        json!(null),
        json!(1),
        json!(""),
    ] {
        assert!(!is_int_zero(&value), "{value}");
    }
}

#[test]
fn a_refusal_names_what_it_refuses() {
    assert_eq!(Refused::new("x"), Refused(String::from("x")));
}

#[test]
fn a_float_is_written_as_php_writes_it_between_the_exponent_bounds() {
    assert_eq!(float_text(1e-4).as_deref(), Ok("0.0001"));
    assert_eq!(float_text(0.0).as_deref(), Ok("0"));
    assert!(float_text(9.9e-5).is_err());
    assert_eq!(
        float_text(999_999_999_999_999.0).as_deref(),
        Ok("999999999999999")
    );
    assert!(float_text(1e15).is_err());
}

#[test]
fn a_number_is_read_as_php_reads_an_operand() {
    use serde_json::json;
    assert_eq!(number(&json!(3)), Some(3.0));
    assert_eq!(number(&json!(" 2.5 ")), Some(2.5));
    assert_eq!(number(&json!("1e2")), Some(100.0));
    assert_eq!(number(&json!("x")), None);
    assert_eq!(number(&json!("inf")), None);
    assert_eq!(number(&json!("NaN")), None);
    assert_eq!(number(&json!(null)), None);
    assert_eq!(operand(&json!(null)), Ok(0.0));
    assert_eq!(operand(&json!(true)), Ok(1.0));
    assert_eq!(operand(&json!("4")), Ok(4.0));
    assert!(operand(&json!("")).is_err());
    assert!(operand(&json!([1])).is_err());
}

#[test]
fn half_is_an_integer_only_where_both_are_integers_and_it_divides() {
    use serde_json::json;
    assert_eq!(half(&json!(10)), Ok(json!(5)));
    assert_eq!(half(&json!("10")), Ok(json!(5)));
    assert_eq!(half(&json!(7)), Ok(json!(3.5)));
    assert_eq!(half(&json!("7.5")), Ok(json!(3.75)));
    assert_eq!(half(&json!(4.0)), Ok(json!(2.0)));
    assert_eq!(half(&json!(null)), Ok(json!(0)));
    assert_eq!(half(&json!(false)), Ok(json!(0)));
    assert_eq!(half(&json!(true)), Ok(json!(0.5)));
    assert!(half(&json!("wide")).is_err());
}

#[test]
fn above_zero_compares_as_php_does() {
    use serde_json::json;
    assert_eq!(above_zero(&json!(null)), Ok(false));
    assert_eq!(above_zero(&json!(true)), Ok(true));
    assert_eq!(above_zero(&json!(false)), Ok(false));
    assert_eq!(above_zero(&json!("")), Ok(false));
    assert_eq!(above_zero(&json!("2")), Ok(true));
    assert_eq!(above_zero(&json!(-1)), Ok(false));
    assert_eq!(above_zero(&json!(0)), Ok(false));
    assert!(above_zero(&json!("thick")).is_err());
    assert!(truthy(&json!("a")));
    assert!(!truthy(&json!("0")));
}
