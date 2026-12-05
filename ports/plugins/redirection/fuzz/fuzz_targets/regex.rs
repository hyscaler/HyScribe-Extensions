// SPDX-License-Identifier: AGPL-3.0-or-later

//! A site owner's regex source over a visitor's URL: compiling, matching
//! and replacing never panic, and take time linear in the subject.

#![no_main]

use hyscribe_plugin_redirection::pcre::Regex;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let mut parts = data.splitn(3, |&b| b == 0xff);
    let (Some(pattern), Some(subject)) = (parts.next(), parts.next()) else {
        return;
    };
    let replacement = parts.next().unwrap_or_default();
    for caseless in [false, true] {
        if let Ok(regex) = Regex::redirection(pattern, caseless) {
            let _ = regex.is_match(subject);
            let _ = regex.replace(replacement, subject);
        }
    }
});
