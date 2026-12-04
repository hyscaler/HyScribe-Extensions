// SPDX-License-Identifier: AGPL-3.0-or-later

//! A visitor's URL through the request, match URL, query and pass through
//! code: no panic in `parse_str()`, `http_build_query()` or the comparisons.

#![no_main]

use hyscribe_plugin_redirection::url::{self, Flags, QueryMode, Request};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let (source, requested) = data.split_at(data.len() / 2);
    let request = Request::new(requested);
    let _ = url::match_url(&request.decoded);
    let _ = url::match_url_with_params(&request.decoded);
    for query in [QueryMode::Exact, QueryMode::Ignore, QueryMode::Pass] {
        let flags = Flags { query, case: true, trailing: true, regex: false };
        let _ = url::is_match(source, &request.decoded, &flags);
        let _ = url::add_to_target(source, &request.original, &flags);
    }
});
