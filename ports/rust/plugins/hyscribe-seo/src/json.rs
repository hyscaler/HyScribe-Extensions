// SPDX-License-Identifier: AGPL-3.0-or-later

//! The schema graph as `WPSEO_Utils::format_json_encode()` writes it:
//! `wp_json_encode( $data, JSON_UNESCAPED_UNICODE )`, so `/` is escaped
//! and `</script>` cannot close the script it is printed in; and [`parse`]
//! for the arrays the host sends as JSON (`wp_robots`, Yoast's options).

use alloc::string::String;
use alloc::vec::Vec;
use core::fmt::Write;

/// A PHP value of the graph.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// A string.
    Str(String),
    /// An integer.
    Int(u64),
    /// A boolean.
    Bool(bool),
    /// A list.
    List(Vec<Json>),
    /// An array with keys, in their order.
    Map(Vec<(&'static str, Json)>),
    /// A list `array_filter()` left gaps in, which PHP encodes as an object.
    Indexed(Vec<(usize, Json)>),
}

impl From<&str> for Json {
    fn from(text: &str) -> Json {
        Json::Str(String::from(text))
    }
}

impl From<String> for Json {
    fn from(text: String) -> Json {
        Json::Str(text)
    }
}

/// A map of one `@id`.
pub fn id(id: impl Into<Json>) -> Json {
    Json::Map(alloc::vec![("@id", id.into())])
}

fn string(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if u32::from(c) < 0x20 || c == '\u{2028}' || c == '\u{2029}' => {
                let _ = write!(out, "\\u{:04x}", u32::from(c));
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

impl Json {
    /// The value encoded.
    pub fn encode(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Json::Str(text) => string(text, out),
            Json::Int(n) => {
                let _ = write!(out, "{n}");
            }
            Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Json::List(items) => joined("[]", items.iter(), out, |item, out| item.write(out)),
            Json::Map(entries) => object(entries.iter().map(|(k, v)| (String::from(*k), v)), out),
            Json::Indexed(entries) => {
                object(entries.iter().map(|(k, v)| (alloc::format!("{k}"), v)), out)
            }
        }
    }
}

/// `items` written by `each` between the two brackets of `ends`, with commas.
fn joined<T>(
    ends: &str,
    items: impl Iterator<Item = T>,
    out: &mut String,
    mut each: impl FnMut(T, &mut String),
) {
    let (open, close) = ends.split_at(1);
    out.push_str(open);
    for (n, item) in items.enumerate() {
        if n > 0 {
            out.push(',');
        }
        each(item, out);
    }
    out.push_str(close);
}

fn object<'a>(entries: impl Iterator<Item = (String, &'a Json)>, out: &mut String) {
    joined("{}", entries, out, |(key, value), out| {
        string(&key, out);
        out.push(':');
        value.write(out);
    });
}

/// A JSON value as [`parse`] reads it, numbers kept as written.
#[derive(Clone, Debug, PartialEq)]
pub enum Parsed {
    /// `null`.
    Null,
    /// `true` or `false`.
    Bool(bool),
    /// A number.
    Number(String),
    /// A string.
    Str(String),
    /// A list.
    List(Vec<Parsed>),
    /// An object, its keys in their order.
    Map(Vec<(String, Parsed)>),
}

impl Parsed {
    /// PHP's `empty()` of the value `json_decode()` gives.
    pub fn is_empty(&self) -> bool {
        match self {
            Parsed::Null => true,
            Parsed::Bool(on) => !on,
            Parsed::Number(n) => n.parse::<f64>().is_ok_and(|n| n == 0.0),
            Parsed::Str(text) => text.is_empty() || text == "0",
            Parsed::List(items) => items.is_empty(),
            Parsed::Map(entries) => entries.is_empty(),
        }
    }

    /// An object's value at `key`, the last one when the key repeats.
    pub fn get(&self, key: &str) -> Option<&Parsed> {
        match self {
            Parsed::Map(entries) => entries.iter().rev().find(|(k, _)| k == key).map(|e| &e.1),
            _ => None,
        }
    }

    /// An object's entries; none for any other value.
    pub fn entries(self) -> Vec<(String, Parsed)> {
        match self {
            Parsed::Map(entries) => entries,
            _ => Vec::new(),
        }
    }

    /// Sets an object's `key` in its place, or last when it has none;
    /// a value that is not an object is left as it is.
    pub fn set(&mut self, key: &str, value: Parsed) {
        let Parsed::Map(entries) = self else {
            return;
        };
        match entries.iter_mut().find(|(k, _)| k == key) {
            Some(entry) => entry.1 = value,
            None => entries.push((String::from(key), value)),
        }
    }

    /// The value as JSON again, its numbers as they were read.
    pub fn encode(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Parsed::Null => out.push_str("null"),
            Parsed::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Parsed::Number(n) => out.push_str(n),
            Parsed::Str(text) => string(text, out),
            Parsed::List(items) => joined("[]", items.iter(), out, |item, out| item.write(out)),
            Parsed::Map(entries) => joined("{}", entries.iter(), out, |(key, value), out| {
                string(key, out);
                out.push(':');
                value.write(out);
            }),
        }
    }
}

