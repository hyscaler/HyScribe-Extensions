// SPDX-License-Identifier: AGPL-3.0-or-later

//! Meta values as the importer hands them to WordPress: its
//! `maybe_unserialize()`, which turns every serialized object into a
//! `stdClass` before core's `maybe_unserialize()` reads it, and PHP's
//! `serialize()` of the result, as the trace and the stored row show it.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::php;

/// Nesting past which a serialized value is refused rather than read.
const MAX_DEPTH: usize = 64;

/// A PHP value read from a serialized meta value.
#[derive(Clone, Debug, Default, PartialEq)]
pub enum Value {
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
    /// An array, its keys in order.
    Array(Vec<(Key, Value)>),
    /// A `stdClass` object's properties in order.
    Object(Vec<(String, Value)>),
}

/// An array key.
#[derive(Clone, Debug, PartialEq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

/// A serialized value the port does not read: references, custom
/// serialization, enums, escaped strings or nesting past [`MAX_DEPTH`].
#[derive(Clone, Debug, PartialEq)]
pub struct Unsupported;

impl Value {
    /// The value's truthiness.
    pub fn truthy(&self) -> bool {
        match self {
            Value::Null => false,
            Value::Bool(b) => *b,
            Value::Int(i) => *i != 0,
            Value::Float(f) => *f != 0.0,
            Value::Str(s) => php::truthy(s),
            Value::Array(items) => !items.is_empty(),
            Value::Object(_) => true,
        }
    }

    /// `(int) $value`.
    pub fn int(&self) -> i64 {
        match self {
            Value::Null => 0,
            Value::Bool(b) => i64::from(*b),
            Value::Int(i) => *i,
            Value::Float(f) => php::float_int(*f),
            Value::Str(s) => php::int(s),
            Value::Array(items) => i64::from(!items.is_empty()),
            Value::Object(_) => 1,
        }
    }

    /// `wp_slash_strings_only()`: `addslashes()` on every string inside.
    pub fn slashed(&self) -> Value {
        match self {
            Value::Str(s) => Value::Str(php::addslashes(s)),
            Value::Array(items) => Value::Array(
                items
                    .iter()
                    .map(|(k, v)| (k.clone(), v.slashed()))
                    .collect(),
            ),
            Value::Object(props) => Value::Object(
                props
                    .iter()
                    .map(|(k, v)| (k.clone(), v.slashed()))
                    .collect(),
            ),
            other => other.clone(),
        }
    }

    /// `serialize()`.
    pub fn serialize(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Value::Null => out.push_str("N;"),
            Value::Bool(b) => out.push_str(if *b { "b:1;" } else { "b:0;" }),
            Value::Int(i) => out.push_str(&format!("i:{i};")),
            Value::Float(f) => out.push_str(&format!("d:{};", float(*f))),
            Value::Str(s) => out.push_str(&format!("s:{}:\"{s}\";", s.len())),
            Value::Array(items) => {
                out.push_str(&format!("a:{}:{{", items.len()));
                for (key, value) in items {
                    match key {
                        Key::Int(i) => Value::Int(*i).write(out),
                        Key::Str(s) => Value::Str(s.clone()).write(out),
                    }
                    value.write(out);
                }
                out.push('}');
            }
            Value::Object(props) => {
                out.push_str(&format!("O:8:\"stdClass\":{}:{{", props.len()));
                for (name, value) in props {
                    Value::Str(name.clone()).write(out);
                    value.write(out);
                }
                out.push('}');
            }
        }
    }
}

/// A float as `serialize()` writes it (`serialize_precision` -1).
fn float(f: f64) -> String {
    if f.is_nan() {
        return "NAN".to_string();
    }
    if f.is_infinite() {
        return if f.is_sign_negative() { "-INF" } else { "INF" }.to_string();
    }
    let sign = if f.is_sign_negative() { "-" } else { "" };
    if f == 0.0 {
        return format!("{sign}0");
    }
    // Shortest round trip digits and their exponent, as zend_dtoa's mode 0.
    let shortest = format!("{:e}", f.abs());
    let (mantissa, exponent) = shortest.split_once('e').unwrap_or((&shortest, "0"));
    let digits: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    let point = exponent.parse::<i32>().unwrap_or_default() + 1;
    let count = digits.len() as i32;
    if !(-3..=17).contains(&point) {
        let (first, rest) = digits.split_at(1);
        let rest = if rest.is_empty() { "0" } else { rest };
        let exp = point - 1;
        format!("{sign}{first}.{rest}E{exp:+}")
    } else if point <= 0 {
        format!(
            "{sign}0.{}{digits}",
            "0".repeat(point.unsigned_abs() as usize)
        )
    } else if point >= count {
        format!("{sign}{digits}{}", "0".repeat((point - count) as usize))
    } else {
        let (whole, fraction) = digits.split_at(point as usize);
        format!("{sign}{whole}.{fraction}")
    }
}

