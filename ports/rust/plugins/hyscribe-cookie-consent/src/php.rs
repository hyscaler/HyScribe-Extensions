// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP and WordPress string functions the plugin's code applies to its
//! settings and contents: `sanitize_text_field()`, `sanitize_hex_color()`,
//! `cky_sanitize_color()` and the rest, over PHP arrays as [`Json`].

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format;

use crate::entities::normalize;
use crate::json::Json;

/// The host's functions the port cannot run itself.
pub trait Wp {
    /// `wp_strip_all_tags( $text )`.
    fn strip_tags(&self, text: &str) -> String;
    /// `esc_url( $url )`.
    fn esc_url(&self, url: &str) -> String;
}

/// `wp_pre_kses_less_than()`: a `<` that opens no tag becomes `&lt;`.
fn pre_kses_less_than(text: &str) -> String {
    let mut out = String::new();
    let mut rest = text;
    while let Some(at) = rest.find('<') {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let after = from.get(1..).unwrap_or_default();
        let len = after.find(['<', '>']).map_or(after.len(), |end| {
            if after.as_bytes().get(end) == Some(&b'>') {
                end + 1
            } else {
                end
            }
        });
        let (inside, tail) = after.split_at(len);
        if inside.ends_with('>') {
            out.push('<');
            out.push_str(inside);
        } else {
            out.push_str(&format::esc_html(&format!("<{inside}")));
        }
        rest = tail;
    }
    out.push_str(rest);
    out
}

/// `sanitize_text_field( $text )` without its filter.
pub fn sanitize_text_field(wp: &impl Wp, text: &str) -> String {
    clean(wp, text, false)
}

/// `sanitize_textarea_field( $text )` without its filter: line breaks kept.
pub fn sanitize_textarea_field(wp: &impl Wp, text: &str) -> String {
    clean(wp, text, true)
}

