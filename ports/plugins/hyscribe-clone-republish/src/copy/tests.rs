// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::Value;

use super::*;
use crate::json::Json;
use crate::settings::tests::{settings, site};
use crate::testing::{dump, flag, int, rows, strings, text, value_of};

const CLONE: &str = include_str!("../../tests/golden/clone.tsv");
const REPUBLISH: &str = include_str!("../../tests/golden/republish.tsv");

const SELF: u64 = 7;
const OTHER: u64 = 1007;

/// Cases whose title text holds a tag, or whose meta list is a regular
/// expression the port does not run.
const NO_TITLE: [&str; 1] = ["prefix-gt"];
const NO_META: [&str; 3] = ["meta-glob-pipe", "meta-glob-dot", "meta-glob-hash"];

fn source(input: &Json, row_source: &Json) -> Source {
    let post = input.get("post").unwrap();
    let field = |key: &str, default: &str| match post.get(key) {
        Some(Json::Str(s)) => s.clone(),
        _ => default.into(),
    };
    let number = |key: &str, default: i64| match post.get(key) {
        Some(Json::Int(n)) => *n,
        _ => default,
    };
    Source {
        post_type: field("post_type", "post"),
        status: field("post_status", "publish"),
        title: field("post_title", "Original"),
        content: field("post_content", "<p>Body</p>"),
        content_filtered: String::new(),
        excerpt: field("post_excerpt", "Excerpt"),
        name: field("post_name", "original"),
        mime_type: field("post_mime_type", ""),
        comment_status: field("comment_status", "closed"),
        ping_status: field("ping_status", "closed"),
        password: field("post_password", ""),
        date: field("post_date", "2020-01-02 03:04:05"),
        author: if text_is(post.get("author"), "self") {
            SELF
        } else {
            OTHER
        },
        parent: number("post_parent", 0),
        menu_order: number("menu_order", 3),
        hierarchical: flag(row_source, "hierarchical"),
    }
}

fn text_is(json: Option<&Json>, expected: &str) -> bool {
    matches!(json, Some(Json::Str(s)) if s == expected)
}

fn user(caps: &Json) -> User {
    User {
        id: SELF,
        publish_posts: flag(caps, "publish_posts"),
        publish_pages: flag(caps, "publish_pages"),
        edit_others_posts: flag(caps, "edit_others_posts"),
        edit_others_pages: flag(caps, "edit_others_pages"),
    }
}

fn site_of(input: &Json) -> alloc::collections::BTreeMap<String, Value> {
    let overrides: Vec<(String, Value)> = match input.get("options") {
        Some(Json::Map(entries)) => entries
            .iter()
            .map(|(k, v)| (k.clone(), value_of(v)))
            .collect(),
        _ => Vec::new(),
    };
    let borrowed: Vec<(&str, Value)> = overrides
        .iter()
        .map(|(k, v)| (k.as_str(), v.clone()))
        .collect();
    site(&borrowed)
}

fn author(label: &str) -> u64 {
    match label {
        "self" => SELF,
        "other" => OTHER,
        n => n.parse().unwrap(),
    }
}

fn author_of(json: Option<&Json>) -> u64 {
    match json {
        Some(Json::Str(s)) => author(s),
        Some(Json::Int(n)) => *n as u64,
        other => panic!("{other:?}"),
    }
}

/// The distinct keys of a copy's meta, less what the plugin writes after and
/// the ping markers a published copy's own insert adds.
fn copied_keys(meta: &Json, source_keys: &[String]) -> Vec<String> {
    let mut keys: Vec<String> = Vec::new();
    for pair in meta.values().unwrap() {
        let key = match pair.values().unwrap()[0] {
            Json::Str(s) => s.clone(),
            other => panic!("{other:?}"),
        };
        let own = matches!(key.as_str(), "_pingme" | "_encloseme") && !source_keys.contains(&key);
        if key != "_dp_original" && !own && !keys.contains(&key) {
            keys.push(key);
        }
    }
    keys.sort();
    keys
}

fn sorted(mut keys: Vec<String>) -> Vec<String> {
    keys.sort();
    keys
}