/// `is_serialized( $data )`, strict.
pub fn is_serialized(data: &str) -> bool {
    let data = php::trim(data);
    if data == "N;" {
        return true;
    }
    let bytes = data.as_bytes();
    if bytes.len() < 4 || bytes.get(1) != Some(&b':') {
        return false;
    }
    if !matches!(bytes.last(), Some(b';' | b'}')) {
        return false;
    }
    let digits_then = |rest: &[u8], end: u8| {
        let n = rest.iter().take_while(|b| b.is_ascii_digit()).count();
        n > 0 && rest.get(n) == Some(&end)
    };
    let rest = bytes.get(2..).unwrap_or_default();
    match bytes.first() {
        Some(b's') if bytes.get(bytes.len() - 2) != Some(&b'"') => false,
        Some(b's' | b'a' | b'O' | b'E') => digits_then(rest, b':'),
        // At least four bytes: a field of one or more before the `;`.
        Some(b'b' | b'i' | b'd') => rest.split_last().is_some_and(|(last, field)| {
            *last == b';'
                && field
                    .iter()
                    .all(|b| b.is_ascii_digit() || b".E+-".contains(b))
        }),
        _ => false,
    }
}

/// The importer's `maybe_unserialize()`: objects read as `stdClass`,
/// `false` when PHP cannot read it, anything else the string it is.
pub fn maybe_unserialize(data: &str) -> Result<Value, Unsupported> {
    if !is_serialized(data) {
        return Ok(Value::Str(data.to_string()));
    }
    // The class rewrite keeps the first token and the last two bytes,
    // so the data stays serialized for core's `maybe_unserialize()`.
    let data = as_std_class(data);
    let mut reader = Reader {
        bytes: php::trim(&data).as_bytes(),
        at: 0,
        depth: 0,
    };
    match reader.value() {
        Ok(value) => Ok(value),
        Err(Fail::Invalid) => Ok(Value::Bool(false)),
        Err(Fail::Unsupported) => Err(Unsupported),
    }
}

/// `preg_replace( '/O:\d+:"[^"]+":/', 'O:8:"stdClass":', $data )`.
fn as_std_class(data: &str) -> String {
    let bytes = data.as_bytes();
    let mut out = String::with_capacity(data.len());
    let mut copied = 0;
    let mut at = 0;
    while let Some(found) = data.get(at..).and_then(|rest| rest.find("O:")) {
        let start = at + found;
        let after = bytes.get(start + 2..).unwrap_or_default();
        let digits = after.iter().take_while(|b| b.is_ascii_digit()).count();
        let name = after
            .get(digits..)
            .filter(|r| digits > 0 && r.starts_with(b":\""));
        let end = name.and_then(|r| {
            let name = r.get(2..).unwrap_or_default();
            let len = name.iter().take_while(|&&b| b != b'"').count();
            (len > 0 && name.get(len..len + 2) == Some(b"\":")).then_some(len)
        });
        match end {
            Some(len) => {
                let stop = start + 2 + digits + 2 + len + 2;
                out.push_str(data.get(copied..start).unwrap_or_default());
                out.push_str("O:8:\"stdClass\":");
                copied = stop;
                at = stop;
            }
            None => at = start + 1,
        }
    }
    out.push_str(data.get(copied..).unwrap_or_default());
    out
}

enum Fail {
    Invalid,
    Unsupported,
}

/// PHP's `unserialize()` over a trimmed string; data after the value is
/// ignored, as PHP 8.3 and later do with a warning.
struct Reader<'a> {
    bytes: &'a [u8],
    at: usize,
    depth: usize,
}

