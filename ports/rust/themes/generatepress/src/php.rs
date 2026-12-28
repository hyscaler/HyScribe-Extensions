// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP values GeneratePress's settings hold, with the casts and
//! comparisons its code makes of them: `empty()`, `is_numeric()`,
//! `absint()`, `floatval()`, `===` and the string a value prints as.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::json::{self, Json};

/// A PHP value; an array keeps its keys in order, an integer key as its
/// decimal string.
#[derive(Clone, Debug, Default, PartialEq)]
pub enum Php {
    /// `null`.
    #[default]
    Null,
    /// A boolean.
    Bool(bool),
    /// An integer.
    Int(i64),
    /// A float.
    Float(f64),
    /// A string.
    Str(String),
    /// An array.
    Arr(Vec<(String, Php)>),
}

/// `false`, the default of `add_property()`'s `$og_default`.
pub const F: Php = Php::Bool(false);

/// A string value.
pub fn t(text: &str) -> Php {
    Php::Str(text.into())
}

impl Php {
    /// What crossed from the host: an array as its JSON.
    pub fn from_value(value: &Value) -> Php {
        match value {
            Value::Null => Php::Null,
            Value::Bool(b) => Php::Bool(*b),
            Value::Int(n) => Php::Int(*n),
            Value::Float(f) => Php::Float(*f),
            Value::Text(text) => Php::Str(text.clone()),
            Value::Json(text) => json::parse(text).map_or(Php::Null, |json| Php::from_json(&json)),
        }
    }

    /// A JSON value as `json_decode( $json, true )` gives it.
    pub fn from_json(json: &Json) -> Php {
        match json {
            Json::Null => Php::Null,
            Json::Bool(b) => Php::Bool(*b),
            Json::Number(number) => match number.parse::<i64>() {
                Ok(n) => Php::Int(n),
                Err(_) => Php::Float(number.parse().unwrap_or(0.0)),
            },
            Json::Str(text) => Php::Str(text.clone()),
            Json::Array(items) => Php::Arr(
                items
                    .iter()
                    .enumerate()
                    .map(|(at, item)| (at.to_string(), Php::from_json(item)))
                    .collect(),
            ),
            Json::Object(members) => Php::Arr(
                members
                    .iter()
                    .map(|(key, item)| (key.clone(), Php::from_json(item)))
                    .collect(),
            ),
        }
    }

    /// `$array[ $key ]`, null for none or for a value that is no array.
    pub fn key(&self, key: &str) -> Php {
        match self {
            Php::Arr(members) => members
                .iter()
                .find(|(name, _)| name == key)
                .map_or(Php::Null, |(_, value)| value.clone()),
            _ => Php::Null,
        }
    }

    /// `(array) $value`'s members.
    pub fn members(&self) -> Vec<(String, Php)> {
        match self {
            Php::Arr(members) => members.clone(),
            Php::Null => Vec::new(),
            other => alloc::vec![("0".into(), other.clone())],
        }
    }

    /// `empty( $value )`.
    pub fn empty(&self) -> bool {
        match self {
            Php::Null => true,
            Php::Bool(b) => !b,
            Php::Int(n) => *n == 0,
            Php::Float(f) => *f == 0.0,
            Php::Str(text) => text.is_empty() || text == "0",
            Php::Arr(members) => members.is_empty(),
        }
    }

    /// PHP's truthiness.
    pub fn truthy(&self) -> bool {
        !self.empty()
    }

    /// `===`.
    pub fn same(&self, other: &Php) -> bool {
        self == other
    }

    /// `is_numeric( $value )`.
    pub fn is_numeric(&self) -> bool {
        match self {
            Php::Int(_) | Php::Float(_) => true,
            Php::Str(text) => numeric(text),
            _ => false,
        }
    }

