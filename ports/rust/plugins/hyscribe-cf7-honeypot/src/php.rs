// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP values the honeypot reads and writes: its options and the
//! request's fields as JSON crosses them, in order, with the casts,
//! comparisons and string functions its PHP applies to them.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use serde::de::{Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};

/// An array key: a string that reads as a canonical integer is one.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

impl Key {
    /// The key PHP makes of `text`.
    pub fn of(text: &str) -> Key {
        let digits = text.strip_prefix('-').unwrap_or(text);
        let canonical = match digits.as_bytes() {
            [b'0'] => digits.len() == text.len(),
            [b'1'..=b'9', rest @ ..] => rest.iter().all(u8::is_ascii_digit),
            _ => false,
        };
        match text.parse() {
            Ok(n) if canonical => Key::Int(n),
            _ => Key::Str(text.into()),
        }
    }

    /// The key as a string.
    pub fn text(&self) -> String {
        match self {
            Key::Int(n) => n.to_string(),
            Key::Str(text) => text.clone(),
        }
    }
}

/// A PHP value; a float keeps the text it is written as.
#[derive(Clone, Debug, PartialEq)]
pub enum Val {
    /// `null`.
    Null,
    /// A boolean.
    Bool(bool),
    /// An integer.
    Int(i64),
    /// A float.
    Float(f64),
    /// A string.
    Str(String),
    /// An array, in order.
    Arr(Vec<(Key, Val)>),
}

impl Val {
    /// A string value.
    pub fn str(text: &str) -> Val {
        Val::Str(text.into())
    }

    /// An array of `entries` with string keys, in order.
    pub fn map(entries: Vec<(&str, Val)>) -> Val {
        let mut array = Val::Arr(Vec::new());
        for (key, value) in entries {
            array.set(key, value);
        }
        array
    }

    /// `array( $text )`.
    pub fn list_of(text: &str) -> Val {
        Val::Arr(Vec::from([(Key::Int(0), Val::str(text))]))
    }

    /// The value at `key` of an array, none for another value.
    pub fn get(&self, key: &str) -> Option<&Val> {
        let key = Key::of(key);
        match self {
            Val::Arr(entries) => entries.iter().find(|(k, _)| *k == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// `$value[ $key ] ?? null`.
    pub fn at(&self, key: &str) -> &Val {
        self.get(key).unwrap_or(&Val::Null)
    }

    /// `$array[ $key ] = $value`: replaced in place, or added at the end.
    pub fn set(&mut self, key: &str, value: Val) {
        let key = Key::of(key);
        if let Val::Arr(entries) = self {
            match entries.iter_mut().find(|(k, _)| *k == key) {
                Some(entry) => entry.1 = value,
                None => entries.push((key, value)),
            }
        }
    }

    /// The entries of an array, none for another value.
    pub fn entries(&self) -> &[(Key, Val)] {
        match self {
            Val::Arr(entries) => entries,
            _ => &[],
        }
    }

    /// `is_array()`.
    pub fn is_array(&self) -> bool {
        matches!(self, Val::Arr(_))
    }

    /// The first value of an array, `reset()`; none for another value or an
    /// empty array.
    pub fn first(&self) -> Option<&Val> {
        match self {
            Val::Arr(entries) => entries.first().map(|(_, value)| value),
            _ => None,
        }
    }

    /// PHP's `(string)`: `Array` for an array.
    pub fn text(&self) -> String {
        match self {
            Val::Null | Val::Bool(false) => String::new(),
            Val::Bool(true) => "1".into(),
            Val::Int(n) => n.to_string(),
            Val::Float(f) => float_text(*f),
            Val::Str(text) => text.clone(),
            Val::Arr(_) => "Array".into(),
        }
    }

    /// PHP's truthiness, `! empty()` of a set value.
    pub fn truthy(&self) -> bool {
        match self {
            Val::Null => false,
            Val::Bool(b) => *b,
            Val::Int(n) => *n != 0,
            Val::Float(f) => *f != 0.0,
            Val::Str(text) => !text.is_empty() && text != "0",
            Val::Arr(entries) => !entries.is_empty(),
        }
    }

    /// PHP's `(int)`.
    pub fn int(&self) -> i64 {
        match self {
            Val::Null | Val::Bool(false) => 0,
            Val::Bool(true) => 1,
            Val::Int(n) => *n,
            Val::Float(f) => float_int(*f, false),
            Val::Str(text) => intval(text),
            Val::Arr(entries) => i64::from(!entries.is_empty()),
        }
    }

    /// `$value == 1`, as PHP 8 compares.
    pub fn equals_one(&self) -> bool {
        match self {
            Val::Null | Val::Arr(_) => false,
            Val::Bool(b) => *b,
            Val::Int(n) => *n == 1,
            Val::Float(f) => *f == 1.0,
            Val::Str(text) => number(text).is_some_and(|n| n == 1.0),
        }
    }

    /// `filter_var( $value, FILTER_VALIDATE_BOOLEAN )`, false where PHP
    /// answers false or null.
    pub fn filter_bool(&self) -> bool {
        match self {
            Val::Null | Val::Arr(_) => false,
            Val::Bool(b) => *b,
            Val::Int(n) => *n == 1,
            Val::Float(f) => *f == 1.0,
            Val::Str(text) => filter_bool(text),
        }
    }

    /// The value as JSON crosses it, a JSON object or list for an array:
    /// [`Value::Json`](hyscribe_sdk::Value::Json) of an array, the matching
    /// scalar otherwise.
    pub fn value(&self) -> hyscribe_sdk::Value {
        use hyscribe_sdk::Value;
        match self {
            Val::Null => Value::Null,
            Val::Bool(b) => Value::Bool(*b),
            Val::Int(n) => Value::Int(*n),
            Val::Float(f) => Value::Float(*f),
            Val::Str(text) => Value::Text(text.clone()),
            Val::Arr(_) => Value::Json(self.json()),
        }
    }

    /// What a value crossing the SDK holds.
    pub fn of(value: &hyscribe_sdk::Value) -> Val {
        use hyscribe_sdk::Value;
        match value {
            Value::Null => Val::Null,
            Value::Bool(b) => Val::Bool(*b),
            Value::Int(n) => Val::Int(*n),
            Value::Float(f) => Val::Float(*f),
            Value::Text(text) => Val::str(text),
            Value::Json(json) => Val::parse_json(json).unwrap_or(Val::Null),
        }
    }

    /// `json_decode( $json, true )`, none for text that is not JSON.
    pub fn parse_json(json: &str) -> Option<Val> {
        serde_json::from_str(json).ok()
    }

    /// The value as `wp_json_encode()` writes it: an array with the keys
    /// 0 to n - 1 in order as a list, any other as an object.
    pub fn json(&self) -> String {
        let mut out = String::new();
        self.write_json(&mut out);
        out
    }

    fn write_json(&self, out: &mut String) {
        match self {
            Val::Null => out.push_str("null"),
            Val::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Val::Int(n) => out.push_str(&n.to_string()),
            Val::Float(f) if f.is_finite() => out.push_str(&format!("{f:?}")),
            Val::Float(_) => out.push('0'),
            Val::Str(text) => json_text(text, out),
            Val::Arr(entries) => {
                let list = entries
                    .iter()
                    .enumerate()
                    .all(|(n, (key, _))| i64::try_from(n).is_ok_and(|n| *key == Key::Int(n)));
                out.push(if list { '[' } else { '{' });
                for (n, (key, value)) in entries.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    if !list {
                        json_text(&key.text(), out);
                        out.push(':');
                    }
                    value.write_json(out);
                }
                out.push(if list { ']' } else { '}' });
            }
        }
    }
}

fn json_text(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            c if u32::from(c) < 0x20 => out.push_str(&format!("\\u{:04x}", u32::from(c))),
            c => out.push(c),
        }
    }
    out.push('"');
}

