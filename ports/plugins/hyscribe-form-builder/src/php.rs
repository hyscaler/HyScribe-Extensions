// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP and WPForms string helpers the markup leans on.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;

/// Ordered name and value pairs, as a PHP array of attributes.
pub(crate) type Pairs = Vec<(String, String)>;

/// PHP's `empty()` of a string.
pub(crate) fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// PHP's `trim()`.
pub(crate) fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `sanitize_html_class()`: percent octets dropped, then anything but
/// letters, digits, `_` and `-`.
pub(crate) fn sanitize_html_class(class: &str) -> String {
    let mut out = String::new();
    for (at, part) in class.split('%').enumerate() {
        let octet = at > 0 && part.chars().take(2).filter(char::is_ascii_hexdigit).count() == 2;
        let kept = if octet {
            part.get(2..).unwrap_or("")
        } else {
            part
        };
        out.extend(
            kept.chars()
                .filter(|c| c.is_ascii_alphanumeric() || *c == '_' || *c == '-'),
        );
    }
    out
}

/// `sanitize_key()`: lowercase letters, digits, `_` and `-`.
pub(crate) fn sanitize_key(key: &str) -> String {
    let lower = key.to_ascii_lowercase();
    lower
        .chars()
        .filter(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || *c == '_' || *c == '-')
        .collect()
}

/// `wpforms_sanitize_classes( $classes, true )` of an array.
pub(crate) fn sanitize_classes(classes: &[String]) -> String {
    let mut seen: Vec<&str> = Vec::new();
    let mut css: Vec<String> = Vec::new();
    for class in classes {
        if seen.contains(&class.as_str()) {
            continue;
        }
        seen.push(class);
        if !empty(class) {
            css.push(sanitize_html_class(class));
        }
    }
    css.join(" ")
}

/// `wpforms_html_attributes( $id, $class, $datas, $atts )`.
pub(crate) fn html_attributes(id: &str, classes: &[String], datas: &Pairs, atts: &Pairs) -> String {
    let mut parts: Vec<String> = Vec::new();
    let id = sanitize_html_class(trim(id));
    if !empty(&id) {
        parts.push(alloc::format!("id=\"{id}\""));
    }
    let class = sanitize_classes(classes);
    if !empty(&class) {
        parts.push(alloc::format!("class=\"{class}\""));
    }
    for (data, value) in datas {
        let name = sanitize_html_class(data);
        parts.push(alloc::format!("data-{name}=\"{}\"", esc_attr(value)));
    }
    for (att, value) in atts {
        if value == "0" || !value.is_empty() {
            let name = sanitize_html_class(att);
            parts.push(alloc::format!("{name}=\"{}\"", esc_attr(value)));
        }
    }
    trim(&parts.join(" ")).into()
}

/// `esc_url()` of a path or an http(s) URL: characters outside its set
/// dropped, `&` as `&#038;`, `'` as `&#039;`, and none for another scheme.
pub(crate) fn esc_url(url: &str) -> String {
    let url = trim(url).replace(' ', "%20");
    let kept: String = url
        .chars()
        .filter(|c| {
            c.is_ascii_alphanumeric() || "-~+_.?#=!&;,/:%@$|*'()[]".contains(*c) || !c.is_ascii()
        })
        .collect();
    let mut out = String::new();
    for (at, part) in kept.split('&').enumerate() {
        if at > 0 {
            let entity = part.split_once(';').is_some_and(|(name, _)| {
                !name.is_empty() && name.chars().all(|c| c.is_ascii_alphanumeric() || c == '#')
            });
            out.push_str(if entity { "&" } else { "&amp;" });
        }
        out.push_str(part);
    }
    let out = out.replace("&amp;", "&#038;").replace('\'', "&#039;");
    let scheme = out.split(['/', '?', '#']).next().unwrap_or("");
    match scheme.split_once(':') {
        Some((name, _)) if !matches!(name, "http" | "https") => String::new(),
        _ => out,
    }
}

/// `esc_textarea()`: `htmlspecialchars()` with `ENT_QUOTES`.
pub(crate) fn esc_textarea(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&#039;"),
            c => out.push(c),
        }
    }
    out
}

/// `wpforms_encode_shortcode_delimiters()`.
pub(crate) fn encode_shortcode_delimiters(text: &str) -> String {
    text.replace('[', "&#091;").replace(']', "&#093;")
}

/// `html_entity_decode()` of the five markup entities and numeric ones,
/// none when another named entity is there.
pub(crate) fn entity_decode(text: &str) -> Option<String> {
    let mut out = String::new();
    let mut rest = text;
    while let Some((before, tail)) = rest.split_once('&') {
        out.push_str(before);
        let (name, after) = tail.split_once(';')?;
        out.push(match name {
            "amp" => '&',
            "lt" => '<',
            "gt" => '>',
            "quot" => '"',
            "#039" | "#39" => '\'',
            _ => return None,
        });
        rest = after;
    }
    out.push_str(rest);
    Some(out)
}

/// PHP's `is_numeric()` of a string.
pub(crate) fn is_numeric(text: &str) -> bool {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let text = text.trim_end_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let text = text.strip_prefix(['+', '-']).unwrap_or(text);
    let (mantissa, exponent) = match text.find(['e', 'E']) {
        Some(at) => (text.get(..at).unwrap_or(""), text.get(at + 1..)),
        None => (text, None),
    };
    let digits = |part: &str| !part.is_empty() && part.bytes().all(|b| b.is_ascii_digit());
    let (whole, fraction) = mantissa.split_once('.').unwrap_or((mantissa, ""));
    let fraction_ok = fraction.bytes().all(|b| b.is_ascii_digit());
    let mantissa_ok = (digits(whole) || (whole.is_empty() && digits(fraction))) && fraction_ok;
    let exponent_ok = exponent.is_none_or(|part| {
        let part = part.strip_prefix(['+', '-']).unwrap_or(part);
        digits(part)
    });
    mantissa_ok && exponent_ok
}

/// PHP's `(float)` of a string: its longest numeric prefix, else 0.
pub(crate) fn to_float(text: &str) -> f64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let ends = core::iter::once(0).chain(text.char_indices().map(|(at, c)| at + c.len_utf8()));
    ends.rev()
        .find_map(|at| {
            let prefix = text.split_at(at).0;
            is_numeric(prefix)
                .then(|| prefix.parse::<f64>().ok())
                .flatten()
        })
        .unwrap_or(0.0)
}

/// PHP's string of a float: `5` for 5.0, `2.5`, `-0` for negative zero.
pub(crate) fn float_string(number: f64) -> String {
    alloc::format!("{number}")
}

/// PHP's `absint()` of a string: the leading digits, 0 for none.
pub(crate) fn absint(text: &str) -> u64 {
    let text = trim(text);
    let unsigned = text.strip_prefix(['+', '-']).unwrap_or(text);
    let end = unsigned
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(unsigned.len());
    unsigned
        .get(..end)
        .and_then(|digits| digits.parse().ok())
        .unwrap_or(0)
}

/// `wp_unslash()` of a string: a backslash and the character after it
/// become that character.
pub(crate) fn stripslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        match c {
            '\\' => out.extend(chars.next()),
            c => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests;
