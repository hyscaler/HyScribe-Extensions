// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::collections::BTreeMap;

use super::*;
use crate::upgrade::defaults;

/// The options a fresh site holds, over which a test lays its own.
pub fn site(overrides: &[(&str, Value)]) -> BTreeMap<String, Value> {
    let mut map: BTreeMap<String, Value> =
        defaults().into_iter().map(|(k, v)| (k.into(), v)).collect();
    for (name, value) in overrides {
        map.insert((*name).into(), value.clone());
    }
    map
}

pub fn settings(map: &BTreeMap<String, Value>) -> Result<Settings, Unserved> {
    read(&|name| map.get(name).cloned())
}

#[test]
fn a_fresh_site_reads_as_the_defaults() {
    let s = settings(&site(&[])).unwrap();
    assert!(s.copy_title && s.copy_excerpt && s.copy_content && s.copy_menu_order);
    assert!(
        !s.copy_date && !s.copy_author && !s.copy_slug && !s.copy_password && s.status_is_draft
    );
    assert!(!s.skip_template && !s.skip_thumbnail && !s.skip_format);
    assert_eq!((s.menu_order_increase, s.title_prefix.as_str()), (0, ""));
    assert_eq!(s.types_enabled, ["post", "page"]);
    assert!(s.taxonomies_blacklist.is_empty() && s.meta_blacklist.is_empty());
}

#[test]
fn missing_options_read_as_false() {
    let s = read(&|_| None).unwrap();
    assert!(
        !s.copy_title && s.status_is_draft && s.skip_template && s.skip_thumbnail && s.skip_format
    );
    assert_eq!(s.types_enabled, ["post", "page"]);
}

#[test]
fn options_are_cast_as_php_casts_them() {
    let text = |s: &str| Value::Text(s.into());
    let s = settings(&site(&[
        ("duplicate_post_copytitle", text("1abc")),
        ("duplicate_post_copydate", Value::Json("[1]".into())),
        ("duplicate_post_copystatus", text("1")),
        ("duplicate_post_title_prefix", Value::Json("[\"x\"]".into())),
        ("duplicate_post_title_suffix", Value::Int(5)),
        ("duplicate_post_blacklist", text("a,b")),
        ("duplicate_post_taxonomies_blacklist", text("category")),
        ("duplicate_post_types_enabled", text("book")),
    ]))
    .unwrap();
    assert!(s.copy_title && s.copy_date && !s.status_is_draft);
    assert_eq!(
        (s.title_prefix.as_str(), s.title_suffix.as_str()),
        ("", "5")
    );
    assert_eq!(s.meta_blacklist, "a,b");
    assert_eq!(
        (s.taxonomies_blacklist, s.types_enabled),
        (vec!["category".into()], vec!["book".into()])
    );
}

#[test]
fn the_menu_order_increase_is_what_php_adds() {
    let value = |v: Value| {
        settings(&site(&[("duplicate_post_increase_menu_order_by", v)]))
            .map(|s| s.menu_order_increase)
    };
    for (given, added) in [
        ("5", 5),
        ("-2", -2),
        ("2.7", 2),
        ("abc", 0),
        ("0", 0),
        ("", 0),
        (" 4", 4),
        ("1e2", 100),
        ("0x1A", 0),
    ] {
        assert_eq!(value(Value::Text(given.into())), Ok(added), "{given}");
    }
    assert_eq!(value(Value::Int(3)), Ok(3));
    assert_eq!(value(Value::Bool(true)), Ok(0));
    assert_eq!(value(Value::Null), Ok(0));
    assert_eq!(value(Value::Json("[1]".into())), Ok(0));
    assert!(value(Value::Float(1.5)).is_err());
}

#[test]
fn options_that_php_reads_oddly_are_refused() {
    let bad = |name: &str, value: Value| settings(&site(&[(name, value)])).is_err();
    assert!(bad("duplicate_post_blacklist", Value::Json("[]".into())));
    assert!(bad("duplicate_post_blacklist", Value::Float(1.0)));
    assert!(bad("duplicate_post_title_prefix", Value::Float(1.0)));
    assert!(bad("duplicate_post_title_suffix", Value::Float(1.0)));
    assert!(bad(
        "duplicate_post_taxonomies_blacklist",
        Value::Json("[true]".into())
    ));
    assert!(bad(
        "duplicate_post_types_enabled",
        Value::Json("[true]".into())
    ));
}

#[test]
fn a_text_with_a_number_in_front_adds_nothing() {
    let s = settings(&site(&[(
        "duplicate_post_increase_menu_order_by",
        Value::Text("5abc".into()),
    )]))
    .unwrap();
    assert_eq!(s.menu_order_increase, 0);
}
