// SPDX-License-Identifier: AGPL-3.0-or-later

//! The banner's shortcodes (`lite/frontend/modules/shortcodes/`) the front
//! end expands for its script: the texts and the buttons' markup, and the
//! part of `do_shortcode()` that reaches them. The shortcodes that build
//! the preference center and the cookie tables belong to the template's
//! generation, which the port does not do.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::data;
use crate::json::Json;
use crate::php::Wp;

/// Shortcodes that answer one text of the banner's contents.
const TEXTS: &[(&str, &[&str])] = &[
    ("cky_notice_title", &["notice", "elements", "title"]),
    (
        "cky_accept_text",
        &["notice", "elements", "buttons", "elements", "accept"],
    ),
    (
        "cky_reject_text",
        &["notice", "elements", "buttons", "elements", "reject"],
    ),
    (
        "cky_settings_text",
        &["notice", "elements", "buttons", "elements", "settings"],
    ),
    (
        "cky_readmore_text",
        &["notice", "elements", "buttons", "elements", "readMore"],
    ),
    (
        "cky_donotsell_text",
        &["notice", "elements", "buttons", "elements", "donotSell"],
    ),
    (
        "cky_preference_title",
        &["preferenceCenter", "elements", "title"],
    ),
    (
        "cky_preference_description",
        &["preferenceCenter", "elements", "description"],
    ),
    (
        "cky_preference_accept_text",
        &[
            "preferenceCenter",
            "elements",
            "buttons",
            "elements",
            "accept",
        ],
    ),
    (
        "cky_preference_reject_text",
        &[
            "preferenceCenter",
            "elements",
            "buttons",
            "elements",
            "reject",
        ],
    ),
    (
        "cky_preference_save_text",
        &[
            "preferenceCenter",
            "elements",
            "buttons",
            "elements",
            "save",
        ],
    ),
    (
        "cky_preference_always_enabled",
        &[
            "preferenceCenter",
            "elements",
            "category",
            "elements",
            "alwaysEnabled",
        ],
    ),
    (
        "cky_revisit_title",
        &["revisitConsent", "elements", "title"],
    ),
    (
        "cky_preview_save_text",
        &["categoryPreview", "elements", "buttons", "elements", "save"],
    ),
    (
        "cky_enable_category_label",
        &[
            "preferenceCenter",
            "elements",
            "category",
            "elements",
            "enable",
        ],
    ),
    (
        "cky_disable_category_label",
        &[
            "preferenceCenter",
            "elements",
            "category",
            "elements",
            "disable",
        ],
    ),
    (
        "cky_audit_table_empty_text",
        &["auditTable", "elements", "message"],
    ),
    (
        "cky_notice_close_label",
        &["notice", "elements", "closeButton"],
    ),
    (
        "cky_preference_close_label",
        &["preferenceCenter", "elements", "closeButton"],
    ),
    (
        "cky_optout_cancel_text",
        &["optoutPopup", "elements", "buttons", "elements", "cancel"],
    ),
    (
        "cky_optout_confirm_text",
        &["optoutPopup", "elements", "buttons", "elements", "confirm"],
    ),
    (
        "cky_optout_confirmation",
        &["optoutPopup", "elements", "confirmation"],
    ),
    (
        "cky_video_placeholder_title",
        &["videoPlaceholder", "elements", "title"],
    ),
    ("cky_optout_title", &["optoutPopup", "elements", "title"]),
    (
        "cky_optout_description",
        &["optoutPopup", "elements", "description"],
    ),
    (
        "cky_optout_option_title",
        &["optoutPopup", "elements", "optOption", "elements", "title"],
    ),
    (
        "cky_optout_gpc_description",
        &[
            "optoutPopup",
            "elements",
            "gpcOption",
            "elements",
            "description",
        ],
    ),
    (
        "cky_enable_optout_label",
        &["optoutPopup", "elements", "optOption", "elements", "enable"],
    ),
    (
        "cky_disable_optout_label",
        &[
            "optoutPopup",
            "elements",
            "optOption",
            "elements",
            "disable",
        ],
    ),
    (
        "cky_optout_close_label",
        &["optoutPopup", "elements", "closeButton"],
    ),
    (
        "cky_optout_success_text",
        &[
            "optoutPopup",
            "elements",
            "optoutSuccess",
            "elements",
            "text",
        ],
    ),
];

