// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP semantics the plugin's code leans on, over the values of [`Json`]:
//! `empty()`, string and integer casts, and the string functions its saves call.

use alloc::string::String;
use alloc::vec::Vec;

use crate::entities::NAMED;
use crate::json::Json;

/// PHP's `empty()`.
pub fn empty(value: &Json) -> bool {
    match value {
        Json::Null => true,
        Json::Bool(b) => !b,
        Json::Int(n) => *n == 0,
        Json::Float(f) => *f == 0.0,
        Json::Str(s) => s.is_empty() || s == "0",
        Json::List(items) => items.is_empty(),
        Json::Map(entries) => entries.is_empty(),
    }
}

/// `(string) $value`; `None` for a float, whose text PHP makes by its own rules.
pub fn to_str(value: &Json) -> Option<String> {
    Some(match value {
        Json::Null | Json::Bool(false) => String::new(),
        Json::Bool(true) => "1".into(),
        Json::Int(n) => alloc::format!("{n}"),
        Json::Float(_) => return None,
        Json::Str(s) => s.clone(),
        Json::List(_) | Json::Map(_) => "Array".into(),
    })
}

/// `get_disp_boolean()`: false for an empty text, `0` and `false`.
pub fn disp_bool(value: &Json) -> Option<bool> {
    let text = to_str(value)?;
    Some(!(text.is_empty() || text == "0" || text == "false"))
}

/// `(int) $value`; `None` for a float.
pub fn to_int(value: &Json) -> Option<i64> {
    Some(match value {
        Json::Null | Json::Bool(false) => 0,
        Json::Bool(true) => 1,
        Json::Int(n) => *n,
        Json::Float(_) => return None,
        Json::Str(s) => int_of(s),
        Json::List(items) => i64::from(!items.is_empty()),
        Json::Map(entries) => i64::from(!entries.is_empty()),
    })
}

/// `(int) "text"`: the number a text starts with, an exponent and a fraction
/// read as PHP reads them, and a number past the integers as the nearest one.
pub fn int_of(text: &str) -> i64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let bytes = text.as_bytes();
    let digits = |from: usize| {
        bytes
            .iter()
            .skip(from)
            .take_while(|b| b.is_ascii_digit())
            .count()
    };
    let negative = bytes.first() == Some(&b'-');
    let start = usize::from(matches!(bytes.first(), Some(b'-' | b'+')));
    let whole = digits(start);
    let mut end = start + whole;
    let mut float = false;
    let mut fraction = 0;
    if bytes.get(end) == Some(&b'.') {
        fraction = digits(end + 1);
        float = true;
        end += 1 + fraction;
    }
    if whole == 0 && fraction == 0 {
        return 0;
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits(end + 1 + sign);
        if exponent > 0 {
            float = true;
            end += 1 + sign + exponent;
        }
    }
    if float {
        return text
            .get(..end)
            .and_then(|number| number.parse::<f64>().ok())
            .map_or(0, float_to_int);
    }
    let magnitude = text.get(start..start + whole).unwrap_or_default();
    let value = magnitude.parse::<u64>().unwrap_or(u64::MAX);
    if negative {
        i64::try_from(value).map_or(i64::MIN, |v| -v)
    } else {
        i64::try_from(value).unwrap_or(i64::MAX)
    }
}

/// A float cast to an integer: its integer part, and 0 past the integers.
fn float_to_int(number: f64) -> i64 {
    if number.is_finite()
        && (-9_223_372_036_854_775_808.0..9_223_372_036_854_775_808.0).contains(&number)
    {
        number as i64
    } else {
        0
    }
}

/// `trim()` with PHP's default characters.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `ucwords( $text )`: the first letter of each word, the delimiters being whitespace.
pub fn ucwords(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut start = true;
    for c in text.chars() {
        out.push(if start { c.to_ascii_uppercase() } else { c });
        start = matches!(c, ' ' | '\t' | '\r' | '\n' | '\u{c}' | '\u{b}');
    }
    out
}

/// `stripslashes()`.
pub fn stripslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
        } else if let Some(next) = chars.next() {
            out.push(if next == '0' { '\0' } else { next });
        }
    }
    out
}

/// `addslashes()`, which `wp_slash()` of a string is.
pub fn addslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '\'' | '"' | '\\' => {
                out.push('\\');
                out.push(c);
            }
            '\0' => out.push_str("\\0"),
            c => out.push(c),
        }
    }
    out
}

/// `filter_var( $text, FILTER_SANITIZE_SPECIAL_CHARS )`: quotes, brackets, `&` and
/// the characters below a space as numeric references.
pub fn special_chars(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        if matches!(c, '\'' | '"' | '<' | '>' | '&') || u32::from(c) < 32 {
            out.push_str(&alloc::format!("&#{};", u32::from(c)));
        } else {
            out.push(c);
        }
    }
    out
}

