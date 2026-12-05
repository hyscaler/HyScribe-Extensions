// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the plugin's `wp_kses_wf()` makes of the text and markup it prints:
//! `wp_kses( $html, wp_kses_allowed_html( 'post' ) with the plugin's tags )`.
//!
//! The SDK gives a plugin no `wp_kses()`, so the port filters the markup it
//! can reproduce byte for byte (text, and the common tags with their
//! `style`, `class`, `id`, `title`, `href` and `target`) and flattens any
//! other markup to its text, which is safe and never more than KSES keeps.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format;

use crate::entities::normalize;

/// What the host answers for the markup the port cannot filter itself.
pub trait Wp {
    /// `esc_url( $url )`.
    fn esc_url(&self, url: &str) -> String;
    /// `wp_strip_all_tags( $text )`.
    fn strip_tags(&self, text: &str) -> String;
}

/// `style` properties `safecss_filter_attr()` lets through.
const PROPERTIES: &[&str] = &[
    "background",
    "background-color",
    "background-image",
    "background-position",
    "background-repeat",
    "background-size",
    "background-attachment",
    "background-blend-mode",
    "border",
    "border-radius",
    "border-width",
    "border-color",
    "border-style",
    "border-right",
    "border-right-color",
    "border-right-style",
    "border-right-width",
    "border-bottom",
    "border-bottom-color",
    "border-bottom-left-radius",
    "border-bottom-right-radius",
    "border-bottom-style",
    "border-bottom-width",
    "border-left",
    "border-left-color",
    "border-left-style",
    "border-left-width",
    "border-top",
    "border-top-color",
    "border-top-left-radius",
    "border-top-right-radius",
    "border-top-style",
    "border-top-width",
    "border-spacing",
    "border-collapse",
    "caption-side",
    "columns",
    "column-count",
    "column-fill",
    "column-gap",
    "column-rule",
    "column-span",
    "column-width",
    "display",
    "color",
    "filter",
    "font",
    "font-family",
    "font-size",
    "font-style",
    "font-variant",
    "font-weight",
    "letter-spacing",
    "line-height",
    "text-align",
    "text-decoration",
    "text-indent",
    "text-transform",
    "white-space",
    "height",
    "min-height",
    "max-height",
    "width",
    "min-width",
    "max-width",
    "margin",
    "margin-right",
    "margin-bottom",
    "margin-left",
    "margin-top",
    "margin-block-start",
    "margin-block-end",
    "margin-inline-start",
    "margin-inline-end",
    "padding",
    "padding-right",
    "padding-bottom",
    "padding-left",
    "padding-top",
    "padding-block-start",
    "padding-block-end",
    "padding-inline-start",
    "padding-inline-end",
    "flex",
    "flex-basis",
    "flex-direction",
    "flex-flow",
    "flex-grow",
    "flex-shrink",
    "flex-wrap",
    "gap",
    "row-gap",
    "grid-template-columns",
    "grid-auto-columns",
    "grid-column-start",
    "grid-column-end",
    "grid-column",
    "grid-column-gap",
    "grid-template-rows",
    "grid-auto-rows",
    "grid-row-start",
    "grid-row-end",
    "grid-row",
    "grid-row-gap",
    "grid-gap",
    "justify-content",
    "justify-items",
    "justify-self",
    "align-content",
    "align-items",
    "align-self",
    "clear",
    "cursor",
    "direction",
    "float",
    "list-style-type",
    "object-fit",
    "object-position",
    "opacity",
    "overflow",
    "vertical-align",
    "writing-mode",
    "position",
    "top",
    "right",
    "bottom",
    "left",
    "z-index",
    "box-shadow",
    "aspect-ratio",
    "container-type",
    "fill",
    "fill-opacity",
    "fill-rule",
    "stroke",
    "stroke-dasharray",
    "stroke-dashoffset",
    "stroke-linecap",
    "stroke-linejoin",
    "stroke-miterlimit",
    "stroke-opacity",
    "stroke-width",
    "color-interpolation",
    "color-interpolation-filters",
    "paint-order",
    "stop-color",
    "stop-opacity",
    "flood-color",
    "flood-opacity",
    "lighting-color",
    "marker",
    "marker-end",
    "marker-mid",
    "marker-start",
    "clip-path",
    "clip-rule",
    "mask",
    "mask-type",
    "word-spacing",
    "text-anchor",
    "unicode-bidi",
    "font-size-adjust",
    "font-stretch",
    "transform",
    "transform-origin",
    "pointer-events",
    "visibility",
    "text-rendering",
    "image-rendering",
    "shape-rendering",
    "color-rendering",
    "vector-effect",
    "dominant-baseline",
];

