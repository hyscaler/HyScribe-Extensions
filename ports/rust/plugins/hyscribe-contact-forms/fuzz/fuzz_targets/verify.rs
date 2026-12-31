// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any answer of a verify service, of any status, reads as reCAPTCHA and
//! Turnstile read it without panicking.

#![no_main]

use hyscribe_plugin_contact_forms::services::verdicts;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let (status, body) = match data.split_first() {
        Some((first, body)) => (if first % 2 == 0 { 200 } else { 500 }, body),
        None => (200, data),
    };
    let _ = verdicts(status, body);
});
