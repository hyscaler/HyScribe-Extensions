// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP arrays as the host hands them over and as `wp_json_encode()` writes
//! them: JSON read with its keys in order, and written the way PHP writes an
//! array (an empty one as `[]`, one keyed `0`, `1`, ... as a list).

use alloc::string::{String, ToString};
use alloc::vec::Vec;

/// A PHP value.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// `null`.
    Null,
    /// `true` or `false`.
    Bool(bool),
    /// A number, as written.
    Num(String),
    /// A string.
    Str(String),
    /// A list.
    List(Vec<Json>),
    /// An array or object with its keys, in order.
    Map(Vec<(String, Json)>),
}

/// Nesting deeper than this is not read.
const DEPTH: usize = 64;

impl Json {
    /// The value under `key` of a map.
    pub fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Map(entries) => entries.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// The value under each key of `path` in turn.
    pub fn at(&self, path: &[&str]) -> Option<&Json> {
        path.iter().try_fold(self, |value, key| value.get(key))
    }

    /// The text of a string; none for anything else.
    pub fn str(&self) -> Option<&str> {
        match self {
            Json::Str(text) => Some(text),
            _ => None,
        }
    }

    /// `isset( $value )`: present and not `null`.
    pub fn is_set(&self) -> bool {
        !matches!(self, Json::Null)
    }

    /// Whether the value is a PHP array.
    pub fn is_array(&self) -> bool {
        matches!(self, Json::List(_) | Json::Map(_))
    }

    /// A PHP array's entries with their keys: a list's are `0`, `1`, ....
    pub fn entries(&self) -> Vec<(String, &Json)> {
        match self {
            Json::List(items) => items
                .iter()
                .enumerate()
                .map(|(at, item)| (at.to_string(), item))
                .collect(),
            Json::Map(entries) => entries.iter().map(|(k, v)| (k.clone(), v)).collect(),
            _ => Vec::new(),
        }
    }

    /// `(string) $value` for a scalar: PHP's string conversion.
    pub fn scalar_text(&self) -> Option<String> {
        match self {
            Json::Null | Json::Bool(false) => Some(String::new()),
            Json::Bool(true) => Some(String::from("1")),
            Json::Num(n) | Json::Str(n) => Some(n.clone()),
            Json::List(_) | Json::Map(_) => None,
        }
    }

    /// The value as `wp_json_encode()` writes it: `hex_tag` is
    /// `JSON_HEX_TAG` and `plain_slashes` `JSON_UNESCAPED_SLASHES`.
    pub fn encode(&self, hex_tag: bool, plain_slashes: bool) -> String {
        let mut out = String::new();
        self.write(&mut out, hex_tag, plain_slashes);
        out
    }

    fn write(&self, out: &mut String, hex_tag: bool, plain_slashes: bool) {
        match self {
            Json::Null => out.push_str("null"),
            Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Json::Num(n) => out.push_str(&number(n)),
            Json::Str(text) => string(out, text, hex_tag, plain_slashes),
            Json::List(items) => {
                out.push('[');
                for (at, item) in items.iter().enumerate() {
                    if at > 0 {
                        out.push(',');
                    }
                    item.write(out, hex_tag, plain_slashes);
                }
                out.push(']');
            }
            Json::Map(entries) => {
                let sequential = entries
                    .iter()
                    .enumerate()
                    .all(|(at, (key, _))| *key == at.to_string());
                if sequential {
                    let items = entries.iter().map(|(_, v)| v.clone()).collect();
                    return Json::List(items).write(out, hex_tag, plain_slashes);
                }
                out.push('{');
                for (at, (key, value)) in entries.iter().enumerate() {
                    if at > 0 {
                        out.push(',');
                    }
                    string(out, key, hex_tag, plain_slashes);
                    out.push(':');
                    value.write(out, hex_tag, plain_slashes);
                }
                out.push('}');
            }
        }
    }
}

/// A number as PHP prints the float or integer it decoded to: a float
/// keeps `.0`, and is written as `1.0e+20` from 1e15 and below 1e-4.
fn number(text: &str) -> String {
    if text.bytes().all(|b| b.is_ascii_digit() || b == b'-') {
        return String::from(text);
    }
    let value = text.parse::<f64>().unwrap_or(0.0);
    if !value.is_finite() {
        return String::from("0");
    }
    if value != 0.0 && !(1e-4..1e15).contains(&value.abs()) {
        let scientific = alloc::format!("{value:e}");
        let (mantissa, exponent) = scientific.split_once('e').unwrap_or_default();
        let mantissa = if mantissa.contains('.') {
            String::from(mantissa)
        } else {
            alloc::format!("{mantissa}.0")
        };
        let sign = if exponent.starts_with('-') { "" } else { "+" };
        return alloc::format!("{mantissa}e{sign}{exponent}");
    }
    if value % 1.0 == 0.0 {
        alloc::format!("{value:.1}")
    } else {
        alloc::format!("{value}")
    }
}

/// `json_encode()` of a string.
fn string(out: &mut String, text: &str, hex_tag: bool, plain_slashes: bool) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' if !plain_slashes => out.push_str("\\/"),
            '<' if hex_tag => out.push_str("\\u003C"),
            '>' if hex_tag => out.push_str("\\u003E"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if (c as u32) < 0x20 || (c as u32) >= 0x80 => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    out.push_str(&alloc::format!("\\u{unit:04x}"));
                }
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

