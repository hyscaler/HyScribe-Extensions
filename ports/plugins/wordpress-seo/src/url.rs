// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP and WordPress URL functions the sitemap renderer and the post
//! sitemap call: `parse_url()` as PHP 8.4 splits a string, `wp_parse_url()`,
//! `filter_var( $url, FILTER_VALIDATE_URL )`, `get_link_type()` and the
//! RFC 3986 re-encoding of a URL that does not validate.

use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt::Write;

/// The components of a URL that PHP's `parse_url()` gives.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Parts {
    /// The scheme.
    pub scheme: Option<String>,
    /// The user.
    pub user: Option<String>,
    /// The password.
    pub pass: Option<String>,
    /// The host.
    pub host: Option<String>,
    /// The path.
    pub path: Option<String>,
    /// The query.
    pub query: Option<String>,
}

/// Where `parse_url()` goes on after its scheme or port is parsed.
enum Step<'a> {
    Host(&'a str, bool),
    Path(&'a str),
}

fn from(text: &str, at: usize) -> &str {
    text.get(at..).unwrap_or_default()
}

fn until(text: &str, at: usize) -> &str {
    text.get(..at).unwrap_or_default()
}

fn at(text: &str, index: usize) -> Option<u8> {
    text.as_bytes().get(index).copied()
}

fn digits(text: &str, from: usize, limit: usize) -> usize {
    text.bytes()
        .skip(from)
        .take(limit)
        .take_while(u8::is_ascii_digit)
        .count()
}

/// `strtol()` on a port: optional space and sign, then digits, in range.
fn port(text: &str) -> Option<()> {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (negative, digits) = match text.as_bytes().first() {
        Some(b'-') => (true, from(text, 1)),
        Some(b'+') => (false, from(text, 1)),
        _ => (false, text),
    };
    let count = digits.bytes().take_while(u8::is_ascii_digit).count();
    let value = until(digits, count).parse::<u64>().ok()?;
    (value <= 65535 && (!negative || value == 0)).then_some(())
}

/// The part after a colon at `colon` that PHP takes for a port.
fn after_port(url: &str, colon: usize) -> Option<Step<'_>> {
    let start = colon + 1;
    let count = digits(url, start, 6);
    let end = start + count;
    if count > 0 && count < 6 && (end == url.len() || at(url, end) == Some(b'/')) {
        port(until(from(url, start), count))?;
        let rest = if url.starts_with("//") {
            from(url, 2)
        } else {
            url
        };
        return Some(Step::Host(rest, true));
    }
    if count == 0 && end == url.len() {
        return None;
    }
    Some(if url.starts_with("//") {
        Step::Host(from(url, 2), false)
    } else {
        Step::Path(url)
    })
}

/// The scheme of `url` before its colon, and where parsing goes on.
fn after_scheme<'a>(url: &'a str, colon: usize, parts: &mut Parts) -> Option<Option<Step<'a>>> {
    let scheme = until(url, colon);
    let valid = scheme
        .bytes()
        .all(|b| b.is_ascii_alphanumeric() || matches!(b, b'+' | b'.' | b'-'));
    let end = url.len();
    if !valid {
        let in_path = until(url, colon).contains(['?', '#']);
        return Some(Some(if colon + 1 < end && !in_path {
            after_port(url, colon)?
        } else if url.starts_with("//") {
            Step::Host(from(url, 2), false)
        } else {
            Step::Path(url)
        }));
    }
    if colon + 1 == end {
        parts.scheme = Some(scheme.to_string());
        return Some(None);
    }
    if at(url, colon + 1) != Some(b'/') {
        let count = digits(url, colon + 1, usize::MAX);
        let stop = colon + 1 + count;
        if (stop == end || at(url, stop) == Some(b'/')) && count + 1 < 7 {
            return Some(Some(after_port(url, colon)?));
        }
        parts.scheme = Some(scheme.to_string());
        return Some(Some(Step::Path(from(url, colon + 1))));
    }
    parts.scheme = Some(scheme.to_string());
    if at(url, colon + 2) != Some(b'/') {
        return Some(Some(Step::Path(from(url, colon + 1))));
    }
    let mut start = colon + 3;
    if scheme.eq_ignore_ascii_case("file") && at(url, colon + 3) == Some(b'/') {
        if at(url, colon + 5) == Some(b':') {
            start = colon + 4;
        }
        return Some(Some(Step::Path(from(url, start))));
    }
    Some(Some(Step::Host(from(url, start), false)))
}

/// What follows the authority: the path, the query and the fragment.
fn path_and_query(rest: &str, parts: &mut Parts) {
    let at_end = rest.is_empty();
    let end = rest.find('#').unwrap_or(rest.len());
    let rest = until(rest, end);
    let split = rest.find('?');
    let path = until(rest, split.unwrap_or(rest.len()));
    parts.query = split.map(|at| from(rest, at + 1).to_string());
    if !path.is_empty() || at_end {
        parts.path = Some(path.to_string());
    }
}

