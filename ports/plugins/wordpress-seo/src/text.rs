// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's text helpers: `WPSEO_Replace_Vars::replace()` for the variables
//! its default templates use, `standardize_whitespace()`,
//! `smart_strip_tags()` and the word counts of its schema and reading time.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::head::Wp;

/// PHP's `trim()`.
pub(crate) fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\u{b}'])
}

/// `String_Helper::standardize_whitespace()`: tabs and breaks as spaces,
/// each pair of spaces as one, trimmed.
pub fn standardize_whitespace(text: &str) -> String {
    let spaced: String = text
        .chars()
        .map(|c| match c {
            '\t' | '\n' | '\r' | '\u{c}' => ' ',
            c => c,
        })
        .collect();
    String::from(trim(&spaced.replace("  ", " ")))
}

/// The variables `%%([^%]+(%%single)?)%%?` matches in `text`, in order.
pub fn variables(text: &str) -> Vec<&str> {
    let mut found = Vec::new();
    let mut at = 0;
    while let Some(start) = text.get(at..).and_then(|rest| rest.find("%%")) {
        let open = at + start + 2;
        let rest = text.get(open..).unwrap_or_default();
        let run = rest.find('%').unwrap_or(rest.len());
        if run == 0 || run == rest.len() {
            at = at + start + 1;
            continue;
        }
        let after = rest.get(run..).unwrap_or_default();
        let single = after
            .get(..9)
            .is_some_and(|s| s.eq_ignore_ascii_case("%%single%"));
        let name_end = if single { run + 8 } else { run };
        let end = open + name_end + 1;
        found.push(rest.get(..name_end).unwrap_or_default());
        at = end + usize::from(text.get(end..).is_some_and(|r| r.starts_with('%')));
    }
    found
}

/// `WPSEO_Replace_Vars::replace( $text, $args )`: `value` answers a
/// variable's replacement, none for one that is removed.
pub fn replace(
    template: &str,
    value: impl Fn(&str) -> Result<Option<String>, String>,
    wp: &dyn Wp,
) -> Result<String, String> {
    let mut text = wp.strip_all_tags(template, false);
    if !text.contains("%%") {
        return Ok(standardize_whitespace(&text));
    }
    let names: Vec<String> = variables(&text).into_iter().map(String::from).collect();
    let mut replacements: Vec<(String, String)> = Vec::new();
    for name in &names {
        let key = format!("%%{name}%%");
        if replacements.iter().any(|(k, _)| *k == key) {
            continue;
        }
        if let Some(replacement) = value(name)? {
            replacements.push((key, replacement));
        }
    }
    for (key, replacement) in &replacements {
        text = text.replace(key.as_str(), replacement);
    }
    for name in &names {
        text = text.replace(format!("%%{name}%%").as_str(), "");
    }
    let sep = replacements
        .iter()
        .find(|(key, _)| key == "%%sep%%")
        .map(|(_, sep)| sep.as_str());
    if let Some(sep) = sep.filter(|sep| !sep.is_empty()) {
        text = undouble(&text, sep);
    }
    Ok(standardize_whitespace(&text))
}

/// PCRE's `\s` with the `u` modifier.
fn pcre_space(c: char) -> bool {
    c.is_whitespace() && c != '\u{85}'
}

/// `` preg_replace( '`SEP(?:\s*SEP)*`u', SEP, $text ) ``.
fn undouble(text: &str, sep: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find(sep) {
        out.push_str(rest.get(..at).unwrap_or_default());
        out.push_str(sep);
        rest = rest.get(at + sep.len()..).unwrap_or_default();
        loop {
            let skipped = rest.trim_start_matches(pcre_space);
            match skipped.strip_prefix(sep) {
                Some(after) => rest = after,
                None => break,
            }
        }
    }
    out.push_str(rest);
    out
}

