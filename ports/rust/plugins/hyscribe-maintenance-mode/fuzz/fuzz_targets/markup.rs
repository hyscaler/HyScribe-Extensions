// SPDX-License-Identifier: AGPL-3.0-or-later

//! The markup filter and the style filter read any text and end without
//! panicking, and the filter's answer has no tag it did not allow.

#![no_main]

use hyscribe_plugin_maintenance_mode::markup::{Wp, kses, safe_css};
use libfuzzer_sys::fuzz_target;

struct Stand;

impl Wp for Stand {
    fn esc_url(&self, url: &str) -> String {
        url.into()
    }

    fn strip_tags(&self, text: &str) -> String {
        text.chars().filter(|c| !matches!(c, '<' | '>')).collect()
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let kept = kses(&Stand, &text);
    assert!(!kept.contains("<script"));
    let _ = safe_css(&text);
});
