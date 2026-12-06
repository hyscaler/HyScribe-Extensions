// SPDX-License-Identifier: AGPL-3.0-or-later

//! The text helpers of Rank Math's head: `Str::truncate()`, the variable
//! replacement of `RankMath\Replace_Variables\Replacer`, the smilie check of
//! `convert_smilies()`, the time to read and the excerpt Rank Math makes of
//! a post's content.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

/// The WordPress call the head needs the host to answer.
pub trait Wp {
    /// `wp_strip_all_tags( $text, $remove_breaks )`.
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String;
}

/// PHP's `trim()` with its default characters.
pub fn trim(text: &str) -> &str {
    text.trim_matches(|c| matches!(c, ' ' | '\t' | '\n' | '\r' | '\0' | '\u{b}'))
}

/// PCRE's `\s` without the `u` flag.
fn space(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\u{b}' | '\u{c}' | '\r')
}

/// `preg_replace( '[\s\s+]', ' ', $text )`: the pattern is one character
/// class, so each space or `+` becomes a space and none is merged.
pub fn spaces(text: &str) -> String {
    text.chars()
        .map(|c| if space(c) || c == '+' { ' ' } else { c })
        .collect()
}

/// `Str::truncate( $text, $length )` with nothing appended.
pub fn truncate(text: &str, length: usize, wp: &dyn Wp) -> String {
    let text = wp.strip_all_tags(text, true);
    let mut excerpt: String = text.chars().take(length).collect();
    // Remove part of an entity at the end: `/&[^;\s]{0,6}$/`.
    if let Some(amp) = excerpt.rfind('&') {
        let tail = excerpt.get(amp + 1..).unwrap_or_default();
        if tail.chars().count() <= 6 && !tail.contains(';') && !tail.contains(space) {
            excerpt.truncate(amp);
        }
    }
    if text == excerpt {
        return excerpt;
    }
    // `mb_substr( $str, 0, mb_strrpos( trim( $excerpt ), ' ' ) )`: no space is `false`, 0.
    let cut = trim(&excerpt).chars().rev().position(|c| c == ' ');
    let keep = cut.map_or(0, |from_end| trim(&excerpt).chars().count() - from_end - 1);
    text.chars().take(keep).collect()
}

/// The variables of `text`, as `/%(([a-z0-9_-]+)\(([^)]*)\)|[^\s]+)%/iu`
/// finds them, each with its `%`s, in order.
pub fn variables(text: &str) -> Vec<String> {
    let mut found = Vec::new();
    let mut rest = text;
    while let Some((_, after)) = rest.split_once('%') {
        let (run, _) = after.split_at(after.find(space).unwrap_or(after.len()));
        // `[^\s]+` needs a character before the closing `%`.
        match run.rfind('%').filter(|end| *end > 0) {
            Some(end) => {
                let (matched, tail) = after.split_at(end + 1);
                found.push(format!("%{matched}"));
                rest = tail;
            }
            None => rest = after,
        }
    }
    found
}

/// The variables a template uses, replaced by `value` (`None`: not ported,
/// an error), as `Replacer::replace()` does with the separator `sep`.
pub fn replace(
    template: &str,
    sep: &str,
    value: impl Fn(&str) -> Result<Option<String>, String>,
    wp: &dyn Wp,
) -> Result<String, String> {
    let mut text = wp.strip_all_tags(template, false);
    if !text.contains('%') {
        return Ok(text);
    }
    if let Some(trimmed) = text.strip_suffix(" %sep%") {
        text = format!("{trimmed} ");
    }
    let mut seen: Vec<(String, String)> = Vec::new();
    for found in variables(&text) {
        if seen.iter().any(|(key, _)| *key == found) {
            continue;
        }
        let name = found.trim_matches('%');
        if name.contains('(') {
            return Err(format!("the variable {found} is not ported"));
        }
        let replacement = match name {
            "sep" => Some(sep.to_string()),
            other => value(other)?,
        };
        seen.push((found, replacement.unwrap_or_default()));
    }
    for (key, replacement) in &seen {
        text = text.replace(key.as_str(), replacement);
    }
    Ok(spaces(&collapse(&text, sep)))
}

