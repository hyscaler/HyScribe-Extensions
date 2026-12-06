// SPDX-License-Identifier: AGPL-3.0-or-later

//! The options of the Clone and New Draft actions as
//! `duplicate_post_create_duplicate()` reads them, each cast as PHP casts it.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::php::{Unserved, empty, int_of, int_of_text, is_numeric, list_of, text_of};

/// What the copy takes from the original, and how.
#[derive(Clone, Debug, PartialEq)]
pub struct Settings {
    /// `duplicate_post_copytitle` is 1.
    pub copy_title: bool,
    /// `duplicate_post_copydate` is 1.
    pub copy_date: bool,
    /// `duplicate_post_copystatus` is 0: the copy is a draft.
    pub status_is_draft: bool,
    /// `duplicate_post_copyauthor` is 1.
    pub copy_author: bool,
    /// `duplicate_post_copymenuorder` is 1.
    pub copy_menu_order: bool,
    /// `duplicate_post_copyslug` is 1.
    pub copy_slug: bool,
    /// `duplicate_post_copycontent` is 1.
    pub copy_content: bool,
    /// `duplicate_post_copyexcerpt` is 1.
    pub copy_excerpt: bool,
    /// `duplicate_post_copypassword` is 1.
    pub copy_password: bool,
    /// `duplicate_post_copytemplate` is 0.
    pub skip_template: bool,
    /// `duplicate_post_copythumbnail` is 0.
    pub skip_thumbnail: bool,
    /// `duplicate_post_copyformat` is 0.
    pub skip_format: bool,
    /// `duplicate_post_title_prefix`, before `sanitize_text_field()`.
    pub title_prefix: String,
    /// `duplicate_post_title_suffix`, before `sanitize_text_field()`.
    pub title_suffix: String,
    /// What `duplicate_post_increase_menu_order_by` adds, 0 for nothing.
    pub menu_order_increase: i64,
    /// `duplicate_post_blacklist`, the comma separated meta keys.
    pub meta_blacklist: String,
    /// `duplicate_post_taxonomies_blacklist` as a list.
    pub taxonomies_blacklist: Vec<String>,
    /// `duplicate_post_types_enabled` as a list.
    pub types_enabled: Vec<String>,
}

/// `! empty( $v ) && is_numeric( $v )` of the increase, and its `(int)`.
fn increase(value: Option<&Value>) -> Result<i64, Unserved> {
    match value {
        None | Some(Value::Null | Value::Bool(_) | Value::Json(_)) => Ok(0),
        Some(Value::Int(n)) => Ok(*n),
        Some(Value::Float(_)) => Err(Unserved("a float option")),
        Some(Value::Text(text)) if !empty(text) && is_numeric(text) => Ok(int_of_text(text)),
        Some(Value::Text(_)) => Ok(0),
    }
}

/// The settings over `get_option()`, `None` where an option is not stored.
/// Fails where an option holds a value whose PHP reading the port does not
/// follow.
pub fn read(get: &dyn Fn(&str) -> Option<Value>) -> Result<Settings, Unserved> {
    let value = |name: &str| get(&alloc::format!("duplicate_post_{name}"));
    let is = |name: &str, n: i64| int_of(value(name).as_ref()) == n;
    let blacklist = match value("blacklist") {
        Some(Value::Json(_)) => return Err(Unserved("an array in the meta list")),
        other => text_of(other.as_ref())?,
    };
    Ok(Settings {
        copy_title: is("copytitle", 1),
        copy_date: is("copydate", 1),
        status_is_draft: is("copystatus", 0),
        copy_author: is("copyauthor", 1),
        copy_menu_order: is("copymenuorder", 1),
        copy_slug: is("copyslug", 1),
        copy_content: is("copycontent", 1),
        copy_excerpt: is("copyexcerpt", 1),
        copy_password: is("copypassword", 1),
        skip_template: is("copytemplate", 0),
        skip_thumbnail: is("copythumbnail", 0),
        skip_format: is("copyformat", 0),
        title_prefix: sanitizable(value("title_prefix"))?,
        title_suffix: sanitizable(value("title_suffix"))?,
        menu_order_increase: increase(value("increase_menu_order_by").as_ref())?,
        meta_blacklist: blacklist,
        taxonomies_blacklist: list_of(value("taxonomies_blacklist").as_ref())?,
        types_enabled: match value("types_enabled") {
            None => alloc::vec!["post".into(), "page".into()],
            other => list_of(other.as_ref())?,
        },
    })
}

/// What `sanitize_text_field()` is given: an array is read as no text.
fn sanitizable(value: Option<Value>) -> Result<String, Unserved> {
    match value {
        Some(Value::Json(_)) => Ok(String::new()),
        other => text_of(other.as_ref()),
    }
}

#[cfg(test)]
pub(crate) mod tests;
