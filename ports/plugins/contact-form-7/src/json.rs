// SPDX-License-Identifier: AGPL-3.0-or-later

//! JSON kept in its order, as `json_decode( $json, true )` keeps an
//! array's, and written as `wp_json_encode()` writes it with
//! `JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use serde::de::{Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};

/// A JSON value; a number keeps the text it is printed as.
#[derive(Clone, Debug, PartialEq)]
pub(crate) enum Json {
    Null,
    Bool(bool),
    Number(String),
    Text(String),
    List(Vec<Json>),
    Map(Vec<(String, Json)>),
}

/// An empty array, as a property no form has set.
impl Default for Json {
    fn default() -> Json {
        Json::Map(Vec::new())
    }
}

impl Json {
    /// `json_decode( $text, true )`, none when it is not JSON.
    pub(crate) fn parse(text: &str) -> Option<Json> {
        serde_json::from_str(text).ok()
    }

    /// A text value.
    pub(crate) fn text(text: &str) -> Json {
        Json::Text(text.into())
    }

    /// An object of `entries`, in order.
    pub(crate) fn map(entries: Vec<(&str, Json)>) -> Json {
        let entries = entries.into_iter().map(|(key, value)| (key.into(), value));
        Json::Map(entries.collect())
    }

    /// The value at `key` of an object, the last one when it repeats.
    pub(crate) fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Map(entries) => entries.iter().rev().find(|(k, _)| k == key).map(|e| &e.1),
            _ => None,
        }
    }

    /// An array's or an object's values, in order.
    pub(crate) fn items(&self) -> Vec<&Json> {
        match self {
            Json::List(items) => items.iter().collect(),
            Json::Map(entries) => entries.iter().map(|(_, item)| item).collect(),
            _ => Vec::new(),
        }
    }

    /// PHP's `(string)` of a scalar: `1` for true, empty for false, null
    /// and an array.
    pub(crate) fn string(&self) -> String {
        match self {
            Json::Bool(true) => "1".into(),
            Json::Number(n) => n.clone(),
            Json::Text(text) => text.clone(),
            _ => String::new(),
        }
    }

    /// PHP's truthiness.
    pub(crate) fn truthy(&self) -> bool {
        match self {
            Json::Null | Json::Bool(false) => false,
            Json::Number(n) => !matches!(n.as_str(), "0" | "0.0" | "-0" | "-0.0"),
            Json::Text(text) => crate::text::truthy(text),
            Json::List(items) => !items.is_empty(),
            Json::Map(entries) => !entries.is_empty(),
            Json::Bool(true) => true,
        }
    }

    /// The value written as JSON.
    pub(crate) fn encode(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Json::Null => out.push_str("null"),
            Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Json::Number(n) => out.push_str(n),
            Json::Text(text) => write_text(text, out),
            Json::List(items) => {
                out.push('[');
                for (n, item) in items.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    item.write(out);
                }
                out.push(']');
            }
            Json::Map(entries) => {
                out.push('{');
                for (n, (key, item)) in entries.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    write_text(key, out);
                    out.push(':');
                    item.write(out);
                }
                out.push('}');
            }
        }
    }
}

impl Json {
    /// The value as `wp_json_encode( $value, JSON_PRETTY_PRINT )` writes
    /// it: indented, slashes and characters past ASCII escaped.
    pub(crate) fn pretty(&self) -> String {
        let mut out = String::new();
        self.write_pretty(&mut out, 0);
        out
    }

    fn write_pretty(&self, out: &mut String, depth: usize) {
        let indent = |out: &mut String, depth: usize| {
            out.push('\n');
            out.push_str(&"    ".repeat(depth));
        };
        match self {
            Json::List(items) if !items.is_empty() => {
                out.push('[');
                for (n, item) in items.iter().enumerate() {
                    out.push_str(if n > 0 { "," } else { "" });
                    indent(out, depth + 1);
                    item.write_pretty(out, depth + 1);
                }
                indent(out, depth);
                out.push(']');
            }
            Json::Map(entries) if !entries.is_empty() => {
                out.push('{');
                for (n, (key, item)) in entries.iter().enumerate() {
                    out.push_str(if n > 0 { "," } else { "" });
                    indent(out, depth + 1);
                    out.push_str(&escaped(key));
                    out.push_str(": ");
                    item.write_pretty(out, depth + 1);
                }
                indent(out, depth);
                out.push('}');
            }
            Json::Text(text) => out.push_str(&escaped(text)),
            other => other.write(out),
        }
    }
}

/// A string as `json_encode()` escapes it without flags.
fn escaped(text: &str) -> String {
    let mut plain = String::new();
    write_text(text, &mut plain);
    let mut out = String::with_capacity(plain.len());
    for c in plain.chars() {
        match c {
            '/' => out.push_str("\\/"),
            c if c.is_ascii() => out.push(c),
            c => {
                let mut units = [0; 2];
                for unit in c.encode_utf16(&mut units) {
                    out.push_str(&format!("\\u{unit:04x}"));
                }
            }
        }
    }
    out
}

/// A string as `json_encode()` escapes it with those flags.
fn write_text(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if u32::from(c) < 0x20 || c == '\u{2028}' || c == '\u{2029}' => {
                out.push_str(&format!("\\u{:04x}", u32::from(c)));
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

impl<'de> Deserialize<'de> for Json {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Json, D::Error> {
        deserializer.deserialize_any(Read)
    }
}

/// Reads a value as it comes, objects in order.
struct Read;

impl<'de> Visitor<'de> for Read {
    type Value = Json;

    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("JSON")
    }

    fn visit_unit<E>(self) -> Result<Json, E> {
        Ok(Json::Null)
    }

    fn visit_bool<E>(self, b: bool) -> Result<Json, E> {
        Ok(Json::Bool(b))
    }

    fn visit_i64<E>(self, n: i64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_u64<E>(self, n: u64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_f64<E>(self, n: f64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_str<E>(self, text: &str) -> Result<Json, E> {
        Ok(Json::Text(text.into()))
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Json, A::Error> {
        let mut items = Vec::new();
        while let Some(item) = seq.next_element()? {
            items.push(item);
        }
        Ok(Json::List(items))
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Json, A::Error> {
        let mut entries = Vec::new();
        while let Some(entry) = map.next_entry()? {
            entries.push(entry);
        }
        Ok(Json::Map(entries))
    }
}

#[cfg(test)]
mod tests;
