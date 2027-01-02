// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Header Footer Scripts, a drop-in port for Header and Footer
//! Scripts 2.4.2 (ADR 0022): the three boxes printed in the head, after
//! `<body>` and in the footer at their priorities, a post's own head script,
//! the settings page with its sanitizers, the legacy options' migration and
//! the uninstall. The README lists what it leaves out.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{ObjectKind, Plugin, SdkError, Value, admin, context, hooks, meta, options, wp};

mod page;
pub mod php;

/// The settings page's slug and its option group.
pub const SLUG: &str = "header-and-footer-scripts";

/// The head box.
pub const HEADER: &str = "jamify_hfs_insert_header";
/// The box printed after `<body>`.
pub const BODY: &str = "jamify_hfs_insert_body";
/// The footer box.
pub const FOOTER: &str = "jamify_hfs_insert_footer";
/// The boxes' priorities, in the same order.
pub const PRIORITIES: [&str; 3] = [
    "jamify_hfs_insert_header_priority",
    "jamify_hfs_insert_body_priority",
    "jamify_hfs_insert_footer_priority",
];
/// `jamify_hfs_clean_on_uninstall`.
pub const CLEAN: &str = "jamify_hfs_clean_on_uninstall";

/// A post's own head script.
pub const POST_META: &str = "_inpost_head_script";

/// `admin_init()`'s migration: each legacy option and the one it moves to.
pub const MIGRATED: [(&str, &str); 8] = [
    ("shfs_insert_header", HEADER),
    ("shfs_insert_body", BODY),
    ("shfs_insert_footer", FOOTER),
    ("shfs_insert_header_priority", PRIORITIES[0]),
    ("shfs_insert_body_priority", PRIORITIES[1]),
    ("shfs_insert_footer_priority", PRIORITIES[2]),
    ("shfs_allow_author", "jamify_hfs_allow_author"),
    ("shfs_allow_contributor", "jamify_hfs_allow_contributor"),
];

/// What `uninstall.php` deletes, in its order.
pub const UNINSTALLED: [&str; 14] = [
    "shfs_insert_header",
    "shfs_insert_footer",
    "shfs_insert_header_priority",
    "shfs_insert_footer_priority",
    "shfs_script_access_level",
    HEADER,
    BODY,
    FOOTER,
    PRIORITIES[0],
    PRIORITIES[1],
    PRIORITIES[2],
    "jamify_hfs_allow_author",
    "jamify_hfs_allow_contributor",
    CLEAN,
];

hyscribe_sdk::callbacks! {
    pub enum Cb {
        Head => on_head,
        Body => on_body,
        Footer => on_footer,
        Migrate => on_migrate,
        Page => on_page,
        Trim => on_trim,
        Int => on_int,
        Text => on_text,
    }
}

/// The settings `register_setting()` registers, with their sanitizers.
const SETTINGS: [(&str, Cb); 7] = [
    (HEADER, Cb::Trim),
    (BODY, Cb::Trim),
    (FOOTER, Cb::Trim),
    (PRIORITIES[0], Cb::Int),
    (PRIORITIES[1], Cb::Int),
    (PRIORITIES[2], Cb::Int),
    (CLEAN, Cb::Text),
];

type Answer = Result<Value, String>;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// An option as stored, none when it is not.
fn stored(name: &str) -> Result<Option<Value>, String> {
    options::get(name).map_err(why)
}

/// The option `name` echoed with a line break, unless it is the empty
/// string, as `'' !== $meta` reads it.
fn echoed(name: &str) -> Result<String, String> {
    Ok(match stored(name)? {
        Some(Value::Text(text)) if text.is_empty() => String::new(),
        Some(value) => php::string(&value) + "\n",
        None => String::new(),
    })
}

/// `! is_admin() && ! is_feed() && ! is_robots() && ! is_trackback()`;
/// HyScribe fires these actions on no robots or trackback request.
fn on_a_page() -> bool {
    !context::is_admin().unwrap_or(false) && !context::is_feed().unwrap_or(false)
}

/// What `$meta['synth_header_script']` echoes, with its line break, of a
/// post's meta `held` as `get_post_meta( $id, '_inpost_head_script', true )`
/// reads it: nothing for none or the empty string, PHP's `TypeError` for
/// another string, and a line break alone for a scalar's offset, null.
pub fn post_script(held: Option<&Value>) -> Result<String, String> {
    let script = match held {
        None => return Ok(String::new()),
        Some(Value::Text(text)) if text.is_empty() => return Ok(String::new()),
        Some(Value::Text(_)) => {
            return Err("TypeError: Cannot access offset of type string on string".into());
        }
        Some(Value::Json(json)) => {
            let parsed: serde_json::Value = serde_json::from_str(json).unwrap_or_default();
            match parsed.get("synth_header_script") {
                Some(serde_json::Value::String(text)) => text.clone(),
                Some(serde_json::Value::Number(n)) => format!("{n}"),
                Some(serde_json::Value::Bool(true)) => String::from("1"),
                Some(serde_json::Value::Array(_) | serde_json::Value::Object(_)) => {
                    String::from("Array")
                }
                _ => String::new(),
            }
        }
        Some(_) => String::new(),
    };
    Ok(script + "\n")
}

