// SPDX-License-Identifier: AGPL-3.0-or-later

//! JSON kept in its order, as `json_decode( $json, true )` keeps an
//! array's, with PHP's casts of what it holds.

use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use serde::de::{Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};

use crate::php;

/// A JSON value; a number keeps the text PHP prints it as.
#[derive(Clone, Debug, PartialEq)]
pub(crate) enum Json {
    Null,
    Bool(bool),
    Number(String),
    Text(String),
    List(Vec<Json>),
    Map(Vec<(String, Json)>),
}

impl Json {
    /// `json_decode( $text, true )`, none when it is not JSON.
    pub(crate) fn parse(text: &str) -> Option<Json> {
        serde_json::from_str(text).ok()
    }

    /// The value at `key` of an object, the last one when it repeats.
    pub(crate) fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Map(entries) => entries.iter().rev().find(|(k, _)| k == key).map(|e| &e.1),
            _ => None,
        }
    }

    /// An array's or an object's entries, in order, a list's keyed by
    /// their position.
    pub(crate) fn entries(&self) -> Vec<(String, &Json)> {
        match self {
            Json::List(items) => items
                .iter()
                .enumerate()
                .map(|(at, item)| (at.to_string(), item))
                .collect(),
            Json::Map(entries) => entries.iter().map(|(k, v)| (k.clone(), v)).collect(),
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

    /// PHP's `! empty()`.
    pub(crate) fn truthy(&self) -> bool {
        match self {
            Json::Null | Json::Bool(false) => false,
            Json::Number(n) => !matches!(n.as_str(), "0" | "0.0" | "-0" | "-0.0"),
            Json::Text(text) => !php::empty(text),
            Json::List(items) => !items.is_empty(),
            Json::Map(entries) => !entries.is_empty(),
            Json::Bool(true) => true,
        }
    }
}

impl Json {
    /// `wp_unslash()` of every string in the value.
    pub(crate) fn unslash(self) -> Json {
        match self {
            Json::Text(text) => Json::Text(php::stripslashes(&text)),
            Json::List(items) => Json::List(items.into_iter().map(Json::unslash).collect()),
            Json::Map(entries) => Json::Map(
                entries
                    .into_iter()
                    .map(|(key, value)| (key, value.unslash()))
                    .collect(),
            ),
            other => other,
        }
    }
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
        Ok(Json::Number(php::float_string(n)))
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
