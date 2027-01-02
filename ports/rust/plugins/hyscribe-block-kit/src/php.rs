// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP conversions the settings are read through: `is_numeric()` and
//! `floatval()` of a string, a float printed as PHP 8 prints it, and a
//! value's `(string)` and `empty()`.

use alloc::format;
use alloc::string::{String, ToString};

use hyscribe_sdk::Value;

/// PHP's white space around a numeric string: `" \t\n\r\v\f"`.
fn is_space(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c)
}

/// How many ASCII digits start `bytes`.
fn digits(bytes: &[u8]) -> usize {
    bytes.iter().take_while(|b| b.is_ascii_digit()).count()
}

/// `is_numeric( $text ) ? floatval( $text ) : null`: an optional sign,
/// digits with an optional fraction (or a fraction alone), an optional
/// exponent, white space allowed before and after.
pub fn numeric(text: &str) -> Option<f64> {
    let trimmed = text.trim_matches(|c: char| c.is_ascii() && is_space(c as u8));
    let bytes = trimmed.as_bytes();
    let mut at = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let whole = digits(bytes.get(at..).unwrap_or_default());
    at += whole;
    let mut fraction = 0;
    if bytes.get(at) == Some(&b'.') {
        fraction = digits(bytes.get(at + 1..).unwrap_or_default());
        at += 1 + fraction;
    }
    if whole + fraction == 0 {
        return None;
    }
    if matches!(bytes.get(at), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(at + 1), Some(b'+' | b'-')));
        let exponent = digits(bytes.get(at + 1 + sign..).unwrap_or_default());
        if exponent == 0 {
            return None;
        }
        at += 1 + sign + exponent;
    }
    if at != bytes.len() {
        return None;
    }
    trimmed.parse().ok()
}

/// A float as PHP prints it in a string (`precision` 14): `zend_gcvt()`'s
/// 14 significant digits, in exponent form below 1.0E-4 and from 1.0E+14.
pub fn float(value: f64) -> String {
    if value.is_nan() {
        return "NAN".into();
    }
    let sign = if value.is_sign_negative() { "-" } else { "" };
    if value.is_infinite() {
        return format!("{sign}INF");
    }
    if value == 0.0 {
        return format!("{sign}0");
    }
    let scientific = format!("{:.13e}", value.abs());
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or_default();
    let digits: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    let digits = digits.trim_end_matches('0');
    // Where the point goes in the digits, `decpt` of `zend_dtoa()`.
    let point = exponent.parse::<i32>().unwrap_or_default() + 1;
    let shown = if !(-3..=14).contains(&point) {
        let (first, rest) = digits.split_at_checked(1).unwrap_or_default();
        let rest = if rest.is_empty() { "0" } else { rest };
        format!("{first}.{rest}E{:+}", point - 1)
    } else if point <= 0 {
        format!("0.{}{digits}", "0".repeat(point.unsigned_abs() as usize))
    } else {
        let point = point.unsigned_abs() as usize;
        match (digits.get(..point), digits.get(point..)) {
            (Some(whole), Some(fraction)) if !fraction.is_empty() => format!("{whole}.{fraction}"),
            _ => format!("{digits}{}", "0".repeat(point.saturating_sub(digits.len()))),
        }
    };
    format!("{sign}{shown}")
}

/// `(string) $value` of an option or a filter's answer, none being
/// `false`: `1` for true, nothing for false and null, and `Array` for an
/// array, as an echo of one prints it.
pub fn string(value: Option<&Value>) -> String {
    match value {
        None | Some(Value::Null | Value::Bool(false)) => String::new(),
        Some(Value::Bool(true)) => "1".into(),
        Some(Value::Int(number)) => number.to_string(),
        Some(Value::Float(number)) => float(*number),
        Some(Value::Text(text)) => text.clone(),
        Some(Value::Json(_)) => "Array".into(),
    }
}

/// `empty()` of a string: nothing, or `"0"`.
pub fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

#[cfg(test)]
mod tests;