fn clean(wp: &impl Wp, text: &str, keep_newlines: bool) -> String {
    let mut filtered = String::from(text);
    if filtered.contains('<') {
        filtered = wp.strip_tags(&pre_kses_less_than(&filtered));
        filtered = filtered.replace("<\n", "&lt;\n");
    }
    let mut collapsed = String::new();
    let mut space = false;
    for c in filtered.chars() {
        if !keep_newlines && matches!(c, '\r' | '\n' | '\t' | ' ') {
            space = true;
            continue;
        }
        if space {
            collapsed.push(' ');
            space = false;
        }
        collapsed.push(c);
    }
    if space {
        collapsed.push(' ');
    }
    let mut filtered = String::from(collapsed.trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b']));
    let mut found = false;
    while let Some(at) = octet(&filtered) {
        filtered.replace_range(at..at + 3, "");
        found = true;
    }
    if found {
        let mut squeezed = String::new();
        for part in filtered.split(' ').filter(|part| !part.is_empty()) {
            if !squeezed.is_empty() {
                squeezed.push(' ');
            }
            squeezed.push_str(part);
        }
        filtered = squeezed;
        filtered = String::from(filtered.trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b']));
    }
    filtered
}

/// Where the first percent-encoded octet (`%` and two hex digits) starts.
fn octet(text: &str) -> Option<usize> {
    let bytes = text.as_bytes();
    (0..bytes.len().saturating_sub(2)).find(|&at| {
        bytes.get(at) == Some(&b'%')
            && bytes
                .get(at + 1..at + 3)
                .is_some_and(|pair| pair.iter().all(u8::is_ascii_hexdigit))
    })
}

/// `cky_sanitize_text( $value )`: strings cleaned, arrays cleaned in place,
/// numbers and booleans turned into the cleaned text of their conversion.
pub fn sanitize_text(wp: &impl Wp, value: &Json) -> Json {
    match value {
        Json::List(items) => Json::List(items.iter().map(|item| sanitize_text(wp, item)).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(key, item)| (key.clone(), sanitize_text(wp, item)))
                .collect(),
        ),
        Json::Null => Json::Null,
        scalar => Json::Str(sanitize_text_field(
            wp,
            &scalar.scalar_text().unwrap_or_default(),
        )),
    }
}

/// `cky_sanitize_bool( $value )`.
pub fn sanitize_bool(value: &Json) -> bool {
    match value {
        Json::Str(text) => {
            let lower = text.to_ascii_lowercase();
            !(lower == "false" || lower == "0" || lower.is_empty())
        }
        Json::Null | Json::Bool(false) => false,
        Json::Bool(true) => true,
        Json::Num(n) => n.parse::<f64>().is_ok_and(|n| n != 0.0),
        Json::List(items) => !items.is_empty(),
        Json::Map(entries) => !entries.is_empty(),
    }
}

/// `sanitize_hex_color( $color )`: none where PHP answers `null`.
pub fn sanitize_hex_color(color: &str) -> Option<String> {
    if color.is_empty() {
        return Some(String::new());
    }
    let digits = color.strip_prefix('#')?;
    let digits = digits.strip_suffix('\n').unwrap_or(digits);
    let valid = matches!(digits.len(), 3 | 6) && digits.bytes().all(|b| b.is_ascii_hexdigit());
    valid.then(|| String::from(color))
}

/// The integer `sscanf()` reads for `%d` at `text`, and what follows it.
fn scan_int(text: &str) -> Option<(i64, &str)> {
    let text = text.trim_start();
    let digits = text
        .char_indices()
        .take_while(|&(at, c)| c.is_ascii_digit() || (at == 0 && (c == '-' || c == '+')))
        .count();
    let (number, rest) = text.split_at(digits);
    number.parse().ok().map(|n| (n, rest))
}

/// The float `sscanf()` reads for `%f` at `text`.
fn scan_float(text: &str) -> Option<f64> {
    numeric_prefix(text.trim_start()).0.parse().ok()
}

/// A float as PHP converts it to text: 14 significant digits, in
/// scientific notation from `1.0E+14` and below `1.0E-4`.
fn float_text(value: f64) -> String {
    if value == 0.0 {
        return String::from(if value.is_sign_negative() { "-0" } else { "0" });
    }
    let scientific = format!("{value:.13e}");
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or_default();
    let exponent: i32 = exponent.parse().unwrap_or(0);
    if !(-4..14).contains(&exponent) {
        let mantissa = mantissa.trim_end_matches('0');
        let mantissa = if mantissa.ends_with('.') {
            format!("{mantissa}0")
        } else {
            String::from(mantissa)
        };
        return format!("{mantissa}E{exponent:+}");
    }
    let decimals = usize::try_from(13 - exponent).unwrap_or(0);
    let fixed = format!("{value:.decimals$}");
    if fixed.contains('.') {
        String::from(fixed.trim_end_matches('0').trim_end_matches('.'))
    } else {
        fixed
    }
}

/// `cky_sanitize_color( $value )`.
pub fn sanitize_color(wp: &impl Wp, value: &Json) -> Json {
    let text = value.scalar_text().unwrap_or_default();
    if text.eq_ignore_ascii_case("transparent") {
        return Json::Str(sanitize_text_field(wp, &text));
    }
    if !text.contains("rgba") {
        return sanitize_hex_color(&text).map_or(Json::Null, Json::Str);
    }
    let mut numbers: Vec<String> = Vec::new();
    let mut rest = text.strip_prefix("rgba(");
    for _ in 0..3 {
        let Some((n, tail)) = rest.and_then(scan_int) else {
            rest = None;
            break;
        };
        numbers.push(format!("{n}"));
        rest = tail.strip_prefix(',');
    }
    let alpha = rest.and_then(scan_float).map(float_text);
    let get = |at: usize| numbers.get(at).cloned().unwrap_or_default();
    Json::Str(format!(
        "rgba({},{},{},{})",
        get(0),
        get(1),
        get(2),
        alpha.unwrap_or_default()
    ))
}

/// `stripslashes( $text )`.
pub fn stripslashes(text: &str) -> String {
    let mut out = String::new();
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

/// `wp_kses( $text, $allowed )` over the text of the plugin's settings:
/// entities normalised, and every tag dropped with its attributes, its
/// text kept. The SDK has no `wp_kses()`, so the tags KSES would let
/// through (`cky_allowed_html()`) are dropped too.
pub fn kses(text: &str) -> String {
    let text = normalize(&text.replace('\0', ""));
    let text = pre_kses_less_than(&text);
    let mut out = String::new();
    let mut rest = text.as_str();
    while let Some(at) = rest.find(['<', '>']) {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        if from.starts_with('>') {
            out.push_str("&gt;");
            rest = from.get(1..).unwrap_or_default();
            continue;
        }
        if from.starts_with("<!--") {
            let end = from.find("-->").map_or(from.len(), |end| end + 3);
            out.push_str(&comment(from.get(..end).unwrap_or_default()));
            rest = from.get(end..).unwrap_or_default();
        } else {
            let end = from.find('>').map_or(from.len(), |end| end + 1);
            rest = from.get(end..).unwrap_or_default();
        }
    }
    out.push_str(rest);
    out
}

/// A comment as KSES keeps it: its text cleaned until it no longer changes,
/// runs of dashes cut to one, and no dash before the end.
fn comment(piece: &str) -> String {
    let mut text = piece.replace("<!--", "").replace("-->", "");
    loop {
        let cleaned = kses(&text);
        if cleaned == text {
            break;
        }
        text = cleaned;
    }
    if text.is_empty() {
        return text;
    }
    let mut single = String::new();
    for c in text.chars() {
        if !(c == '-' && single.ends_with('-')) {
            single.push(c);
        }
    }
    format!("<!--{}-->", single.strip_suffix('-').unwrap_or(&single))
}

/// `absint( $value )`: PHP's `(int)` of a number or of the numeric start of
/// text (`7abc` is 7, `1e3` is 1000), without its sign.
pub fn absint(value: &Json) -> i64 {
    let text = value.scalar_text().unwrap_or_default();
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (number, float) = numeric_prefix(text);
    if number.is_empty() {
        0
    } else if float {
        let number = number.parse::<f64>().unwrap_or(0.0);
        if number.is_finite() {
            (number as i64).saturating_abs()
        } else {
            0
        }
    } else {
        number
            .parse::<i64>()
            .map_or_else(|_| i64::MAX, |n| n.saturating_abs())
    }
}

/// The start of `text` that PHP reads as a number, and whether it has a
/// fraction or an exponent.
fn numeric_prefix(text: &str) -> (&str, bool) {
    let bytes = text.as_bytes();
    let digits = |from: usize| {
        bytes.get(from..).map_or(0, |rest| {
            rest.iter().take_while(|b| b.is_ascii_digit()).count()
        })
    };
    let sign = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let whole = digits(sign);
    let mut end = sign + whole;
    let mut float = false;
    let fraction = if bytes.get(end) == Some(&b'.') {
        digits(end + 1)
    } else {
        0
    };
    if fraction > 0 || (whole > 0 && bytes.get(end) == Some(&b'.')) {
        end += 1 + fraction;
        float = true;
    }
    if whole + fraction == 0 {
        return ("", false);
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let exp_sign = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exp = digits(end + 1 + exp_sign);
        if exp > 0 {
            end += 1 + exp_sign + exp;
            float = true;
        }
    }
    (text.get(..end).unwrap_or_default(), float)
}

/// `html_entity_decode( $text, ENT_QUOTES, 'UTF-8' )` for `&amp;`, `&lt;`,
/// `&gt;`, `&quot;` and numeric references. PHP decodes every HTML 4.01 name.
pub fn html_entity_decode(text: &str) -> String {
    let mut out = String::new();
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let end = from.find(';').filter(|&end| end <= 10);
        let decoded = end.and_then(|end| entity(from.get(1..end).unwrap_or_default()));
        match (decoded, end) {
            (Some(c), Some(end)) => {
                out.push(c);
                rest = from.get(end + 1..).unwrap_or_default();
            }
            _ => {
                out.push('&');
                rest = from.get(1..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    out
}

fn entity(name: &str) -> Option<char> {
    match name {
        "amp" => Some('&'),
        "lt" => Some('<'),
        "gt" => Some('>'),
        "quot" => Some('"'),
        _ => {
            let digits = name.strip_prefix('#')?;
            let code = match digits.strip_prefix(['x', 'X']) {
                Some(hex) => u32::from_str_radix(hex, 16).ok()?,
                None => digits.parse().ok()?,
            };
            let allowed = matches!(code, 0x09 | 0x0a | 0x0d | 0x20..=0x7e | 0xa0..=0xd7ff | 0xe000..=0x10ffff);
            char::from_u32(code).filter(|_| allowed)
        }
    }
}

/// `sanitize_title( $title )` for a slug that is already one: lower case
/// letters, digits, `-`, `_` and percent-encoded octets stay, the rest is
/// turned into dashes as `sanitize_title_with_dashes()` does, without its
/// transliteration of accented letters.
pub fn sanitize_title(title: &str) -> String {
    let mut utf8 = String::new();
    for (at, c) in title.char_indices() {
        let octet = title
            .as_bytes()
            .get(at + 1..at + 3)
            .is_some_and(|pair| pair.iter().all(u8::is_ascii_hexdigit));
        if c == '%' && !octet {
            continue;
        }
        if c.is_ascii() {
            utf8.push(c);
        } else {
            let mut buffer = [0u8; 4];
            for byte in c.encode_utf8(&mut buffer).bytes() {
                utf8.push_str(&format!("%{byte:02x}"));
            }
        }
    }
    let mut lower = utf8.to_ascii_lowercase();
    let dashes = [
        "%c2%a0",
        "%e2%80%93",
        "%e2%80%94",
        "&nbsp;",
        "&#160;",
        "&ndash;",
    ];
    for dash in dashes
        .into_iter()
        .chain(["&#8211;", "&mdash;", "&#8212;", "/"])
    {
        lower = lower.replace(dash, "-");
    }
    while let Some(start) = lower.find('&') {
        let Some(end) = lower.get(start + 2..).and_then(|rest| rest.find(';')) else {
            break;
        };
        lower.replace_range(start..start + 2 + end + 1, "");
    }
    let lower = lower.replace('.', "-");
    let kept: String = lower
        .chars()
        .filter(|c| {
            c.is_ascii_lowercase() || c.is_ascii_digit() || matches!(c, '%' | ' ' | '_' | '-')
        })
        .collect();
    let mut dashed = String::new();
    for c in kept.chars() {
        let c = if c == ' ' { '-' } else { c };
        if c == '-' && dashed.ends_with('-') {
            continue;
        }
        dashed.push(c);
    }
    String::from(dashed.trim_matches('-'))
}

#[cfg(test)]
mod tests;
