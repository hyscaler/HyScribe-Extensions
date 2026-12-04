// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `disable_comments_options` array and the decision Disable Comments'
//! `is_disabled_for_post()` makes from it.

use alloc::string::String;
use alloc::vec::Vec;

use crate::json::{Json, parse};

/// The settings the port acts on.
#[derive(Debug, PartialEq)]
pub struct Settings {
    everywhere: bool,
    types: Vec<Json>,
    /// `show_existing_comments`.
    pub show_existing: bool,
}

/// A numeric string's value, as PHP's `is_numeric()` reads it.
fn numeric(text: &str) -> Option<f64> {
    let text = text.trim_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let plain = text
        .chars()
        .all(|c| c.is_ascii_digit() || "+-.eE".contains(c));
    let start = text
        .chars()
        .next()
        .is_some_and(|c| c.is_ascii_digit() || "+-.".contains(c));
    if plain && start {
        text.parse().ok()
    } else {
        None
    }
}

/// PHP 8's `$type == $item` for a post type and a stored list item.
fn loosely_equals(post_type: &str, item: &Json) -> bool {
    match item {
        Json::Str(s) => {
            s == post_type
                || matches!((numeric(s), numeric(post_type)), (Some(a), Some(b)) if a == b)
        }
        Json::Bool(b) => *b,
        Json::Int(n) => numeric(post_type).is_some_and(|t| t == *n as f64),
        Json::Float(f) => numeric(post_type).is_some_and(|t| t == *f),
        _ => false,
    }
}

/// Whether `allowed_comment_types` less `blocked_comment_types` holds a type.
fn has_allowed_types(options: &Json) -> bool {
    let list = |key: &str| options.get(key).and_then(Json::values).unwrap_or_default();
    let blocked = list("blocked_comment_types");
    list("allowed_comment_types")
        .into_iter()
        .any(|item| !matches!(item, Json::Str(s) if blocked.iter().any(|b| matches!(b, Json::Str(t) if t == s))))
}

impl Settings {
    /// Reads the option's JSON. Nothing for text that is not an array whose
    /// `disabled_post_types` is one, or for a configuration the port cannot
    /// follow: a role exclusion, conditional rules or allowed comment types
    /// need the user's roles, the post's terms and date, and the comments'
    /// types, so those are left to core.
    pub fn parse(json: &str) -> Option<Settings> {
        let options = parse(json)?;
        let truthy = |key: &str| options.get(key).is_some_and(Json::truthy);
        let excluded = truthy("enable_exclude_by_role") && truthy("exclude_by_role");
        let rules = truthy("enable_conditional_rules")
            && (truthy("conditional_rules") || truthy("auto_close_days"));
        if excluded || rules || has_allowed_types(&options) {
            return None;
        }
        let types = options.get("disabled_post_types")?.values()?;
        Some(Settings {
            everywhere: truthy("remove_everywhere"),
            types: types.into_iter().cloned().collect(),
            show_existing: truthy("show_existing_comments"),
        })
    }

    /// `is_disabled_for_post()`, from the post's type where it is known.
    pub fn disabled(&self, post_type: Option<&str>) -> bool {
        let listed = |t: &str| t != "0" && self.types.iter().any(|item| loosely_equals(t, item));
        self.everywhere || post_type.is_some_and(|t| !t.is_empty() && listed(t))
    }

    /// Whether the type of a post is needed to decide.
    pub fn needs_type(&self) -> bool {
        !self.everywhere
    }
}

/// `disable_comments_options` and `disable_comment_version` as the first
/// load of Disable Comments 2.9.2 stores them on a single site.
pub fn defaults() -> (String, &'static str) {
    (
        String::from(
            "{\"sitewide_settings\":false,\"disabled_post_types\":[],\"remove_everywhere\":false,\
\"show_existing_comments\":false,\
\"extra_post_types\":false,\"db_version\":8}",
        ),
        "2.9.2",
    )
}
