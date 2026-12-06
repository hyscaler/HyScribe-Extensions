// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP conversions the plugin's code leans on, over option values:
//! `(int)`, `is_numeric()`, `empty()`, `sanitize_text_field()` and `trim()`.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::json::{Json, parse};

/// Something PHP does that the port does not follow.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Unserved(pub &'static str);

/// The whitespace `is_numeric()` and `(int)` skip before a number.
const SPACE: [char; 6] = [' ', '\t', '\n', '\r', '\u{b}', '\u{c}'];

/// The longest numeric prefix of `text` after leading whitespace, whether
/// it is the whole text (bar trailing whitespace) and whether it is a float.
fn numeric_prefix(text: &str) -> Option<(&str, bool, bool)> {
    let start = text.trim_start_matches(SPACE);
    let bytes = start.as_bytes();
    let mut at = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let digits = |from: usize| {
        bytes
            .get(from..)
            .unwrap_or_default()
            .iter()
            .take_while(|b| b.is_ascii_digit())
            .count()
    };
    let whole = digits(at);
    at += whole;
    let mut fraction = 0;
    let mut float = false;
    if bytes.get(at) == Some(&b'.') {
        fraction = digits(at + 1);
        if whole + fraction > 0 {
            at += 1 + fraction;
            float = true;
        }
    }
    if whole + fraction == 0 {
        return None;
    }
    if matches!(bytes.get(at), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(at + 1), Some(b'+' | b'-')));
        let exponent = digits(at + 1 + sign);
        if exponent > 0 {
            at += 1 + sign + exponent;
            float = true;
        }
    }
    let (prefix, rest) = start.split_at(at);
    Some((prefix, rest.trim_end_matches(SPACE).is_empty(), float))
}

/// `(int) $text`: a numeric prefix's value, saturating, else 0.
pub fn int_of_text(text: &str) -> i64 {
    let Some((prefix, _, float)) = numeric_prefix(text) else {
        return 0;
    };
    if !float {
        return match prefix.parse::<i64>() {
            Ok(n) => n,
            Err(_) if prefix.starts_with('-') => i64::MIN,
            Err(_) => i64::MAX,
        };
    }
    match prefix.parse::<f64>() {
        Ok(f) if f.is_finite() => f as i64,
        _ => 0,
    }
}

/// `is_numeric( $text )`.
pub fn is_numeric(text: &str) -> bool {
    numeric_prefix(text).is_some_and(|(_, whole, _)| whole)
}

/// `empty( $text )` of a string.
pub fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// `(int) $value` of what `get_option()` answers; `None` is `false`.
pub fn int_of(value: Option<&Value>) -> i64 {
    match value {
        None | Some(Value::Null) => 0,
        Some(Value::Bool(b)) => i64::from(*b),
        Some(Value::Int(n)) => *n,
        Some(Value::Float(f)) if f.is_finite() => *f as i64,
        Some(Value::Float(_)) => 0,
        Some(Value::Text(text)) => int_of_text(text),
        Some(Value::Json(json)) => i64::from(parse(json).is_some_and(|j| j.truthy())),
    }
}

/// `(string) $value`, where PHP's conversion is the plain one.
pub fn text_of(value: Option<&Value>) -> Result<String, Unserved> {
    Ok(match value {
        None | Some(Value::Null | Value::Bool(false)) => String::new(),
        Some(Value::Bool(true)) => "1".into(),
        Some(Value::Int(n)) => alloc::format!("{n}"),
        Some(Value::Text(text)) => text.clone(),
        Some(Value::Float(_)) => return Err(Unserved("a float option")),
        Some(Value::Json(_)) => return Err(Unserved("an array option read as text")),
    })
}

/// `trim( $text )` with PHP's default characters.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `sanitize_text_field( $text )` of a string without `<`, which PHP
/// would run through `wp_pre_kses_less_than()` and `strip_tags()`.
pub fn sanitize_text_field(text: &str) -> Result<String, Unserved> {
    if text.contains('<') {
        return Err(Unserved("a tag in a text field"));
    }
    let mut filtered = squeeze(text);
    filtered = trim(&filtered).into();
    let mut found = false;
    while let Some(at) = percent_octet(&filtered) {
        filtered.replace_range(at..at + 3, "");
        found = true;
    }
    if found {
        filtered = trim(&collapse_spaces(&filtered)).into();
    }
    Ok(filtered)
}

/// `preg_replace( '/[\r\n\t ]+/', ' ', $text )`.
fn squeeze(text: &str) -> String {
    let mut out = String::new();
    let mut run = false;
    for c in text.chars() {
        if matches!(c, '\r' | '\n' | '\t' | ' ') {
            if !run {
                out.push(' ');
            }
            run = true;
        } else {
            out.push(c);
            run = false;
        }
    }
    out
}

/// `preg_replace( '/ +/', ' ', $text )`.
fn collapse_spaces(text: &str) -> String {
    let mut out = String::new();
    for c in text.chars() {
        if c != ' ' || !out.ends_with(' ') {
            out.push(c);
        }
    }
    out
}

/// The offset of the first `%` and two hex digits, `/%[a-f0-9]{2}/i`.
fn percent_octet(text: &str) -> Option<usize> {
    let bytes = text.as_bytes();
    (0..bytes.len()).find(|&at| {
        bytes.get(at) == Some(&b'%')
            && bytes
                .get(at + 1..at + 3)
                .is_some_and(|pair| pair.iter().all(u8::is_ascii_hexdigit))
    })
}

/// A stored list option as the plugin's code reads it: `empty()` is none,
/// anything but an array is one item, the items' text kept. Arrays holding
/// something that is not text or a number are not followed.
pub fn list_of(value: Option<&Value>) -> Result<Vec<String>, Unserved> {
    let item = |json: &Json| match json {
        Json::Str(s) => Ok(s.clone()),
        Json::Int(n) => Ok(alloc::format!("{n}")),
        _ => Err(Unserved("a list item that is not text")),
    };
    match value {
        None | Some(Value::Null) => Ok(Vec::new()),
        Some(Value::Json(json)) => {
            let parsed = parse(json).ok_or(Unserved("an unreadable array"))?;
            parsed
                .values()
                .ok_or(Unserved("not an array"))?
                .into_iter()
                .map(item)
                .collect()
        }
        Some(Value::Text(text)) if empty(text) => Ok(Vec::new()),
        Some(Value::Bool(false)) => Ok(Vec::new()),
        Some(Value::Int(0)) => Ok(Vec::new()),
        Some(other) => Ok(alloc::vec![text_of(Some(other))?]),
    }
}

#[cfg(test)]
mod tests;
