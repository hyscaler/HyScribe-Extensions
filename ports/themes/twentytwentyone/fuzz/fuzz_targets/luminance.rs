// SPDX-License-Identifier: AGPL-3.0-or-later

//! Twenty Twenty-One's hex colour reading, `get_relative_luminance_from_hex()`,
//! reads any stored background colour into a luminance PHP can give, and
//! the colour variables of it end without panicking.

#![no_main]

use hyscribe_theme_twentytwentyone::colors;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let luminance = colors::luminance(&text);
    assert!((0..=255).contains(&luminance));
    let _ = (colors::variables(":root{", &text), colors::body_classes(luminance));
});
