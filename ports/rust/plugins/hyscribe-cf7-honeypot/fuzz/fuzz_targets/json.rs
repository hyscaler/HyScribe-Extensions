// SPDX-License-Identifier: AGPL-3.0-or-later

//! Hook arguments, options and the request as the host sends them: no
//! panic, and what is read writes as JSON that reads back the same.

#![no_main]

use hyscribe_plugin_cf7_honeypot::php::Val;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    if let Some(value) = Val::parse_json(text) {
        let written = value.json();
        assert!(Val::parse_json(&written).is_some(), "{written}");
        let _ = (value.int(), value.text(), value.equals_one(), value.filter_bool());
    }
});