    /// `(string) $value`.
    pub fn to_php_string(&self) -> String {
        match self {
            Php::Str(text) => text.clone(),
            Php::Int(n) => n.to_string(),
            Php::Float(f) => float_string(*f),
            Php::Bool(true) => "1".into(),
            Php::Arr(_) => "Array".into(),
            Php::Null | Php::Bool(false) => String::new(),
        }
    }

    /// `floatval( $value )`.
    pub fn floatval(&self) -> f64 {
        match self {
            Php::Int(n) => *n as f64,
            Php::Float(f) => *f,
            Php::Bool(b) => f64::from(u8::from(*b)),
            Php::Str(text) => leading_number(text).0.parse().unwrap_or(0.0),
            Php::Arr(members) => f64::from(u8::from(!members.is_empty())),
            Php::Null => 0.0,
        }
    }

    /// `intval( $value )`.
    pub fn intval(&self) -> i64 {
        match self {
            Php::Int(n) => *n,
            Php::Float(f) => float_to_int(*f),
            Php::Bool(b) => i64::from(*b),
            Php::Str(text) => match leading_number(text) {
                (number, true) => match number.parse::<f64>().unwrap_or(0.0) {
                    number if !number.is_finite() => 0,
                    number => clamp(number),
                },
                // Whole digits read exactly, saturating past the integers.
                (number, false) => number.parse().unwrap_or(match number.as_bytes().first() {
                    None => 0,
                    Some(b'-') => i64::MIN,
                    Some(_) => i64::MAX,
                }),
            },
            Php::Arr(members) => i64::from(!members.is_empty()),
            Php::Null => 0,
        }
    }

    /// `absint( $value )`.
    pub fn absint(&self) -> Php {
        Php::Int(self.intval().saturating_abs())
    }

    /// The number PHP's arithmetic takes a value as.
    fn number(&self) -> Php {
        match self {
            Php::Float(_) => self.clone(),
            // A string of whole digits past the integers is a float.
            Php::Str(text) => match leading_number(text) {
                (number, false) => number.parse().map_or_else(
                    |_| match number.is_empty() {
                        true => Php::Int(0),
                        false => Php::Float(self.floatval()),
                    },
                    Php::Int,
                ),
                (_, true) => Php::Float(self.floatval()),
            },
            _ => Php::Int(self.intval()),
        }
    }

    /// `$a + $b`, a float where the integers overflow.
    pub fn plus(&self, other: &Php) -> Php {
        match (self.number(), other.number()) {
            (Php::Int(a), Php::Int(b)) => a
                .checked_add(b)
                .map_or(Php::Float(a as f64 + b as f64), Php::Int),
            (a, b) => Php::Float(a.floatval() + b.floatval()),
        }
    }

    /// `$a - $b`, a float where the integers overflow.
    pub fn minus(&self, other: &Php) -> Php {
        match (self.number(), other.number()) {
            (Php::Int(a), Php::Int(b)) => a
                .checked_sub(b)
                .map_or(Php::Float(a as f64 - b as f64), Php::Int),
            (a, b) => Php::Float(a.floatval() - b.floatval()),
        }
    }
}

/// An integer string's value, saturated as PHP's cast of one too long.
fn clamp(number: f64) -> i64 {
    if number >= 9.223_372_036_854_776e18 {
        i64::MAX
    } else if number <= -9.223_372_036_854_776e18 {
        i64::MIN
    } else {
        number as i64
    }
}

/// A float's integer cast: truncated, modulo 2^64 out of range, 0 for
/// infinity or NaN (`zend_dval_to_lval()`).
fn float_to_int(f: f64) -> i64 {
    const TWO_64: f64 = 18_446_744_073_709_551_616.0;
    const TWO_63: f64 = 9_223_372_036_854_775_808.0;
    if !f.is_finite() {
        return 0;
    }
    if f.abs() < TWO_63 {
        return f as i64;
    }
    let mut wrapped = f % TWO_64;
    if wrapped < -TWO_63 {
        wrapped += TWO_64;
    } else if wrapped >= TWO_63 {
        wrapped -= TWO_64;
    }
    wrapped as i64
}

