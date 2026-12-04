// SPDX-License-Identifier: AGPL-3.0-or-later

//! The entries of a sitemap as `GoogleSitemapGeneratorPage` and
//! `GoogleSitemapGeneratorSitemapEntry` render them.

use alloc::format;
use alloc::string::String;

use crate::php::{gmdate, number_format1};

/// `GSG_LASTMOD_SKEW_TOLERANCE`.
const SKEW: i64 = 300;

/// `gsg_clamp_lastmod()`: 0 for an unknown time or one in the future.
fn clamp(time: i64, now: i64) -> i64 {
    if time <= 0 || time > now + SKEW {
        0
    } else {
        time
    }
}

/// PHP's `empty()` of a URL.
fn blank(url: &str) -> bool {
    url.is_empty() || url == "0"
}

/// A `<url>` entry: `raw` is `esc_url_raw( $url )` of `url`.
pub fn url(
    url: &str,
    raw: &str,
    last_mod: i64,
    frequency: &str,
    priority: f64,
    now: i64,
) -> String {
    if url == "/" || blank(url) {
        return String::new();
    }
    let mut out = String::from("\t<url>\n");
    out.push_str(&format!("\t\t<loc>{}</loc>\n", escape(raw, true)));
    let last_mod = clamp(last_mod, now);
    if last_mod > 0 {
        let date = gmdate("Y-m-d\\TH:i:sP", last_mod).unwrap_or_default();
        out.push_str(&format!("\t\t<lastmod>{date}</lastmod>\n"));
    }
    if !blank(frequency) {
        out.push_str(&format!("\t\t<changefreq>{frequency}</changefreq>\n"));
    }
    out.push_str(&format!(
        "\t\t<priority>{}</priority>\n",
        number_format1(priority)
    ));
    out.push_str("\t</url>\n");
    out
}

/// A `<sitemap>` entry of the index.
pub fn sitemap(url: &str, raw: &str, last_mod: i64, now: i64) -> String {
    if url == "/" || blank(url) {
        return String::new();
    }
    let mut out = String::from("\t<sitemap>\n");
    out.push_str(&format!("\t\t<loc>{}</loc>\n", escape(raw, false)));
    let last_mod = clamp(last_mod, now);
    if last_mod > 0 {
        let date = gmdate("Y-m-d\\TH:i:s+00:00", last_mod).unwrap_or_default();
        out.push_str(&format!("\t\t<lastmod>{date}</lastmod>\n"));
    }
    out.push_str("\t</sitemap>\n");
    out
}

/// `escape_xml()`: the page's turns a quote into `&quot;` and an
/// apostrophe into `&apos;`; the sitemap entry's list names the apostrophe
/// twice, so it turns it into `&quot;` and leaves quotes alone.
fn escape(text: &str, page: bool) -> String {
    let mut out = String::new();
    for c in text.chars() {
        match (c, page) {
            ('&', _) => out.push_str("&amp;"),
            ('"', true) => out.push_str("&quot;"),
            ('\'', true) => out.push_str("&apos;"),
            ('\'', false) => out.push_str("&quot;"),
            ('<', _) => out.push_str("&lt;"),
            ('>', _) => out.push_str("&gt;"),
            (c, _) => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests;