/// `sanitize_text_field()` of a text that holds no `<`, as the saves give it
/// after [`special_chars`]: whitespace runs as one space, no percent-encoded octets.
pub fn sanitize_text_field(text: &str) -> String {
    let mut filtered = collapse(text, &[' ', '\t', '\r', '\n']);
    filtered = trim(&filtered).into();
    let before = filtered.len();
    // Each pass removes at least three bytes, so `before` passes are more than enough.
    for _ in 0..before {
        let Some(octet) = find_octet(&filtered) else {
            break;
        };
        filtered = filtered.replace(octet.as_str(), "");
    }
    if filtered.len() != before {
        filtered = trim(&collapse(&filtered, &[' '])).into();
    }
    filtered
}

/// `text` with each run of `set` characters as one space.
fn collapse(text: &str, set: &[char]) -> String {
    let mut out = String::with_capacity(text.len());
    let mut in_run = false;
    for c in text.chars() {
        if set.contains(&c) {
            if !in_run {
                out.push(' ');
            }
            in_run = true;
        } else {
            out.push(c);
            in_run = false;
        }
    }
    out
}

/// The first `%` and two hex digits.
fn find_octet(text: &str) -> Option<String> {
    text.as_bytes()
        .windows(3)
        .find(|w| matches!(w, [b'%', a, b] if a.is_ascii_hexdigit() && b.is_ascii_hexdigit()))
        .map(|w| String::from_utf8_lossy(w).into_owned())
}

/// `htmlspecialchars( $text, ENT_QUOTES )`.
pub fn htmlspecialchars(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&#039;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            c => out.push(c),
        }
    }
    out
}

/// `htmlspecialchars_decode( $text )`: the five characters `htmlspecialchars()` writes.
pub fn htmlspecialchars_decode(text: &str) -> String {
    decode(text, false)
}

/// `html_entity_decode( $text )`: every HTML 4.01 entity and the numeric ones PHP allows.
pub fn html_entity_decode(text: &str) -> String {
    decode(text, true)
}

fn decode(text: &str, all: bool) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some((head, tail)) = rest.split_once('&') {
        out.push_str(head);
        match entity(tail, all) {
            Some((c, used)) => {
                out.push(c);
                rest = tail.get(used..).unwrap_or_default();
            }
            None => {
                out.push('&');
                rest = tail;
            }
        }
    }
    out.push_str(rest);
    out
}

/// The character the entity at the start of `tail` (after its `&`) stands for, and its length.
fn entity(tail: &str, all: bool) -> Option<(char, usize)> {
    if let Some(number) = tail.strip_prefix('#') {
        let hex = number.starts_with(['x', 'X']);
        let digits = if hex {
            number.strip_prefix(['x', 'X']).unwrap_or(number)
        } else {
            number
        };
        let count = digits
            .bytes()
            .take_while(|b| {
                if hex {
                    b.is_ascii_hexdigit()
                } else {
                    b.is_ascii_digit()
                }
            })
            .count();
        if count == 0 || digits.as_bytes().get(count) != Some(&b';') {
            return None;
        }
        let run: String = digits.chars().take(count).collect();
        let code = u32::from_str_radix(&run, if hex { 16 } else { 10 }).ok()?;
        let special = matches!(code, 34 | 38 | 39 | 60 | 62);
        let allowed =
            matches!(code, 0x20..=0x7e | 0x09 | 0x0a | 0x0d | 0xa0..=0xd7ff | 0xe000..=0x10ffff);
        if !(allowed && (all || special)) {
            return None;
        }
        let used = 1 + usize::from(hex) + count + 1;
        return char::from_u32(code).map(|c| (c, used));
    }
    let count = tail.bytes().take_while(u8::is_ascii_alphanumeric).count();
    if count == 0 || tail.as_bytes().get(count) != Some(&b';') {
        return None;
    }
    let name: String = tail.chars().take(count).collect();
    let name = name.as_str();
    let special = matches!(name, "amp" | "lt" | "gt" | "quot");
    if !(all || special) {
        return None;
    }
    let found = NAMED
        .binary_search_by(|(known, _)| (*known).cmp(name))
        .ok()?;
    NAMED.get(found).map(|(_, c)| (*c, count + 1))
}

/// `strtolower()`, which PHP 8 keeps to ASCII.
pub fn strtolower(text: &str) -> String {
    text.to_ascii_lowercase()
}

/// `explode( ',', $text )`.
pub fn explode_commas(text: &str) -> Vec<&str> {
    text.split(',').collect()
}
