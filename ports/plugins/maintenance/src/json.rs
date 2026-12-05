// SPDX-License-Identifier: AGPL-3.0-or-later

//! The option as the host hands it over: `wp_json_encode()`'s JSON, read
//! with its objects and arrays in order, and the PHP rules the plugin's
//! code applies to its values (`empty()`, string conversion).

use alloc::string::String;
use alloc::vec::Vec;

/// A PHP value of the option.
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

    /// PHP's `empty()`.
    pub fn is_empty(&self) -> bool {
        match self {
            Json::Null | Json::Bool(false) => true,
            Json::Bool(true) => false,
            Json::Num(n) => n.parse::<f64>().is_ok_and(|n| n == 0.0),
            Json::Str(text) => text.is_empty() || text == "0",
            Json::List(items) => items.is_empty(),
            Json::Map(entries) => entries.is_empty(),
        }
    }

    /// The value as PHP's string conversion gives it.
    pub fn text(&self) -> String {
        match self {
            Json::Null | Json::Bool(false) => String::new(),
            Json::Bool(true) => String::from("1"),
            Json::Num(n) | Json::Str(n) => n.clone(),
            Json::List(_) | Json::Map(_) => String::from("Array"),
        }
    }

    /// The values of a list or map.
    pub fn values(&self) -> Vec<&Json> {
        match self {
            Json::List(items) => items.iter().collect(),
            Json::Map(entries) => entries.iter().map(|(_, v)| v).collect(),
            _ => Vec::new(),
        }
    }

    /// PHP's `$value == '1'`.
    pub fn is_one(&self) -> bool {
        match self {
            Json::Bool(b) => *b,
            Json::Num(n) | Json::Str(n) => n.parse::<f64>().is_ok_and(|n| n == 1.0),
            _ => false,
        }
    }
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
