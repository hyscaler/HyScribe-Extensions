// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP text conversions take any text and end without panicking.

#![no_main]

use hyscribe_plugin_clone_republish::php::{int_of_text, is_numeric, sanitize_text_field};
use hyscribe_plugin_clone_republish::version::version_compare;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = (
        int_of_text(&text),
        is_numeric(&text),
        sanitize_text_field(&text),
    );
    let (a, b) = text.split_once('\n').unwrap_or((&text, ""));
    let _ = version_compare(a, b);
});
