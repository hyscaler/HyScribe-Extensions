// SPDX-License-Identifier: AGPL-3.0-or-later

//! Where the port refuses what Duplicate Page 4.5.9 allows. In PHP a user with
//! `edit_others_posts` copies any post of any type, and publishes the copy
//! whatever their rights over the type: `editor-secret` copies a private post
//! of a type the editor has no rights to, `editor-hidden` a type with no
//! screen, `pre-rich-publish` publishes without `publish_posts`.

use super::copy::{COPY, HARDENED, expected, run};
use super::support::{Fake, rows};
use crate::copy::{Outcome, duplicate};

const DENIED: &str = "call-die\t\"Unauthorized Access.\"";

#[test]
fn php_allows_what_the_port_refuses() {
    for case in [
        "admin-hidden",
        "admin-secret",
        "editor-hidden",
        "editor-secret",
        "pre-secret",
    ] {
        assert!(
            expected(case).last().unwrap().starts_with("call-redirect"),
            "{case}: PHP redirects"
        );
        assert_eq!(run(case), [DENIED], "{case}");
    }
}

#[test]
fn a_status_the_user_may_not_publish_is_pending() {
    for case in ["pre-own-co", "pre-rich-publish"] {
        let golden = expected(case);
        let ours = run(case);
        assert_eq!(ours.len(), golden.len(), "{case}");
        for (ours, theirs) in ours.iter().zip(&golden) {
            if theirs.starts_with("call-insert") {
                let status = theirs
                    .split("\"post_status\":\"")
                    .nth(1)
                    .unwrap()
                    .split('"')
                    .next()
                    .unwrap();
                assert!(["publish", "private"].contains(&status), "{case}");
                assert_eq!(
                    ours,
                    &theirs.replace(
                        &format!("\"post_status\":\"{status}\""),
                        "\"post_status\":\"pending\""
                    ),
                    "{case}"
                );
            } else {
                assert_eq!(ours, theirs, "{case}");
            }
        }
    }
}

#[test]
fn every_hardened_case_is_covered_above() {
    let tested = [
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
    assert_eq!(HARDENED.to_vec(), tested.to_vec());
    for case in HARDENED {
        assert!(!rows(COPY, case).is_empty());
    }
}

#[test]
fn a_failed_insert_with_no_error_ends_the_copy() {
    // PHP goes on with the id 0: terms of object 0, then the redirect.
    let golden = expected("admin-empty");
    assert!(golden.iter().any(|line| line.starts_with("call-terms")));
    assert!(golden.last().unwrap().starts_with("call-redirect"));
    let (mut fake, request, settings) = Fake::load(COPY, "admin-empty");
    fake.insert_zero = true;
    assert_eq!(
        duplicate(&mut fake, &settings, &request),
        Outcome::Die(String::from("Error! Post creation failed."))
    );
    assert!(fake.calls.is_empty());
}

#[test]
fn a_type_that_is_not_registered_is_refused() {
    let (mut fake, request, settings) = Fake::load(COPY, "admin-rich");
    fake.types.clear();
    assert_eq!(
        duplicate(&mut fake, &settings, &request),
        Outcome::Die(String::from("Unauthorized Access."))
    );
}

#[test]
fn an_attachment_has_no_screen_of_its_own_and_may_be_copied() {
    let (mut fake, request, settings) = Fake::load(COPY, "admin-hidden");
    fake.post.as_mut().unwrap().post_type = String::from("attachment");
    fake.types
        .insert(String::from("attachment"), fake.kind.clone().unwrap());
    fake.caps.insert(String::from("read_post:14"), true);
    fake.caps.insert(String::from("edit_posts"), true);
    assert!(matches!(
        duplicate(&mut fake, &settings, &request),
        Outcome::Redirect(_)
    ));
}

fn plain_user(own: bool, may_edit: bool) -> Outcome {
    let (mut fake, request, settings) = Fake::load(COPY, "admin-rich");
    for (cap, answer) in [
        ("manage_options", false),
        ("edit_others_posts", false),
        ("edit_posts", true),
        ("publish_posts", true),
        ("edit_post:5", may_edit),
    ] {
        fake.caps.insert(String::from(cap), answer);
    }
    fake.user = fake.post.as_ref().unwrap().author + u64::from(!own);
    duplicate(&mut fake, &settings, &request)
}

#[test]
fn editing_rights_and_authorship_are_both_needed() {
    let denied = Outcome::Die(String::from("Unauthorized Access."));
    assert!(matches!(plain_user(true, true), Outcome::Redirect(_)));
    assert_eq!(plain_user(true, false), denied);
    assert_eq!(plain_user(false, true), denied);
}
