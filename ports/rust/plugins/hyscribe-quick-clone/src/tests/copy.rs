// SPDX-License-Identifier: AGPL-3.0-or-later

//! The copy against PHP's calls for each case of `reference/copy.list`.

use super::support::{Fake, NEW, cases, rows};
use crate::copy::{Outcome, duplicate};

pub const COPY: &str = include_str!("../../tests/golden/copy.tsv");

/// The cases where PHP copies and the port refuses or lowers the status:
/// see `harden.rs`.
pub const HARDENED: [&str; 9] = [
    "admin-empty",
    "admin-hidden",
    "admin-secret",
    "editor-hidden",
    "editor-secret",
    "pre-own-co",
    "pre-private-publish",
    "pre-rich-publish",
    "pre-secret",
];

/// What the port does for a case, as golden rows.
pub fn run(case: &str) -> Vec<String> {
    let (mut fake, request, settings) = Fake::load(COPY, case);
    let outcome = duplicate(&mut fake, &settings, &request);
    let mut lines = std::mem::take(&mut fake.calls);
    lines.push(match outcome {
        Outcome::Redirect(url) => format!(
            "call-redirect\t{}",
            serde_json::to_string(&url.replace(&format!("post={NEW}"), "post=%new%")).unwrap()
        ),
        Outcome::Die(message) => format!("call-die\t{}", serde_json::to_string(&message).unwrap()),
    });
    lines
}

pub fn expected(case: &str) -> Vec<String> {
    rows(COPY, case)
        .into_iter()
        .filter(|(kind, _)| kind.starts_with("call-"))
        .map(|(kind, text)| format!("{kind}\t{text}"))
        .collect()
}

#[test]
fn copies_as_php_does() {
    let mut checked = 0;
    for case in cases(COPY) {
        if HARDENED.contains(&case) {
            continue;
        }
        assert_eq!(run(case), expected(case), "{case}");
        checked += 1;
    }
    assert_eq!(checked, 62 - HARDENED.len());
}

#[test]
fn an_error_from_the_insert_ends_the_copy() {
    let (mut fake, request, settings) = Fake::load(COPY, "admin-rich");
    fake.insert_error = Some(String::from("Content, title, and excerpt are empty."));
    assert_eq!(
        duplicate(&mut fake, &settings, &request),
        Outcome::Die(String::from("Content, title, and excerpt are empty."))
    );
    assert!(fake.calls.is_empty());
}

#[test]
fn other_plugins_may_keep_serialized_objects_by_prefix() {
    let (mut fake, request, settings) = Fake::load(COPY, "admin-rich");
    fake.prefixes = Some(vec![String::from("ser_")]);
    duplicate(&mut fake, &settings, &request);
    assert!(fake.calls.iter().any(|c| c.contains("\"ser_obj\"")));
    assert!(!fake.calls.iter().any(|c| c.contains("\"breakdance_x\"")));
    assert!(fake.calls.iter().any(|c| c.contains("\"ser_inner\"")));
}
