// SPDX-License-Identifier: AGPL-3.0-or-later

//! The dimensions of any file, sanitized or not, are read without panicking.

#![no_main]

use hyscribe_plugin_svg_uploads::dimensions;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Some(found) = dimensions(data) {
        let _ = (found.metadata(), found.orientation());
    }
});
