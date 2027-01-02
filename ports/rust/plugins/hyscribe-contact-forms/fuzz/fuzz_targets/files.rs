// SPDX-License-Identifier: AGPL-3.0-or-later

//! The file field's readers: `$_FILES` as JSON, its `filetypes:` and
//! `limit:` options and SWV's `file` and `maxfilesize` rules over them,
//! without panicking.

#![no_main]

use hyscribe_plugin_contact_forms::file::passes;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (options, files) = text.split_once('\n').unwrap_or((&text, ""));
    let options: Vec<String> = options.split(' ').map(String::from).collect();
    let _ = passes(files, "f", &options);
});