/// Lists and objects nest at most this deep.
const DEPTH: usize = 64;

/// `text` as one JSON value, none when it is not one.
pub fn parse(text: &str) -> Option<Parsed> {
    let mut reader = Reader { text, at: 0 };
    let value = reader.value(0)?;
    reader.space();
    (reader.at == text.len()).then_some(value)
}

struct Reader<'a> {
    text: &'a str,
    at: usize,
}

impl Reader<'_> {
    fn peek(&self) -> Option<u8> {
        self.text.as_bytes().get(self.at).copied()
    }

    /// What is left to read.
    fn rest(&self) -> &str {
        self.text.get(self.at..).unwrap_or_default()
    }

    fn space(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.at += 1;
        }
    }

    /// Skips spaces, then `byte` if it is next.
    fn eat(&mut self, byte: u8) -> bool {
        self.space();
        let next = self.peek() == Some(byte);
        self.at += usize::from(next);
        next
    }

    fn word(&mut self, word: &str, value: Parsed) -> Option<Parsed> {
        let found = self.rest().starts_with(word);
        self.at += word.len();
        found.then_some(value)
    }

    fn value(&mut self, depth: usize) -> Option<Parsed> {
        if depth > DEPTH {
            return None;
        }
        self.space();
        match self.peek()? {
            b'{' => {
                self.at += 1;
                let mut entries = Vec::new();
                if self.eat(b'}') {
                    return Some(Parsed::Map(entries));
                }
                loop {
                    self.space();
                    let key = self.string()?;
                    if !self.eat(b':') {
                        return None;
                    }
                    entries.push((key, self.value(depth + 1)?));
                    if self.eat(b'}') {
                        return Some(Parsed::Map(entries));
                    }
                    if !self.eat(b',') {
                        return None;
                    }
                }
            }
            b'[' => {
                self.at += 1;
                let mut items = Vec::new();
                if self.eat(b']') {
                    return Some(Parsed::List(items));
                }
                loop {
                    items.push(self.value(depth + 1)?);
                    if self.eat(b']') {
                        return Some(Parsed::List(items));
                    }
                    if !self.eat(b',') {
                        return None;
                    }
                }
            }
            b'"' => self.string().map(Parsed::Str),
            b't' => self.word("true", Parsed::Bool(true)),
            b'f' => self.word("false", Parsed::Bool(false)),
            b'n' => self.word("null", Parsed::Null),
            _ => self.number().map(Parsed::Number),
        }
    }

    /// How many digits follow, skipped.
    fn digits(&mut self) -> usize {
        let start = self.at;
        while self.peek().is_some_and(|b| b.is_ascii_digit()) {
            self.at += 1;
        }
        self.at - start
    }

    /// `-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`.
    fn number(&mut self) -> Option<String> {
        let start = self.at;
        self.at += usize::from(self.peek() == Some(b'-'));
        match self.peek()? {
            b'0' => self.at += 1,
            b'1'..=b'9' => {
                self.digits();
            }
            _ => return None,
        }
        if self.peek() == Some(b'.') {
            self.at += 1;
            (self.digits() > 0).then_some(())?;
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.at += 1;
            self.at += usize::from(matches!(self.peek(), Some(b'+' | b'-')));
            (self.digits() > 0).then_some(())?;
        }
        self.text.get(start..self.at).map(String::from)
    }

    /// Four hex digits of a `\u` escape.
    fn unit(&mut self) -> Option<u32> {
        let hex = self.text.get(self.at..self.at + 4)?;
        if !hex.bytes().all(|b| b.is_ascii_hexdigit()) {
            return None;
        }
        self.at += 4;
        u32::from_str_radix(hex, 16).ok()
    }

    fn string(&mut self) -> Option<String> {
        if self.peek() != Some(b'"') {
            return None;
        }
        self.at += 1;
        let mut out = String::new();
        loop {
            let c = self.rest().chars().next()?;
            self.at += c.len_utf8();
            match c {
                '"' => return Some(out),
                '\\' => {
                    let escaped = self.peek()?;
                    self.at += 1;
                    out.push(match escaped {
                        b'"' => '"',
                        b'\\' => '\\',
                        b'/' => '/',
                        b'b' => '\u{8}',
                        b'f' => '\u{c}',
                        b'n' => '\n',
                        b'r' => '\r',
                        b't' => '\t',
                        b'u' => self.code_point()?,
                        _ => return None,
                    });
                }
                c if u32::from(c) < 0x20 => return None,
                c => out.push(c),
            }
        }
    }

    /// The character of a `\u` escape, a surrogate pair read whole.
    fn code_point(&mut self) -> Option<char> {
        let unit = self.unit()?;
        if !(0xD800..0xDC00).contains(&unit) {
            return char::from_u32(unit);
        }
        if !self.rest().starts_with("\\u") {
            return None;
        }
        self.at += 2;
        let low = self.unit()?;
        if !(0xDC00..0xE000).contains(&low) {
            return None;
        }
        char::from_u32(0x10000 + ((unit - 0xD800) << 10) + (low - 0xDC00))
    }
}

#[cfg(test)]
mod tests;
