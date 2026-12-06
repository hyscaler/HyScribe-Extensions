// SPDX-License-Identifier: AGPL-3.0-or-later

//! The string work of All in One SEO's head, as PHP does it for the text
//! the port serves: what `html_entity_decode()` and `htmlspecialchars()`
//! would do with an entity the port does not know is an error, so the page
//! is left to core rather than printed differently.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// PHP's `trim()`.
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `preg_replace( '/[\s]+/u', ' ', trim( $text ) )`: PCRE's `\s` without
/// Unicode properties is ASCII white space.
pub fn collapse(text: &str) -> String {
    let space = |c: char| matches!(c, ' ' | '\t' | '\n' | '\r' | '\u{b}' | '\u{c}');
    let mut out = String::new();
    let mut gap = false;
    for c in trim(text).chars() {
        match (space(c), gap) {
            (true, true) => {}
            (true, false) => {
                out.push(' ');
                gap = true;
            }
            (false, _) => {
                out.push(c);
                gap = false;
            }
        }
    }
    out
}

/// The entity at the start of `text` (after its `&`) in `&name;`, `&#12;`
/// or `&#x1f;` form: its body and length, none for a bare ampersand.
fn entity(text: &str) -> Option<&str> {
    let (body, _) = text.split_once(';')?;
    let digits = |s: &str, radix| !s.is_empty() && s.chars().all(|c| c.is_digit(radix));
    let valid = match body.strip_prefix('#') {
        Some(hex) if hex.starts_with(['x', 'X']) => digits(hex.get(1..).unwrap_or(""), 16),
        Some(dec) => digits(dec, 10),
        None => !body.is_empty() && body.chars().all(|c| c.is_ascii_alphanumeric()),
    };
    valid.then_some(body)
}

/// Whether HTML 4.01 allows the code point as a numeric entity.
fn allowed(cp: u32) -> bool {
    matches!(cp, 0x20..=0x7e | 0x09 | 0x0a | 0x0d | 0xa0..=0xd7ff | 0xe000..=0x10ffff)
}

/// `html_entity_decode( $text, ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401 )`
/// after `&nbsp;` became a space, for `&amp;`, `&lt;`, `&gt;`, `&quot;` and
/// numeric entities; any other named entity is an error.
pub fn decode(text: &str) -> Result<String, String> {
    let text = text.replace("&nbsp;", " ");
    let mut out = String::new();
    let mut rest = text.as_str();
    while let Some((before, after)) = rest.split_once('&') {
        out.push_str(before);
        rest = after;
        let Some(body) = entity(rest) else {
            out.push('&');
            continue;
        };
        let decoded = match body {
            "amp" => Some('&'),
            "lt" => Some('<'),
            "gt" => Some('>'),
            "quot" => Some('"'),
            name if name.starts_with('#') => {
                let number = match name.get(1..).unwrap_or("").strip_prefix(['x', 'X']) {
                    Some(hex) => u32::from_str_radix(hex, 16),
                    None => name.get(1..).unwrap_or("").parse(),
                };
                number
                    .ok()
                    .filter(|cp| allowed(*cp))
                    .and_then(char::from_u32)
            }
            other => return Err(format!("the entity &{other}; is not ported")),
        };
        match decoded {
            Some(c) => out.push(c),
            None => {
                out.push('&');
                out.push_str(body);
                out.push(';');
            }
        }
        rest = rest.get(body.len() + 1..).unwrap_or("");
    }
    out.push_str(rest);
    Ok(out)
}

/// `decodeHtmlEntitiesRecursive()`: decoded until it stops changing, ten times at most.
pub fn decode_all(text: &str) -> Result<String, String> {
    let mut value = String::from(text);
    for _ in 0..10 {
        let next = decode(&value)?;
        if next == value {
            break;
        }
        value = next;
    }
    Ok(value)
}

