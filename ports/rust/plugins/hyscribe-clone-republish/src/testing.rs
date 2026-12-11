// SPDX-License-Identifier: AGPL-3.0-or-later

//! Helpers the golden tests share: PHP's rows as JSON, and values back.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::json::{Json, parse};
use crate::upgrade::quote;

/// `name<TAB>json` rows of a golden file.
pub fn rows(text: &str) -> Vec<(&str, Json)> {
    text.lines()
        .map(|line| {
            let (name, json) = line.split_once('\t').unwrap();
            (name, parse(json).unwrap())
        })
        .collect()
}

/// The text of a JSON value, as PHP's `wp_json_encode()` writes it.
pub fn dump(json: &Json) -> String {
    match json {
        Json::Null => "null".into(),
        Json::Bool(b) => format!("{b}"),
        Json::Int(n) => format!("{n}"),
        Json::Float(f) => format!("{f}"),
        Json::Str(s) => quote(s),
        Json::List(items) => format!("[{}]", items.iter().map(dump).collect::<Vec<_>>().join(",")),
        Json::Map(entries) => format!(
            "{{{}}}",
            entries
                .iter()
                .map(|(k, v)| format!("{}:{}", quote(k), dump(v)))
                .collect::<Vec<_>>()
                .join(",")
        ),
    }
}

/// An option's value as the host hands it over.
pub fn value_of(json: &Json) -> Value {
    match json {
        Json::Str(s) => Value::Text(s.clone()),
        Json::Int(n) => Value::Int(*n),
        other => Value::Json(dump(other)),
    }
}

pub fn text<'a>(json: &'a Json, key: &str) -> &'a str {
    match json.get(key) {
        Some(Json::Str(s)) => s,
        other => panic!("{key}: {other:?}"),
    }
}

pub fn int(json: &Json, key: &str) -> i64 {
    match json.get(key) {
        Some(Json::Int(n)) => *n,
        other => panic!("{key}: {other:?}"),
    }
}

pub fn flag(json: &Json, key: &str) -> bool {
    matches!(json.get(key), Some(Json::Bool(true)))
}

/// The strings of an array.
pub fn strings(json: &Json) -> Vec<String> {
    json.values()
        .unwrap()
        .into_iter()
        .map(|j| match j {
            Json::Str(s) => s.clone(),
            other => panic!("{other:?}"),
        })
        .collect()
}

/// `hex` as the text PHP printed it from.
pub fn unhex(hex: &str) -> String {
    let bytes: Vec<u8> = (0..hex.len())
        .step_by(2)
        .map(|at| u8::from_str_radix(hex.get(at..at + 2).unwrap_or_default(), 16).unwrap_or(0))
        .collect();
    String::from_utf8_lossy(&bytes).into_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn json_dumps_and_values_convert() {
        let json = parse("[null,true,-3,1.5,\"a\",{\"k\":[]}]").unwrap();
        assert_eq!(dump(&json), "[null,true,-3,1.5,\"a\",{\"k\":[]}]");
        assert_eq!(value_of(&Json::Int(4)), Value::Int(4));
        assert_eq!(value_of(&Json::Str("x".into())), Value::Text("x".into()));
        assert_eq!(value_of(&Json::Null), Value::Json("null".into()));
        assert!(!flag(&parse("{\"a\":false}").unwrap(), "a"));
        assert_eq!(unhex("41zz"), "A\0");
    }

    #[test]
    #[should_panic]
    fn a_missing_text_panics() {
        text(&Json::Null, "k");
    }

    #[test]
    #[should_panic]
    fn a_missing_int_panics() {
        int(&Json::Null, "k");
    }

    #[test]
    #[should_panic]
    fn a_list_of_numbers_is_not_strings() {
        strings(&parse("[1]").unwrap());
    }
}