/// The separator repeated, with only space between, as one.
fn collapse(text: &str, sep: &str) -> String {
    if sep.is_empty() {
        return text.to_string();
    }
    let mut out = String::new();
    let mut rest = text;
    while let Some(c) = rest.chars().next() {
        if let Some(after) = rest.strip_prefix(sep) {
            out.push_str(sep);
            rest = after;
            while let Some(next) = rest.trim_start_matches(space).strip_prefix(sep) {
                rest = next;
            }
        } else {
            out.push(c);
            rest = rest.get(c.len_utf8()..).unwrap_or_default();
        }
    }
    out
}

/// The sequences `convert_smilies()` would turn into images.
const SMILIES: [&str; 43] = [
    ";-)",
    ";)",
    ":|",
    ":x",
    ":wink:",
    ":twisted:",
    ":smile:",
    ":shock:",
    ":sad:",
    ":roll:",
    ":razz:",
    ":oops:",
    ":o",
    ":neutral:",
    ":mrgreen:",
    ":mad:",
    ":lol:",
    ":idea:",
    ":grin:",
    ":evil:",
    ":eek:",
    ":cry:",
    ":cool:",
    ":arrow:",
    ":P",
    ":D",
    ":???:",
    ":?:",
    ":?",
    ":-|",
    ":-x",
    ":-o",
    ":-P",
    ":-D",
    ":-?",
    ":-)",
    ":-(",
    ":)",
    ":(",
    ":!:",
    "8O",
    "8-O",
    "8-)",
];

/// Whether `text` has a smilie, which the port does not convert.
pub fn has_smilie(text: &str) -> bool {
    SMILIES.iter().any(|smilie| text.contains(smilie))
}

/// The number of runs of letters in `text`, as `preg_match_all( '/\p{L}+/u' )` counts them.
pub fn words(text: &str) -> u64 {
    let mut count = 0;
    let mut inside = false;
    for c in text.chars() {
        let letter = c.is_alphabetic();
        count += u64::from(letter && !inside);
        inside = letter;
    }
    count
}

/// The `Time to read` label of Rank Math's Slack tags.
pub fn time_to_read(content: &str, wp: &dyn Wp) -> String {
    match words(&wp.strip_all_tags(content, false)) / 200 {
        0 => "Less than a minute".to_string(),
        1 => "1 minute".to_string(),
        minutes => format!("{minutes} minutes"),
    }
}

/// What `%excerpt%` is for a post without an excerpt of its own, when its
/// content is blocks of one-line paragraphs (`<p>text</p>`, one to a line)
/// or empty: the first paragraph, as `wpautop()` and `wp_kses()` leave it.
pub fn excerpt_of(content: &str, wp: &dyn Wp) -> Result<String, String> {
    let mut stripped = String::new();
    let mut rest = content;
    while let Some(open) = rest.find("<!--") {
        let (before, after) = rest.split_at(open);
        stripped.push_str(before);
        let close = after
            .find("-->")
            .ok_or("an unclosed comment in the content is not ported")?;
        rest = after.get(close + 3..).unwrap_or_default();
    }
    stripped.push_str(rest);
    if stripped.contains('[') {
        return Err("shortcodes in the content are not ported".to_string());
    }
    if trim(&stripped).is_empty() {
        return Ok(wp.strip_all_tags(content, false));
    }
    let mut first = None;
    for line in stripped.lines().map(trim).filter(|line| !line.is_empty()) {
        let inner = line
            .strip_prefix("<p>")
            .and_then(|line| line.strip_suffix("</p>"))
            .filter(|inner| !inner.contains(['<', '>', '&']) || entity_only(inner))
            .ok_or("content other than plain paragraphs is not ported")?;
        first.get_or_insert(inner);
    }
    Ok(first.unwrap_or_default().to_string())
}

/// Whether every `&` of `text` starts a numeric entity and no tag is in it.
fn entity_only(text: &str) -> bool {
    if text.contains(['<', '>']) {
        return false;
    }
    text.split('&').skip(1).all(|part| {
        let digits = part.strip_prefix('#').and_then(|part| part.split_once(';'));
        matches!(digits, Some((number, _)) if !number.is_empty() && number.bytes().all(|b| b.is_ascii_digit()))
    })
}

#[cfg(test)]
mod tests;
