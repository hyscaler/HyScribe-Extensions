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

/// `$value === 0`: the integer zero.
pub fn is_int_zero(value: &Value) -> bool {
    matches!(value, Value::Number(n) if n.as_i64() == Some(0))
}

#[cfg(test)]
mod tests;
