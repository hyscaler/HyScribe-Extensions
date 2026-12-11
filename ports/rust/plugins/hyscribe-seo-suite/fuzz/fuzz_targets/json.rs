// SPDX-License-Identifier: AGPL-3.0-or-later

//! The JSON reader of the options and meta ends without panicking on any
//! text, and what it reads encodes again.

#![no_main]

use hyscribe_plugin_seo_suite::json::parse;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Some(parsed) = parse(&text) {
        let _ = parsed.is_empty();
        let _ = parsed.get("a");
        let _ = parsed.text();
    }
});
