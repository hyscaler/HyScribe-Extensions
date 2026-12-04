// SPDX-License-Identifier: AGPL-3.0-or-later

//! Which sitemap a request asks for: the options string of the `xml_sitemap`
//! query var and `change_url_to_required()`, which reads the file name again.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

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
    let rest = text.get(start..)?;
    let len = rest
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(rest.len());
    rest.get(..len)
}

/// `change_url_to_required()` of the request's path (with its leading
/// slash): the options its file name asks for, none for any other.
pub fn required(path: &str, name: &str, taxonomy_exists: impl Fn(&str) -> bool) -> Option<String> {
    let current = path.strip_prefix('/').filter(|c| !c.is_empty())?;
    let pieces: Vec<&str> = current.split('.').collect();
    let extension = *pieces.get(1)?;
    if !matches!(extension, "xml" | "html") {
        return None;
    }
    let first = *pieces.first()?;
    let mut split: Vec<String> = if !name.is_empty() && first == name {
        alloc::vec![format!("{name}.{extension}")]
    } else if first.contains("-misc") {
        alloc::vec!["sitemap".to_string(), extension.to_string()]
    } else {
        current.split("-sitemap").map(String::from).collect()
    };
    let head = split.first_mut()?;
    if let Some((_, last)) = head.clone().rsplit_once('/') {
        *head = last.to_string();
    }
    if head.contains("authors")
        && let Some((_, last)) = head.clone().rsplit_once('-')
    {
        *head = last.to_string();
    }
    let tail = split.get(1)?;
    let number = digits(tail).unwrap_or("1");
    let head = split.first()?.as_str();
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
