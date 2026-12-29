// SPDX-License-Identifier: AGPL-3.0-or-later

//! The conversions beyond the sanitizer rows of the golden, which hold
//! PHP's answers for the forms a settings page posts.

use super::*;

fn text(text: &str) -> i64 {
    intval(&Value::from(text))
}

#[test]
fn intval_reads_a_numeric_prefix() {
    assert_eq!(text("1.e3"), 1000);
    assert_eq!(text(".e3"), 0);
    assert_eq!(text("1e"), 1);
    assert_eq!(text("1e+2"), 100);
    assert_eq!(text("2E-1"), 0);
    assert_eq!(text("-2.5e1x"), -25);
    assert_eq!(text("1."), 1);
    assert_eq!(text("+-1"), 0);
    assert_eq!(text("-"), 0);
    assert_eq!(text("\x0c\t5"), 5);
    assert_eq!(text("007"), 7);
}

#[test]
fn intval_saturates_past_php_s_integers() {
    assert_eq!(text("9223372036854775807"), i64::MAX);
    assert_eq!(text("9223372036854775808"), i64::MAX);
    assert_eq!(text("18446744073709551616"), i64::MAX);
    assert_eq!(text("-9223372036854775808"), i64::MIN);
    assert_eq!(text("-9223372036854775809"), i64::MIN);
    assert_eq!(text("-18446744073709551616"), i64::MIN);
    assert_eq!(text("1e30"), i64::MAX);
    assert_eq!(text("-1e30"), i64::MIN);
    assert_eq!(text("-1e400"), 0);
}

#[test]
fn intval_of_other_values() {
    assert_eq!(intval(&Value::Float(f64::NAN)), 0);
    assert_eq!(intval(&Value::Float(f64::INFINITY)), 0);
    assert_eq!(intval(&Value::Float(-2.9)), -2);
    assert_eq!(intval(&Value::Float(1e30)), i64::MAX);
    assert_eq!(intval(&Value::Json("{}".into())), 1);
    assert_eq!(intval(&Value::Json("[0]".into())), 1);
    assert_eq!(intval(&Value::Json("[]".into())), 0);
}

#[test]
fn a_value_echoed() {
    assert_eq!(string(&Value::from("x")), "x");
    assert_eq!(string(&Value::Int(-4)), "-4");
    assert_eq!(string(&Value::Float(2.5)), "2.5");
    assert_eq!(string(&Value::Bool(true)), "1");
    assert_eq!(string(&Value::Bool(false)), "");
    assert_eq!(string(&Value::Null), "");
    assert_eq!(string(&Value::Json("{}".into())), "Array");
}

#[test]
fn trim_takes_php_s_characters_only() {
    assert_eq!(trim(" \t\n\r\0\x0bx y\x0b\0\r\n\t "), "x y");
    assert_eq!(trim("\x0cx\u{a0}"), "\x0cx\u{a0}");
}

#[test]
fn a_priority_within_32_bits() {
    assert_eq!(priority(None), 10);
    assert_eq!(priority(Some(&Value::from("05"))), 5);
    assert_eq!(priority(Some(&Value::from(""))), 0);
    assert_eq!(priority(Some(&Value::from("-7"))), -7);
    assert_eq!(priority(Some(&Value::from("4294967296"))), i32::MAX);
    assert_eq!(priority(Some(&Value::from("-4294967296"))), i32::MIN);
    assert_eq!(priority(Some(&Value::Int(i64::from(i32::MAX)))), i32::MAX);
    assert_eq!(priority(Some(&Value::Int(i64::from(i32::MIN)))), i32::MIN);
}
