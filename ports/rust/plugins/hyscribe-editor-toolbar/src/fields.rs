// SPDX-License-Identifier: AGPL-3.0-or-later

//! A PHP array with string keys as JSON, in PHP's order: serde_json's own
//! map sorts its keys, and the editor's settings are read in the order PHP
//! wrote them. Values are kept as the JSON text they arrived in, so nested
//! arrays keep their order too.

use alloc::boxed::Box;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use serde::Deserialize;
use serde::de::{Deserializer, MapAccess, SeqAccess, Visitor};
use serde_json::value::RawValue;

/// An ordered array of JSON values.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Fields(Vec<(String, String)>);

impl Fields {
    /// An array of string values, in the order given.
    pub fn of(pairs: &[(&str, &str)]) -> Fields {
        let mut fields = Fields::default();
        for (key, value) in pairs {
            fields.set_text(key, value);
        }
        fields
    }

    /// A PHP array as JSON: an object as it is, a list with its positions as
    /// keys; none for any other JSON, or text that is not JSON.
    pub fn parse(json: &str) -> Option<Fields> {
        serde_json::from_str(json).ok()
    }

    /// The raw JSON of a key's value.
    pub fn raw(&self, key: &str) -> Option<&str> {
        self.0
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.as_str())
    }

    /// The text of a key's value, where it is a string.
    pub fn text(&self, key: &str) -> Option<String> {
        serde_json::from_str(self.raw(key)?).ok()
    }

    /// `$array[ $key ] = $json`: a key that exists keeps its place.
    pub fn set_raw(&mut self, key: &str, json: &str) {
        match self.0.iter_mut().find(|(k, _)| k == key) {
            Some((_, value)) => *value = json.into(),
            None => self.0.push((key.into(), json.into())),
        }
    }

    /// `$array[ $key ] = $text`.
    pub fn set_text(&mut self, key: &str, text: &str) {
        self.set_raw(key, &serde_json::to_string(text).unwrap_or_default());
    }

    /// `$array[ $key ] = $flag`.
    pub fn set_bool(&mut self, key: &str, flag: bool) {
        self.set_raw(key, &flag.to_string());
    }

    /// Whether the array has no keys.
    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    /// The keys, in order.
    pub fn keys(&self) -> impl Iterator<Item = &str> {
        self.0.iter().map(|(key, _)| key.as_str())
    }

    /// The raw JSON values, in order.
    pub fn values(&self) -> impl Iterator<Item = &str> {
        self.0.iter().map(|(_, value)| value.as_str())
    }

    /// The array as a JSON object.
    pub fn to_json(&self) -> String {
        let mut out = String::from("{");
        for (n, (key, value)) in self.0.iter().enumerate() {
            if n > 0 {
                out.push(',');
            }
            out.push_str(&serde_json::to_string(key).unwrap_or_default());
            out.push(':');
            out.push_str(value);
        }
        out.push('}');
        out
    }
}

struct Ordered;

impl<'de> Visitor<'de> for Ordered {
    type Value = Fields;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("a JSON object or array")
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Fields, A::Error> {
        let mut fields = Fields::default();
        while let Some((key, value)) = map.next_entry::<String, Box<RawValue>>()? {
            fields.set_raw(&key, value.get());
        }
        Ok(fields)
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Fields, A::Error> {
        let mut fields = Fields::default();
        let mut position = 0usize;
        while let Some(value) = seq.next_element::<Box<RawValue>>()? {
            fields.set_raw(&position.to_string(), value.get());
            position += 1;
        }
        Ok(fields)
    }
}

impl<'de> Deserialize<'de> for Fields {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Fields, D::Error> {
        deserializer.deserialize_any(Ordered)
    }
}

#[cfg(test)]
mod tests;