/// The number a string starts with, as PHP reads one, and whether it has
/// a fraction or an exponent; empty where it starts with none.
fn leading_number(text: &str) -> (&str, bool) {
    let bytes = text.as_bytes();
    let digits = |from: usize| {
        bytes
            .iter()
            .skip(from)
            .take_while(|b| b.is_ascii_digit())
            .count()
    };
    let space = |b: &&u8| matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c);
    let start = bytes.iter().take_while(space).count();
    let mut at = start + usize::from(matches!(bytes.get(start), Some(b'+' | b'-')));
    let whole = digits(at);
    at += whole;
    let mut fraction = 0;
    let mut float = false;
    // A lone point is no number, which the check below answers.
    if bytes.get(at) == Some(&b'.') {
        fraction = digits(at + 1);
        at += 1 + fraction;
        float = true;
    }
    if whole + fraction == 0 {
        return ("", false);
    }
    if matches!(bytes.get(at), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(at + 1), Some(b'+' | b'-')));
        let exponent = digits(at + 1 + sign);
        if exponent > 0 {
            at += 1 + sign + exponent;
            float = true;
        }
    }
    (text.get(start..at).unwrap_or_default(), float)
}

/// `is_numeric()` of a string: optional leading and trailing whitespace
/// around a number.
fn numeric(text: &str) -> bool {
    let trimmed = text.trim_end_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let lead = trimmed.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let body = lead.strip_prefix(['+', '-']).unwrap_or(lead);
    let (mantissa, exponent) = match body.find(['e', 'E']) {
        Some(at) => (body.get(..at).unwrap_or(""), body.get(at + 1..)),
        None => (body, None),
    };
    let (whole, fraction) = mantissa.split_once('.').unwrap_or((mantissa, ""));
    let all_digits = |part: &str| part.bytes().all(|b| b.is_ascii_digit());
    let mantissa_ok =
        all_digits(whole) && all_digits(fraction) && !(whole.is_empty() && fraction.is_empty());
    let exponent_ok = exponent.is_none_or(|e| {
        let e = e.strip_prefix(['+', '-']).unwrap_or(e);
        !e.is_empty() && all_digits(e)
    });
    mantissa_ok && exponent_ok
}

/// A float as PHP prints it: 14 significant digits, no trailing zeros.
pub fn float_string(f: f64) -> String {
    if f.is_nan() {
        return "NAN".into();
    }
    if f.is_infinite() {
        return if f.is_sign_negative() { "-INF" } else { "INF" }.into();
    }
    if f == 0.0 {
        return if f.is_sign_negative() { "-0" } else { "0" }.into();
    }
    let scientific = format!("{f:.13e}");
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or((&scientific, "0"));
    let exponent: i32 = exponent.parse().unwrap_or(0);
    let negative = mantissa.starts_with('-');
    let digits: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    let digits = digits.trim_end_matches('0');
    let sign = if negative { "-" } else { "" };
    if (-4..14).contains(&exponent) {
        let point = exponent + 1;
        let out = if point <= 0 {
            let zeros = "0".repeat(usize::try_from(-point).unwrap_or(0));
            format!("0.{zeros}{digits}")
        } else {
            let point = usize::try_from(point).unwrap_or(0);
            let padded = format!("{digits:0<point$}");
            let (whole, fraction) = padded.split_at(point.min(padded.len()));
            match fraction.is_empty() {
                true => whole.into(),
                false => format!("{whole}.{fraction}"),
            }
        };
        return format!("{sign}{out}");
    }
    let (first, rest) = digits.split_at(1.min(digits.len()));
    let rest = match rest.is_empty() {
        true => ".0".into(),
        false => format!(".{rest}"),
    };
    let exponent_sign = if exponent.is_negative() { "-" } else { "+" };
    format!("{sign}{first}{rest}E{exponent_sign}{}", exponent.abs())
}

#[cfg(test)]
mod tests;
