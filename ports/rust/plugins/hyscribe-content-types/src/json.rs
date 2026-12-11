// SPDX-License-Identifier: AGPL-3.0-or-later

//! A reader for the JSON the host gives a PHP array option as, and the
//! writer of PHP's `json_encode()` for what the port registers and exports.

use alloc::string::String;
use alloc::vec::Vec;
use core::fmt::Write;
use core::str::Chars;

/// How deep arrays may nest.
const DEPTH: usize = 32;

/// A PHP value, an array as a list or an ordered map.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// `null`.
    Null,
    /// `true` or `false`.
    Bool(bool),
    /// A number without fraction or exponent.
    Int(i64),
    /// Any other number.
    Float(f64),
    /// A string.
    Str(String),
    /// An array with the keys 0, 1, 2 and so on.
    List(Vec<Json>),
    /// An array with other keys, in order.
    Map(Vec<(String, Json)>),
}

/// The value of a key that is not there.
pub static NULL: Json = Json::Null;

impl Json {
    /// A string value.
    pub fn text(text: &str) -> Json {
        Json::Str(text.into())
    }

    /// The value of `key` in an object; `Null` for none, as PHP reads a missing key.
    pub fn get(&self, key: &str) -> &Json {
        match self {
            Json::Map(entries) => entries
                .iter()
                .find(|(k, _)| k == key)
                .map_or(&NULL, |(_, v)| v),
            _ => &NULL,
        }
    }

    /// The entries of an array as `foreach` visits them: a list's keys are its places.
    pub fn entries(&self) -> Vec<(String, &Json)> {
        match self {
            Json::List(items) => items
                .iter()
                .enumerate()
                .map(|(n, v)| (alloc::format!("{n}"), v))
                .collect(),
            Json::Map(entries) => entries.iter().map(|(k, v)| (k.clone(), v)).collect(),
            _ => Vec::new(),
        }
    }

    /// The values of an array, as PHP's `array_values()` gives them.
    pub fn values(&self) -> Vec<&Json> {
        self.entries().into_iter().map(|(_, v)| v).collect()
    }

    /// Whether the value is an array.
    pub fn is_array(&self) -> bool {
        matches!(self, Json::List(_) | Json::Map(_))
    }

    /// Sets `key` of an object, in its place when it is there, at the end otherwise.
    pub fn set(entries: &mut Vec<(String, Json)>, key: &str, value: Json) {
        match entries.iter_mut().find(|(k, _)| k == key) {
            Some((_, old)) => *old = value,
            None => entries.push((key.into(), value)),
        }
    }

    /// An array as a map, a list's keys being its places.
    pub fn into_map(self) -> Vec<(String, Json)> {
        match self {
            Json::Map(entries) => entries,
            Json::List(items) => items
                .into_iter()
                .enumerate()
                .map(|(n, v)| (alloc::format!("{n}"), v))
                .collect(),
            _ => Vec::new(),
        }
    }
}

/// Reads one JSON value, and nothing after it.
pub fn parse(text: &str) -> Option<Json> {
    let mut reader = Reader { text, at: 0 };
    let value = reader.value(0)?;
    reader.skip();
    (reader.at == text.len()).then_some(value)
}

struct Reader<'a> {
    text: &'a str,
    at: usize,
}

/// Four hex digits, as `\u` takes them.
fn hex4(chars: &mut Chars<'_>) -> Option<u32> {
    (0..4).try_fold(0, |n, _| Some(n * 16 + chars.next()?.to_digit(16)?))
}

/// The character an escape stands for, after its backslash.
fn escape(chars: &mut Chars<'_>) -> Option<char> {
    Some(match chars.next()? {
        '"' => '"',
        '\\' => '\\',
        '/' => '/',
        'b' => '\u{8}',
        'f' => '\u{c}',
        'n' => '\n',
        'r' => '\r',
        't' => '\t',
        'u' => {
            let high = hex4(chars)?;
            if (0xd800..0xdc00).contains(&high) {
                if !(chars.next() == Some('\\') && chars.next() == Some('u')) {
                    return None;
                }
                let low = hex4(chars)?;
                if !(0xdc00..0xe000).contains(&low) {
                    return None;
                }
                char::from_u32(0x10000 + ((high - 0xd800) << 10) + (low - 0xdc00))
                    .unwrap_or(char::REPLACEMENT_CHARACTER)
            } else {
                char::from_u32(high)?
            }
        }
        _ => return None,
    })
}

