// SPDX-License-Identifier: AGPL-3.0-or-later

//! The schema graph as All in One SEO prints it, `wp_json_encode( $schema )`
//! with no flags (so `/` and every non-ASCII character are escaped), after
//! its `cleanAndParseData()` dropped what is empty; and [`parse`] for the
//! options the plugin stores as JSON.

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
    /// A list.
    List(Vec<Json>),
    /// An array with keys, in their order.
    Map(Vec<(&'static str, Json)>),
    /// A list that lost items, which PHP encodes as an object of the indices left.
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

/// PHP's `empty()` of a string.
fn blank(text: &str) -> bool {
    text.is_empty() || text == "0"
}

impl Json {
    /// `cleanAndParseData()`: strings through `strip`, which is
    /// `trim( wp_strip_all_tags() )` and `unescapeTags()`, and every empty value dropped, a list that lost
    /// items becoming an object; none for a value that is empty itself.
    pub fn clean(self, strip: &mut dyn FnMut(&str) -> String) -> Option<Json> {
        match self {
            Json::Str(text) => Some(strip(&text))
                .filter(|text| !blank(text))
                .map(Json::Str),
            Json::Int(0) => None,
            Json::Int(n) => Some(Json::Int(n)),
            Json::List(items) => {
                let total = items.len();
                let kept: Vec<(usize, Json)> = items
                    .into_iter()
                    .enumerate()
                    .filter_map(|(at, item)| item.clean(strip).map(|item| (at, item)))
                    .collect();
                match (kept.len(), kept.len() == total) {
                    (0, _) => None,
                    (_, true) => Some(Json::List(kept.into_iter().map(|(_, item)| item).collect())),
                    _ => Some(Json::Indexed(kept)),
                }
            }
            Json::Map(entries) => {
                let kept: Vec<(&'static str, Json)> = entries
                    .into_iter()
                    .filter_map(|(key, value)| value.clean(strip).map(|value| (key, value)))
                    .collect();
                (!kept.is_empty()).then_some(Json::Map(kept))
            }
            Json::Indexed(entries) => {
                let kept: Vec<(usize, Json)> = entries
                    .into_iter()
                    .filter_map(|(at, item)| item.clean(strip).map(|item| (at, item)))
                    .collect();
                (!kept.is_empty()).then_some(Json::Indexed(kept))
            }
        }
    }

    /// The value as `wp_json_encode()` writes it.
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
            Json::List(items) => joined("[]", items.iter(), out, |item, out| item.write(out)),
            Json::Map(entries) => joined("{}", entries.iter(), out, |(key, value), out| {
                string(key, out);
                out.push(':');
                value.write(out);
            }),
            Json::Indexed(entries) => joined("{}", entries.iter(), out, |(at, value), out| {
                let _ = write!(out, "\"{at}\":");
                value.write(out);
            }),
        }
    }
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
            c if (c as u32) < 0x20 || !c.is_ascii() => {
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
    /// The member `key` of an object.
    pub fn get(&self, key: &str) -> Option<&Parsed> {
        match self {
            Parsed::Map(entries) => entries.iter().find(|(name, _)| name == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// The value at a path of keys joined by dots.
    pub fn at(&self, path: &str) -> Option<&Parsed> {
        path.split('.').try_fold(self, |value, key| value.get(key))
    }

    /// PHP's `empty()` of the value `json_decode()` gives.
    pub fn is_empty(&self) -> bool {
        match self {
            Parsed::Null => true,
            Parsed::Bool(on) => !on,
            Parsed::Number(n) => n.parse::<f64>().is_ok_and(|n| n == 0.0),
            Parsed::Str(text) => blank(text),
            Parsed::List(items) => items.is_empty(),
            Parsed::Map(entries) => entries.is_empty(),
        }
    }
}

/// The deepest nesting [`parse`] reads.
const DEPTH: usize = 64;

/// Reads one JSON document; none when it is not one.
pub fn parse(text: &str) -> Option<Parsed> {
    let mut at = 0;
    let value = value(text.as_bytes(), &mut at, 0)?;
    space(text.as_bytes(), &mut at);
    (at == text.len()).then_some(value)
}

fn space(bytes: &[u8], at: &mut usize) {
    let rest = bytes.get(*at..).unwrap_or_default();
    *at += rest
        .iter()
        .take_while(|b| matches!(b, b' ' | b'\t' | b'\n' | b'\r'))
        .count();
}

fn expect(bytes: &[u8], at: &mut usize, word: &str) -> Option<()> {
    let end = at.saturating_add(word.len());
    (bytes.get(*at..end)? == word.as_bytes()).then(|| *at = end)
}

fn value(bytes: &[u8], at: &mut usize, depth: usize) -> Option<Parsed> {
    if depth > DEPTH {
        return None;
    }
    space(bytes, at);
    match bytes.get(*at)? {
        b'n' => expect(bytes, at, "null").map(|()| Parsed::Null),
        b't' => expect(bytes, at, "true").map(|()| Parsed::Bool(true)),
        b'f' => expect(bytes, at, "false").map(|()| Parsed::Bool(false)),
        b'"' => quoted(bytes, at).map(Parsed::Str),
        b'[' => {
            *at += 1;
            let mut items = Vec::new();
            space(bytes, at);
            if bytes.get(*at) == Some(&b']') {
                *at += 1;
                return Some(Parsed::List(items));
            }
            loop {
                items.push(value(bytes, at, depth + 1)?);
                space(bytes, at);
                match bytes.get(*at)? {
                    b',' => *at += 1,
                    b']' => {
                        *at += 1;
                        return Some(Parsed::List(items));
                    }
                    _ => return None,
                }
            }
        }
        b'{' => {
            *at += 1;
            let mut entries = Vec::new();
            space(bytes, at);
            if bytes.get(*at) == Some(&b'}') {
                *at += 1;
                return Some(Parsed::Map(entries));
            }
            loop {
                space(bytes, at);
                let key = quoted(bytes, at)?;
                space(bytes, at);
                expect(bytes, at, ":")?;
                entries.push((key, value(bytes, at, depth + 1)?));
                space(bytes, at);
                match bytes.get(*at)? {
                    b',' => *at += 1,
                    b'}' => {
                        *at += 1;
                        return Some(Parsed::Map(entries));
                    }
                    _ => return None,
                }
            }
        }
        b'-' | b'0'..=b'9' => {
            let start = *at;
            let rest = bytes.get(start..).unwrap_or_default();
            let length = rest
                .iter()
                .take_while(|b| matches!(b, b'-' | b'+' | b'.' | b'e' | b'E' | b'0'..=b'9'))
                .count();
            *at += length;
            let number = String::from_utf8_lossy(bytes.get(start..*at).unwrap_or_default());
            number.parse::<f64>().ok()?;
            Some(Parsed::Number(number.into_owned()))
        }
        _ => None,
    }
}

fn hex4(bytes: &[u8], at: &mut usize) -> Option<u32> {
    let digits = core::str::from_utf8(bytes.get(*at..at.saturating_add(4))?).ok()?;
    *at += 4;
    u32::from_str_radix(digits, 16)
        .ok()
        .filter(|_| digits.chars().all(|c| c.is_ascii_hexdigit()))
}

fn quoted(bytes: &[u8], at: &mut usize) -> Option<String> {
    expect(bytes, at, "\"")?;
    let mut out = Vec::new();
    loop {
        let byte = *bytes.get(*at)?;
        *at += 1;
        match byte {
            b'"' => return String::from_utf8(out).ok(),
            b'\\' => {
                let escape = *bytes.get(*at)?;
                *at += 1;
                let c = match escape {
                    b'"' | b'\\' | b'/' => char::from(escape),
                    b'b' => '\u{8}',
                    b'f' => '\u{c}',
                    b'n' => '\n',
                    b'r' => '\r',
                    b't' => '\t',
                    b'u' => {
                        let high = hex4(bytes, at)?;
                        match high {
                            0xd800..=0xdbff => {
                                expect(bytes, at, "\\u")?;
                                let low = hex4(bytes, at)?;
                                let both =
                                    0x10000 + ((high - 0xd800) << 10) + low.checked_sub(0xdc00)?;
                                char::from_u32(both).filter(|_| (0xdc00..=0xdfff).contains(&low))?
                            }
                            _ => char::from_u32(high)?,
                        }
                    }
                    _ => return None,
                };
                let mut buf = [0u8; 4];
                out.extend_from_slice(c.encode_utf8(&mut buf).as_bytes());
            }
            0..=0x1f => return None,
            other => out.push(other),
        }
    }
}

#[cfg(test)]
mod tests;
