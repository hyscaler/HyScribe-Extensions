// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::unhex;

/// PHP's `wpcf7_autop()`, `reference/autop-golden.php`: input and output
/// in hex.
const GOLDEN: &str = include_str!("../../tests/golden/autop.tsv");

#[test]
fn formats_as_php_does() {
    let mut failures = Vec::new();
    for line in GOLDEN.lines() {
        let (input, expected) = line.split_once('\t').unwrap();
        let (input, expected) = (unhex(input), unhex(expected));
        let got = autop(&input);
        if got != expected {
            failures.push(format!("{input:?}\n  PHP:  {expected:?}\n  port: {got:?}"));
        }
    }
    assert_eq!(GOLDEN.lines().count(), 565);
    assert!(
        failures.is_empty(),
        "{} of 565:\n{}",
        failures.len(),
        failures.join("\n")
    );
}

#[test]
fn start_tags_normalize_as_php_s() {
    assert_eq!(normalize_start_tag("<BR>"), ("<BR />".into(), "br".into()));
    assert_eq!(
        normalize_start_tag("<input a=\"x\"/ >"),
        ("<input a=\"x\"/ />".into(), "input".into())
    );
    assert_eq!(normalize_start_tag("p"), ("<p>".into(), "p".into()));
    assert_eq!(normalize_start_tag("<\n<b>"), ("<\n<b>".into(), "b".into()));
    assert_eq!(normalize_start_tag("<x"), ("<<x>".into(), "<x".into()));
    assert_eq!(normalize_start_tag("< a>"), ("< a>".into(), " a".into()));
    assert_eq!(normalize_start_tag("<\n<\n<b>").1, "b");
    assert!(!valid_name("a:B") && !valid_name("A:b") && valid_name("a1:b2"));
}

#[test]
fn start_tags_build_from_attributes() {
    let mut f = Formatter::new();
    f.append_start_tag("input", &[("a", Att::Off)], "");
    f.append_start_tag("div", &[], "");
    f.append_start_tag("Bad", &[], "");
    assert_eq!(f.output(), "<input  />\n<div>\n</div>");
}
