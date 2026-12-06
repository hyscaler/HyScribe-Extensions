// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Case, Golden};
use crate::json::Json;
use hyscribe_sdk::i18n::translate;

fn site(user: u64, query: &str) -> Golden {
    Golden::new(&Case {
        name: String::new(),
        user,
        page: "wpcf7".into(),
        query: query.into(),
        posted: "[]".into(),
        post: false,
        filtered: false,
        answer: String::new(),
    })
}

#[test]
fn numbers_group_thousands() {
    assert_eq!(number(0), "0");
    assert_eq!(number(999), "999");
    assert_eq!(number(1000), "1,000");
    assert_eq!(number(1234567), "1,234,567");
}

#[test]
fn versions_compare_by_their_numbers() {
    assert!(version_le("6.2.6", "6.2.6"));
    assert!(version_le("6.2.6", "6.10"));
    assert!(!version_le("6.2.6", "6.2"));
    assert!(!version_le("6.2.6", ""));
}

#[test]
fn request_arguments_are_stripped() {
    let site = site(1, "s=%00+a%E3%80%80");
    assert_eq!(request(&site, "s"), "a");
    assert_eq!(request(&site, "none"), "");
}

#[test]
fn notices_follow_the_page_and_the_user() {
    let warning = "<div class=\"notice notice-warning\"><p>You are not allowed to edit this contact form.</p></div>";
    assert_eq!(
        notices(&site(802, ""), &here(), "wpcf7", "", Some(7001)),
        warning
    );
    let site = site(802, "message=saved");
    assert_eq!(notices(&site, &here(), "wpcf7-integration", "", None), "");
    let validated = site_validated(5);
    assert!(
        notices(&validated, &here(), "wpcf7", "", None)
            .contains("5 invalid contact forms were found")
    );
    assert!(
        notices(&site_validated(0), &here(), "wpcf7", "", None).contains("No invalid contact form")
    );
}

fn site_validated(invalid: u64) -> Golden {
    let mut site = site(1, "message=validated");
    site.validated = ("6.3".into(), invalid);
    site
}

fn here() -> Here {
    Here::new(&site(1, "")).unwrap()
}

#[test]
fn the_validation_page_has_no_reminder() {
    let reminder = "Validate your contact forms now.";
    let shown = |page: &str, action: &str| {
        notices(&site(1, ""), &here(), page, action, None).contains(reminder)
    };
    assert!(!shown("wpcf7", "validate"));
    assert!(shown("wpcf7-new", "validate"));
    assert!(shown("wpcf7", "edit"));
}

#[test]
fn nulls_go_as_wp_kses_no_null_takes_them() {
    assert_eq!(no_null("a\0b\x01\tc\x1f\n"), "ab\tc\n");
    assert_eq!(no_null("x\\\\00y\\z\\"), "xy\\z\\");
}

#[test]
fn a_posted_array_is_no_argument() {
    let mut site = site(1, "a=1");
    site.posted = crate::json::Json::parse("{\"a\":[1]}").unwrap();
    assert_eq!(site.arg("a"), None);
}

#[test]
fn menu_badges_are_php_s() {
    let mut seen = 0;
    for (name, user, php) in crate::admin::golden::menus() {
        let mut case = crate::admin::golden::pages().remove(0);
        (case.name, case.user) = (name.clone(), user);
        let site = Golden::new(&case);
        let titled = |item: &Json| item.items()[0].string();
        let [top, sub] = [php.items()[0], php.items()[1]];
        let contact = format!("{}{}", translate("Contact"), change_notice(&site, ""));
        assert_eq!(titled(top.items()[0]), contact, "{name}");
        let slugs = ["wpcf7-dashboard", "wpcf7", "wpcf7-new", "wpcf7-integration"];
        for item in sub.items() {
            let slug = item.items()[2].string();
            assert!(slugs.contains(&slug.as_str()));
            let plain = titled(item).split(" <span").next().unwrap().to_string();
            assert_eq!(
                titled(item),
                plain + &change_notice(&site, &slug),
                "{name} {slug}"
            );
        }
        seen += 1;
    }
    assert_eq!(seen, 5);
}
