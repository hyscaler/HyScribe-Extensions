// SPDX-License-Identifier: AGPL-3.0-or-later

//! The two URLs All in One SEO keeps for a page: `getUrl()`, which names
//! the schema's nodes, and `canonicalUrl()`, for the canonical link and
//! `og:url`, as they follow the permalink structure.

use alloc::format;
use alloc::string::String;

/// The query variables whose pair is the whole query string of a plain-permalink request.
const KEYS: [&str; 6] = ["p", "page_id", "cat", "tag", "author", "s"];

/// `untrailingslashit()`.
fn untrail(url: &str) -> &str {
    url.trim_end_matches(['/', '\\'])
}

/// `user_trailingslashit()` of a URL under permalink structure `structure`.
fn user_trailing(url: &str, structure: &str) -> String {
    match structure.ends_with('/') {
        true => format!("{}/", untrail(url)),
        false => String::from(untrail(url)),
    }
}

/// `getUrl()` for a page that is not a post: the request's path or, with
/// plain permalinks, its one query pair, under `home`, `home_url( '' )`.
pub fn request(home: &str, request_uri: &str, structure: &str) -> Result<String, String> {
    let host = home.split_once("://").map_or("", |(_, rest)| rest);
    if host.contains('/') {
        return Err(String::from("a site in a folder is not ported"));
    }
    let (path, query) = request_uri.split_once('?').unwrap_or((request_uri, ""));
    if structure.is_empty() {
        let word =
            |s: &str| !s.is_empty() && s.chars().all(|c| c.is_ascii_alphanumeric() || c == '_');
        let pair = query.split_once('=');
        return match (path, query, pair) {
            ("/" | "/index.php", "", _) => Ok(String::from(home)),
            ("/" | "/index.php", _, Some((key, value))) if KEYS.contains(&key) && word(value) => {
                Ok(format!("{home}/?{query}"))
            }
            _ => Err(String::from("the request's query string is not ported")),
        };
    }
    let path = path.trim_matches('/');
    let safe = path
        .chars()
        .all(|c| c.is_ascii_alphanumeric() || matches!(c, '/' | '_' | '-'));
    if !safe || path.starts_with("index.php") {
        return Err(String::from("the request's path is not ported"));
    }
    let url = match path.is_empty() {
        true => String::from(home),
        false => format!("{home}/{path}"),
    };
    Ok(user_trailing(&url, structure))
}

/// `maybeRemoveTrailingSlash()` of a canonical URL, `home` whether the
/// page is the posts' home page.
pub fn canonical(url: &str, structure: &str, home: bool) -> String {
    let mut url = String::from(url);
    if !structure.is_empty() && !home && !structure.ends_with('/') {
        url = String::from(untrail(&url));
    }
    if url.contains('?') {
        url = String::from(untrail(&url));
    }
    url
}

#[cfg(test)]
mod tests;
