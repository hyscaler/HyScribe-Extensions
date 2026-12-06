// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP values Elementor's settings are, and the PHP 8 rules its code
//! reads them by: `empty()`, `is_numeric()`, string conversion, and loose
//! and strict comparison.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::cmp::Ordering;
use core::fmt;

/// An array key: an integer, or a string that is not one written plainly.
#[derive(Clone, Debug, PartialEq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

impl From<String> for Key {
    fn from(text: String) -> Key {
        let plain = text == "0"
            || (!text.starts_with('0')
                && !text.starts_with("-0")
                && text
                    .strip_prefix('-')
                    .unwrap_or(&text)
                    .bytes()
                    .all(|b| b.is_ascii_digit())
                && text != "-"
                && !text.is_empty());
        match text.parse() {
            Ok(n) if plain => Key::Int(n),
            _ => Key::Str(text),
        }
    }
}

impl From<&str> for Key {
    fn from(text: &str) -> Key {
        Key::from(String::from(text))
    }
}

impl fmt::Display for Key {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Key::Int(n) => write!(f, "{n}"),
            Key::Str(s) => f.write_str(s),
        }
    }
}

/// A PHP value.
#[derive(Clone, Debug, PartialEq)]
pub enum Value {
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
    /// An array, its entries in order.
    Arr(Vec<(Key, Value)>),
}

/// `null`, for lookups that find nothing.
pub static NULL: Value = Value::Null;

impl From<&str> for Value {
    fn from(text: &str) -> Value {
        Value::Str(String::from(text))
    }
}

impl Value {
    /// `$value[ $key ]`, `null` when there is no such entry.
    pub fn get(&self, key: &str) -> &Value {
        match self {
            Value::Arr(entries) => {
                let key = Key::from(key);
                entries
                    .iter()
                    .find(|(k, _)| *k == key)
                    .map_or(&NULL, |(_, v)| v)
            }
            _ => &NULL,
        }
    }

    /// `isset( $value[ $key ] )`.
    pub fn has(&self, key: &str) -> bool {
        self.get(key).is_set()
    }

    /// `isset( $value )`.
    pub fn is_set(&self) -> bool {
        !matches!(self, Value::Null)
    }

    /// `$value[ $key ] = $item`, kept in its place when it is there.
    pub fn set(&mut self, key: &str, item: Value) {
        if let Value::Arr(entries) = self {
            let key = Key::from(key);
            match entries.iter_mut().find(|(k, _)| *k == key) {
                Some(entry) => entry.1 = item,
                None => entries.push((key, item)),
            }
        }
    }

    /// The entries of an array; none for any other value.
    pub fn entries(&self) -> &[(Key, Value)] {
        match self {
            Value::Arr(entries) => entries,
            _ => &[],
        }
    }

    /// The string, when it is one.
    pub fn as_str(&self) -> Option<&str> {
        match self {
            Value::Str(s) => Some(s),
            _ => None,
        }
    }

    /// `empty( $value )`.
    pub fn is_empty(&self) -> bool {
        match self {
            Value::Null => true,
            Value::Bool(b) => !b,
            Value::Int(n) => *n == 0,
            Value::Float(f) => *f == 0.0,
            Value::Str(s) => s.is_empty() || s == "0",
            Value::Arr(entries) => entries.is_empty(),
        }
    }

    /// `is_numeric( $value )`.
    pub fn is_numeric(&self) -> bool {
        match self {
            Value::Int(_) | Value::Float(_) => true,
            Value::Str(s) => numeric(s).is_some(),
            _ => false,
        }
    }

    /// `(string) $value`; an array is "Array", as PHP prints it with a warning.
    pub fn to_php_string(&self) -> String {
        match self {
            Value::Null | Value::Bool(false) => String::new(),
            Value::Bool(true) => String::from("1"),
            Value::Int(n) => n.to_string(),
            Value::Float(f) => float_string(*f),
            Value::Str(s) => s.clone(),
            Value::Arr(_) => String::from("Array"),
        }
    }

    /// `$a === $b`.
    pub fn identical(&self, other: &Value) -> bool {
        // Same types, values, keys and order: Rust's equality of the values.
        self == other
    }

    /// `$a == $b`.
    pub fn loose_eq(&self, other: &Value) -> bool {
        match (self, other) {
            (Value::Arr(a), Value::Arr(b)) => {
                a.len() == b.len()
                    && a.iter().all(|(k, v)| {
                        b.iter()
                            .find(|(kb, _)| kb == k)
                            .is_some_and(|(_, vb)| v.loose_eq(vb))
                    })
            }
            (Value::Arr(_), Value::Null | Value::Bool(_))
            | (Value::Null | Value::Bool(_), Value::Arr(_)) => self.truthy() == other.truthy(),
            _ => self.compare(other) == Some(Ordering::Equal),
        }
    }

    /// `(bool) $value`.
    pub fn truthy(&self) -> bool {
        !self.is_empty()
    }

    /// `$a <=> $b` for scalars as PHP 8 compares them; `None` for arrays.
    pub fn compare(&self, other: &Value) -> Option<Ordering> {
        match (self, other) {
            (Value::Arr(_), _) | (_, Value::Arr(_)) => None,
            (Value::Null, Value::Str(s)) => Some(String::new().as_str().cmp(s.as_str())),
            (Value::Str(s), Value::Null) => Some(s.as_str().cmp("")),
            (Value::Null | Value::Bool(_), _) | (_, Value::Null | Value::Bool(_)) => {
                Some(self.truthy().cmp(&other.truthy()))
            }
            (Value::Str(a), Value::Str(b)) => match (numeric(a), numeric(b)) {
                (Some(x), Some(y)) => x.partial_cmp(&y),
                _ => Some(a.as_str().cmp(b.as_str())),
            },
            (Value::Str(s), number) => match numeric(s) {
                Some(x) => x.partial_cmp(&number.number()),
                None => Some(s.as_str().cmp(number.to_php_string().as_str())),
            },
            (number, Value::Str(_)) => other.compare(number).map(Ordering::reverse),
            (a, b) => a.number().partial_cmp(&b.number()),
        }
    }

