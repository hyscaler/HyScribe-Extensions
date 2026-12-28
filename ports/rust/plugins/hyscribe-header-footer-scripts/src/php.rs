// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP conversions the original leans on: a value echoed, `trim()` and
//! `intval()`, the sanitizers `register_setting()` names, and the priority
//! `add_action()` is given.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::Value;

/// `(string) $value`, as `echo` prints it: an array as `Array`, which PHP
/// prints with a warning.
pub fn string(value: &Value) -> String {
    match value {
        Value::Text(text) => text.clone(),
        Value::Int(n) => format!("{n}"),
        Value::Float(f) => format!("{f}"),
        Value::Bool(true) => String::from("1"),
        Value::Json(_) => String::from("Array"),
        Value::Bool(false) | Value::Null => String::new(),
    }
}

/// `trim( $text )`: PHP's white space and NUL off both ends.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b'])
}

/// `intval( $value )`: a string's numeric prefix, a float toward zero, an
/// array 1 unless it is empty.
pub fn intval(value: &Value) -> i64 {
    match value {
        Value::Int(n) => *n,
        Value::Float(f) => of_float(*f),
        Value::Bool(b) => i64::from(*b),
        Value::Text(text) => of_text(text),
        Value::Json(json) => i64::from(json != "[]"),
        Value::Null => 0,
    }
}

/// A float toward zero, saturating where it is past PHP's integers and 0
/// where it is not finite, as PHP casts a numeric string's float.
fn of_float(f: f64) -> i64 {
    match f.is_finite() {
        true => f as i64,
        false => 0,
    }
}

/// How many ASCII digits `text` starts with.
fn digits(text: &str) -> usize {
    text.bytes().take_while(u8::is_ascii_digit).count()
}

/// `(int) $text`: leading white space, a sign and digits; with a fraction
/// or an exponent the prefix is read as a float. Past PHP's integers it
/// saturates.
fn of_text(text: &str) -> i64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (negative, unsigned) = match text.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, text.strip_prefix('+').unwrap_or(text)),
    };
    let whole = digits(unsigned);
    let rest = unsigned.get(whole..).unwrap_or_default();
    let fraction = rest.strip_prefix('.').map(digits);
    if whole + fraction.unwrap_or(0) == 0 {
        return 0;
    }
    let mantissa = whole + fraction.map_or(0, |n| n + 1);
    let after = unsigned.get(mantissa..).unwrap_or_default();
    let exponent = after.strip_prefix(['e', 'E']).and_then(|exp| {
        let unsigned = exp.strip_prefix(['+', '-']).unwrap_or(exp);
        let count = digits(unsigned);
        let sign = exp.get(..exp.len() - unsigned.len()).unwrap_or_default();
        (count > 0).then(|| format!("e{sign}{}", unsigned.get(..count).unwrap_or_default()))
    });
    let integer = unsigned.get(..whole).unwrap_or_default();
    if fraction.is_none() && exponent.is_none() {
        return saturated(integer, negative);
    }
    // Written out whole, `1.e3` and `.5` as `1.0e3` and `0.5`.
    let fraction = rest.get(1..=fraction.unwrap_or(0)).unwrap_or_default();
    let number = format!(
        "{}{integer}.{fraction}0{}",
        if negative { "-0" } else { "0" },
        exponent.unwrap_or_default()
    );
    of_float(number.parse().unwrap_or(0.0))
}

/// Decimal digits as an integer, the sign given apart, saturating.
fn saturated(integer: &str, negative: bool) -> i64 {
    let mut magnitude: u64 = 0;
    for digit in integer.bytes() {
        let next = magnitude
            .checked_mul(10)
            .and_then(|m| m.checked_add(u64::from(digit - b'0')));
        magnitude = next.unwrap_or(u64::MAX);
    }
    match negative {
        true => 0i64.checked_sub_unsigned(magnitude).unwrap_or(i64::MIN),
        false => i64::try_from(magnitude).unwrap_or(i64::MAX),
    }
}

/// The priority `add_action()` is given for `get_option( $name, 10 )`: none
/// stored is 10, anything else read as `intval()` reads it, which is what
/// the plugin's own sanitizer saves, within the host's 32 bits.
pub fn priority(stored: Option<&Value>) -> i32 {
    let Some(stored) = stored else {
        return 10;
    };
    let n = intval(stored);
    // Clamped first, so the cast keeps every value.
    n.clamp(i32::MIN.into(), i32::MAX.into()) as i32
}

#[cfg(test)]
mod tests;
