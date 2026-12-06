// SPDX-License-Identifier: AGPL-3.0-or-later

//! The text helpers read any text and end without panicking.

#![no_main]

use hyscribe_plugin_search_optimizer::text;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let input = String::from_utf8_lossy(data);
    let _ = (text::decode(&input), text::decode_all(&input), text::specialchars(&input));
    let _ = (text::collapse(&input), text::trim_words(&input, 3));
    let _ = (text::fill(&input, &[("a", "b")]), text::iso8601(&input), text::url(&input));
    let _ = (text::title(&input), text::name(&input));
});
