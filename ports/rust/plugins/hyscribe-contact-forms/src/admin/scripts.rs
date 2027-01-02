// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wpcf7_admin_enqueue_scripts()` (`admin/admin.php`) on
//! `admin_enqueue_scripts`, on every screen whose hook suffix names `wpcf7`:
//! the admin stylesheet, its RTL one on a right to left site, and the
//! admin script `wpcf7-admin` with the dependencies of its
//! `index.asset.php`, its translations and the inline `var wpcf7` settings
//! it reads (the REST namespace and, for the form a screen edits, its
//! nonces and stored configuration errors). On the Dashboard, core's
//! `dashboard` script first, which `wpcf7_load_dashboard_page()` enqueues
//! on the page's `load-` action before.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{Value, auth, context, superglobals};

use super::config;
use crate::form::{ContactForm, form_json};
use crate::form_tag::scan;
use crate::json::Json;
use crate::{Answer, VERSION, why};

/// The admin script's handle.
pub(crate) const SCRIPT: &str = "wpcf7-admin";

/// `admin/includes/js/index.asset.php`'s dependencies.
const DEPENDENCIES: [&str; 3] = ["wp-api-fetch", "wp-i18n", "wp-url"];

/// The Dashboard's hook suffix.
const DASHBOARD: &str = "toplevel_page_wpcf7-dashboard";

/// The form a screen edits, as `wpcf7_get_current_contact_form()` has it
/// after the page's `load-` action.
enum Current {
    /// Add Contact Form's template, `initial()`.
    Template,
    /// A saved form.
    Saved(ContactForm),
}

/// What `wpcf7_load_contact_form_admin()` makes current: the template on
/// Add Contact Form, the form `post` names on the forms' page, each read
/// as `wpcf7_superglobal_get()` reads it.
fn current() -> Result<Option<Current>, String> {
    let get = Json::parse(&superglobals::get().map_err(why)?).unwrap_or(Json::Null);
    let arg = |name: &str| {
        let value = get.get(name).map(Json::string).unwrap_or_default();
        String::from(crate::text::strip_ws(&super::no_null(&value)))
    };
    match arg("page").as_str() {
        "wpcf7-new" => Ok(Some(Current::Template)),
        "wpcf7" => match crate::post_id(&arg("post")) {
            0 => Ok(None),
            id => Ok(ContactForm::find(id)?.map(Current::Saved)),
        },
        _ => Ok(None),
    }
}

/// A file of the package, as `wp_enqueue_style()` or `wp_enqueue_script()`
/// with a source registers it.
fn file(kind: AssetKind, handle: &str, src: &str, deps: &[&str], placement: &str) -> Asset {
    Asset {
        kind,
        handle: handle.into(),
        src: src.into(),
        deps: deps.iter().map(|dep| String::from(*dep)).collect(),
        version: Some(VERSION.into()),
        placement: placement.into(),
    }
}

/// The callback, handed the screen's hook suffix.
pub(crate) fn enqueue(args: Vec<Value>) -> Answer {
    use AssetKind::{Script, Style};
    let suffix = match args.first() {
        Some(Value::Text(suffix)) => suffix.as_str(),
        _ => "",
    };
    if !suffix.contains("wpcf7") {
        return Ok(Value::Null);
    }
    let mut queue = Vec::new();
    if suffix == DASHBOARD {
        queue.push((Script, "dashboard", None));
    }
    let css = "admin/includes/css/styles.css";
    queue.push((
        Style,
        "contact-form-7-admin",
        Some(file(Style, "contact-form-7-admin", css, &[], "all")),
    ));
    // `wpcf7_is_rtl()`; a screen whose direction the host cannot tell is
    // taken as left to right.
    if matches!(context::is_rtl(), Ok(true)) {
        let rtl = "contact-form-7-admin-rtl";
        let css = "admin/includes/css/styles-rtl.css";
        queue.push((Style, rtl, Some(file(Style, rtl, css, &[], "all"))));
    }
    let js = "admin/includes/js/index.js";
    queue.push((
        Script,
        SCRIPT,
        Some(file(Script, SCRIPT, js, &DEPENDENCIES, "true")),
    ));
    for (kind, handle, asset) in queue {
        if let Some(asset) = asset {
            assets::register(&asset).map_err(why)?;
        }
        assets::enqueue(kind, handle).map_err(why)?;
    }
    // An English site has no translation file, as in PHP; the host answers
    // the others as not served yet, and the script then shows English.
    let _english = assets::set_script_translations(SCRIPT, "contact-form-7", None);
    let root = context::get_rest_url(crate::rest::NAMESPACE).map_err(why)?;
    let root = crate::assets::sanitize_url(&root).map_err(why)?;
    let settings = settings(&root, current()?.as_ref());
    let inline = format!("var wpcf7 = {};", pretty(&settings));
    assets::add_inline(Script, SCRIPT, &inline, true).map_err(why)?;
    Ok(Value::Null)
}

