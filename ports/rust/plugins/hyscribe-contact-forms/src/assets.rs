// SPDX-License-Identifier: AGPL-3.0-or-later

//! The front end's scripts and styles (`includes/controller.php`,
//! `includes/swv/script-loader.php`), on `wp_enqueue_scripts`. The script
//! is registered but not enqueued: its inline `wpcf7` settings need
//! `get_rest_url()`, and `wp_set_script_translations()`, which a plugin
//! cannot reach yet; nor can it ask `is_rtl()` for the RTL stylesheet.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{Value, hooks};

use crate::{Answer, ContactForm7, VERSION, why};

/// A file of the package's `public/` by its handle.
fn asset(
    kind: AssetKind,
    handle: &str,
    src: &str,
    deps: &[&str],
    version: &str,
    placement: &str,
) -> Asset {
    Asset {
        kind,
        handle: handle.into(),
        src: src.into(),
        deps: deps.iter().map(|dep| String::from(*dep)).collect(),
        version: Some(version.into()),
        placement: placement.into(),
    }
}

/// PHP's truthiness of what a filter answered.
pub(crate) fn truthy(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Int(n) => *n != 0,
        Value::Float(f) => *f != 0.0,
        Value::Text(text) => crate::text::truthy(text),
        Value::Json(json) => json != "[]",
    }
}

/// Both closures on `wp_enqueue_scripts` at 10, the script loader's first.
pub(crate) fn enqueue(_: Vec<Value>) -> Answer {
    use AssetKind::{Script, Style};
    let registered = [
        asset(
            Script,
            "swv",
            "includes/swv/js/index.js",
            &[],
            VERSION,
            "true",
        ),
        asset(
            Script,
            "contact-form-7",
            "includes/js/index.js",
            &["wp-i18n", "swv"],
            VERSION,
            "true",
        ),
        asset(
            Script,
            "contact-form-7-html5-fallback",
            "includes/js/html5-fallback.js",
            &["jquery-ui-datepicker"],
            VERSION,
            "true",
        ),
        asset(
            Style,
            "contact-form-7",
            "includes/css/styles.css",
            &[],
            VERSION,
            "all",
        ),
        asset(
            Style,
            "contact-form-7-rtl",
            "includes/css/styles-rtl.css",
            &["contact-form-7"],
            VERSION,
            "all",
        ),
        asset(
            Style,
            "jquery-ui-smoothness",
            "includes/js/jquery-ui/themes/smoothness/jquery-ui.min.css",
            &[],
            "1.12.1",
            "screen",
        ),
    ];
    for asset in &registered {
        assets::register(asset).map_err(why)?;
    }
    if truthy(&hooks::filter::<ContactForm7>(
        "wpcf7_load_css",
        Value::Bool(true),
        &[],
    )) {
        assets::enqueue(Style, "contact-form-7").map_err(why)?;
    }
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
