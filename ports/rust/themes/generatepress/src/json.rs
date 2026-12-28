// SPDX-License-Identifier: AGPL-3.0-or-later

//! A JSON reader for what the host hands over as JSON (an array option,
//! a hook's object argument), keeping an object's members in order as
//! PHP's arrays keep them. Bounded in depth; anything malformed is `None`.

use alloc::string::String;
use alloc::vec::Vec;

/// A JSON value; a number as its text.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// `null`.
    Null,
    /// `true` or `false`.
    Bool(bool),
    /// A number, as written.
    Number(String),
    /// A string.
    Str(String),
    /// An array.
    Array(Vec<Json>),
    /// An object, its members in order.
    Object(Vec<(String, Json)>),
}

/// How deep arrays and objects may nest.
const DEPTH: usize = 64;

/// `text` read as one JSON value.
pub fn parse(text: &str) -> Option<Json> {
    let mut reader = Reader {
        bytes: text.as_bytes(),
        at: 0,
    };
    let value = reader.value(0)?;
    reader.space();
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

    fn space(&mut self) {
        let rest = self.bytes.get(self.at..).unwrap_or_default();
        self.at += rest
            .iter()
            .take_while(|b| matches!(b, b' ' | b'\t' | b'\n' | b'\r'))
            .count();
    }

    /// Whether the text goes on with `word`.
    fn ahead(&self, word: &[u8]) -> bool {
        self.bytes
            .get(self.at..)
            .is_some_and(|rest| rest.starts_with(word))
    }

    fn literal(&mut self, word: &[u8], value: Json) -> Option<Json> {
        self.ahead(word).then(|| {
            self.at += word.len();
            value
        })
    }

    fn value(&mut self, depth: usize) -> Option<Json> {
        self.space();
        match self.peek()? {
            b'n' => self.literal(b"null", Json::Null),
            b't' => self.literal(b"true", Json::Bool(true)),
            b'f' => self.literal(b"false", Json::Bool(false)),
            b'"' => self.string().map(Json::Str),
            b'[' if depth < DEPTH => self.array(depth + 1),
            b'{' if depth < DEPTH => self.object(depth + 1),
            b'-' | b'0'..=b'9' => self.number(),
            _ => None,
        }
    }

    fn digits(&mut self) -> usize {
        let rest = self.bytes.get(self.at..).unwrap_or_default();
        let count = rest.iter().take_while(|b| b.is_ascii_digit()).count();
        self.at += count;
        count
    }

    fn number(&mut self) -> Option<Json> {
        let from = self.at;
        if self.peek() == Some(b'-') {
            self.at += 1;
        }
        let leading_zero = self.peek() == Some(b'0');
        let whole = self.digits();
        if whole == 0 || (leading_zero && whole > 1) {
            return None;
        }
        if self.peek() == Some(b'.') {
            self.at += 1;
            if self.digits() == 0 {
                return None;
            }
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.at += 1;
            if matches!(self.peek(), Some(b'+' | b'-')) {
                self.at += 1;
            }
            if self.digits() == 0 {
                return None;
            }
        }
        let text = self.bytes.iter().take(self.at).skip(from);
        Some(Json::Number(text.map(|&b| char::from(b)).collect()))
    }

    fn hex4(&mut self) -> Option<u32> {
        let mut code = 0;
        for _ in 0..4 {
            code = code * 16 + char::from(self.peek()?).to_digit(16)?;
            self.at += 1;
        }
        Some(code)
    }

    fn string(&mut self) -> Option<String> {
        // Read from a slice, so no step of the reader can go back.
        let mut rest = self.bytes.get(self.at + 1..).unwrap_or_default().iter();
        let mut out = Vec::new();
        while let Some(&byte) = rest.next() {
            match byte {
                b'"' => {
                    self.at = self.bytes.len() - rest.len();
                    return String::from_utf8(out).ok();
                }
                b'\\' => {
                    let unescaped = match rest.next()? {
                        b'"' => '"',
                        b'\\' => '\\',
                        b'/' => '/',
                        b'b' => '\u{8}',
                        b'f' => '\u{c}',
                        b'n' => '\n',
                        b'r' => '\r',
                        b't' => '\t',
                        b'u' => {
                            self.at = self.bytes.len() - rest.len();
                            let code = self.unicode()?;
                            rest = self.bytes.get(self.at..).unwrap_or_default().iter();
                            code
                        }
                        _ => return None,
                    };
                    out.extend(unescaped.encode_utf8(&mut [0; 4]).as_bytes());
                }
                0..=0x1f => return None,
                other => out.push(other),
            }
        }
        None
    }

    fn unicode(&mut self) -> Option<char> {
        let high = self.hex4()?;
        if !(0xd800..0xdc00).contains(&high) {
            return char::from_u32(high);
        }
        if !self.ahead(b"\\u") {
            return None;
        }
        self.at += 2;
        let low = self.hex4()?;
        if !(0xdc00..0xe000).contains(&low) {
            return None;
        }
        char::from_u32(0x10000 + ((high - 0xd800) << 10) + (low - 0xdc00))
    }

    /// The members of an array or object up to `close`, each read by `item`.
    fn list<T>(
        &mut self,
        close: u8,
        mut item: impl FnMut(&mut Self) -> Option<T>,
    ) -> Option<Vec<T>> {
        self.at += 1;
        let mut items = Vec::new();
        self.space();
        if self.peek() == Some(close) {
            self.at += 1;
            return Some(items);
        }
        // Each turn reads a byte at least, so the text's length bounds it.
        let closed = (self.at..self.bytes.len()).find_map(|_| {
            let Some(member) = item(self) else {
                return Some(false);
            };
            items.push(member);
            self.space();
            match self.peek() {
                Some(b',') => {
                    self.at += 1;
                    None
                }
                Some(byte) if byte == close => {
                    self.at += 1;
                    Some(true)
                }
                _ => Some(false),
            }
        });
        closed.filter(|closed| *closed).map(|_| items)
    }

    fn array(&mut self, depth: usize) -> Option<Json> {
        self.list(b']', |reader| reader.value(depth))
            .map(Json::Array)
    }

    fn object(&mut self, depth: usize) -> Option<Json> {
        let members = self.list(b'}', |reader| {
            reader.space();
            if reader.peek()? != b'"' {
                return None;
            }
            let key = reader.string()?;
            reader.space();
            if reader.peek()? != b':' {
                return None;
            }
            reader.at += 1;
            Some((key, reader.value(depth)?))
        })?;
        Some(Json::Object(members))
    }
}

#[cfg(test)]
mod tests;