/// Reads `text` as JSON; `None` for anything else.
pub fn parse(text: &str) -> Option<Json> {
    let mut reader = Reader {
        bytes: text.as_bytes(),
        at: 0,
    };
    let value = reader.value(0)?;
    reader.skip();
    (reader.at == reader.bytes.len()).then_some(value)
}

struct Reader<'a> {
    bytes: &'a [u8],
    at: usize,
}

impl Reader<'_> {
    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.at).copied()
    }

    fn skip(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.at += 1;
        }
    }

    fn eat(&mut self, word: &str) -> bool {
        let found = self
            .bytes
            .get(self.at..)
            .is_some_and(|rest| rest.starts_with(word.as_bytes()));
        if found {
            self.at += word.len();
        }
        found
    }

    fn value(&mut self, depth: usize) -> Option<Json> {
        if depth > DEPTH {
            return None;
        }
        self.skip();
        match self.peek()? {
            b'{' => self.map(depth),
            b'[' => self.list(depth),
            b'"' => self.string().map(Json::Str),
            b't' => self.eat("true").then_some(Json::Bool(true)),
            b'f' => self.eat("false").then_some(Json::Bool(false)),
            b'n' => self.eat("null").then_some(Json::Null),
            _ => self.number(),
        }
    }

    fn number(&mut self) -> Option<Json> {
        let start = self.at;
        while matches!(
            self.peek(),
            Some(b'0'..=b'9' | b'-' | b'+' | b'.' | b'e' | b'E')
        ) {
            self.at += 1;
        }
        let text = core::str::from_utf8(self.bytes.get(start..self.at).unwrap_or_default())
            .unwrap_or_default();
        text.parse::<f64>().ok()?;
        Some(Json::Num(String::from(text)))
    }

    fn list(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut items = Vec::new();
        self.skip();
        if self.peek() == Some(b']') {
            self.at += 1;
            return Some(Json::List(items));
        }
        loop {
            items.push(self.value(depth + 1)?);
            self.skip();
            match self.peek()? {
                b',' => self.at += 1,
                b']' => {
                    self.at += 1;
                    return Some(Json::List(items));
                }
                _ => return None,
            }
        }
    }

    fn map(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut entries: Vec<(String, Json)> = Vec::new();
        self.skip();
        if self.peek() == Some(b'}') {
            self.at += 1;
            return Some(Json::Map(entries));
        }
        loop {
            self.skip();
            let key = self.string()?;
            self.skip();
            if self.peek()? != b':' {
                return None;
            }
            self.at += 1;
            let value = self.value(depth + 1)?;
            // A repeated key keeps its first place and the last value, as PHP's arrays do.
            match entries.iter_mut().find(|(k, _)| *k == key) {
                Some(entry) => entry.1 = value,
                None => entries.push((key, value)),
            }
            self.skip();
            match self.peek()? {
                b',' => self.at += 1,
                b'}' => {
                    self.at += 1;
                    return Some(Json::Map(entries));
                }
                _ => return None,
            }
        }
    }

    fn string(&mut self) -> Option<String> {
        if self.peek()? != b'"' {
            return None;
        }
        self.at += 1;
        let mut out: Vec<u8> = Vec::new();
        loop {
            let byte = self.peek()?;
            self.at += 1;
            match byte {
                b'"' => return String::from_utf8(out).ok(),
                b'\\' => {
                    let escape = self.peek()?;
                    self.at += 1;
                    let mut buffer = [0u8; 4];
                    let plain: &[u8] = match escape {
                        b'"' => b"\"",
                        b'\\' => b"\\",
                        b'/' => b"/",
                        b'b' => b"\x08",
                        b'f' => b"\x0c",
                        b'n' => b"\n",
                        b'r' => b"\r",
                        b't' => b"\t",
                        b'u' => core::char::from_u32(self.unicode()?)
                            .unwrap_or('\u{fffd}')
                            .encode_utf8(&mut buffer)
                            .as_bytes(),
                        _ => return None,
                    };
                    out.extend_from_slice(plain);
                }
                0x00..=0x1f => return None,
                other => out.push(other),
            }
        }
    }

    /// The code point of a `\u` escape, pairing a surrogate with its mate.
    fn unicode(&mut self) -> Option<u32> {
        let first = self.hex4()?;
        match first {
            0xd800..=0xdbff => {
                if !self.eat("\\u") {
                    return None;
                }
                let second = self.hex4()?;
                (0xdc00..=0xdfff)
                    .contains(&second)
                    .then(|| 0x10000 + ((first - 0xd800) << 10) + (second - 0xdc00))
            }
            0xdc00..=0xdfff => None,
            other => Some(other),
        }
    }

    fn hex4(&mut self) -> Option<u32> {
        let digits = self.bytes.get(self.at..self.at + 4)?;
        let text = core::str::from_utf8(digits).ok()?;
        if !text.bytes().all(|b| b.is_ascii_hexdigit()) {
            return None;
        }
        self.at += 4;
        u32::from_str_radix(text, 16).ok()
    }
}

#[cfg(test)]
mod tests;
