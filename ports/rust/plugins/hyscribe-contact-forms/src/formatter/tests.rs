// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::unhex;
use core::cell::Cell;
use hyscribe_sdk::Value;
use hyscribe_sdk::test::Host;

std::thread_local! {
    /// Whether `print()` asks the host; the screens' tests read the
    /// formatter's markup before it, as the goldens keep PHP's.
    static HOSTED: Cell<bool> = const { Cell::new(false) };
}

/// `print()`'s markup as the formatter made it, while the host is not asked.
pub(super) fn unsanitized(html: &str) -> Option<String> {
    (!HOSTED.with(Cell::get)).then(|| html.into())
}

#[test]
fn print_hands_the_host_s_wp_kses_the_screen_s_list() {
    let host = Host::<crate::ContactForm7>::new();
    let mut f = Formatter::with(crate::admin::kses::PANELS);
    f.start("dialog", &[("id", Att::text("a"))]);
    let html = f.output();
    let list = allowed_html(crate::admin::kses::PANELS);
    let asked = format!(
        "wp_kses[{:?}, {:?}]",
        Value::from(html.as_str()),
        Value::from(list.as_str())
    );
    host.state(|state| state.values.insert(asked, Value::from("sanitized")));
    HOSTED.with(|hosted| hosted.set(true));
    let mut again = Formatter::with(crate::admin::kses::PANELS);
    again.start("dialog", &[("id", Att::text("a"))]);
    let printed = again.print();
    let mut refused = Formatter::new();
    refused.start("b", &[]);
    let none = refused.print();
    HOSTED.with(|hosted| hosted.set(false));
    assert_eq!((printed.as_str(), none.as_str()), ("sanitized", ""));
}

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
