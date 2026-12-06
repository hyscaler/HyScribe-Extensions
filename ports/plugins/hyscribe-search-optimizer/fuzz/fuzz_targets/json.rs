// SPDX-License-Identifier: AGPL-3.0-or-later

//! The JSON reader reads any text, as the host's arrays and the stored
//! options are, and ends without panicking.

#![no_main]

use hyscribe_plugin_search_optimizer::json::parse;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Some(parsed) = parse(&text) {
        let _ = (parsed.is_empty(), parsed.get("a"), parsed.at("a.b"));
    }
});
