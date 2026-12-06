// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any stored option text, and any posted form, ends without a panic in the
//! readers of the registrations, the saves and the export.

#![no_main]

use hyscribe_plugin_content_types::json::{ARGUMENTS, EXPORT, encode, parse};
use hyscribe_plugin_content_types::register::{post_type_call, stored, taxonomy_call};
use hyscribe_plugin_content_types::save::{Site, delete, update_post_type, update_taxonomy};
use hyscribe_plugin_content_types::tools::export;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let Some(value) = parse(&text) else { return };
    let _ = (encode(&value, EXPORT), encode(&value, ARGUMENTS), export(&value));
    for entry in stored(&value) {
        let _ = post_type_call(entry).map(|call| encode(&call.args, ARGUMENTS));
        let _ = taxonomy_call(entry).map(|call| encode(&call.args, ARGUMENTS));
    }
    let taken = [String::from("book")];
    let page = |slug: &str| slug == "sample-page";
    let site = Site { option: &value, taken: &taken, page_exists: &page, description: "" };
    let _ = update_post_type(&value, &site);
    let _ = update_taxonomy(&value, &site);
    let _ = delete(value.get("cpt_custom_post_type"), &site, false);
    let _ = delete(value.get("cpt_custom_tax"), &site, true);
});
