// SPDX-License-Identifier: AGPL-3.0-or-later

//! The text helpers end without panicking on any text: truncation,
//! variables, the smilie check, the time to read and the excerpt.

#![no_main]

use hyscribe_plugin_seo_suite::text::{self, Wp};
use libfuzzer_sys::fuzz_target;

/// A host that strips nothing.
struct Plain;

impl Wp for Plain {
    fn strip_all_tags(&self, text: &str, _: bool) -> String {
        text.into()
    }
}

fuzz_target!(|data: &[u8]| {
    let input = String::from_utf8_lossy(data);
    let _ = text::truncate(&input, 20, &Plain);
    let _ = text::variables(&input);
    let _ = text::spaces(&input);
    let _ = text::has_smilie(&input);
    let _ = text::time_to_read(&input, &Plain);
    let _ = text::excerpt_of(&input, &Plain);
});
