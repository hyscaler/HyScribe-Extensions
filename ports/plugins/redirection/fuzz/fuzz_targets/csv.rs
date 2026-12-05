// SPDX-License-Identifier: AGPL-3.0-or-later

//! An uploaded CSV file through `fgetcsv()`'s reader and the row parser:
//! no panic, whatever its quotes, line ends and numbers.

#![no_main]

use hyscribe_plugin_redirection::csv;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let _ = csv::import(data);
});
