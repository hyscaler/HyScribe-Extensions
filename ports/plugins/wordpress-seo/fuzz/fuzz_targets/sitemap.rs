// SPDX-License-Identifier: AGPL-3.0-or-later

//! The URL parser and the sitemap renderer read any URL, date and entry and
//! end without panicking: `parse_url()`, the validation, the re-encoding,
//! the link type and the XML of an index and a sitemap.

#![no_main]

use hyscribe_plugin_wordpress_seo::sitemap::{Entry, Error, Host, Url, index, urlset};
use hyscribe_plugin_wordpress_seo::url::{
    encode_url_rfc3986, is_external, parse_url, validate_url, wp_parse_url,
};
use libfuzzer_sys::fuzz_target;

/// `esc_url()` answered with the URL as given.
struct Same;

impl Host for Same {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.into())
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let text: &str = &text;
    let (first, second) = text.split_once('\n').unwrap_or((text, text));
    let _ = (parse_url(first), wp_parse_url(first), validate_url(first));
    let _ = (encode_url_rfc3986(first), is_external(first, second));
    let entry = Entry { loc: first.into(), lastmod: second.into() };
    let _ = index(&[entry]);
    let url = Url { loc: first.into(), modified: second.into(), images: vec![second.into()] };
    let _ = urlset(&[url], &Same);
});