/// The user, password, host and port of the text before a path, as
/// `parse_url()` reads them; `None` when PHP gives up.
fn authority(rest: &str, port_set: bool, parts: &mut Parts) -> Option<usize> {
    let end = rest.find(['/', '?', '#']).unwrap_or(rest.len());
    let mut auth = until(rest, end);
    if let Some(at) = auth.rfind('@') {
        let userinfo = until(auth, at);
        match userinfo.split_once(':') {
            Some((user, pass)) => {
                parts.user = Some(user.to_string());
                parts.pass = Some(pass.to_string());
            }
            None => parts.user = Some(userinfo.to_string()),
        }
        auth = from(auth, at + 1);
    }
    let bracketed = auth.starts_with('[') && auth.ends_with(']');
    let colon = if bracketed { None } else { auth.rfind(':') };
    let host = match colon {
        Some(colon) => {
            let digits = from(auth, colon + 1);
            if !port_set {
                if digits.len() > 5 {
                    return None;
                }
                if !digits.is_empty() {
                    port(digits)?;
                }
            }
            until(auth, colon)
        }
        None => auth,
    };
    if host.is_empty() {
        return None;
    }
    parts.host = Some(host.to_string());
    Some(end)
}

/// PHP's `parse_url( $url )`, `None` where it returns `false`.
pub fn parse_url(url: &str) -> Option<Parts> {
    let mut parts = Parts::default();
    let step = match url.find(':') {
        Some(0) => after_port(url, 0)?,
        Some(colon) => match after_scheme(url, colon, &mut parts)? {
            Some(step) => step,
            None => return Some(parts),
        },
        None if url.starts_with("//") => Step::Host(from(url, 2), false),
        None => Step::Path(url),
    };
    match step {
        Step::Host(rest, port_set) => {
            let end = authority(rest, port_set, &mut parts)?;
            if end < rest.len() {
                path_and_query(from(rest, end), &mut parts);
            }
        }
        Step::Path(rest) => path_and_query(rest, &mut parts),
    }
    Some(parts)
}

/// WordPress's `wp_parse_url( $url )`, which gives a URL without a scheme
/// or a host a placeholder one and takes it off again.
pub fn wp_parse_url(url: &str) -> Option<Parts> {
    if url.starts_with("//") {
        return parse_url(&alloc::format!("placeholder:{url}")).map(|mut parts| {
            parts.scheme = None;
            parts
        });
    }
    if url.starts_with('/') {
        return parse_url(&alloc::format!("placeholder://placeholder{url}")).map(|mut parts| {
            parts.scheme = None;
            parts.host = None;
            parts
        });
    }
    parse_url(url)
}

fn alnum(byte: Option<u8>) -> bool {
    byte.is_some_and(|b| b.is_ascii_alphanumeric())
}

/// `_php_filter_validate_domain()` with `FILTER_FLAG_HOSTNAME`.
fn hostname(domain: &str) -> bool {
    let bytes = domain.as_bytes();
    let trimmed = bytes.strip_suffix(b".").unwrap_or(bytes);
    if trimmed.len() > 253 || !alnum(trimmed.first().copied()) {
        return false;
    }
    trimmed.split(|&b| b == b'.').all(|label| {
        label.len() <= 63
            && label
                .iter()
                .all(|&b| b == b'-' || b.is_ascii_alphanumeric())
            && alnum(label.first().copied())
            && alnum(label.last().copied())
    })
}

fn userinfo(text: &str) -> bool {
    let bytes = text.as_bytes();
    let mut index = 0;
    while let Some(&b) = bytes.get(index) {
        let hex = |at: usize| bytes.get(at).is_some_and(u8::is_ascii_hexdigit);
        if b == b'%' && hex(index + 1) && hex(index + 2) {
            index += 3;
            continue;
        }
        if !(b.is_ascii_alphanumeric() || b"-._~!$&'()*+,;=:".contains(&b)) {
            return false;
        }
        index += 1;
    }
    true
}

