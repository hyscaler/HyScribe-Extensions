// SPDX-License-Identifier: AGPL-3.0-or-later

//! The schema graph as Rank Math writes it, `wp_json_encode( wp_kses_post_deep(
//! $json ), JSON_UNESCAPED_SLASHES )`, and [`parse`] for the arrays the host
//! sends as JSON (Rank Math's options).

use alloc::string::String;
use alloc::vec::Vec;
use core::fmt::Write;

/// A PHP value of the graph.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// A string.
    Str(String),
    /// A list.
    List(Vec<Json>),
    /// An array with keys, in their order.
    Map(Vec<(&'static str, Json)>),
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

/// `wp_kses_normalize_entities()` of a string without tags: an `&` that
/// starts no entity becomes `&amp;`.
fn normalize(text: &str, out: &mut String) {
    let bytes = text.as_bytes();
    for (at, c) in text.char_indices() {
        if c != '&' {
            out.push(c);
            continue;
        }
        let rest = bytes.get(at + 1..).unwrap_or_default();
        let named = rest
            .iter()
            .take_while(|b| b.is_ascii_alphanumeric())
            .count();
        let numeric = rest.first() == Some(&b'#');
        let digits = rest
            .iter()
            .skip(1)
            .take_while(|b| b.is_ascii_digit())
            .count();
        let end = if numeric { 1 + digits } else { named };
        let closed = end > 0 && rest.get(end) == Some(&b';') && (!numeric || digits > 0);
        out.push_str(if closed { "&" } else { "&amp;" });
    }
}

fn string(text: &str, out: &mut String) {
    let mut normalized = String::new();
    normalize(text, &mut normalized);
    out.push('"');
    for c in normalized.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            // PHP takes tags out before; this keeps any `</script` from closing the script.
            '<' => out.push_str("\\u003C"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if u32::from(c) < 0x20 || u32::from(c) > 0x7f => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    let _ = write!(out, "\\u{unit:04x}");
                }
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

/// `value` as JSON.
pub fn encode(value: &Json) -> String {
    let mut out = String::new();
    write_json(value, &mut out);
    out
}

fn write_json(value: &Json, out: &mut String) {
    match value {
        Json::Str(text) => string(text, out),
        Json::List(items) => {
            out.push('[');
            for (n, item) in items.iter().enumerate() {
                if n > 0 {
                    out.push(',');
                }
                write_json(item, out);
            }
            out.push(']');
        }
        Json::Map(entries) => {
            out.push('{');
            for (n, (key, item)) in entries.iter().enumerate() {
                if n > 0 {
                    out.push(',');
                }
                string(key, out);
                out.push(':');
                write_json(item, out);
            }
            out.push('}');
        }
    }
}

/// A value parsed from JSON.
#[derive(Clone, Debug, PartialEq)]
pub enum Parsed {
    /// `null`.
    Null,
    /// A boolean.
    Bool(bool),
    /// A number, as written.
    Number(String),
    /// A string.
    Str(String),
    /// A list.
    List(Vec<Parsed>),
    /// An object, in its order.
    Map(Vec<(String, Parsed)>),
}

impl Parsed {
    /// The value of `key` of an object.
    pub fn get(&self, key: &str) -> Option<&Parsed> {
        match self {
            Parsed::Map(entries) => entries.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// The text of a string, or the digits of a number.
    pub fn text(&self) -> Option<&str> {
        match self {
            Parsed::Str(text) | Parsed::Number(text) => Some(text),
            _ => None,
        }
    }

    /// PHP's `empty()`.
    pub fn is_empty(&self) -> bool {
        match self {
            Parsed::Null | Parsed::Bool(false) => true,
            Parsed::Number(n) => n == "0",
            Parsed::Str(text) => text.is_empty() || text == "0",
            Parsed::List(items) => items.is_empty(),
            Parsed::Map(entries) => entries.is_empty(),
            Parsed::Bool(true) => false,
        }
    }
}

struct Reader<'a> {
    text: &'a str,
    at: usize,
}

impl Reader<'_> {
    fn rest(&self) -> &str {
        self.text.get(self.at..).unwrap_or_default()
    }

    fn peek(&self) -> Option<u8> {
        self.text.as_bytes().get(self.at).copied()
    }

    fn skip(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.at = self.at.saturating_add(1);
        }
    }

    fn eat(&mut self, byte: u8) -> Option<()> {
        self.skip();
        (self.peek() == Some(byte)).then(|| self.at = self.at.saturating_add(1))
    }

    fn word(&mut self, word: &str, value: Parsed) -> Option<Parsed> {
        self.rest().starts_with(word).then(|| {
            self.at = self.at.saturating_add(word.len());
            value
        })
    }

    fn string(&mut self) -> Option<String> {
        self.eat(b'"')?;
        let mut out = String::new();
        loop {
            let c = self.rest().chars().next()?;
            self.at = self.at.saturating_add(c.len_utf8());
            match c {
                '"' => return Some(out),
                '\\' => {
                    let e = self.rest().chars().next()?;
                    self.at = self.at.saturating_add(e.len_utf8());
                    match e {
                        'n' => out.push('\n'),
                        't' => out.push('\t'),
                        'r' => out.push('\r'),
                        'b' => out.push('\u{8}'),
                        'f' => out.push('\u{c}'),
                        '/' | '\\' | '"' => out.push(e),
                        'u' => {
                            let hex = self.text.get(self.at..self.at + 4)?;
                            self.at = self.at.saturating_add(4);
                            let unit = u32::from_str_radix(hex, 16).ok()?;
                            out.push(char::from_u32(unit)?);
                        }
                        _ => return None,
                    }
                }
                c => out.push(c),
            }
        }
    }

    fn value(&mut self, depth: usize) -> Option<Parsed> {
        self.skip();
        if depth > 32 {
            return None;
        }
        match self.peek()? {
            b'"' => self.string().map(Parsed::Str),
            b'n' => self.word("null", Parsed::Null),
            b't' => self.word("true", Parsed::Bool(true)),
            b'f' => self.word("false", Parsed::Bool(false)),
            b'[' => {
                self.at = self.at.saturating_add(1);
                let mut items = Vec::new();
                if self.eat(b']').is_some() {
                    return Some(Parsed::List(items));
                }
                loop {
                    items.push(self.value(depth + 1)?);
                    if self.eat(b',').is_none() {
                        self.eat(b']')?;
                        return Some(Parsed::List(items));
                    }
                }
            }
            b'{' => {
                self.at = self.at.saturating_add(1);
                let mut entries = Vec::new();
                if self.eat(b'}').is_some() {
                    return Some(Parsed::Map(entries));
                }
                loop {
                    let key = self.string()?;
                    self.eat(b':')?;
                    entries.push((key, self.value(depth + 1)?));
                    if self.eat(b',').is_none() {
                        self.eat(b'}')?;
                        return Some(Parsed::Map(entries));
                    }
                }
            }
            b'-' | b'0'..=b'9' => {
                let start = self.at;
                while matches!(
                    self.peek(),
                    Some(b'-' | b'+' | b'.' | b'e' | b'E' | b'0'..=b'9')
                ) {
                    self.at = self.at.saturating_add(1);
                }
                self.text
                    .get(start..self.at)
                    .map(|n| Parsed::Number(n.into()))
            }
            _ => None,
        }
    }
}

/// `text` as JSON, or `None` when it is not.
pub fn parse(text: &str) -> Option<Parsed> {
    let mut reader = Reader { text, at: 0 };
    let value = reader.value(0)?;
    reader.skip();
    (reader.at == text.len()).then_some(value)
}

#[cfg(test)]
mod tests;
