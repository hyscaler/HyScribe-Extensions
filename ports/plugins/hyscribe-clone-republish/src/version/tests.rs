// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::testing::unhex;

/// PHP's answers, `reference/golden.php version`.
const GOLDEN: &str = include_str!("../../tests/golden/version.tsv");

#[test]
fn versions_compare_as_php_compares_them() {
    let mut failures = Vec::new();
    for line in GOLDEN.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let (a, b) = (unhex(fields[0]), unhex(fields[1]));
        let expected = match fields[2] {
            "-1" => Ordering::Less,
            "0" => Ordering::Equal,
            _ => Ordering::Greater,
        };
        if version_compare(&a, &b) != expected {
            failures.push(format!("{a:?} {b:?}: PHP says {}", fields[2]));
        }
    }
    assert_eq!(GOLDEN.lines().count(), 68 * 68);
    assert!(failures.is_empty(), "{}", failures.join("\n"));
}

#[test]
fn numbers_compare_by_their_digits() {
    assert_eq!(
        numeric(b"99999999999999999999", b"99999999999999999998"),
        Ordering::Greater
    );
    assert_eq!(numeric(b"007", b"7"), Ordering::Equal);
    assert_eq!(numeric(b"12a", b"12"), Ordering::Equal);
    assert_eq!(numeric(b"000", b"0"), Ordering::Equal);
}
