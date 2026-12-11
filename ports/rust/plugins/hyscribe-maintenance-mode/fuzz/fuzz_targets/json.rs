// SPDX-License-Identifier: AGPL-3.0-or-later

//! The option's JSON reader reads any text and ends without panicking.

#![no_main]

use hyscribe_plugin_maintenance_mode::json::parse;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Some(json) = parse(&text) {
        let _ = (json.is_empty(), json.text(), json.is_one(), json.values().len(), json.at(&["a", "b"]));
    }
});
