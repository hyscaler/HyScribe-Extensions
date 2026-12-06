// SPDX-License-Identifier: AGPL-3.0-or-later

//! The decision reads any request path, option and user agent and ends
//! without panicking.

#![no_main]

use hyscribe_plugin_maintenance_mode::decide::{Request, shows};
use hyscribe_plugin_maintenance_mode::json::parse;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (uri, rest) = text.split_once('\u{0}').unwrap_or((&text, ""));
    let (agent, options) = rest.split_once('\u{0}').unwrap_or((rest, "{}"));
    let Some(options) = parse(options) else {
        return;
    };
    let request = Request {
        home: "http://h.test",
        siteurl: "http://h.test",
        uri,
        ip: "1.2.3.4",
        agent,
        logged_in: false,
        preview: false,
        mainwp: false,
    };
    let _ = shows(&options, &request, |value| value);
});
