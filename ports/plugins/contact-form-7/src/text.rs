// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form 7's text helpers (`includes/formatting.php`) and the PHP
//! string functions its markup leans on.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;

/// A character of `wpcf7_get_unicode_whitespaces()`.
pub(crate) fn is_ws(c: char) -> bool {
    matches!(
        c,
        '\u{9}'..='\u{d}'
            | ' '
            | '\u{85}'
            | '\u{a0}'
            | '\u{1680}'
            | '\u{2000}'..='\u{200a}'
            | '\u{2028}'
            | '\u{2029}'
            | '\u{202f}'
            | '\u{205f}'
            | '\u{3000}'
    )
}

/// What `wpcf7_strip_whitespaces()` strips: those and U+FEFF.
fn strippable(c: char) -> bool {
    is_ws(c) || c == '\u{feff}'
}

/// `wpcf7_strip_whitespaces( $text )`.
pub(crate) fn strip_ws(text: &str) -> &str {
    text.trim_matches(strippable)
}

/// `wpcf7_strip_whitespaces( $text, 'start' )`.
pub(crate) fn strip_ws_start(text: &str) -> &str {
    text.trim_start_matches(strippable)
}

/// `wpcf7_strip_whitespaces( $text, 'end' )`.
pub(crate) fn strip_ws_end(text: &str) -> &str {
    text.trim_end_matches(strippable)
}

/// PHP's `trim( $text )`.
pub(crate) fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// PHP's truthiness of a string: neither empty nor `0`.
pub(crate) fn truthy(text: &str) -> bool {
    !text.is_empty() && text != "0"
}

/// PCRE's `\s` without the `u` flag.
pub(crate) fn is_space(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\x0b' | b'\x0c' | b'\r')
}

/// `sanitize_html_class( $class )`: percent escapes dropped, then all but
/// ASCII letters, digits, `_` and `-`.
pub(crate) fn sanitize_html_class(class: &str) -> String {
    let bytes = class.as_bytes();
    let mut out = String::new();
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        let escape = b == b'%'
            && bytes.get(at + 1).is_some_and(u8::is_ascii_hexdigit)
            && bytes.get(at + 2).is_some_and(u8::is_ascii_hexdigit);
        if escape {
            at += 3;
            continue;
        }
        if b.is_ascii_alphanumeric() || b == b'_' || b == b'-' {
            out.push(char::from(b));
        }
        at += 1;
    }
    out
}

/// An attribute's value for `wpcf7_format_atts()`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub(crate) enum Att {
    /// `null` or `false`: left out.
    Off,
    /// `true`: a boolean attribute.
    On,
    /// A string or number.
    Text(String),
}

impl Att {
    /// A string, or `false` when there is none.
    pub(crate) fn of(value: Option<String>) -> Att {
        value.map_or(Att::Off, Att::Text)
    }

    /// A string.
    pub(crate) fn text(value: &str) -> Att {
        Att::Text(value.into())
    }

    /// A boolean.
    pub(crate) fn flag(on: bool) -> Att {
        if on { Att::On } else { Att::Off }
    }
}

/// The boolean attributes `wpcf7_format_atts()` leaves out when empty.
const BOOLEAN: [&str; 7] = [
    "checked", "disabled", "inert", "multiple", "readonly", "required", "selected",
];

/// `wpcf7_format_atts( $atts )`, for attribute names already valid.
pub(crate) fn format_atts(atts: &[(&str, Att)]) -> String {
    let mut kept: Vec<(&str, String)> = Vec::new();
    for (name, value) in atts {
        let value = match value {
            Att::Text(text) if text.is_empty() && BOOLEAN.contains(name) => None,
            Att::Text(text) => Some(String::from(trim(text))),
            Att::On => Some(String::from(*name)),
            Att::Off => None,
        };
        match value {
            Some(value) => match kept.iter_mut().find(|(held, _)| held == name) {
                Some(entry) => entry.1 = value,
                None => kept.push((name, value)),
            },
            None => kept.retain(|(held, _)| held != name),
        }
    }
    let mut out = String::new();
    for (name, value) in kept {
        if !out.is_empty() {
            out.push(' ');
        }
        out.push_str(name);
        out.push_str("=\"");
        out.push_str(&esc_attr(&value));
        out.push('"');
    }
    out
}

#[cfg(test)]
mod tests;