/// Shortcodes whose answer is built from the rest.
const OTHERS: [&str; 11] = [
    "cky_optout_success_subtext",
    "cky_privacy_link",
    "cky_showmore_text",
    "cky_showless_text",
    "cky_accept",
    "cky_reject",
    "cky_settings",
    "cky_readmore",
    "cky_donot_sell",
    "cky_show_desc",
    "cky_hide_desc",
];

/// The shortcodes of one banner.
pub struct Shortcodes<'a, W: Wp> {
    wp: &'a W,
    contents: Json,
    config: Json,
    law: String,
    entries: Json,
    registered: Vec<String>,
}

/// `cky_array_search()`: the arrays holding `key` as `value`, merged.
pub fn array_search(array: &Json, key: &str, value: &str) -> Json {
    let mut results: Vec<(String, Json)> = Vec::new();
    collect(array, key, value, &mut results);
    Json::Map(results)
}

fn collect(array: &Json, key: &str, value: &str, results: &mut Vec<(String, Json)>) {
    if !array.is_array() {
        return;
    }
    if array.get(key).and_then(Json::str) == Some(value) {
        merge(results, array);
    }
    for (_, sub) in array.entries() {
        collect(sub, key, value, results);
    }
}

/// Whether a key is a string for PHP: not a canonical integer.
fn is_named(key: &str) -> bool {
    key.parse::<usize>().map_or(true, |n| n.to_string() != key)
}

/// `array_merge()` of an array's entries into `results`: a string key's
/// later value replaces the earlier, an integer key is appended.
fn merge(results: &mut Vec<(String, Json)>, array: &Json) {
    for (key, item) in array.entries() {
        let named = is_named(&key);
        match results.iter_mut().find(|(k, _)| *k == key) {
            Some(entry) if named => entry.1 = item.clone(),
            _ if named => results.push((key, item.clone())),
            _ => {
                let next = results.iter().filter(|(k, _)| !is_named(k)).count();
                results.push((next.to_string(), item.clone()));
            }
        }
    }
}

impl<'a, W: Wp> Shortcodes<'a, W> {
    /// The shortcodes `Shortcodes::init()` registers for a banner of
    /// `version`, with its `contents`, `config` and `law`.
    pub fn new(wp: &'a W, version: &str, contents: Json, config: Json, law: &str) -> Self {
        let entries = data::shortcodes(version);
        let registered = entries
            .entries()
            .iter()
            .filter_map(|(_, entry)| entry.get("key").and_then(Json::str).map(String::from))
            .filter(|key| {
                TEXTS.iter().any(|(tag, _)| tag == key)
                    || OTHERS.contains(&key.as_str())
                    || matches!(
                        key.as_str(),
                        "cky_category_toggle_label"
                            | "cky_optout_toggle_label"
                            | "cky_video_placeholder"
                    )
            })
            .collect();
        Shortcodes {
            wp,
            contents,
            config,
            law: String::from(law),
            entries,
            registered,
        }
    }

    fn text(&self, path: &[&str]) -> String {
        self.contents
            .at(path)
            .filter(|value| value.is_set())
            .and_then(Json::scalar_text)
            .unwrap_or_default()
    }

    fn container(&self, ui_tag: &str, part: &str) -> String {
        array_search(&self.entries, "uiTag", ui_tag)
            .at(&["content", part])
            .and_then(Json::str)
            .map(String::from)
            .unwrap_or_default()
    }

    fn button(&self, tag: &str) -> String {
        let config = array_search(&self.config, "tag", tag);
        let part = if config.get("type").and_then(Json::str) == Some("link") {
            "link"
        } else {
            "button"
        };
        self.expand(&self.container(tag, part))
    }