#[test]
fn clones_plan_what_php_inserts() {
    let mut planned = 0;
    let mut refused = 0;
    let mut failed = 0;
    for (name, case) in rows(CLONE) {
        let input = case.get("inputs").unwrap();
        let from = case.get("source").unwrap();
        let map = site_of(input);
        let settings = settings(&map).unwrap();
        let source = source(input, from);
        let status = text(input, "status");
        let parent = match input.get("parent") {
            Some(Json::Int(n)) => *n,
            _ => 0,
        };
        let plan = clone_plan(
            &settings,
            &source,
            status,
            parent,
            &user(case.get("caps").unwrap()),
        );
        let (die, insert_error) = match case.get("die") {
            Some(Json::Str(s)) => (s.strip_prefix("die:"), !s.starts_with("die:")),
            _ => (None, false),
        };
        if let Some(message) = die {
            assert_eq!(
                plan.unwrap_err().message().as_deref(),
                Some(message),
                "{name}"
            );
            refused += 1;
            continue;
        }
        let expected = case.get("plan").unwrap();
        let Ok(plan) = plan else {
            assert!(NO_TITLE.contains(&name), "{name}");
            continue;
        };
        assert!(!NO_TITLE.contains(&name), "{name}");
        assert_eq!(plan.menu_order, int(expected, "menu_order"), "{name}");
        assert_eq!(
            plan.comment_status,
            text(expected, "comment_status"),
            "{name}"
        );
        assert_eq!(plan.ping_status, text(expected, "ping_status"), "{name}");
        assert_eq!(
            plan.author,
            author_of(expected.get("post_author")),
            "{name}"
        );
        assert_eq!(plan.content, text(expected, "post_content"), "{name}");
        assert_eq!(
            plan.content_filtered,
            text(expected, "post_content_filtered"),
            "{name}"
        );
        assert_eq!(plan.excerpt, text(expected, "post_excerpt"), "{name}");
        assert_eq!(plan.mime_type, text(expected, "post_mime_type"), "{name}");
        assert_eq!(plan.parent, int(expected, "post_parent"), "{name}");
        assert_eq!(plan.password, text(expected, "post_password"), "{name}");
        assert_eq!(plan.status, text(expected, "post_status"), "{name}");
        assert_eq!(plan.title, text(expected, "post_title"), "{name}");
        assert_eq!(plan.post_type, text(expected, "post_type"), "{name}");
        assert_eq!(plan.name, text(expected, "post_name"), "{name}");
        match expected.get("post_date") {
            Some(Json::Str(date)) => {
                assert_eq!(plan.date.as_deref(), Some(date.as_str()), "{name}")
            }
            _ => assert_eq!(plan.date, None, "{name}"),
        }
        if insert_error {
            failed += 1;
            continue;
        }
        let row = case.get("row").unwrap();
        // A future copy dated by the clock is published by WordPress.
        if plan.status != "future" {
            assert_eq!(plan.status, text(row, "post_status"), "{name}");
        }
        assert_eq!(plan.menu_order, int(row, "menu_order"), "{name}");
        assert_eq!(plan.parent, int(row, "post_parent"), "{name}");
        assert_eq!(plan.excerpt, text(row, "post_excerpt"), "{name}");
        if plan.title != " " {
            assert_eq!(plan.title, text(row, "post_title"), "{name}");
        }
        planned += 1;

        let keys = strings(from.get("meta_keys").unwrap());
        match clone_meta_keys(&settings, &keys) {
            Ok(kept) => {
                assert!(!NO_META.contains(&name), "{name}");
                // The copy's `_dp_original` is set again after the copy.
                let mut kept = sorted(kept.into_iter().map(String::from).collect());
                kept.retain(|k| k != "_dp_original");
                assert_eq!(
                    kept,
                    copied_keys(case.get("meta").unwrap(), &keys),
                    "{name}"
                );
            }
            Err(_) => assert!(NO_META.contains(&name), "{name}"),
        }

        let taxonomies = strings(from.get("taxonomies").unwrap());
        let copied = clone_taxonomies(&settings, &taxonomies, flag(from, "formats"));
        let terms = case.get("terms").unwrap();
        let held = from.get("terms").unwrap();
        if let Json::Map(entries) = held {
            for (taxonomy, _) in entries {
                assert_eq!(
                    copied.contains(taxonomy),
                    terms.get(taxonomy).is_some(),
                    "{name} {taxonomy}: {}",
                    dump(terms)
                );
            }
        }
    }
    assert_eq!((planned, refused, failed), (58, 2, 1));
}

