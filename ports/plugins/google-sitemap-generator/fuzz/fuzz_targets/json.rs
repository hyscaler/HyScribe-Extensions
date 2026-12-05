// SPDX-License-Identifier: AGPL-3.0-or-later

//! The reader of the stored options and the settings built from them end
//! on any text without panicking.

#![no_main]

use hyscribe_plugin_google_sitemap_generator::json::parse;
use hyscribe_plugin_google_sitemap_generator::settings::Settings;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let parsed = parse(&text);
    let _ = Settings::load(parsed.as_ref());
});
