// SPDX-License-Identifier: AGPL-3.0-or-later

//! The conversions beyond the recorded settings, as PHP 8.4 answers them.

use super::*;

#[test]
fn numeric_strings_are_php_s() {
    for (text, value) in [
        ("1", Some(1.0)),
        ("-.5e-1", Some(-0.05)),
        ("\x0b\x0c 3 \r", Some(3.0)),
        ("1e", None),
        ("1e+", None),
        ("e5", None),
        ("-", None),
        ("1.2.3", None),
        ("inf", None),
        ("nan", None),
        ("1 2", None),
        ("é", None),
    ] {
        assert_eq!(numeric(text), value, "{text:?}");
    }
}

#[test]
fn floats_print_as_php_prints_them() {
    for (value, printed) in [
        (f64::NAN, "NAN"),
        (f64::INFINITY, "INF"),
        (f64::NEG_INFINITY, "-INF"),
        (0.0, "0"),
        (-0.0, "-0"),
        (1.0, "1"),
        (-2.5, "-2.5"),
        (100.0, "100"),
        (0.5, "0.5"),
        (0.001, "0.001"),
        (1e15, "1.0E+15"),
        (1.25e-10, "1.25E-10"),
        (1e100, "1.0E+100"),
        (12345678901234.0, "12345678901234"),
        (1234567890123.25, "1234567890123.2"),
        (0.3333333333333333, "0.33333333333333"),
    ] {
        assert_eq!(float(value), printed, "{value:?}");
    }
}

#[test]
fn values_cast_to_strings_as_php_casts_them() {
    use hyscribe_sdk::Value;
    for (value, text) in [
        (None, ""),
        (Some(Value::Null), ""),
        (Some(Value::Bool(false)), ""),
        (Some(Value::Bool(true)), "1"),
        (Some(Value::Int(-7)), "-7"),
        (Some(Value::Float(1.5)), "1.5"),
        (Some(Value::from("x")), "x"),
        (Some(Value::Json("[1]".into())), "Array"),
    ] {
        assert_eq!(string(value.as_ref()), text, "{value:?}");
    }
    assert!(empty("") && empty("0") && !empty("00"));
}
