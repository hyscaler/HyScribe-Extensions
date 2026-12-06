// SPDX-License-Identifier: AGPL-3.0-or-later

//! `redirection_options` as `Red_Options::get()` reads it.

use alloc::string::String;

use serde_json::{Map, Value};

/// `redirection_options`.
pub const NAME: &str = "redirection_options";

/// `Red_Options::get()`'s source flags: the stored ones, else the defaults,
/// with case and trailing slashes ignored where nothing is stored.
pub fn flags(stored: Option<&Value>) -> Map<String, Value> {
    let empty = Map::new();
    let saved = match stored {
        Some(Value::Object(saved)) => saved,
        _ => &empty,
    };
    let fresh = stored.is_none();
    let mut flags = Map::new();
    let defaults = [
        ("flag_query", Value::String("exact".into())),
        ("flag_case", Value::Bool(fresh)),
        ("flag_trailing", Value::Bool(fresh)),
        ("flag_regex", Value::Bool(false)),
    ];
    for (name, default) in defaults {
        let value = match saved.get(name) {
            Some(value) if !value.is_null() => value.clone(),
            _ => default,
        };
        flags.insert(name.into(), value);
    }
    flags
}