/// `preg_replace( $pattern, $with, $text )` for a pattern of tags: `tag`
/// answers how many bytes of a `<` it matches and what replaces them.
fn each_tag(text: &str, tag: impl Fn(&str) -> Option<(usize, String)>) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find('<') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let from = rest.get(at..).unwrap_or_default();
        match tag(from) {
            Some((len, with)) => {
                out.push_str(&with);
                rest = from.get(len..).unwrap_or_default();
            }
            None => {
                out.push('<');
                rest = from.get(1..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    out
}

/// Whether `text` starts with `prefix`, ASCII case insensitively.
fn starts_ci(text: &str, prefix: &str) -> bool {
    text.get(..prefix.len())
        .is_some_and(|start| start.eq_ignore_ascii_case(prefix))
}

/// `/<br(\s*)?\/?>/i`.
fn br(tag: &str) -> Option<(usize, String)> {
    if !starts_ci(tag, "<br") {
        return None;
    }
    let rest = tag.get(3..).unwrap_or_default();
    let spaces = rest.len()
        - rest
            .trim_start_matches(['\t', '\n', '\u{b}', '\u{c}', '\r', ' '])
            .len();
    let rest = rest.get(spaces..).unwrap_or_default();
    let slash = usize::from(rest.starts_with('/'));
    let rest = rest.get(slash..).unwrap_or_default();
    rest.starts_with('>')
        .then(|| (3 + spaces + slash + 1, String::from(" ")))
}

/// `/<\/(p|div|h\d)>/i`, with a space after.
fn closing(tag: &str) -> Option<(usize, String)> {
    let rest = tag.strip_prefix("</")?;
    let name = ["p>", "div>"]
        .into_iter()
        .find(|name| starts_ci(rest, name))
        .map(str::len)
        .or_else(|| {
            let mut chars = rest.chars();
            let heading = matches!(chars.next(), Some('h' | 'H'))
                && chars.next().is_some_and(|c| c.is_ascii_digit())
                && chars.next() == Some('>');
            heading.then_some(3)
        })?;
    let matched = tag.get(..2 + name).unwrap_or(tag);
    Some((matched.len(), format!("{matched} ")))
}

/// `/(<li[^>]*>)/i`, with a bullet after.
fn list_item(tag: &str) -> Option<(usize, String)> {
    if !starts_ci(tag, "<li") {
        return None;
    }
    let end = tag.find('>')?;
    let matched = tag.get(..=end).unwrap_or(tag);
    Some((matched.len(), format!("{matched}\u{2022} ")))
}

/// `Schema\HTML_Helper::smart_strip_tags( $html )`; PHP's empty strings,
/// `''` and `'0'`, are left empty.
pub fn smart_strip_tags(html: &str, wp: &dyn Wp) -> String {
    if html.is_empty() || html == "0" {
        return String::new();
    }
    let html = html.replace(['\r', '\n'], " ");
    let html = each_tag(&html, br);
    let html = each_tag(&html, closing);
    let html = each_tag(&html, list_item);
    let html = wp.strip_all_tags(&html, false);
    let mut out = String::with_capacity(html.len());
    let mut space = false;
    for c in html.chars() {
        if matches!(c, ' ' | '\t' | '\n' | '\u{b}' | '\u{c}' | '\r') {
            space = true;
            continue;
        }
        if space {
            out.push(' ');
            space = false;
        }
        out.push(c);
    }
    if space {
        out.push(' ');
    }
    String::from(trim(&out))
}

/// PHP's `str_word_count( $text )`.
pub fn str_word_count(text: &str) -> u64 {
    let bytes = text.as_bytes();
    let start = usize::from(matches!(bytes.first(), Some(b'\'' | b'-')));
    let end = bytes.len() - usize::from(bytes.last() == Some(&b'-'));
    let words = bytes.get(start..end.max(start)).unwrap_or_default();
    let word = |b: &u8| b.is_ascii_alphabetic() || matches!(b, b'\'' | b'-');
    let mut count = 0;
    let mut in_word = false;
    for b in words {
        let is = word(b);
        if is && !in_word {
            count += 1;
        }
        in_word = is;
    }
    count
}

/// Whether `text` has a letter of Russian's lower case range, either case.
fn cyrillic(text: &str) -> bool {
    text.chars()
        .any(|c| ('\u{430}'..='\u{44f}').contains(&c) || ('\u{410}'..='\u{42f}').contains(&c))
}

/// `@<(pre|code)[^>]*?>.*?</\1>@si` removed.
fn without_code(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    'scan: while let Some(at) = rest.find('<') {
        let from = rest.get(at..).unwrap_or_default();
        for name in ["pre", "code"] {
            if !starts_ci(from.get(1..).unwrap_or_default(), name) {
                continue;
            }
            let Some(open) = from.find('>') else { continue };
            let close = format!("</{name}>");
            // From the tag's `>`, where its closing tag cannot start.
            let body = from.get(open..).unwrap_or_default();
            let lower = body.to_ascii_lowercase();
            if let Some(end) = lower.find(&close) {
                out.push_str(rest.get(..at).unwrap_or_default());
                rest = body.get(end + close.len()..).unwrap_or_default();
                continue 'scan;
            }
        }
        out.push_str(rest.get(..=at).unwrap_or_default());
        rest = rest.get(at + 1..).unwrap_or_default();
    }
    out.push_str(rest);
    out
}

/// `Article::word_count( $content, $title )`: none where the text is
/// Russian or Ukrainian, whose letter list is not ported.
pub fn article_word_count(content: &str, title: &str, wp: &dyn Wp) -> Result<u64, String> {
    let text = without_code(&format!("{title} {content}")).replace("><", "> <");
    let text = wp.strip_all_tags(&text, false);
    if cyrillic(&text) {
        return Err(String::from("the Cyrillic word count is not ported"));
    }
    // `htmlentities()` and its entities removed: only ASCII letters and
    // hyphens are left to count, `'` included, which becomes `&#039;`.
    let kept: String = text
        .chars()
        .map(|c| match c {
            c if c.is_ascii_alphabetic() || c == '-' => c,
            _ => ' ',
        })
        .collect();
    Ok(str_word_count(&kept))
}

/// `Indexable_Presentation::generate_estimated_reading_time_minutes()`
/// without a stored estimate: the words of the content at 200 a minute.
pub fn reading_minutes(content: &str, wp: &dyn Wp) -> u64 {
    (str_word_count(&wp.strip_all_tags(content, false)) + 100) / 200
}

#[cfg(test)]
mod tests;
