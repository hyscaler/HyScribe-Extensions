// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::testing::{flag, strings};

const GOLDEN: &str = include_str!("../../tests/golden/permissions.tsv");

#[test]
fn decisions_match_what_php_answers() {
    let mut seen = 0;
    for line in GOLDEN.lines() {
        let (key, answer) = line.split_once('\t').unwrap();
        let key = crate::json::parse(key).unwrap();
        let answer = crate::json::parse(answer).unwrap();
        let key = strings(&key);
        let [role, post_type, status, flag_name, enabled] = &key[..] else {
            panic!("{key:?}")
        };
        let list: Vec<String> = if enabled == "default" {
            vec!["post".into(), "page".into()]
        } else {
            vec!["post".into(), "book".into()]
        };
        let facts = Facts {
            can_copy: matches!(role.as_str(), "administrator" | "editor"),
            enabled_types: &list,
            woocommerce_active: false,
            post_type,
            status,
            is_rewrite_copy: flag_name == "rr-copy",
            has_rewrite_copy: flag_name == "has-copy",
        };
        assert_eq!(links_displayed(&facts), flag(&answer, "links"), "{line}");
        assert_eq!(rewrite_allowed(&facts), flag(&answer, "rewrite"), "{line}");
        assert_eq!(
            republish_allowed(status),
            flag(&answer, "republish"),
            "{line}"
        );
        assert_eq!(facts.is_rewrite_copy, flag(&answer, "is_copy"), "{line}");
        assert_eq!(facts.has_rewrite_copy, flag(&answer, "has_copy"), "{line}");
        assert_eq!(
            enabled_types(&facts),
            strings(answer.get("types").unwrap()),
            "{line}"
        );
        let next: Vec<String> = ["publish", "trash", "draft"]
            .iter()
            .map(|o| republished_status(status, o).into())
            .collect();
        assert_eq!(next, strings(answer.get("next").unwrap()), "{line}");
        seen += 1;
    }
    assert_eq!(seen, 504);
}

#[test]
fn woocommerce_takes_products_out() {
    let list = vec!["post".to_string(), "product".to_string()];
    let facts = Facts {
        can_copy: true,
        enabled_types: &list,
        woocommerce_active: true,
        post_type: "product",
        status: "publish",
        is_rewrite_copy: false,
        has_rewrite_copy: false,
    };
    assert_eq!(enabled_types(&facts), ["post"]);
    assert!(!links_displayed(&facts));
}