#[test]
fn rewrite_copies_plan_what_php_inserts() {
    let mut cases = 0;
    for (name, case) in rows(REPUBLISH) {
        let input = case.get("inputs").unwrap();
        let from = case.get("source").unwrap();
        let source = source(input, from);
        let plan = rewrite_plan(&source, &user(case.get("caps").unwrap()));
        let row = case.get("row").unwrap();
        assert_eq!(plan.title, text(row, "post_title"), "{name}");
        assert_eq!(plan.status, text(row, "post_status"), "{name}");
        assert_eq!(plan.name, text(row, "post_name"), "{name}");
        assert_eq!(plan.author, author_of(row.get("post_author")), "{name}");
        assert_eq!(plan.date.as_deref(), Some(text(row, "post_date")), "{name}");
        assert_eq!(plan.password, text(row, "post_password"), "{name}");
        assert_eq!(plan.parent, int(row, "post_parent"), "{name}");
        assert_eq!(plan.menu_order, int(row, "menu_order"), "{name}");
        assert_eq!(plan.excerpt, text(row, "post_excerpt"), "{name}");
        assert_eq!(plan.content, text(row, "post_content"), "{name}");
        assert_eq!(plan.post_type, text(row, "post_type"), "{name}");

        let keys = strings(from.get("meta_keys").unwrap());
        let kept = sorted(
            rewrite_meta_keys(&keys)
                .into_iter()
                .map(String::from)
                .collect(),
        );
        let mut expected = copied_keys(case.get("meta").unwrap(), &keys);
        expected.retain(|k| !k.starts_with("_dp_"));
        assert_eq!(kept, expected, "{name}");

        let taxonomies = strings(from.get("taxonomies").unwrap());
        let copied = rewrite_taxonomies(&taxonomies, flag(from, "formats"));
        let terms = case.get("terms").unwrap();
        if let Json::Map(entries) = terms {
            for (taxonomy, _) in entries {
                assert!(copied.contains(taxonomy), "{name}");
            }
        }

        let writes = rewrite_meta_writes(11, 12, "{now}");
        let wrote = |object: u64| -> Vec<(String, String)> {
            let mut pairs: Vec<(String, String)> = writes
                .iter()
                .filter(|w| w.0 == object)
                .map(|w| (w.1.into(), w.2.clone()))
                .collect();
            pairs.sort();
            pairs
        };
        let mut php: Vec<(String, String)> = Vec::new();
        for pair in case.get("meta").unwrap().values().unwrap() {
            let pair = pair.values().unwrap();
            if let (Json::Str(k), Json::Str(v)) = (pair[0], pair[1])
                && k.starts_with("_dp_")
            {
                let v = if v == "{source}" {
                    "11".to_string()
                } else {
                    v.clone()
                };
                php.push((k.clone(), v));
            }
        }
        php.sort();
        assert_eq!(wrote(12), php, "{name}");
        let mut on_original: Vec<(String, String)> = Vec::new();
        for pair in case.get("original_meta").unwrap().values().unwrap() {
            let pair = pair.values().unwrap();
            if let (Json::Str(k), Json::Str(v)) = (pair[0], pair[1]) {
                on_original.push((k.clone(), v.replace("{new}", "12")));
            }
        }
        assert_eq!(wrote(11), on_original, "{name}");
        assert!(flag(&case, "stamp_is_now"), "{name}");
        cases += 1;
    }
    assert_eq!(cases, 8);
}

#[test]
fn an_attachment_keeps_its_status_and_gets_a_blank_title() {
    let source = Source {
        post_type: "attachment".into(),
        status: "inherit".into(),
        title: "T".into(),
        ..Source::default()
    };
    let plan = rewrite_plan(&source, &User::default());
    assert_eq!((plan.title.as_str(), plan.status.as_str()), ("", "inherit"));
}

#[test]
fn a_menu_order_past_the_range_is_not_followed() {
    let map = site(&[(
        "duplicate_post_increase_menu_order_by",
        Value::Int(i64::MAX),
    )]);
    let source = Source {
        post_type: "post".into(),
        menu_order: 1,
        ..Source::default()
    };
    let plan = clone_plan(&settings(&map).unwrap(), &source, "", 0, &User::default());
    assert_eq!(
        plan,
        Err(Refusal::Unserved(Unserved(
            "a menu order past the integer range"
        )))
    );
    assert_eq!(plan.unwrap_err().message(), None);
}

#[test]
fn meta_patterns_match_as_the_regular_expression_does() {
    assert!(matches("a*b", "a_b") && matches("a*b", "ab") && !matches("a*b", "a-b"));
    assert!(matches("a", "a\n") && !matches("a", "a\n\n") && !matches("a", "b"));
    assert!(matches("", "") && !matches("", "x") && matches("*", ""));
    assert!(!matches("a", ""));
}

#[test]
fn a_post_format_taxonomy_is_added_where_the_type_supports_formats() {
    let all = clone_taxonomies(&settings(&site(&[])).unwrap(), &["category".into()], true);
    assert_eq!(all, ["category", "post_format"]);
    assert_eq!(rewrite_taxonomies(&["category".into()], true), all);
}

#[test]
fn a_title_prefix_with_markup_is_not_followed() {
    let map = site(&[("duplicate_post_title_prefix", Value::Text("<b>".into()))]);
    let source = Source {
        post_type: "post".into(),
        ..Source::default()
    };
    let plan = clone_plan(&settings(&map).unwrap(), &source, "", 0, &User::default());
    assert!(matches!(plan, Err(Refusal::Unserved(_))));
}

#[test]
fn post_format_is_added_only_where_supported_and_missing() {
    let settings = settings(&site(&[])).unwrap();
    let only = |list: &[&str], formats: bool| {
        clone_taxonomies(
            &settings,
            &list.iter().map(|s| (*s).into()).collect::<Vec<_>>(),
            formats,
        )
    };
    assert_eq!(only(&["category"], false), ["category"]);
    assert_eq!(only(&["post_format"], true), ["post_format"]);
}
