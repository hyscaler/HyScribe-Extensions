// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any text in the import boxes ends without a panic, and what an import
//! would store is always an object the validator accepts.

#![no_main]

use hyscribe_plugin_content_types::tools::{Change, Exists, POST_TYPE_NAME, TAXONOMY_NAME, import, valid};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (post, tax) = text.split_once('\u{1}').unwrap_or((&text, ""));
    let exists = Exists { post_types: data.len() % 2 == 0, taxonomies: data.len() % 3 == 0 };
    let got = import(Some(post), Some(tax), exists);
    if let Some(Change::Set(value)) = &got.post_types {
        assert!(valid(value, POST_TYPE_NAME));
    }
    if let Some(Change::Set(value)) = &got.taxonomies {
        assert!(valid(value, TAXONOMY_NAME));
    }
});
