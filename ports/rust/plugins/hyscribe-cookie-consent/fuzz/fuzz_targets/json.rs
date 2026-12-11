// SPDX-License-Identifier: AGPL-3.0-or-later

//! Text through the JSON reader and the writer: no panic, and what is read
//! is read again from what is written.

#![no_main]

use hyscribe_plugin_cookie_consent::json::parse;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    if let Some(value) = parse(text) {
        for (hex_tag, plain_slashes) in [(false, false), (true, true)] {
            let written = value.encode(hex_tag, plain_slashes);
            assert!(parse(&written).is_some(), "{written}");
        }
    }
});