impl Reader<'_> {
    fn peek(&self) -> Option<u8> {
        self.text.as_bytes().get(self.at).copied()
    }

    fn run(&self, accept: fn(&u8) -> bool) -> usize {
        let rest = self.text.as_bytes().get(self.at..).unwrap_or_default();
        rest.iter().take_while(|byte| accept(byte)).count()
    }

    fn skip(&mut self) {
        self.at += self.run(|byte| matches!(byte, b' ' | b'\t' | b'\n' | b'\r'));
    }

    fn eat(&mut self, byte: u8) -> bool {
        let found = self.peek() == Some(byte);
        if found {
            self.at = self.at.saturating_add(1);
        }
        found
    }

    fn word(&mut self, word: &str, value: Json) -> Option<Json> {
        let end = self.at.saturating_add(word.len());
        (self.text.as_bytes().get(self.at..end)? == word.as_bytes()).then(|| {
            self.at = end;
            value
        })
    }

    fn value(&mut self, depth: usize) -> Option<Json> {
        self.skip();
        match self.peek()? {
            b'n' => self.word("null", Json::Null),
            b't' => self.word("true", Json::Bool(true)),
            b'f' => self.word("false", Json::Bool(false)),
            b'"' => self.string().map(Json::Str),
            b'[' if depth < DEPTH => self.list(depth),
            b'{' if depth < DEPTH => self.map(depth),
            b'-' | b'0'..=b'9' => self.number(),
            _ => None,
        }
    }

    fn number(&mut self) -> Option<Json> {
        let start = self.at;
        self.at += self.run(|byte| matches!(byte, b'-' | b'+' | b'.' | b'e' | b'E' | b'0'..=b'9'));
        // Only ASCII bytes were passed, so both ends are character boundaries.
        let text = self.text.get(start..self.at).unwrap_or_default();
        match text.parse::<i64>() {
            Ok(n) => Some(Json::Int(n)),
            Err(_) => text.parse::<f64>().ok().map(Json::Float),
        }
    }

    fn string(&mut self) -> Option<String> {
        let mut chars = self.text.get(self.at + 1..).unwrap_or_default().chars();
        let mut out = String::new();
        while let Some(c) = chars.next() {
            match c {
                '"' => {
                    self.at = self.text.len() - chars.as_str().len();
                    return Some(out);
                }
                '\\' => out.push(escape(&mut chars)?),
                c => out.push(c),
            }
        }
        None
    }

    fn list(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut items = Vec::new();
        self.skip();
        if self.eat(b']') {
            return Some(Json::List(items));
        }
        loop {
            items.push(self.value(depth + 1)?);
            self.skip();
            if self.eat(b']') {
                return Some(Json::List(items));
            }
            if !self.eat(b',') {
                return None;
            }
        }
    }

    fn map(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut entries = Vec::new();
        self.skip();
        if self.eat(b'}') {
            return Some(Json::Map(entries));
        }
        loop {
            self.skip();
            if self.peek()? != b'"' {
                return None;
            }
            let key = self.string()?;
            self.skip();
            if !self.eat(b':') {
                return None;
            }
            // A key given twice keeps its first place and its last value, as in a PHP array.
            let value = self.value(depth + 1)?;
            Json::set(&mut entries, &key, value);
            self.skip();
            if self.eat(b'}') {
                return Some(Json::Map(entries));
            }
            if !self.eat(b',') {
                return None;
            }
        }
    }
}

/// `json_encode()`'s flags the port needs.
#[derive(Clone, Copy)]
pub struct Flags {
    /// `JSON_UNESCAPED_SLASHES`.
    pub plain_slashes: bool,
    /// `JSON_UNESCAPED_UNICODE`.
    pub plain_unicode: bool,
}

/// `wp_json_encode( $data )`: the export's text.
pub const EXPORT: Flags = Flags {
    plain_slashes: false,
    plain_unicode: false,
};

/// The arguments of a registration, as the host reads them.
pub const ARGUMENTS: Flags = Flags {
    plain_slashes: true,
    plain_unicode: true,
};

/// `json_encode( $value, $flags )`; `None` for a float, which PHP prints by its own rules.
pub fn encode(value: &Json, flags: Flags) -> Option<String> {
    let mut out = String::new();
    write_value(&mut out, value, flags)?;
    Some(out)
}

fn write_value(out: &mut String, value: &Json, flags: Flags) -> Option<()> {
    match value {
        Json::Null => out.push_str("null"),
        Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
        Json::Int(n) => {
            let _ = write!(out, "{n}");
        }
        Json::Float(_) => return None,
        Json::Str(text) => write_string(out, text, flags),
        Json::List(items) => {
            out.push('[');
            for (n, item) in items.iter().enumerate() {
                if n > 0 {
                    out.push(',');
                }
                write_value(out, item, flags)?;
            }
            out.push(']');
        }
        Json::Map(entries) => {
            // An array whose keys run 0, 1, 2 is a list to PHP, an empty one too.
            let sequential = entries
                .iter()
                .enumerate()
                .all(|(n, (key, _))| *key == alloc::format!("{n}"));
            if sequential {
                let items: Vec<Json> = entries.iter().map(|(_, v)| v.clone()).collect();
                return write_value(out, &Json::List(items), flags);
            }
            out.push('{');
            for (n, (key, item)) in entries.iter().enumerate() {
                if n > 0 {
                    out.push(',');
                }
                write_string(out, key, flags);
                out.push(':');
                write_value(out, item, flags)?;
            }
            out.push('}');
        }
    }
    Some(())
}

fn write_string(out: &mut String, text: &str, flags: Flags) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' if !flags.plain_slashes => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if u32::from(c) < 0x20 => {
                let _ = write!(out, "\\u{:04x}", u32::from(c));
            }
            c if c.is_ascii() => out.push(c),
            // The line separators stay escaped, as PHP keeps them.
            '\u{2028}' | '\u{2029}' => {
                let _ = write!(out, "\\u{:04x}", u32::from(c));
            }
            c if flags.plain_unicode => out.push(c),
            c => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    let _ = write!(out, "\\u{unit:04x}");
                }
            }
        }
    }
    out.push('"');
}
