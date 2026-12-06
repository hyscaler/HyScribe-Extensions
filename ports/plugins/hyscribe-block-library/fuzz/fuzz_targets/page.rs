// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any post content is parsed into blocks and its stylesheet built without
//! panicking, within the parser's bounds: the delimiter scan, the JSON
//! attributes, the nesting depth and every block's rules.

#![no_main]

use hyscribe_plugin_block_library::block::Site;
use hyscribe_plugin_block_library::page;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Some((flags, rest)) = data.split_first()
        && let Ok(content) = core::str::from_utf8(rest)
    {
        let site = Site {
            rtl: flags & 1 == 1,
            buttons_inherit_theme: flags & 2 == 2,
        };
        let _ = page::of(content, &site);
    }
});
