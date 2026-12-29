// SPDX-License-Identifier: AGPL-3.0-or-later

//! What a settings form posts, through the boxes' and priorities'
//! sanitizers and the priority read back, and a post's meta as JSON through
//! its head script: no panic, and what each answers holds together.

#![no_main]

use hyscribe_plugin_header_footer_scripts::php::{intval, priority, string, trim};
use hyscribe_plugin_header_footer_scripts::post_script;
use hyscribe_sdk::Value;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let trimmed = trim(text);
    assert_eq!(trim(trimmed), trimmed);
    assert!(text.contains(trimmed));
    let value = Value::from(text);
    let n = intval(&value);
    // What the sanitizer saves reads back as itself, and as the priority.
    let saved = Value::from(string(&Value::Int(n)));
    assert_eq!(intval(&saved), n);
    assert_eq!(
        i64::from(priority(Some(&saved))),
        n.clamp(i32::MIN.into(), i32::MAX.into())
    );
    let script = post_script(Some(&Value::Json(text.into())));
    assert!(script.is_ok_and(|script| script.ends_with('\n')));
});
