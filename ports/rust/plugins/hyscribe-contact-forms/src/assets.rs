// SPDX-License-Identifier: AGPL-3.0-or-later

//! The front end's scripts and styles (`includes/controller.php`,
//! `includes/swv/script-loader.php`), on `wp_enqueue_scripts`: the script
//! that sends a form to the feedback route, with its inline `wpcf7`
//! settings, the stylesheet, and on `wpcf7_support_html5_fallback` the
//! date fallback's script and theme. The RTL stylesheet, which needs
//! another enqueued, is registered only.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{Value, context, hooks};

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

/// PHP's truthiness of a filter that starts from true, as `wpcf7_load_js()`
/// and `wpcf7_load_css()` apply theirs.
fn loads(hook: &str) -> bool {
    truthy(&hooks::filter::<ContactForm7>(hook, Value::Bool(true), &[]))
}

/// `wp_register_script()` or `wp_register_style()` of each.
fn register(list: &[Asset]) -> Result<(), String> {
    list.iter()
        .try_for_each(|asset| assets::register(asset).map_err(why))
}

/// Both closures on `wp_enqueue_scripts` at 10, the script loader's first,
/// in PHP's order: the scripts registered and given their translations,
/// the date fallback registered, the scripts enqueued where
/// `wpcf7_load_js` lets them, then the styles registered and enqueued
/// where `wpcf7_load_css` lets them.
pub(crate) fn enqueue(_: Vec<Value>) -> Answer {
    use AssetKind::{Script, Style};
    let scripts = [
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
            SCRIPT,
            "includes/js/index.js",
            &["wp-i18n", "swv"],
            VERSION,
            "true",
        ),
    ];
    let fallback = [asset(
        Script,
        "contact-form-7-html5-fallback",
        "includes/js/html5-fallback.js",
        &["jquery-ui-datepicker"],
        VERSION,
        "true",
    )];
    let styles = [
        asset(
            Style,
            SCRIPT,
            "includes/css/styles.css",
            &[],
            VERSION,
            "all",
        ),
        asset(
            Style,
            "contact-form-7-rtl",
            "includes/css/styles-rtl.css",
            &[SCRIPT],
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
    let steps: [&dyn Fn() -> Result<(), String>; 5] = [
        &|| register(&scripts),
        &|| {
            // A site in another language has translations the host does
            // not load yet: the script then shows its English text, as PHP
            // does where it finds no translation file.
            let _english = assets::set_script_translations(SCRIPT, SCRIPT, None);
            register(&fallback)
        },
        &|| {
            if loads("wpcf7_load_js") {
                enqueue_scripts()
            } else {
                Ok(())
            }
        },
        &|| register(&styles),
        &|| {
            if loads("wpcf7_load_css") {
                enqueue_styles()
            } else {
                Ok(())
            }
        },
    ];
    for step in steps {
        step()?;
    }
    Ok(Value::Null)
}

/// The front end script's handle, which its stylesheet shares.
const SCRIPT: &str = "contact-form-7";

/// `wpcf7_enqueue_styles()`: the stylesheet.
fn enqueue_styles() -> Result<(), String> {
    assets::enqueue(AssetKind::Style, SCRIPT).map_err(why)?;
    hooks::fire::<ContactForm7>("wpcf7_enqueue_styles", &[]);
    Ok(())
}

/// `wpcf7_enqueue_scripts()`: the script, with the settings it reads
/// printed before it.
fn enqueue_scripts() -> Result<(), String> {
    assets::enqueue(AssetKind::Script, SCRIPT).map_err(why)?;
    let root = context::get_rest_url("/").map_err(why)?;
    let root = sanitize_url(&root).map_err(why)?;
    let settings = format!("var wpcf7 = {};", settings(&root));
    assets::add_inline(AssetKind::Script, SCRIPT, &settings, true).map_err(why)?;
    hooks::fire::<ContactForm7>("wpcf7_enqueue_scripts", &[]);
    Ok(())
}

/// `sanitize_url()`, `esc_url()` in its `db` context: the host's
/// `esc_url()` without the two replacements only its display context
/// makes, of `&` and `'`.
pub(crate) fn sanitize_url(url: &str) -> Result<String, hyscribe_sdk::SdkError> {
    let shown = hyscribe_sdk::format::esc_url(url, None)?;
    Ok(shown.replace("&#038;", "&").replace("&#039;", "'"))
}

/// `$wpcf7_obj` as `wp_json_encode( $wpcf7_obj, JSON_PRETTY_PRINT )`
/// writes it. Its `cached` key, added when `WP_CACHE` is on, is never
/// written: HyScribe loads no page cache drop-in for `WP_CACHE` to name.
fn settings(root: &str) -> String {
    format!(
        "{{\n    \"api\": {{\n        \"root\": {},\n        \"namespace\": {}\n    }}\n}}",
        php_string(root),
        php_string(crate::rest::NAMESPACE),
    )
}

/// A string as `json_encode()` writes it with no flags: `/`, the control
/// characters below space and every character past ASCII escaped too,
/// the last in UTF-16.
pub(crate) fn php_string(text: &str) -> String {
    let mut out = String::from("\"");
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            ' '..='\u{7f}' => out.push(c),
            c => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    out.push_str(&format!("\\u{unit:04x}"));
                }
            }
        }
    }
    out.push('"');
    out
}

/// `wpcf7_html5_fallback()` on `wp_enqueue_scripts` at 20: the date
/// fallback's script and theme, where `wpcf7_support_html5_fallback`
/// asks for them, beside the script and stylesheet enqueued.
pub(crate) fn html5_fallback(_: Vec<Value>) -> Answer {
    let wanted =
        hooks::filter::<ContactForm7>("wpcf7_support_html5_fallback", Value::Bool(false), &[]);
    if !truthy(&wanted) {
        return Ok(Value::Null);
    }
    let pairs = [
        (AssetKind::Script, "contact-form-7-html5-fallback"),
        (AssetKind::Style, "jquery-ui-smoothness"),
    ];
    for (kind, handle) in pairs {
        if assets::is(kind, SCRIPT, "enqueued").map_err(why)? {
            assets::enqueue(kind, handle).map_err(why)?;
        }
    }
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
