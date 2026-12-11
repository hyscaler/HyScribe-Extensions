// SPDX-License-Identifier: AGPL-3.0-or-later

//! The IndexNow ping of `GoogleSitemapGeneratorIndexNow` and the addresses
//! `send_ping()` gives it.

use alloc::format;
use alloc::string::String;

use crate::php::{gmdate, mysql_timestamp};
use crate::route::Options;
use crate::sitemap::xml_url;

/// Where a ping is sent.
pub const ENDPOINT: &str = "https://api.indexnow.org/indexnow/";

/// The header `X-Source-Info`: the plugin's version is never set, so the
/// address and the manual flag are both empty.
pub const SOURCE_INFO: &str = "https://wordpress.com//";

/// `json_encode()` of a string.
fn string(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if (' '..='~').contains(&c) => out.push(c),
            c => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    out.push_str(&format!("\\u{unit:04x}"));
                }
            }
        }
    }
    out.push('"');
}

/// `remove_scheme()` of the home URL.
fn host(home: &str) -> &str {
    home.strip_prefix("http://")
        .or_else(|| home.strip_prefix("https://"))
        .unwrap_or(home)
}

/// The body of a ping of `url`, with the key decoded from the stored one.
pub fn body(home: &str, key: &str, url: &str) -> String {
    let mut out = String::from("{\"host\":");
    string(host(home), &mut out);
    out.push_str(",\"key\":");
    string(key, &mut out);
    out.push_str(",\"keyLocation\":");
    string(
        &format!("{}/{key}.txt", home.trim_end_matches('/')),
        &mut out,
    );
    out.push_str(",\"urlList\":[");
    string(url, &mut out);
    out.push_str("]}");
    out
}

/// What `send_ping()` pings: `get_xml_url()` with its last four characters
/// kept at the end and the sitemap's name put before them.
pub fn sitemap_url(home: &str, pretty: bool, name: &str) -> String {
    let url = xml_url(home, pretty, name, &Options::default(), "", None);
    let cut = url.len().saturating_sub(4);
    let (base, kind) = url.split_at(url.floor_char_boundary(cut));
    format!("{base}{name}{kind}")
}

/// The sitemap `sm_sitemap_for_post` gives a post: its type and the month it
/// was last modified (or dated), none when no time is known.
pub fn post_url(
    home: &str,
    pretty: bool,
    name: &str,
    post_type: &str,
    modified_gmt: &str,
    date_gmt: &str,
) -> Option<String> {
    let valid = |d: &str| !d.is_empty() && d != "0000-00-00 00:00:00";
    let known = [modified_gmt, date_gmt].into_iter().find(|d| valid(d))?;
    let time = mysql_timestamp(known);
    if time <= 0 {
        return None;
    }
    let month = gmdate("Y-m", time).unwrap_or_default();
    let params = format!("{post_type}-{month}");
    Some(xml_url(
        home,
        pretty,
        name,
        &Options::default(),
        "pt",
        Some(&params),
    ))
}

#[cfg(test)]
mod tests;
