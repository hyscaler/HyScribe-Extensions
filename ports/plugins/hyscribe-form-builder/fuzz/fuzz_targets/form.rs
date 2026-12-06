// SPDX-License-Identifier: AGPL-3.0-or-later

//! A saved form prints from any JSON, in both render engines, without
//! panicking.

#![no_main]

use hyscribe_plugin_form_builder::form_markup;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    for modern in [false, true] {
        let _ = form_markup(&text, modern, 1);
    }
});