/// `$wpcf7_obj`.
fn settings(root: &str, current: Option<&Current>) -> Json {
    let api = Json::map(Vec::from([
        ("root", Json::text(root)),
        ("namespace", Json::text(crate::rest::NAMESPACE)),
    ]));
    let mut entries = Vec::from([("apiSettings", api)]);
    let Some(current) = current else {
        return Json::map(entries);
    };
    let id = match current {
        Current::Template => String::from("-1"),
        Current::Saved(form) => format!("{}", form.id),
    };
    let nonce = |verb: &str| {
        let action = format!("wpcf7-{verb}-contact-form_{id}");
        Json::Text(auth::create_nonce(&action))
    };
    let nonces = Json::map(Vec::from([
        ("save", nonce("save")),
        ("copy", nonce("copy")),
        ("delete", nonce("delete")),
    ]));
    let errors = match current {
        // The template has no ID, and no errors kept under it.
        Current::Template => {
            let _filtered = auth::can("wpcf7_edit_contact_form", &[]) && config::validates();
            Json::List(Vec::new())
        }
        Current::Saved(form) => {
            let id = Value::Int(i64::try_from(form.id).unwrap_or(i64::MAX));
            if auth::can("wpcf7_edit_contact_form", &[id]) && config::validates() {
                let form_json = form_json(form, &scan(&form.form));
                config::messages(&config::stored(form.id), &form_json)
            } else {
                Json::List(Vec::new())
            }
        }
    };
    let validator = Json::map(Vec::from([
        ("errors", errors),
        ("docUrl", Json::text(config::DOC_URL)),
    ]));
    entries.push(("nonce", nonces));
    entries.push(("configValidator", validator));
    Json::map(entries)
}

/// `wp_json_encode( $value, JSON_PRETTY_PRINT )`: four spaces a level, an
/// empty array or object on one line, strings as `json_encode()` writes
/// them with no other flag.
pub(crate) fn pretty(value: &Json) -> String {
    let mut out = String::new();
    write(value, 0, &mut out);
    out
}

fn write(value: &Json, depth: usize, out: &mut String) {
    let pad = |depth: usize| " ".repeat(depth * 4);
    match value {
        Json::List(items) if items.is_empty() => out.push_str("[]"),
        Json::Map(entries) if entries.is_empty() => out.push_str("{}"),
        Json::List(items) => {
            out.push_str("[\n");
            for (at, item) in items.iter().enumerate() {
                out.push_str(&pad(depth + 1));
                write(item, depth + 1, out);
                out.push_str(if at + 1 < items.len() { ",\n" } else { "\n" });
            }
            out.push_str(&pad(depth));
            out.push(']');
        }
        Json::Map(entries) => {
            out.push_str("{\n");
            for (at, (key, item)) in entries.iter().enumerate() {
                out.push_str(&pad(depth + 1));
                out.push_str(&crate::assets::php_string(key));
                out.push_str(": ");
                write(item, depth + 1, out);
                out.push_str(if at + 1 < entries.len() { ",\n" } else { "\n" });
            }
            out.push_str(&pad(depth));
            out.push('}');
        }
        Json::Text(text) => out.push_str(&crate::assets::php_string(text)),
        scalar => out.push_str(&scalar.encode()),
    }
}

#[cfg(test)]
mod tests;