/// A float as PHP prints the ones a setting may hold: a whole number
/// without its point, `NAN` and `INF` by name, any other as Rust writes
/// it.
fn float_text(f: f64) -> String {
    match f {
        f if f.is_nan() => "NAN".into(),
        f if f.is_infinite() => if f > 0.0 { "INF" } else { "-INF" }.into(),
        // Below 1e15 the cast is exact, so it tells a whole number.
        f if f.abs() < 1e15 && f == (f as i64) as f64 => format!("{f:.0}"),
        f => format!("{f}"),
    }
}

/// A float's `(int)`: truncated; out of range, 0 for a float
/// (`zend_dval_to_lval()`) and the nearest integer for a numeric string's
/// (`zend_dval_to_lval_cap()`); 0 where it is not finite.
fn float_int(f: f64, cap: bool) -> i64 {
    const RANGE: f64 = 9_223_372_036_854_775_808.0;
    match f {
        f if !f.is_finite() => 0,
        f if f >= RANGE => {
            if cap {
                i64::MAX
            } else {
                0
            }
        }
        f if f < -RANGE => {
            if cap {
                i64::MIN
            } else {
                0
            }
        }
        // In range, the cast truncates exactly.
        #[allow(clippy::cast_possible_truncation)]
        f => f as i64,
    }
}

/// The whitespace PHP's numeric strings may begin and end with.
fn is_space(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c)
}

/// How many of `bytes` from `at` are ASCII digits.
fn digits(bytes: &[u8], at: usize) -> usize {
    let rest = bytes.get(at..).unwrap_or_default();
    rest.iter().take_while(|b| b.is_ascii_digit()).count()
}

