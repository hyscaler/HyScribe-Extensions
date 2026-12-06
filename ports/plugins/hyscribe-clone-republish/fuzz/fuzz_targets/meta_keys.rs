// SPDX-License-Identifier: AGPL-3.0-or-later

//! The meta list and the options JSON take any text and end without panicking.

#![no_main]

use hyscribe_plugin_clone_republish::copy::clone_meta_keys;
use hyscribe_plugin_clone_republish::json::parse;
use hyscribe_plugin_clone_republish::settings::read;
use hyscribe_sdk::Value;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data).into_owned();
    let _ = parse(&text);
    let (list, keys) = text.split_once('\n').unwrap_or((&text, ""));
    let settings = read(|name| {
        (name == "duplicate_post_blacklist").then(|| Value::Text(list.into()))
    });
    if let Ok(settings) = settings {
        let keys: Vec<String> = keys.split('\n').map(String::from).collect();
        let _ = clone_meta_keys(&settings, &keys);
    }
});
