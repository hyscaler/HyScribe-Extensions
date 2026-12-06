// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sanitizer reads any upload, parser included, without panicking, and
//! the dimensions of what it keeps are read back as the plugin reads them.

#![no_main]

use hyscribe_plugin_svg_uploads::{dimensions, sanitize};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Ok(clean) = sanitize(data) {
        let _ = dimensions(clean.as_bytes());
    }
});