/// Where the leading number of `text` starts and ends, after leading
/// whitespace, as `is_numeric_string()` reads it, and whether it has a
/// fraction or exponent; none for a string that does not begin with one.
fn prefix(text: &str) -> Option<(usize, usize, bool)> {
    let bytes = text.as_bytes();
    let start = bytes.iter().take_while(|b| is_space(**b)).count();
    let mut at = start + usize::from(matches!(bytes.get(start), Some(b'+' | b'-')));
    let whole = digits(bytes, at);
    at += whole;
    let mut float = false;
    let mut fraction = 0;
    if bytes.get(at) == Some(&b'.') {
        fraction = digits(bytes, at + 1);
        if whole + fraction > 0 {
            at += 1 + fraction;
            float = true;
        }
    }
    if whole + fraction == 0 {
        return None;
    }
    if matches!(bytes.get(at), Some(b'e' | b'E')) {
        let exp = at + 1 + usize::from(matches!(bytes.get(at + 1), Some(b'+' | b'-')));
        let more = digits(bytes, exp);
        if more > 0 {
            at = exp + more;
            float = true;
        }
    }
    Some((start, at, float))
}

/// PHP's `(int)` of a string: its leading number, whole digits saturating
/// at the integer range, a fraction or exponent read as a float; 0 for
/// none.
pub fn intval(text: &str) -> i64 {
    let Some((start, end, float)) = prefix(text) else {
        return 0;
    };
    let number = text.get(start..end).unwrap_or_default();
    match float {
        true => number.parse::<f64>().map_or(0, |f| float_int(f, true)),
        false => number
            .parse::<i64>()
            .unwrap_or(match number.starts_with('-') {
                true => i64::MIN,
                false => i64::MAX,
            }),
    }
}

/// The number a numeric string is, as PHP 8 compares one: whitespace
/// around it and nothing else; none for another string.
fn number(text: &str) -> Option<f64> {
    let (start, end, _) = prefix(text)?;
    let rest = text.as_bytes().get(end..).unwrap_or_default();
    match rest.iter().all(|b| is_space(*b)) {
        true => text.get(start..end).unwrap_or_default().parse().ok(),
        false => None,
    }
}

/// `FILTER_VALIDATE_BOOLEAN` of a string: `1`, `true`, `on` and `yes`
/// whatever their case, around whitespace.
pub fn filter_bool(text: &str) -> bool {
    let text = trim(text).to_ascii_lowercase();
    matches!(text.as_str(), "1" | "true" | "on" | "yes")
}

/// PHP's `trim()`: spaces, tabs, line ends, NUL and vertical tabs.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b'])
}

/// `sanitize_html_class()`: percent escapes taken out, then all but
/// letters, digits, `_` and `-`.
pub fn sanitize_html_class(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = String::new();
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        let escape = b == b'%'
            && bytes.get(at + 1).is_some_and(u8::is_ascii_hexdigit)
            && bytes.get(at + 2).is_some_and(u8::is_ascii_hexdigit);
        if escape {
            at += 3;
            continue;
        }
        if b.is_ascii_alphanumeric() || b == b'_' || b == b'-' {
            out.push(char::from(b));
        }
        at += 1;
    }
    out
}

/// Nested arrays deeper than this are not read, which bounds the stack.
const MAX_DEPTH: usize = 32;

impl<'de> Deserialize<'de> for Val {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Val, D::Error> {
        deserializer.deserialize_any(JsonVisitor(0))
    }
}

struct JsonVisitor(usize);

struct Nested(usize);

impl<'de> serde::de::DeserializeSeed<'de> for Nested {
    type Value = Val;

    fn deserialize<D: Deserializer<'de>>(self, deserializer: D) -> Result<Val, D::Error> {
        deserializer.deserialize_any(JsonVisitor(self.0))
    }
}

impl<'de> Visitor<'de> for JsonVisitor {
    type Value = Val;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("JSON")
    }

    fn visit_unit<E>(self) -> Result<Val, E> {
        Ok(Val::Null)
    }

    fn visit_bool<E>(self, b: bool) -> Result<Val, E> {
        Ok(Val::Bool(b))
    }

    fn visit_i64<E>(self, n: i64) -> Result<Val, E> {
        Ok(Val::Int(n))
    }

    fn visit_u64<E>(self, n: u64) -> Result<Val, E> {
        // Past the integers, json_decode() reads a float.
        #[allow(clippy::cast_precision_loss)]
        let float = n as f64;
        Ok(i64::try_from(n).map_or(Val::Float(float), Val::Int))
    }

    fn visit_f64<E>(self, f: f64) -> Result<Val, E> {
        Ok(Val::Float(f))
    }

    fn visit_str<E>(self, text: &str) -> Result<Val, E> {
        Ok(Val::str(text))
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Val, A::Error> {
        if self.0 >= MAX_DEPTH {
            return Err(serde::de::Error::custom("too deep"));
        }
        let mut entries = Vec::new();
        while let Some(value) = seq.next_element_seed(Nested(self.0 + 1))? {
            let key = i64::try_from(entries.len()).unwrap_or(i64::MAX);
            entries.push((Key::Int(key), value));
        }
        Ok(Val::Arr(entries))
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Val, A::Error> {
        if self.0 >= MAX_DEPTH {
            return Err(serde::de::Error::custom("too deep"));
        }
        let mut array = Val::Arr(Vec::new());
        while let Some(key) = map.next_key::<String>()? {
            let value = map.next_value_seed(Nested(self.0 + 1))?;
            array.set(&key, value);
        }
        Ok(array)
    }
}

#[cfg(test)]
mod tests;