/// `htmlspecialchars( $text, ENT_COMPAT | ENT_HTML401, 'UTF-8', false )`:
/// text with an entity in it is an error, as the entities it would keep are not listed here.
pub fn specialchars(text: &str) -> Result<String, String> {
    let mut out = String::new();
    let mut rest = text;
    while let Some((before, after)) = rest.split_once('&') {
        out.push_str(before);
        rest = after;
        if entity(rest).is_some() {
            return Err(String::from("text with an entity is not ported"));
        }
        out.push_str("&amp;");
    }
    out.push_str(rest);
    Ok(out
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;"))
}

/// `wp_trim_words( $text, $num_words, '' )` of text without tags.
pub fn trim_words(text: &str, count: usize) -> String {
    let words: Vec<&str> = text
        .split(['\n', '\r', '\t', ' '])
        .filter(|word| !word.is_empty())
        .collect();
    words
        .iter()
        .take(count)
        .copied()
        .collect::<Vec<_>>()
        .join(" ")
}

/// `replaceTags()` over the tags of `values`: each `#name` not followed by
/// a letter, digit or underscore is replaced, the others stay as they are.
pub fn fill(template: &str, values: &[(&str, &str)]) -> String {
    let mut out = String::new();
    let mut rest = template;
    while let Some(at) = rest.find('#') {
        out.push_str(rest.get(..at).unwrap_or(""));
        rest = rest.get(at + 1..).unwrap_or("");
        let end = rest
            .find(|c: char| !(c.is_ascii_alphanumeric() || c == '_'))
            .unwrap_or(rest.len());
        let name = rest.get(..end).unwrap_or("");
        match values
            .iter()
            .find(|(tag, _)| tag.eq_ignore_ascii_case(name))
        {
            Some((_, value)) => {
                out.push_str(value);
                rest = rest.get(end..).unwrap_or("");
            }
            None => out.push('#'),
        }
    }
    out.push_str(rest);
    out
}

/// A title `get_the_title()`'s filters (`wptexturize()` among them) leave
/// as it is, with nothing the smart tags or entity handling would change.
pub fn title(text: &str) -> bool {
    let times = text
        .as_bytes()
        .windows(2)
        .any(|pair| matches!(pair, [digit, b'x'] if digit.is_ascii_digit()));
    let safe =
        |c: char| c.is_alphanumeric() || matches!(c, ' ' | '!' | '?' | ',' | ':' | ';' | '_');
    text.chars().all(safe)
        && trim(text) == text
        && !text.contains("  ")
        && !times
        && !text.to_lowercase().contains("ordpress")
        && !text.is_empty()
}

/// A term or user name, which no filter changes, without markup, quotes
/// or entities.
pub fn name(text: &str) -> bool {
    let safe = |c: char| c.is_alphanumeric() || matches!(c, ' ' | '.' | '_' | '-');
    text.chars().all(safe) && trim(text) == text && !text.contains("  ") && !text.is_empty()
}

/// `date( 'c', strtotime( $mysql_date ) )` of a UTC `Y-m-d H:i:s` date.
pub fn iso8601(date: &str) -> Option<String> {
    let (day, time) = date.split_once(' ')?;
    let valid = day.len() == 10 && time.len() == 8 && day != "0000-00-00";
    valid.then(|| format!("{day}T{time}+00:00"))
}

/// `esc_url()` of a URL the filter leaves unchanged: `http` or `https`
/// and characters that need no escaping.
pub fn url(url: &str) -> Result<&str, String> {
    let rest = url
        .strip_prefix("http://")
        .or_else(|| url.strip_prefix("https://"));
    let safe = |c: char| {
        c.is_ascii_alphanumeric()
            || matches!(c, '/' | ':' | '.' | '_' | '~' | '%' | '?' | '=' | '-' | '#')
    };
    match rest {
        Some(rest) if !rest.is_empty() && rest.chars().all(safe) => Ok(url),
        _ => Err(format!("the URL {url} is not ported")),
    }
}

#[cfg(test)]
mod tests;
