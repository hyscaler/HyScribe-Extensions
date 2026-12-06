// SPDX-License-Identifier: AGPL-3.0-or-later

//! The request URI and the canonical URL are read from any text and end
//! without panicking.

#![no_main]

use hyscribe_plugin_search_optimizer::url;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    for structure in ["", "/%postname%/", "/%postname%"] {
        let _ = url::request("http://x.test", &text, structure);
        let _ = url::canonical(&text, structure, false);
    }
});
