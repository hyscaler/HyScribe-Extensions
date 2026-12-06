// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemaps' writers end without panicking on any URL and date.

#![no_main]

use hyscribe_plugin_seo_suite::sitemap::{Listed, PostRow, TermRow, format_date, index, posts, terms};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (a, b) = text.split_once('\n').unwrap_or((&text, ""));
    let _ = format_date(a);
    let listed = [Listed { name: a.into(), total: 1, modified: b.into() }];
    let _ = index(a, b, &listed, 10);
    let row = PostRow { loc: a.into(), date_gmt: b.into(), modified_gmt: a.into(), canonical: b.into() };
    let _ = posts(a, b, a, &[row], 10);
    let term = TermRow { loc: a.into(), modified: b.into(), canonical: a.into() };
    let _ = terms(a, &[term], 10);
});
