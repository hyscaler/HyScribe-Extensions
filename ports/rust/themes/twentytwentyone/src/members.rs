// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the port reads of the arrays the host answers as JSON.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;
use hyscribe_sdk::json::string as string_of;

/// The JSON string `rest` starts in, decoded, and what follows its closing
/// quote.
fn string(rest: &str) -> (String, &str) {
    let mut units: Vec<u16> = Vec::new();
    let mut chars = rest.chars();
    while let Some(c) = chars.next().filter(|c| *c != '"') {
        let c = match (c, c == '\\') {
            (_, true) => match chars.next() {
                Some('n') => '\n',
                Some('r') => '\r',
                Some('t') => '\t',
                Some('u') => {
                    let digits: String = chars.by_ref().take(4).collect();
                    units.extend(u16::from_str_radix(&digits, 16));
                    continue;
                }
                other => other.unwrap_or('\\'),
            },
            (c, false) => c,
        };
        units.extend(c.encode_utf16(&mut [0; 2]).iter());
    }
    (String::from_utf16_lossy(&units), chars.as_str())
}

/// The string member `name` of the JSON object `json`, none without one:
/// what stands before it, its value and what follows.
fn split<'a>(json: &'a str, name: &str) -> Option<(&'a str, String, &'a str)> {
    let (before, rest) = json.split_once(&format!("\"{name}\":\""))?;
    let (value, after) = string(rest);
    Some((before, value, after))
}

/// A string member of the JSON object `json`, empty for none.
pub(crate) fn member(json: &str, name: &str) -> String {
    split(json, name).map_or_else(String::new, |(_, value, _)| value)
}

/// The JSON object `json` with its string member `name` made `value`, added
/// last when it has none.
pub(crate) fn with_member(json: &str, name: &str, value: &str) -> String {
    let entry = format!("{}:{}", string_of(name), string_of(value));
    if let Some((before, _, after)) = split(json, name) {
        return format!("{before}{entry}{after}");
    }
    let open = json.strip_suffix('}').unwrap_or("{");
    let comma = if open.ends_with('{') { "" } else { "," };
    format!("{open}{comma}{entry}}}")
}

/// Whether the list `json` holds the number `id`, given as one or as text.
pub(crate) fn lists(json: &str, id: u64) -> bool {
    json.split([',', '[', ']', '{', '}']).any(|entry| {
        let value = entry.rsplit(':').next().unwrap_or_default();
        value.trim_matches('"').parse() == Ok(id)
    })
}

/// The first whole number member of the JSON object `json` named `name`, 0
/// for none.
pub(crate) fn number(json: &str, name: &str) -> u64 {
    let start = format!("\"{name}\":");
    let rest = json.split_once(&start).map_or("", |(_, rest)| rest);
    let value = rest.split([',', '}']).next().unwrap_or_default();
    value.trim_matches('"').parse().unwrap_or(0)
}

/// A whole number that crossed as one or as text.
pub(crate) fn number_of(value: &Value) -> i64 {
    let text = value.text().and_then(|text| text.parse().ok());
    value.int().or(text).unwrap_or(0)
}
