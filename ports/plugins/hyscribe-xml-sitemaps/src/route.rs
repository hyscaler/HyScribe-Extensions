// SPDX-License-Identifier: AGPL-3.0-or-later

//! Which sitemap a request asks for: the options string of the `xml_sitemap`
//! query var and `change_url_to_required()`, which reads the file name again.

use alloc::format;
use alloc::string::{String, ToString};

/// The options of a request, `params=...;html=true;zip=true`.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Options {
    /// `params`: empty for the index.
    pub params: String,
    /// `html` is set and truthy.
    pub html: bool,
    /// `html` is exactly `true`.
    pub html_true: bool,
    /// `zip` is set and truthy.
    pub zip: bool,
}

/// PHP's truth of a string.
fn truthy(text: &str) -> bool {
    !text.is_empty() && text != "0"
}

/// `show_sitemap()`'s reading of the options: `;` between pairs, `=` inside
/// one, a pair without a value left unset.
pub fn parse_options(options: &str) -> Options {
    let mut found = Options::default();
    for pair in options.split(';') {
        let mut parts = pair.split('=');
        let (Some(key), Some(value)) = (parts.next(), parts.next()) else {
            continue;
        };
        match key {
            "params" => found.params = value.to_string(),
            "html" => {
                found.html = truthy(value);
                found.html_true = value == "true";
            }
            "zip" => found.zip = truthy(value),
            _ => {}
        }
    }
    found
}

/// The first run of digits of `text`.
fn digits(text: &str) -> Option<&str> {
    let start = text.find(|c: char| c.is_ascii_digit())?;
    let rest = text.get(start..).unwrap_or_default();
    let len = rest
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(rest.len());
    rest.get(..len)
}

/// `change_url_to_required()` of the request's path (with its leading
/// slash): the options its file name asks for, none for any other.
pub fn required(path: &str, name: &str, taxonomy_exists: impl Fn(&str) -> bool) -> Option<String> {
    let current = path.strip_prefix('/').filter(|c| !c.is_empty())?;
    let mut pieces = current.split('.');
    let first = pieces.next().unwrap_or_default();
    let extension = pieces.next()?;
    if !matches!(extension, "xml" | "html") {
        return None;
    }
    let (mut head, tail) = if !name.is_empty() && first == name {
        (format!("{name}.{extension}"), None)
    } else if first.contains("-misc") {
        ("sitemap".to_string(), Some(extension))
    } else {
        let mut parts = current.split("-sitemap");
        (parts.next().unwrap_or_default().to_string(), parts.next())
    };
    if let Some((_, last)) = head.clone().rsplit_once('/') {
        head = last.to_string();
    }
    if head.contains("authors")
        && let Some((_, last)) = head.clone().rsplit_once('-')
    {
        head = last.to_string();
    }
    let number = digits(tail?).unwrap_or("1");
    let head = head.as_str();
    Some(match head {
        "sitemap" => "params=misc".to_string(),
        "post_tag" | "category" => format!("params=tax-{head}-{number}"),
        _ if taxonomy_exists(head) => format!("params=tax-{head}-{number}"),
        "productcat" => format!("params=productcat-{number}"),
        "authors" | "archives" => format!("params={head}"),
        "producttags" => format!("params=producttags-{number}"),
        _ => format!("params=pt-{head}-p{number}-2023-11"),
    })
}

#[cfg(test)]
mod tests;