/// `safecss_filter_attr()` for declarations the port can judge: a property
/// KSES allows whose text holds none of `\ ( & = }` or a comment. What
/// KSES would keep with a function or a custom property is dropped.
pub fn safe_css(css: &str) -> String {
    let css: String = css
        .chars()
        .filter(|c| !matches!(c, '\0' | '\n' | '\r' | '\t'))
        .collect();
    let mut kept = String::new();
    for item in css.trim().split(';') {
        if item.is_empty() {
            continue;
        }
        let item = item.trim();
        let allowed = match item.split_once(':') {
            None => true,
            Some((property, _)) => PROPERTIES.contains(&property.trim()),
        };
        let clean = !item.contains(['\\', '(', '&', '=', '}']) && !item.contains("/*");
        if allowed && clean {
            if !kept.is_empty() {
                kept.push(';');
            }
            kept.push_str(item);
        }
    }
    kept
}

/// `$text` after `wp_kses()` for text with no `<`: the entities
/// normalized and each `>` written as `&gt;`.
fn text(content: &str) -> String {
    let content: String = content.chars().filter(|&c| c != '\0').collect();
    normalize(&content).replace('>', "&gt;")
}

/// The tags the port filters itself, with the attributes each allows
/// beyond `style`, `class` and `id`: `title` where the plugin's own tag
/// lists keep it, `href` and `target` on links.
fn extras(tag: &str) -> Option<&'static [&'static str]> {
    match tag {
        "p" | "strong" | "b" | "em" | "i" | "u" | "br" | "ul" | "ol" | "small" | "sub" | "sup"
        | "h1" | "h3" | "h4" | "h5" | "h6" => Some(&["title"]),
        "span" | "div" | "h2" | "li" => Some(&[]),
        "a" => Some(&["href", "target"]),
        "img" => Some(&["title", "src", "alt", "width", "height"]),
        _ => None,
    }
}

/// An attribute value as the HTML API reads it, over text whose `&` are
/// already entities: `&amp;`, `&lt;`, `&gt;`, `&quot;` and the numeric ones;
/// `None` for another named one.
fn decode(value: &str) -> Option<String> {
    let mut out = String::new();
    let mut rest = value;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at + 1..).unwrap_or_default();
        let end = after.find(';').unwrap_or(after.len());
        let name = after.get(..end).unwrap_or_default();
        let decoded = match name {
            "amp" => '&',
            "lt" => '<',
            "gt" => '>',
            "quot" => '"',
            numeric => {
                let digits = numeric.strip_prefix('#')?;
                let code = match digits.strip_prefix(['x', 'X']) {
                    Some(hex) => u32::from_str_radix(hex, 16).unwrap_or(0),
                    None => digits.parse().unwrap_or(0),
                };
                char::from_u32(code).unwrap_or('\u{fffd}')
            }
        };
        out.push(decoded);
        rest = after.get(end + 1..).unwrap_or_default();
    }
    out.push_str(rest);
    Some(out)
}

/// A link target KSES keeps unchanged: relative, or `http`, `https`,
/// `mailto` or `tel`.
fn safe_link(url: &str) -> bool {
    let url = url.trim();
    let lower = url.to_ascii_lowercase();
    let scheme = ["http://", "https://", "mailto:", "tel:"]
        .iter()
        .any(|s| lower.starts_with(s));
    let relative = !url
        .chars()
        .take_while(|c| !matches!(c, '/' | '?' | '#'))
        .any(|c| c == ':');
    (scheme || relative) && !url.chars().any(|c| c.is_control())
}

/// `wp_kses_bad_protocol()` for `javascript:`: the protocol is removed,
/// as often as it repeats, and the rest kept.
fn without_script_protocol(url: &str) -> String {
    let mut url = url.trim_start();
    while let Some((scheme, rest)) = url.split_once(':') {
        if !scheme.eq_ignore_ascii_case("javascript") {
            break;
        }
        url = rest.trim_start();
    }
    url.into()
}