/// `wp_head()`: the head box, then on a post shown on its own its meta.
fn on_head(_: Vec<Value>) -> Answer {
    let mut out = echoed(HEADER)?;
    if context::is_singular(&[]).unwrap_or(false) {
        let held = match context::get_the_id().ok().flatten() {
            Some(id) => meta::get(ObjectKind::Post, id, POST_META)
                .map_err(why)?
                .into_iter()
                .next(),
            // `get_post_meta( false, ... )` is false.
            None => Some(Value::Bool(false)),
        };
        out.push_str(&post_script(held.as_ref())?);
    }
    Ok(Value::Text(out))
}

/// `wp_body_open()`.
fn on_body(_: Vec<Value>) -> Answer {
    let out = match on_a_page() {
        true => echoed(BODY)?,
        false => String::new(),
    };
    Ok(Value::Text(out))
}

/// `wp_footer()`: the box as it is, without `convert_smilies()` and
/// `do_shortcode()` (README), when it is not empty.
fn on_footer(_: Vec<Value>) -> Answer {
    let text = match on_a_page() {
        true => stored(FOOTER)?.as_ref().map(php::string),
        false => None,
    };
    Ok(Value::Text(match text.unwrap_or_default() {
        text if text.is_empty() => text,
        text => text + "\n",
    }))
}

/// `admin_init()`'s migration: each legacy option copied to its new name
/// where only the legacy one is stored.
fn on_migrate(_: Vec<Value>) -> Answer {
    for (old, new) in MIGRATED {
        if let [None, Some(value)] = &all_stored([new, old])? {
            options::set(new, value, None).map_err(why)?;
        }
    }
    Ok(Value::Null)
}

/// The options `names` as stored, in their order.
fn all_stored<const N: usize>(names: [&str; N]) -> Result<[Option<Value>; N], String> {
    let mut held = [const { None }; N];
    for (slot, name) in held.iter_mut().zip(names) {
        *slot = stored(name)?;
    }
    Ok(held)
}

/// `jamify_hfs_options_panel()`.
fn on_page(_: Vec<Value>) -> Answer {
    let fields = admin::settings_fields(SLUG).map_err(why)?;
    let [p0, p1, p2] = PRIORITIES;
    let [header, body, footer, p0, p1, p2, clean] =
        all_stored([HEADER, BODY, FOOTER, p0, p1, p2, CLEAN])?;
    Ok(Value::Text(page::page(&page::Shown {
        fields: &String::from_utf8_lossy(&fields),
        boxes: [header.as_ref(), body.as_ref(), footer.as_ref()],
        priorities: [p0.as_ref(), p1.as_ref(), p2.as_ref()],
        clean: clean.as_ref(),
    })))
}

/// The value a sanitizer is given.
fn given(args: Vec<Value>) -> Value {
    args.into_iter().next().unwrap_or(Value::Null)
}

/// `trim()`, the boxes' sanitizer. PHP's throws a `TypeError` for an
/// array, which ends `options.php`; the port saves it as empty.
fn on_trim(args: Vec<Value>) -> Answer {
    let text = match given(args) {
        Value::Json(_) => String::new(),
        value => php::trim(&php::string(&value)).into(),
    };
    Ok(Value::Text(text))
}

/// `intval()`, the priorities' sanitizer.
fn on_int(args: Vec<Value>) -> Answer {
    Ok(Value::Int(php::intval(&given(args))))
}

/// `sanitize_text_field()`, the check box's: an array is empty.
fn on_text(args: Vec<Value>) -> Answer {
    let text = match given(args) {
        Value::Json(_) => String::new(),
        value => wp::sanitize_text_field(&php::string(&value)).map_err(why)?,
    };
    Ok(Value::Text(text))
}

/// The plugin.
pub struct HeaderFooterScripts;

impl Plugin for HeaderFooterScripts {
    /// The constructor's hooks, each box at its priority as stored, and
    /// `admin_init()`'s and `admin_menu()`'s registrations.
    fn init() -> Result<(), String> {
        let [head, body, footer] = all_stored(PRIORITIES)?.map(|held| php::priority(held.as_ref()));
        let hooked = [
            ("wp_head", Cb::Head, head),
            ("wp_body_open", Cb::Body, body),
            ("wp_footer", Cb::Footer, footer),
            ("admin_init", Cb::Migrate, 10),
        ];
        for (action, callback, priority) in hooked {
            hooks::on_action(action, callback, priority, 0).map_err(why)?;
        }
        let title = "Header and Footer Scripts";
        admin::add_options_page(title, title, "manage_options", SLUG, Cb::Page).map_err(why)?;
        for (option, sanitize) in SETTINGS {
            admin::register_setting(SLUG, option, "{}", Some(sanitize as u32)).map_err(why)?;
        }
        Ok(())
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    /// `uninstall.php`: every option it knows deleted when
    /// `jamify_hfs_clean_on_uninstall` is `yes`.
    fn uninstall() -> Result<(), String> {
        if stored(CLEAN)? != Some(Value::Text("yes".into())) {
            return Ok(());
        }
        for name in UNINSTALLED {
            options::delete(name).map_err(why)?;
        }
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Answer {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::HeaderFooterScripts);
}

#[cfg(test)]
mod tests;
