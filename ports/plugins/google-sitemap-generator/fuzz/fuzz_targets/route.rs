// SPDX-License-Identifier: AGPL-3.0-or-later

//! The request's options, the file name it asks for and the date, number
//! and robots.txt readers end on any text without panicking.

#![no_main]

use hyscribe_plugin_google_sitemap_generator::php::{gmdate, mysql_timestamp};
use hyscribe_plugin_google_sitemap_generator::robots::fence;
use hyscribe_plugin_google_sitemap_generator::route::{parse_options, required};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = parse_options(&text);
    let _ = required(&text, "sitemap", |name| name.len() % 2 == 0);
    let _ = mysql_timestamp(&text);
    let _ = gmdate(&text, 1_700_000_000);
    let _ = fence(&text, "Disallow: /");
});
