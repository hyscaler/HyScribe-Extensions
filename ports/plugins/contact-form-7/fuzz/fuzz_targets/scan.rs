// SPDX-License-Identifier: AGPL-3.0-or-later

//! The form-tag scanner reads any template and ends without panicking.

#![no_main]

use hyscribe_plugin_contact_form_7::form_tag::{pieces, scan};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = (scan(&text), pieces(&text));
});
