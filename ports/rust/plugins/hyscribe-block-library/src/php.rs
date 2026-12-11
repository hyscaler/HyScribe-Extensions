// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP semantics the stylesheets rest on: how `json_decode()`'s values
//! are tested, compared and written as text. What the port cannot write the
//! way PHP does is refused, never approximated.

use alloc::string::{String, ToString};

use serde_json::{Number, Value};

/// A part of Spectra the port leaves out: the page gets no stylesheet from it.
#[derive(Clone, Debug, PartialEq)]
pub struct Refused(pub String);

impl Refused {
    /// A refusal for what is named.
    pub fn new(what: &str) -> Refused {
        Refused(String::from(what))
    }
}

/// `empty( $value )`.
pub fn empty(value: &Value) -> bool {
    match value {
        Value::Null => true,
        Value::Bool(b) => !b,
        Value::Number(n) => n.as_f64() == Some(0.0),
        Value::String(s) => s.is_empty() || s == "0",
        Value::Array(a) => a.is_empty(),
        Value::Object(o) => o.is_empty(),
    }
}

/// A value as PHP's `if ( $value )` reads it.
pub fn truthy(value: &Value) -> bool {
    !empty(value)
}

/// PHP 8's white space around a number: `" \t\n\r\v\f"`.
const SPACE: [char; 6] = [' ', '\t', '\n', '\r', '\u{b}', '\u{c}'];

/// `is_numeric( $value )`.
pub fn is_numeric(value: &Value) -> bool {
    match value {
        Value::Number(_) => true,
        Value::String(s) => numeric_text(s),
        _ => false,
    }
}

/// A numeric string: optional sign, digits with an optional point, an
/// optional exponent, and white space around it.
fn numeric_text(text: &str) -> bool {
    let t = text.trim_matches(SPACE);
    let t = t.strip_prefix(['+', '-']).unwrap_or(t);
    let (mantissa, exponent) = match t.split_once(['e', 'E']) {
        Some((m, e)) => (m, Some(e)),
        None => (t, None),
    };
    let (whole, fraction) = mantissa.split_once('.').unwrap_or((mantissa, ""));
    let digits = |s: &str| s.bytes().all(|b| b.is_ascii_digit());
    let mantissa_ok =
        digits(whole) && digits(fraction) && !(whole.is_empty() && fraction.is_empty());
    let exponent_ok = exponent.is_none_or(|e| {
        let e = e.strip_prefix(['+', '-']).unwrap_or(e);
        !e.is_empty() && digits(e)
    });
    mantissa_ok && exponent_ok
}

/// `is_numeric( $value ) ? $value : $fallback`.
pub fn numeric_or(value: &Value, fallback: &Value) -> Value {
    if is_numeric(value) {
        value.clone()
    } else {
        fallback.clone()
    }
}

/// The float value of a number or numeric string.
pub fn number(value: &Value) -> Option<f64> {
    match value {
        Value::Number(n) => n.as_f64(),
        Value::String(s) if numeric_text(s) => s.trim_matches(SPACE).parse().ok(),
        _ => None,
    }
}

/// An operand of PHP's arithmetic. A string that is not numeric is a
/// `TypeError` there, so it is refused here.
pub fn operand(value: &Value) -> Result<f64, Refused> {
    match value {
        Value::Null => Ok(0.0),
        Value::Bool(flag) => Ok(f64::from(u8::from(*flag))),
        other => number(other).ok_or_else(|| Refused::new("a non-numeric value in arithmetic")),
    }
}

/// `$value / 2`: an integer where both are integers and it divides, else a float.
pub fn half(value: &Value) -> Result<Value, Refused> {
    let divided = operand(value)? / 2.0;
    let whole = value
        .as_i64()
        .or_else(|| {
            value
                .as_str()
                .and_then(|s| s.trim_matches(SPACE).parse().ok())
        })
        .or_else(|| value.as_bool().map(i64::from))
        .or_else(|| value.is_null().then_some(0));
    Ok(match whole {
        Some(int) if int % 2 == 0 => Value::from(int / 2),
        _ => Value::from(divided),
    })
}

/// `$value > 0`. A string that is not numeric is compared as text with
/// `"0"` in PHP 8; only the empty one is allowed.
pub fn above_zero(value: &Value) -> Result<bool, Refused> {
    match value {
        Value::Null => Ok(false),
        Value::Bool(flag) => Ok(*flag),
        Value::String(s) if s.is_empty() => Ok(false),
        other => operand(other).map(|n| n > 0.0),
    }
}

/// A float as PHP writes it with `precision` -1 (a whole one without its
/// point); one PHP would write in exponent form is refused.
fn float_text(f: f64) -> Result<String, Refused> {
    if !f.is_finite() || f.abs() >= 1e15 || (f != 0.0 && f.abs() < 1e-4) {
        return Err(Refused::new("a number PHP writes in exponent form"));
    }
    Ok(f.to_string())
}

/// A number as `(string) $number`.
pub fn number_text(n: &Number) -> Result<String, Refused> {
    if n.is_i64() || n.is_u64() {
        return Ok(n.to_string());
    }
    float_text(n.as_f64().unwrap_or(f64::INFINITY))
}

/// `(string) $value` of a scalar: `true` is `1`, `false` and `null` are
/// empty. An array is `Array` with a notice in PHP, so it is refused.
pub fn text(value: &Value) -> Result<String, Refused> {
    match value {
        Value::Null | Value::Bool(false) => Ok(String::new()),
        Value::Bool(true) => Ok(String::from("1")),
        Value::Number(n) => number_text(n),
        Value::String(s) => Ok(s.clone()),
        _ => Err(Refused::new("an array where PHP writes a string")),
    }
}

/// `is_int( $value )`.
pub fn is_int(value: &Value) -> bool {
    matches!(value, Value::Number(n) if n.is_i64())
}

/// `$value === 0`: the integer zero.
pub fn is_int_zero(value: &Value) -> bool {
    matches!(value, Value::Number(n) if n.as_i64() == Some(0))
}

#[cfg(test)]
mod tests;
