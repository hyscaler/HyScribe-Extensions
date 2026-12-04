// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP conversions the importer's code leans on: `(int)` casts of
//! strings and floats, `trim()`, `addslashes()`, a string's truthiness,
//! array keys, `basename()` and `dirname()`.

use alloc::string::String;

/// `(int) $text`: the leading number, a float one saturating, 0 for none.
pub fn int(text: &str) -> i64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let bytes = text.as_bytes();
    let digits_from = |at: usize| {
        bytes.get(at..).map_or(0, |rest| {
            rest.iter().take_while(|b| b.is_ascii_digit()).count()
        })
    };
    let sign = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let whole = digits_from(sign);
    let mut end = sign + whole;
    // A lone `.` reads as no number either way: Rust's parse refuses it.
    if bytes.get(end) == Some(&b'.') {
        end += 1 + digits_from(end + 1);
    } else if whole == 0 {
        return 0;
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let signed = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits_from(end + 1 + signed);
        if exponent > 0 {
            end += 1 + signed + exponent;
        }
    }
    let number = text.get(..end).unwrap_or_default();
    if let Ok(int) = number.parse::<i64>() {
        return int;
    }
    // `as` saturates as PHP does for a numeric string out of range.
    let float = number.parse::<f64>().unwrap_or_default();
    if float.is_finite() { float as i64 } else { 0 }
}

/// `(int) $float`: PHP's modular conversion of a float out of range.
pub fn float_int(float: f64) -> i64 {
    const TWO_64: f64 = 18_446_744_073_709_551_616.0;
    if !float.is_finite() {
        return 0;
    }
    let wrapped = float % TWO_64;
    let wrapped = if wrapped >= 9_223_372_036_854_775_808.0 {
        wrapped - TWO_64
    } else if wrapped < -9_223_372_036_854_775_808.0 {
        wrapped + TWO_64
    } else {
        wrapped
    };
    wrapped as i64
}

/// `trim()` with its default characters.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `addslashes()`.
pub fn addslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '\'' | '"' | '\\' => {
                out.push('\\');
                out.push(c);
            }
            '\0' => out.push_str("\\0"),
            _ => out.push(c),
        }
    }
    out
}

/// A string's truthiness: all but `""` and `"0"`.
pub fn truthy(text: &str) -> bool {
    !text.is_empty() && text != "0"
}

/// The integer a string array key becomes, when it is one in canonical form.
pub fn int_key(text: &str) -> Option<i64> {
    let digits = text.strip_prefix('-').unwrap_or(text);
    let canonical = match digits.as_bytes() {
        [b'0'] => digits.len() == text.len(),
        [first, rest @ ..] => (b'1'..=b'9').contains(first) && rest.iter().all(u8::is_ascii_digit),
        [] => false,
    };
    canonical.then(|| text.parse().ok()).flatten()
}

/// `basename( $path, $suffix )`, byte for byte as PHP does it on Linux.
pub fn basename<'a>(path: &'a str, suffix: &str) -> &'a str {
    let trimmed = path.trim_end_matches('/');
    let name = trimmed.rsplit('/').next().unwrap_or_default();
    match name.strip_suffix(suffix) {
        Some(stem) if suffix.len() < name.len() => stem,
        _ => name,
    }
}

/// `dirname( $path )`.
pub fn dirname(path: &str) -> &str {
    if path.is_empty() {
        return "";
    }
    let trimmed = path.trim_end_matches('/');
    if trimmed.is_empty() {
        return "/";
    }
    match trimmed.rfind('/') {
        None => ".",
        Some(slash) => match trimmed
            .get(..slash)
            .unwrap_or_default()
            .trim_end_matches('/')
        {
            "" => "/",
            parent => parent,
        },
    }
}

#[cfg(test)]
pub(crate) mod tests;