    /// What the shortcode `tag` answers.
    fn answer(&self, tag: &str) -> String {
        if let Some((_, path)) = TEXTS.iter().find(|(name, _)| *name == tag) {
            return self.text(path);
        }
        let key = if self.law == "ccpa" {
            "optoutPopup"
        } else {
            "preferenceCenter"
        };
        match tag {
            "cky_optout_success_subtext" => self.text(&[
                "optoutPopup",
                "elements",
                "optoutSuccess",
                "elements",
                "subtext",
            ]),
            "cky_privacy_link" => match self.text(&["notice", "elements", "privacyLink"]) {
                link if link.is_empty() => String::from("#"),
                link => self.wp.esc_url(&link),
            },
            "cky_showmore_text" => self.text(&[key, "elements", "showMore"]),
            "cky_showless_text" => self.text(&[key, "elements", "showLess"]),
            "cky_accept" => self.button("accept-button"),
            "cky_reject" => self.button("reject-button"),
            "cky_settings" => self.button("settings-button"),
            "cky_readmore" => self.button("readmore-button"),
            "cky_donot_sell" => self.button("donotsell-button"),
            "cky_show_desc" => self.button("show-desc-button"),
            "cky_hide_desc" => self.button("hide-desc-button"),
            "cky_category_toggle_label" => self.container("detail-category-toggle", "container"),
            "cky_optout_toggle_label" => self.container("optout-option-toggle", "container"),
            // The one shortcode left that `new()` registers.
            _ => self.expand(&self.container("video-placeholder", "container")),
        }
    }

    /// `do_shortcode( $text )` over the registered shortcodes: in the text
    /// as they answer, in a quoted attribute of a tag escaped as
    /// `wp_kses_one_attr()` escapes it.
    pub fn expand(&self, text: &str) -> String {
        let mut out = String::new();
        let mut rest = text;
        while let Some(at) = rest.find('<') {
            let (before, from) = rest.split_at(at);
            out.push_str(&self.replace(before, false));
            let end = tag_end(from);
            let (tag, tail) = from.split_at(end);
            out.push_str(&self.in_tag(tag));
            rest = tail;
        }
        out.push_str(&self.replace(rest, false));
        out
    }

    /// A tag, with the shortcodes in its quoted attributes expanded.
    fn in_tag(&self, tag: &str) -> String {
        let mut out = String::new();
        let mut rest = tag;
        while let Some(at) = rest.find(['"', '\'']) {
            let (before, from) = rest.split_at(at);
            let quote = from.chars().next().unwrap_or('"');
            let after = from.get(1..).unwrap_or_default();
            out.push_str(before);
            let Some(close) = after.find(quote) else {
                out.push_str(from);
                return out;
            };
            let (value, tail) = after.split_at(close);
            let name = before
                .trim_end_matches(['=', ' '])
                .rsplit(' ')
                .next()
                .unwrap_or("");
            out.push(quote);
            out.push_str(&if self.attribute_allowed(name) {
                self.replace(value, true)
            } else {
                String::from(value)
            });
            out.push(quote);
            rest = tail.get(1..).unwrap_or_default();
        }
        out.push_str(rest);
        out
    }

    /// The attributes `wp_kses_one_attr()` keeps on the markup of the banner.
    fn attribute_allowed(&self, name: &str) -> bool {
        let name = name.to_ascii_lowercase();
        name.starts_with("data-")
            || matches!(
                name.as_str(),
                "href"
                    | "class"
                    | "id"
                    | "style"
                    | "title"
                    | "role"
                    | "aria-label"
                    | "aria-describedby"
                    | "aria-details"
                    | "aria-labelledby"
                    | "aria-hidden"
            )
    }

    /// The shortcodes of `text` replaced by their answers.
    fn replace(&self, text: &str, attribute: bool) -> String {
        let mut out = String::new();
        let mut rest = text;
        while let Some(at) = rest.find('[') {
            let (before, from) = rest.split_at(at);
            out.push_str(before);
            let after = from.get(1..).unwrap_or_default();
            let name_len = after
                .find(|c: char| !(c.is_ascii_alphanumeric() || c == '_' || c == '-'))
                .unwrap_or(after.len());
            let (name, tail) = after.split_at(name_len);
            if self.registered.iter().any(|tag| tag == name) && tail.starts_with(']') {
                let answer = self.answer(name);
                out.push_str(&if attribute {
                    hyscribe_sdk::format::esc_attr(&answer)
                } else {
                    answer
                });
                rest = tail.get(1..).unwrap_or_default();
            } else {
                out.push('[');
                rest = after;
            }
        }
        out.push_str(rest);
        out
    }
}

/// Where the tag that starts `text` (at its `<`) ends.
fn tag_end(text: &str) -> usize {
    let mut quote: Option<char> = None;
    for (at, c) in text.char_indices().skip(1) {
        match (quote, c) {
            (None, '"' | '\'') => quote = Some(c),
            (Some(open), c) if c == open => quote = None,
            (None, '>') => return at + 1,
            _ => {}
        }
    }
    text.len()
}

#[cfg(test)]
mod tests;
