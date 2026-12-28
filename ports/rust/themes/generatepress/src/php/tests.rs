// SPDX-License-Identifier: AGPL-3.0-or-later
// Test code: a golden that does not parse is a failed test.
#![allow(clippy::string_slice)]

//! The casts against PHP's own, as HyScribe's PHP oracle recorded them
//! (`crates/hyscribe-phpser/tests/golden/cast.tsv` of the HyScribe checkout
//! beside this repository, by its `reference/phpser/cast-golden.php`).

use alloc::vec;

use super::*;

const CASTS: &str =
    include_str!("../../../../../../../HyScribe/crates/hyscribe-phpser/tests/golden/cast.tsv");

fn hex(digits: &str) -> Vec<u8> {
    (0..digits.len())
        .step_by(2)
        .map(|at| u8::from_str_radix(&digits[at..at + 2], 16).unwrap())
        .collect()
}

/// The text up to `end`, and the bytes after it.
fn upto(bytes: &[u8], end: u8) -> (String, &[u8]) {
    let at = bytes.iter().position(|&b| b == end).unwrap();
    (
        String::from_utf8(bytes[..at].to_vec()).unwrap(),
        &bytes[at + 1..],
    )
}

/// `unserialize()` of the scalars and arrays the golden holds, with the
/// bytes it did not read.
fn unserialize(bytes: &[u8]) -> (Php, &[u8]) {
    match bytes[0] {
        b'N' => (Php::Null, &bytes[2..]),
        b'b' => (Php::Bool(bytes[2] == b'1'), &bytes[4..]),
        b'i' => {
            let (n, rest) = upto(&bytes[2..], b';');
            (Php::Int(n.parse().unwrap()), rest)
        }
        b'd' => {
            let (f, rest) = upto(&bytes[2..], b';');
            let f = match f.as_str() {
                "NAN" => f64::NAN,
                "INF" => f64::INFINITY,
                "-INF" => f64::NEG_INFINITY,
                f => f.parse().unwrap(),
            };
            (Php::Float(f), rest)
        }
        b's' => {
            let (length, rest) = upto(&bytes[2..], b':');
            let length: usize = length.parse().unwrap();
            let text = String::from_utf8_lossy(&rest[1..1 + length]).into_owned();
            (Php::Str(text), &rest[length + 3..])
        }
        b'a' => {
            let (count, rest) = upto(&bytes[2..], b':');
            let mut rest = &rest[1..];
            let mut members = Vec::new();
            for _ in 0..count.parse::<usize>().unwrap() {
                let (key, after) = unserialize(rest);
                let (value, after) = unserialize(after);
                members.push((key.to_php_string(), value));
                rest = after;
            }
            (Php::Arr(members), &rest[1..])
        }
        other => panic!("{}", other as char),
    }
}

fn value(digits: &str) -> Php {
    unserialize(&hex(digits)).0
}

/// Whether two floats are the same, NaN being the same as NaN.
fn same_float(a: f64, b: f64) -> bool {
    (a.is_nan() && b.is_nan()) || a.to_bits() == b.to_bits() || a == b
}

/// The golden's strings that are not valid UTF-8, which no setting
/// crossing as JSON holds.
fn utf8(digits: &str) -> bool {
    let bytes = hex(digits);
    let (Php::Str(text), _) = unserialize(&bytes) else {
        return true;
    };
    !text.contains('\u{fffd}')
}

#[test]
fn the_casts_are_php_s() {
    let mut checked = 0;
    for line in CASTS.lines() {
        let [kind, given, result] = line.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{line}");
        };
        if !utf8(given) {
            continue;
        }
        let (given, result) = (value(given), value(result));
        let ok = match (kind, &result) {
            ("empty", Php::Bool(b)) => given.empty() == *b && given.truthy() != *b,
            ("is_numeric", Php::Bool(b)) => given.is_numeric() == *b,
            ("float", Php::Float(f)) => same_float(given.floatval(), *f),
            ("int", Php::Int(n)) => given.intval() == *n,
            ("string", Php::Str(text)) => given.to_php_string() == *text,
            ("plus", _) => continue,
            _ => panic!("{line}"),
        };
        assert!(ok, "{kind} of {given:?}: PHP gives {result:?}");
        checked += 1;
    }
    assert!(checked > 500, "{checked}");
}

#[test]
fn absint_is_the_absolute_integer() {
    assert_eq!(t("-12px").absint(), Php::Int(12));
    assert_eq!(Php::Int(i64::MIN).absint(), Php::Int(i64::MAX));
    assert_eq!(Php::Null.absint(), Php::Int(0));
}

#[test]
fn values_cross_from_the_host() {
    assert_eq!(Php::from_value(&Value::Null), Php::Null);
    assert_eq!(Php::from_value(&Value::Bool(true)), Php::Bool(true));
    assert_eq!(Php::from_value(&Value::Int(-3)), Php::Int(-3));
    assert_eq!(Php::from_value(&Value::Float(0.5)), Php::Float(0.5));
    assert_eq!(Php::from_value(&Value::Text("a".into())), t("a"));
    assert_eq!(Php::from_value(&Value::Json("{".into())), Php::Null);
    assert_eq!(
        Php::from_value(&Value::Json(
            "[1, 2.5, 1e999, null, true, \"x\", {\"k\": []}]".into()
        )),
        Php::Arr(vec![
            ("0".into(), Php::Int(1)),
            ("1".into(), Php::Float(2.5)),
            ("2".into(), Php::Float(f64::INFINITY)),
            ("3".into(), Php::Null),
            ("4".into(), Php::Bool(true)),
            ("5".into(), t("x")),
            ("6".into(), Php::Arr(vec![("k".into(), Php::Arr(vec![]))])),
        ])
    );
}

#[test]
fn keys_and_members_read_arrays() {
    let array = Php::Arr(vec![("a".into(), Php::Int(1))]);
    assert_eq!(array.key("a"), Php::Int(1));
    assert_eq!(array.key("b"), Php::Null);
    assert_eq!(t("a").key("a"), Php::Null);
    assert_eq!(array.members(), vec![("a".into(), Php::Int(1))]);
    assert_eq!(Php::Null.members(), vec![]);
    assert_eq!(t("x").members(), vec![("0".into(), t("x"))]);
    assert!(t("x").same(&t("x")));
    assert!(!t("1").same(&Php::Int(1)));
    assert_eq!(F, Php::Bool(false));
}

#[test]
fn floats_print_as_php_prints_them() {
    for (f, printed) in [
        (123_456.0, "123456"),
        (-0.000_012_345, "-1.2345E-5"),
        (0.0001, "0.0001"),
        (-1.5, "-1.5"),
        (-0.0, "-0"),
    ] {
        assert_eq!(float_string(f), printed, "{f}");
    }
}