/// `filter_var( $url, FILTER_VALIDATE_URL )`; an IPv6 host is not ported.
pub fn validate_url(url: &str) -> Result<bool, String> {
    let allowed =
        |b: u8| b.is_ascii_alphanumeric() || b"$-_.+!*'(),{}|\\^~[]`<>#%\";/?:@&=".contains(&b);
    if !url.bytes().all(allowed) {
        return Ok(false);
    }
    let Some(parts) = parse_url(url) else {
        return Ok(false);
    };
    let scheme = parts.scheme.as_deref();
    if scheme.is_some_and(|s| s.eq_ignore_ascii_case("http") || s.eq_ignore_ascii_case("https")) {
        let Some(host) = parts.host.as_deref() else {
            return Ok(false);
        };
        if host.starts_with('[') && host.ends_with(']') {
            return Err(String::from("an IPv6 host is not ported"));
        }
        if !hostname(host) {
            return Ok(false);
        }
    }
    let host_optional = matches!(scheme, Some("mailto" | "news" | "file"));
    Ok(scheme.is_some()
        && (parts.host.is_some() || host_optional)
        && parts.user.as_deref().is_none_or(userinfo)
        && parts.pass.as_deref().is_none_or(userinfo))
}

/// Whether `Url_Helper::get_link_type()` calls `url` external to `home`.
pub fn is_external(url: &str, home: &str) -> bool {
    let (url, home) = (wp_parse_url(url), wp_parse_url(home));
    let url = url.unwrap_or_default();
    let home = home.unwrap_or_default();
    let blank = |text: &Option<String>| text.as_deref().is_none_or(str::is_empty);
    if blank(&url.scheme) && blank(&url.host) {
        return false;
    }
    if url
        .scheme
        .as_deref()
        .is_some_and(|s| s != "http" && s != "https")
    {
        return true;
    }
    if url.host.is_some() && url.host != home.host {
        return true;
    }
    if blank(&home.path) {
        return false;
    }
    !matches!((&url.path, &home.path), (Some(path), Some(base)) if path.starts_with(base.as_str()))
}

fn rawurldecode(text: &str) -> Vec<u8> {
    let bytes = text.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut index = 0;
    while let Some(&b) = bytes.get(index) {
        let hex = bytes
            .get(index + 1..index + 3)
            .and_then(|h| core::str::from_utf8(h).ok())
            .filter(|h| h.bytes().all(|c| c.is_ascii_hexdigit()))
            .and_then(|h| u8::from_str_radix(h, 16).ok());
        match (b, hex) {
            (b'%', Some(decoded)) => {
                out.push(decoded);
                index += 3;
            }
            _ => {
                out.push(b);
                index += 1;
            }
        }
    }
    out
}

fn rawurlencode(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len());
    for &b in bytes {
        if b.is_ascii_alphanumeric() || matches!(b, b'-' | b'_' | b'.' | b'~') {
            out.push(char::from(b));
        } else {
            let _ = write!(out, "%{b:02X}");
        }
    }
    out
}

/// `http_build_query( parse_str( $query ), '', '&amp;', PHP_QUERY_RFC3986 )`
/// for names without brackets.
fn rebuild_query(query: &str) -> Result<String, String> {
    let mut pairs: Vec<(Vec<u8>, Vec<u8>)> = Vec::new();
    for pair in query.split('&').filter(|pair| !pair.is_empty()) {
        let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
        let decode = |text: &str| rawurldecode(&text.replace('+', " "));
        let mut name = decode(name);
        if name.contains(&b'[') {
            return Err(String::from("a query name with brackets is not ported"));
        }
        let skip = name.iter().take_while(|&&b| b == b' ').count();
        name.drain(..skip);
        let name: Vec<u8> = name
            .into_iter()
            .map(|b| if b == b' ' || b == b'.' { b'_' } else { b })
            .collect();
        if name.is_empty() {
            continue;
        }
        let value = decode(value);
        match pairs.iter_mut().find(|(known, _)| *known == name) {
            Some(known) => known.1 = value,
            None => pairs.push((name, value)),
        }
    }
    let parts: Vec<String> = pairs
        .iter()
        .map(|(name, value)| alloc::format!("{}={}", rawurlencode(name), rawurlencode(value)))
        .collect();
    Ok(parts.join("&amp;"))
}

/// `WPSEO_Sitemaps_Renderer::encode_url_rfc3986()`.
pub fn encode_url_rfc3986(url: &str) -> Result<String, String> {
    if validate_url(url)? {
        return Ok(url.to_string());
    }
    if url.bytes().any(|b| b < 0x20 || b == 0x7f) {
        return Err(String::from("a control character in a URL is not ported"));
    }
    let mut url = url.to_string();
    let path = wp_parse_url(&url).and_then(|parts| parts.path);
    if let Some(path) = path {
        let encoded: Vec<String> = path
            .split('/')
            .map(|segment| rawurlencode(&rawurldecode(segment)))
            .collect();
        url = url.replace(&path, &encoded.join("/"));
    }
    let query = wp_parse_url(&url).and_then(|parts| parts.query);
    if let Some(query) = query {
        url = url.replace(&query, &rebuild_query(&query)?);
    }
    Ok(url)
}

#[cfg(test)]
mod tests;
