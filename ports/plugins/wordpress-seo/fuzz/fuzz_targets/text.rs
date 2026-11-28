// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's text helpers read any title, template, excerpt or content and
//! end without panicking: the variable pattern, the replacement, the tag
//! patterns, the word counts and the URL decoding.

#![no_main]

use hyscribe_plugin_wordpress_seo::head::{Wp, rawurlencode, stripslashes, urldecode};
use hyscribe_plugin_wordpress_seo::text::{
    article_word_count, reading_minutes, replace, smart_strip_tags, standardize_whitespace,
    variables,
};
use libfuzzer_sys::fuzz_target;

/// WordPress's calls answered with the text as given.
struct Same;

impl Wp for Same {
    fn strip_all_tags(&self, text: &str, _: bool) -> String {
        text.into()
    }
    fn esc_attr(&self, text: &str) -> String {
        text.into()
    }
    fn esc_url(&self, url: &str) -> String {
        url.into()
    }
    fn strip_shortcodes(&self, text: &str) -> String {
        text.into()
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = variables(&text);
    let _ = replace(&text, |name| Ok(Some(name.into())), &Same);
    let _ = replace(&text, |name| Ok((name == "sep").then(|| "-".into())), &Same);
    let _ = (smart_strip_tags(&text, &Same), standardize_whitespace(&text));
    let _ = (article_word_count(&text, "t", &Same), reading_minutes(&text, &Same));
    let _ = (urldecode(&text), rawurlencode(&text), stripslashes(&text));
});
