// SPDX-License-Identifier: AGPL-3.0-or-later

//! The reader of the stored settings takes any text and ends without panicking.

#![no_main]

use hyscribe_plugin_disable_comments::settings::Settings;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Some(settings) = Settings::parse(&text) {
        let _ = (settings.disabled(Some("post")), settings.disabled(None));
    }
});
