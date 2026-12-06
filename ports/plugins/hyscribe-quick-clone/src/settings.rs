// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `duplicate_page_options` array and what Duplicate Page reads from it.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;
use hyscribe_sdk::json;
use serde_json::Value as Json;

use crate::php::{collapse, empty, htmlentities};

/// The option's name.
pub const OPTION: &str = "duplicate_page_options";

/// Which editors show the link.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Editor {
    /// `gutenberg`: the block editor's button, content slashed.
    Gutenberg,
    /// `all`: both buttons.
    All,
    /// Anything else, as `classic`: the classic editor's.
    Classic,
}

/// The stored settings. A value that is not a string or an integer reads as
/// unset: the form only stores strings.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Settings {
    stored: Option<serde_json::Map<String, Json>>,
}

impl Settings {
    /// Reads the option's JSON; anything but an array is no settings, as
    /// `isset( $opt['key'] )` finds none in a string or `false`.
    pub fn parse(json: &str) -> Settings {
        match serde_json::from_str(json) {
            Ok(Json::Object(map)) => Settings { stored: Some(map) },
            _ => Settings::default(),
        }
    }

    /// `$opt[$key]` as the string PHP would print, if it is set.
    pub fn get(&self, key: &str) -> Option<String> {
        match self.stored.as_ref()?.get(key)? {
            Json::String(text) => Some(text.clone()),
            Json::Number(n) if n.is_i64() => Some(n.to_string()),
            _ => None,
        }
    }

    fn filled(&self, key: &str, fallback: &str) -> String {
        self.get(key)
            .filter(|text| !empty(text))
            .map_or_else(|| String::from(fallback), |text| esc_attr(&text))
    }

    /// The status a copy gets: `esc_attr()` of a filled setting, else `draft`.
    pub fn status(&self) -> String {
        self.filled("duplicate_post_status", "draft")
    }

    /// Where the click goes after: a filled setting, else `to_list`.
    pub fn redirect(&self) -> String {
        self.filled("duplicate_post_redirect", "to_list")
    }

    /// The suffix a copy's title gets (two hyphens after a space, as PHP writes it), or nothing.
    pub fn suffix(&self) -> String {
        match self
            .get("duplicate_post_suffix")
            .filter(|text| !empty(text))
        {
            Some(text) => alloc::format!(" -- {}", esc_attr(&text)),
            None => String::new(),
        }
    }

    /// The editor setting, `isset( $opt['duplicate_post_editor'] )` and its value.
    pub fn editor(&self) -> Editor {
        match self.get("duplicate_post_editor").as_deref() {
            Some("gutenberg") => Editor::Gutenberg,
            Some("all") => Editor::All,
            _ => Editor::Classic,
        }
    }
}

/// What `duplicate_page_install()` stores, as JSON.
pub const DEFAULTS: &str = "{\"duplicate_post_status\":\"draft\",\"duplicate_post_redirect\":\"to_list\",\"duplicate_post_suffix\":\"\",\"duplicate_post_editor\":\"classic\"}";

/// Whether activation stores the defaults: `isset( $opt['duplicate_post_status'] )`
/// is false, which a stored `null` or a missing key is, but an empty string is not.
pub fn needs_defaults(stored: Option<&str>) -> bool {
    let set = stored.and_then(|json| match serde_json::from_str::<Json>(json) {
        Ok(Json::Object(map)) => map.get("duplicate_post_status").map(|v| !v.is_null()),
        _ => None,
    });
    set != Some(true)
}

/// The form's four fields: what `admin-settings.php` stores for them, in its
/// order, as the option's JSON. A field not sent is empty.
pub fn from_form(fields: &[Option<&str>; 4]) -> String {
    const KEYS: [&str; 4] = [
        "duplicate_post_editor",
        "duplicate_post_status",
        "duplicate_post_redirect",
        "duplicate_post_suffix",
    ];
    let mut values = Vec::with_capacity(4);
    for field in fields {
        values.push(json::string(&collapse(&htmlentities(
            field.unwrap_or_default(),
        ))));
    }
    let entries: Vec<(&str, &str)> = KEYS
        .iter()
        .copied()
        .zip(values.iter().map(String::as_str))
        .collect();
    json::object(&entries)
}
