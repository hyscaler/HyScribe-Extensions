// SPDX-License-Identifier: AGPL-3.0-or-later

//! The JSON reader and the request URI's redirect read any text and end
//! without panicking: the host's arrays, `wp_robots`' directives and the
//! paths of core's sitemaps.

#![no_main]

use hyscribe_plugin_wordpress_seo::head::robots_from;
use hyscribe_plugin_wordpress_seo::json::parse;
use hyscribe_plugin_wordpress_seo::sitemap::core_redirect;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Some(parsed) = parse(&text) {
        let _ = (parsed.is_empty(), parsed.get("a"), robots_from(&parsed));
    }
    let _ = core_redirect(&text);
});