/// One attribute of a tag, kept as `name="value"`, dropped (`Some(None)`)
/// or beyond the port (`None`).
fn attribute(tag: &str, name: &str, raw: &str) -> Option<Option<String>> {
    if name.starts_with("on") {
        return Some(None);
    }
    let allowed = matches!(name, "style" | "class" | "id")
        || extras(tag).is_some_and(|extra| extra.contains(&name));
    if !allowed {
        return None;
    }
    let mut value = decode(&normalize(raw))?;
    if matches!(name, "href" | "src") {
        value = without_script_protocol(&value);
    }
    if matches!(name, "href" | "src") && !safe_link(&value) {
        return None;
    }
    let value = if name == "style" {
        let css = safe_css(&value);
        if css.is_empty() {
            return Some(None);
        }
        css
    } else {
        value
    };
    Some(Some(alloc::format!(
        "{name}=\"{}\"",
        format::esc_attr(&value)
    )))
}

/// A closing tag name KSES drops with the tag alone: lowercase letters and digits.
fn plain_name(name: &str) -> bool {
    !name.is_empty()
        && name
            .bytes()
            .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit())
}

/// A tag at the start of `markup` (which begins with `<`) and its length.
fn tag(markup: &str) -> Option<(String, usize)> {
    let end = markup.find('>')? + 1;
    let inner = markup.get(1..end - 1).unwrap_or_default();
    if let Some(name) = inner.strip_prefix('/') {
        if extras(name).is_none() {
            return plain_name(name).then(|| (String::new(), end));
        }
        return Some((alloc::format!("</{name}>"), end));
    }
    let name_len = inner
        .bytes()
        .take_while(|b| b.is_ascii_lowercase() || b.is_ascii_digit())
        .count();
    let name = inner.get(..name_len).unwrap_or_default();
    if extras(name).is_none() {
        let rest = inner.get(name_len..).unwrap_or_default();
        let plain = name_len > 0
            && !rest.contains(['"', '\''])
            && rest
                .chars()
                .next()
                .is_none_or(|c| c.is_ascii_whitespace() || c == '/');
        return plain.then(|| (String::new(), end));
    }
    let mut rest = inner.get(name_len..).unwrap_or_default();
    let mut out = alloc::format!("<{name}");
    let mut seen: Vec<&str> = Vec::new();
    loop {
        let trimmed = rest.trim_start();
        if trimmed.is_empty() || trimmed == "/" {
            if trimmed == "/" {
                out.push_str(" /");
            }
            out.push('>');
            return Some((out, end));
        }
        if trimmed.len() == rest.len() {
            return None;
        }
        let key_len = trimmed.bytes().take_while(u8::is_ascii_lowercase).count();
        let key = trimmed.get(..key_len).unwrap_or_default();
        let after = trimmed
            .get(key_len..)
            .unwrap_or_default()
            .strip_prefix("=\"")?;
        let close = after.find('"')?;
        let raw = after.get(..close).unwrap_or_default();
        if key.is_empty() || raw.contains('<') || seen.contains(&key) {
            return None;
        }
        seen.push(key);
        if let Some(kept) = attribute(name, key, raw)? {
            out.push(' ');
            out.push_str(&kept);
        }
        rest = after.get(close + 1..).unwrap_or_default();
    }
}

/// `wp_kses( $html, ... )`'s answer where the port can give it.
fn filter(markup: &str) -> Option<String> {
    let mut out = String::new();
    let mut rest = markup;
    while let Some(at) = rest.find('<') {
        out.push_str(&text(rest.get(..at).unwrap_or_default()));
        let (kept, used) = tag(rest.get(at..).unwrap_or_default())?;
        out.push_str(&kept);
        rest = rest.get(at + used..).unwrap_or_default();
    }
    out.push_str(&text(rest));
    Some(out)
}

/// What `wp_kses_wf( $html )` prints: the markup filtered, or where the
/// port cannot reproduce KSES, the text of it.
pub fn kses<W: Wp>(wp: &W, markup: &str) -> String {
    if !markup.contains('<') {
        return text(markup);
    }
    filter(markup).unwrap_or_else(|| text(&wp.strip_tags(markup)))
}

#[cfg(test)]
mod tests;
