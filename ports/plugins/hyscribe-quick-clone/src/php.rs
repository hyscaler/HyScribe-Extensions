// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP behaviours Duplicate Page's code leans on, as pure functions:
//! `intval()` of a request parameter, `htmlentities()`, the part of
//! `sanitize_text_field()` its settings need, `wp_slash()` of a string, the
//! `empty()` of a string and the check for a serialized object in meta.

use alloc::string::String;

use crate::entities::ENTITIES;

/// A request parameter as `$_GET` and `$_POST` hold it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Param {
    /// Not sent.
    Unset,
    /// A string.
    Text(String),
    /// An array (`post[]=7`), of which only `empty()` matters.
    List {
        /// Whether it has an item.
        has_items: bool,
    },
}

impl Param {
    /// `isset( $_GET['x'] )`.
    pub fn is_set(&self) -> bool {
        !matches!(self, Param::Unset)
    }

    /// `intval()` of it: a missing value is 0, an array 1 or 0.
    pub fn intval(&self) -> i64 {
        match self {
            Param::Unset => 0,
            Param::Text(text) => intval(text),
            Param::List { has_items } => i64::from(*has_items),
        }
    }
}

/// What `trim()` strips.
const TRIM: [char; 6] = [' ', '\t', '\n', '\r', '\0', '\u{b}'];

const SPACE: [char; 6] = [' ', '\t', '\n', '\r', '\u{b}', '\u{c}'];

/// `intval( $text )`: the number a string starts with, a decimal or one with
/// an exponent, saturating, and 0 for a number past a double's range.
pub fn intval(text: &str) -> i64 {
    let text = text.trim_start_matches(SPACE);
    let bytes = text.as_bytes();
    let mut end = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let digits = |from: usize| {
        bytes
            .iter()
            .skip(from)
            .take_while(|b| b.is_ascii_digit())
            .count()
    };
    let whole = digits(end);
    end += whole;
    let mut float = false;
    let fraction = match bytes.get(end) {
        Some(b'.') => digits(end + 1),
        _ => 0,
    };
    if bytes.get(end) == Some(&b'.') && whole + fraction > 0 {
        float = true;
        end += 1 + fraction;
    }
    if whole + fraction == 0 {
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
    let number = text.get(..end).unwrap_or_default();
    if !float && let Ok(n) = number.parse::<i64>() {
        return n;
    }
    match number.parse::<f64>() {
        Ok(f) if f.is_finite() => f as i64,
        _ => 0,
    }
}

/// `htmlentities( $text )`: UTF-8, `ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401`.
pub fn htmlentities(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match ENTITIES.binary_search_by_key(&c, |&(known, _)| known) {
            Ok(at) => out.push_str(ENTITIES.get(at).map_or("", |&(_, entity)| entity)),
            Err(_) => out.push(c),
        }
    }
    out
}

/// `sanitize_text_field( $text )` for text with no `<`, which
/// `htmlentities()` leaves none of: runs of whitespace become a space, the
/// ends are trimmed and `%xx` octets go. Text with a `<` needs the tag
/// stripping of `wp_strip_all_tags()`, which the host does not offer: none.
pub fn sanitize_text_field(text: &str) -> Option<String> {
    (!text.contains('<')).then(|| collapse(text))
}

/// The whitespace and octet steps of `sanitize_text_field()`.
pub(crate) fn collapse(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars().peekable();
    while let Some(c) = chars.next() {
        if matches!(c, '\r' | '\n' | '\t' | ' ') {
            while chars
                .next_if(|n| matches!(n, '\r' | '\n' | '\t' | ' '))
                .is_some()
            {}
            out.push(' ');
        } else {
            out.push(c);
        }
    }
    let mut text = String::from(out.trim_matches(TRIM));
    let mut found = false;
    while let Some(at) = octet(&text) {
        text.replace_range(at..at + 3, "");
        found = true;
    }
    if !found {
        return text;
    }
    let mut spaced = String::with_capacity(text.len());
    for c in text.chars() {
        if !(c == ' ' && spaced.ends_with(' ')) {
            spaced.push(c);
        }
    }
    String::from(spaced.trim_matches(TRIM))
}

/// Where a `%` and two hex digits start.
fn octet(text: &str) -> Option<usize> {
    let bytes = text.as_bytes();
    (0..bytes.len().saturating_sub(2)).find(|&at| {
        bytes.get(at) == Some(&b'%')
            && bytes
                .get(at + 1..at + 3)
                .is_some_and(|hex| hex.iter().all(u8::is_ascii_hexdigit))
    })
}

/// `wp_slash( $text )` of a string: `addslashes()`.
pub fn wp_slash(text: &str) -> String {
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

/// `empty( $text )` of a string: `""` and `"0"`.
pub fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// `preg_match( '/^O:\d+:|C:\d+:/', $text )`: a serialized object at the
/// start, or the mark of a serialized class anywhere.
pub fn serialized_object(text: &str) -> bool {
    let counted = |rest: &str| {
        let digits = rest.bytes().take_while(u8::is_ascii_digit).count();
        digits > 0 && rest.as_bytes().get(digits) == Some(&b':')
    };
    text.strip_prefix("O:").is_some_and(counted)
        || text
            .match_indices("C:")
            .any(|(at, _)| text.get(at + 2..).is_some_and(counted))
}

#[cfg(test)]
mod tests;
