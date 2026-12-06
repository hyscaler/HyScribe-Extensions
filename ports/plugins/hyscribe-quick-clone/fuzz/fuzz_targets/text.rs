// SPDX-License-Identifier: AGPL-3.0-or-later

//! The parsers of request and stored text take any text and end without panicking.

#![no_main]

use hyscribe_plugin_quick_clone::php::{htmlentities, intval, sanitize_text_field, serialized_object, wp_slash};
use hyscribe_plugin_quick_clone::settings::{Settings, from_form};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = (intval(&text), htmlentities(&text), sanitize_text_field(&text), serialized_object(&text), wp_slash(&text));
    let settings = Settings::parse(&text);
    let _ = (settings.status(), settings.redirect(), settings.suffix(), settings.editor());
    let _ = from_form(&[Some(&text), Some(&text), None, Some(&text)]);
});