    /// `(float) $value`: a string by its leading number, PHP 8's way.
    pub fn to_float(&self) -> f64 {
        match self {
            Value::Str(s) => leading_number(s),
            Value::Arr(entries) => f64::from(u8::from(!entries.is_empty())),
            Value::Bool(b) => f64::from(u8::from(*b)),
            other => other.number(),
        }
    }

    fn number(&self) -> f64 {
        match self {
            Value::Int(n) => *n as f64,
            Value::Float(f) => *f,
            _ => 0.0,
        }
    }
}

/// PHP's `trim()`: spaces, tabs, line ends, NUL and vertical tabs.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// The number a numeric string is, PHP 8's way: white space around it
/// allowed, a sign, digits with a point, an exponent.
pub fn numeric(text: &str) -> Option<f64> {
    let trimmed = text.trim_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    // Rust reads the same forms, and also `inf` and `nan`, which these leave out.
    let shape = trimmed
        .bytes()
        .all(|b| b.is_ascii_digit() || b"+-.eE".contains(&b));
    trimmed.parse().ok().filter(|_| shape)
}

/// A float without its fraction; the build for wasm32 has no `f64::trunc()`.
pub fn trunc(value: f64) -> f64 {
    // Past 2^52 every float is whole.
    if !(-4_503_599_627_370_496.0..4_503_599_627_370_496.0).contains(&value) {
        return value;
    }
    let whole = value as i64 as f64;
    // A zero keeps the value's sign, as C's trunc() keeps it.
    if whole == 0.0 { value * 0.0 } else { whole }
}

/// `floor()`.
pub fn floor(value: f64) -> f64 {
    let whole = trunc(value);
    if whole > value { whole - 1.0 } else { whole }
}

/// `ceil()`.
pub fn ceil(value: f64) -> f64 {
    let whole = trunc(value);
    if whole < value { whole + 1.0 } else { whole }
}

/// The number a string starts with, after white space: a sign, digits
/// with a point and an exponent; 0 for none.
fn leading_number(text: &str) -> f64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let bytes = text.as_bytes();
    let digits = |from: usize| {
        bytes.get(from..).map_or(0, |rest| {
            rest.iter().take_while(|b| b.is_ascii_digit()).count()
        })
    };
    let mut end = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let whole = digits(end);
    end += whole;
    let mut fraction = 0;
    if bytes.get(end) == Some(&b'.') {
        fraction = digits(end + 1);
        end += 1 + fraction;
    }
    if whole + fraction == 0 {
        return 0.0;
    }
    if let Some(b'e' | b'E') = bytes.get(end) {
        let sign = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits(end + 1 + sign);
        if exponent > 0 {
            end += 1 + sign + exponent;
        }
    }
    text.get(..end).and_then(|n| n.parse().ok()).unwrap_or(0.0)
}

/// A float written with `digits` significant digits, PHP's way: the
/// shortest that round trips when `digits` is `None`, with an exponent
/// (`1.0E+25`, its letter `e`) past `limit` digits before the point or four
/// zeros after it.
fn float_format(value: f64, digits: Option<usize>, limit: i32, e: char) -> String {
    if value.is_nan() {
        return String::from("NAN");
    }
    if value.is_infinite() {
        return String::from(if value.is_sign_positive() {
            "INF"
        } else {
            "-INF"
        });
    }
    if value == 0.0 {
        return String::from(if value.is_sign_negative() { "-0" } else { "0" });
    }
    let scientific = match digits {
        Some(n) => format!("{:.*e}", n - 1, value),
        None => format!("{value:e}"),
    };
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or((&scientific, "0"));
    let exponent: i32 = exponent.parse().unwrap_or(0);
    let negative = mantissa.starts_with('-');
    let figures: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    // A value not zero has a first figure that is not.
    let figures = figures.trim_end_matches('0');
    let mut out = String::from(if negative { "-" } else { "" });
    if exponent < -4 || exponent >= limit {
        let (first, rest) = figures.split_at(1);
        let rest = if rest.is_empty() { "0" } else { rest };
        let sign = if exponent.is_negative() { '-' } else { '+' };
        out.push_str(&format!(
            "{first}.{rest}{e}{sign}{}",
            exponent.unsigned_abs()
        ));
    } else if exponent < 0 {
        out.push_str("0.");
        out.extend(core::iter::repeat_n('0', (-exponent - 1) as usize));
        out.push_str(figures);
    } else {
        let point = exponent as usize + 1;
        if figures.len() <= point {
            out.push_str(figures);
            out.extend(core::iter::repeat_n('0', point - figures.len()));
        } else {
            let (whole, fraction) = figures.split_at(point);
            out.push_str(whole);
            out.push('.');
            out.push_str(fraction);
        }
    }
    out
}

/// `(string) $float`, at PHP's `precision` of 14.
pub fn float_string(value: f64) -> String {
    float_format(value, Some(14), 14, 'E')
}

/// A float as `json_encode()` writes it, at `serialize_precision` -1.
pub fn float_json(value: f64) -> String {
    float_format(value, None, 17, 'e')
}

#[cfg(test)]
pub(crate) mod tests;