impl Reader<'_> {
    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.at).copied()
    }

    fn expect(&mut self, text: &[u8]) -> Result<(), Fail> {
        if self.bytes.get(self.at..self.at + text.len()) == Some(text) {
            self.at += text.len();
            Ok(())
        } else {
            Err(Fail::Invalid)
        }
    }

    /// The bytes up to `end`, which is consumed.
    fn until(&mut self, end: u8) -> Result<&str, Fail> {
        let rest = self.bytes.get(self.at..).unwrap_or_default();
        let len = rest.iter().position(|&b| b == end).ok_or(Fail::Invalid)?;
        self.at += len + 1;
        rest.get(..len)
            .and_then(|field| core::str::from_utf8(field).ok())
            .ok_or(Fail::Invalid)
    }

    fn count(&mut self, end: u8) -> Result<usize, Fail> {
        let field = self.until(end)?;
        if !field.bytes().all(|b| b.is_ascii_digit()) {
            return Err(Fail::Invalid);
        }
        field.parse().map_err(|_| Fail::Invalid)
    }

    fn value(&mut self) -> Result<Value, Fail> {
        let token = self.peek().ok_or(Fail::Invalid)?;
        if token == b'N' {
            self.expect(b"N;")?;
            return Ok(Value::Null);
        }
        if self.bytes.get(self.at + 1) != Some(&b':') {
            return Err(Fail::Invalid);
        }
        match token {
            b'b' => {
                self.at += 2;
                let field = self.until(b';')?;
                match field {
                    "0" => Ok(Value::Bool(false)),
                    "1" => Ok(Value::Bool(true)),
                    _ => Err(Fail::Invalid),
                }
            }
            b'i' => {
                self.at += 2;
                self.int().map(Value::Int)
            }
            b'd' => {
                self.at += 2;
                let field = self.until(b';')?;
                double(field).map(Value::Float).ok_or(Fail::Invalid)
            }
            b's' => {
                self.at += 2;
                self.string().map(Value::Str)
            }
            b'a' => {
                self.at += 2;
                let len = self.count(b':')?;
                self.nested(|reader| {
                    let mut items: Vec<(Key, Value)> = Vec::new();
                    for _ in 0..len {
                        let key = reader.key()?;
                        let value = reader.value()?;
                        match items.iter_mut().find(|(k, _)| *k == key) {
                            Some(slot) => slot.1 = value,
                            None => items.push((key, value)),
                        }
                    }
                    Ok(Value::Array(items))
                })
            }
            b'O' => {
                self.at += 2;
                let len = self.count(b':')?;
                self.expect(b"\"")?;
                let name_end = self.at + len;
                let name = self.bytes.get(self.at..name_end).ok_or(Fail::Invalid)?;
                // Every object's class was rewritten; any other name is not valid.
                if !name.eq_ignore_ascii_case(b"stdClass") {
                    return Err(Fail::Invalid);
                }
                self.at = name_end;
                self.expect(b"\":")?;
                let props = self.count(b':')?;
                self.nested(|reader| {
                    let mut items: Vec<(String, Value)> = Vec::new();
                    for _ in 0..props {
                        let name = match reader.key()? {
                            Key::Int(i) => i.to_string(),
                            Key::Str(s) => s,
                        };
                        let value = reader.value()?;
                        match items.iter_mut().find(|(k, _)| *k == name) {
                            Some(slot) => slot.1 = value,
                            None => items.push((name, value)),
                        }
                    }
                    Ok(Value::Object(items))
                })
            }
            b'r' | b'R' | b'C' | b'E' | b'S' => Err(Fail::Unsupported),
            _ => Err(Fail::Invalid),
        }
    }

    /// `{` the members `}` one level deeper.
    fn nested<T>(&mut self, members: impl FnOnce(&mut Self) -> Result<T, Fail>) -> Result<T, Fail> {
        if self.depth >= MAX_DEPTH {
            return Err(Fail::Unsupported);
        }
        self.expect(b"{")?;
        self.depth += 1;
        let value = members(self)?;
        self.depth -= 1;
        self.expect(b"}")?;
        Ok(value)
    }

    fn string(&mut self) -> Result<String, Fail> {
        let len = self.count(b':')?;
        self.expect(b"\"")?;
        let end = self.at.checked_add(len).ok_or(Fail::Invalid)?;
        let text = self.bytes.get(self.at..end).ok_or(Fail::Invalid)?;
        let text = core::str::from_utf8(text)
            .map_err(|_| Fail::Invalid)?
            .to_string();
        self.at = end;
        self.expect(b"\";")?;
        Ok(text)
    }

    /// An `i:` field after its `i:`.
    fn int(&mut self) -> Result<i64, Fail> {
        let field = self.until(b';')?;
        let digits = field.strip_prefix(['+', '-']).unwrap_or(field);
        if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
            return Err(Fail::Invalid);
        }
        Ok(php::int(field))
    }

    fn key(&mut self) -> Result<Key, Fail> {
        let token = self.peek();
        if self.bytes.get(self.at + 1) != Some(&b':') {
            return Err(Fail::Invalid);
        }
        self.at += 2;
        match token {
            Some(b'i') => self.int().map(Key::Int),
            Some(b's') => self
                .string()
                .map(|s| php::int_key(&s).map_or(Key::Str(s), Key::Int)),
            Some(b'S') => Err(Fail::Unsupported),
            _ => Err(Fail::Invalid),
        }
    }
}

/// A `d:` field: PHP's `iv`, `nv` and `nvexp` forms, `NAN`, `INF` and `-INF`;
/// over these bytes Rust's parse accepts what PHP's grammar does.
fn double(field: &str) -> Option<f64> {
    match field {
        "NAN" => Some(f64::NAN),
        "INF" => Some(f64::INFINITY),
        "-INF" => Some(f64::NEG_INFINITY),
        _ if field
            .bytes()
            .all(|b| b.is_ascii_digit() || b"+-.eE".contains(&b)) =>
        {
            field.parse().ok()
        }
        _ => None,
    }
}

#[cfg(test)]
mod tests;
