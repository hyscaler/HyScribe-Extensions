// SPDX-License-Identifier: AGPL-3.0-or-later

//! An element's render attributes (`add_render_attribute()`,
//! `get_render_attribute_string()`), its links' (`add_link_attributes()`
//! with `Utils::parse_custom_attributes()`) and `Utils::validate_html_tag()`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::php::{Key, Value};
use crate::settings::array_merge;
use crate::{Refused, Wp};

/// The attributes of one tag, each with its values in order.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Attributes {
    entries: Vec<(String, Vec<String>)>,
}

impl Attributes {
    /// `add_render_attribute( $element, $key, $values )`.
    pub fn add<S: Into<String>>(&mut self, key: &str, values: impl IntoIterator<Item = S>) {
        let values = values.into_iter().map(Into::into);
        match self.entries.iter_mut().find(|(k, _)| k == key) {
            Some((_, list)) => list.extend(values),
            None => self.entries.push((String::from(key), values.collect())),
        }
    }

    /// `add_render_attribute( $element, $key, $value, true )`: the value
    /// in place of the key's others.
    pub fn set(&mut self, key: &str, value: String) {
        match self.entries.iter_mut().find(|(k, _)| k == key) {
            Some((_, list)) => *list = alloc::vec![value],
            None => self.entries.push((String::from(key), alloc::vec![value])),
        }
    }

    /// `get_render_attribute_string()`: `key="value"` pairs, each value
    /// its values joined by spaces and escaped.
    pub fn render(&self, wp: &dyn Wp) -> String {
        self.entries
            .iter()
            .map(|(key, values)| format!("{key}=\"{}\"", wp.esc_attr(&values.join(" "))))
            .collect::<Vec<_>>()
            .join(" ")
    }

    /// `add_link_attributes( $element, $url_control )`: the link's URL
    /// escaped, its target and rel, and its custom attributes.
    pub fn link(&mut self, url: &Value, wp: &dyn Wp) -> Result<(), Refused> {
        let mut attributes: Vec<(Key, Value)> = Vec::new();
        if !url.get("url").is_empty() {
            attributes.push((
                Key::from("href"),
                Value::Str(wp.esc_url(&url.get("url").to_php_string(), true)),
            ));
        }
        if !url.get("is_external").is_empty() {
            attributes.push((Key::from("target"), Value::from("_blank")));
        }
        if !url.get("nofollow").is_empty() {
            attributes.push((Key::from("rel"), Value::from("nofollow")));
        }
        let custom = url.get("custom_attributes");
        if !custom.is_empty() {
            let Value::Str(custom) = custom else {
                return Err(Refused::new("custom link attributes that are not text"));
            };
            let merged = array_merge(&Value::Arr(attributes), &custom_attributes(custom));
            attributes = merged.entries().to_vec();
        }
        for (key, value) in attributes {
            self.add(&key.to_string(), [value.to_php_string()]);
        }
        Ok(())
    }
}

/// `Utils::parse_custom_attributes()`: `key|value` pairs split at commas,
/// each key lowercased and cut to its first run of `-_a-z0-9`, `href`
/// and `on...` keys left out.
fn custom_attributes(text: &str) -> Value {
    let mut out = Value::Arr(Vec::new());
    for attribute in text.split(',') {
        let mut parts = attribute.split('|');
        let key = parts.next().unwrap_or_default().to_lowercase();
        let allowed =
            |c: char| c == '-' || c == '_' || c.is_ascii_lowercase() || c.is_ascii_digit();
        let Some(start) = key.find(allowed) else {
            continue;
        };
        let run = key.get(start..).unwrap_or_default();
        let key = run
            .get(..run.find(|c| !allowed(c)).unwrap_or(run.len()))
            .unwrap_or_default();
        if key == "href" || key.starts_with("on") {
            continue;
        }
        let value = parts.next().map_or("", crate::php::trim);
        out.set(key, Value::from(value));
    }
    out
}

/// Elementor's allowed wrapper tags (`Utils::ALLOWED_HTML_WRAPPER_TAGS`).
const TAGS: [&str; 19] = [
    "a", "article", "aside", "button", "form", "div", "footer", "h1", "h2", "h3", "h4", "h5", "h6",
    "header", "main", "nav", "p", "section", "span",
];

/// `Utils::validate_html_tag()`: the tag as given when it is allowed in
/// any case, `div` otherwise.
pub fn html_tag(tag: &Value) -> String {
    let tag = tag.to_php_string();
    if !TAGS.contains(&tag.to_lowercase().as_str()) {
        return String::from("div");
    }
    tag
}

#[cfg(test)]
mod tests;
