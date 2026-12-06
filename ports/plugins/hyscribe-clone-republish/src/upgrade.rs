// SPDX-License-Identifier: AGPL-3.0-or-later

//! `duplicate_post_plugin_upgrade()`: the options and the `copy_posts`
//! capability the plugin stores the first time it loads in the admin,
//! and what it changes when it finds an older version's options.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::cmp::Ordering;

use hyscribe_sdk::{SdkError, Value, options, roles};

use crate::json::{Json, parse};
use crate::php::{Unserved, empty, text_of, trim};
use crate::version::version_compare;

/// `DUPLICATE_POST_CURRENT_VERSION`.
pub const VERSION: &str = "4.7";

const VERSION_OPTION: &str = "duplicate_post_version";

/// The roles that get `copy_posts` on a first load.
const ROLES: [&str; 4] = ["editor", "administrator", "wpseo_manager", "wpseo_editor"];

/// The options added when missing, in the order PHP adds them.
pub fn defaults() -> Vec<(&'static str, Value)> {
    let text = |s: &str| Value::Text(s.into());
    let json = |s: &str| Value::Json(s.into());
    alloc::vec![
        ("duplicate_post_copytitle", text("1")),
        ("duplicate_post_copydate", text("0")),
        ("duplicate_post_copystatus", text("0")),
        ("duplicate_post_copyslug", text("0")),
        ("duplicate_post_copyexcerpt", text("1")),
        ("duplicate_post_copycontent", text("1")),
        ("duplicate_post_copythumbnail", text("1")),
        ("duplicate_post_copytemplate", text("1")),
        ("duplicate_post_copyformat", text("1")),
        ("duplicate_post_copyauthor", text("0")),
        ("duplicate_post_copypassword", text("0")),
        ("duplicate_post_copyattachments", text("0")),
        ("duplicate_post_copychildren", text("0")),
        ("duplicate_post_copycomments", text("0")),
        ("duplicate_post_copymenuorder", text("1")),
        ("duplicate_post_taxonomies_blacklist", json("[]")),
        ("duplicate_post_blacklist", text("")),
        ("duplicate_post_types_enabled", json("[\"post\",\"page\"]")),
        ("duplicate_post_show_original_column", text("0")),
        ("duplicate_post_show_original_in_post_states", text("0")),
        ("duplicate_post_show_original_meta_box", text("0")),
        (
            "duplicate_post_show_link",
            json("{\"new_draft\":\"1\",\"clone\":\"1\",\"rewrite_republish\":\"1\"}"),
        ),
        ("duplicate_post_show_link_in", json(SHOW_LINKS_IN)),
    ]
}

const SHOW_LINKS_IN: &str =
    "{\"row\":\"1\",\"adminbar\":\"1\",\"submitbox\":\"1\",\"bulkactions\":\"1\"}";

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

fn unserved(error: Unserved) -> String {
    format!("not followed: {}", error.0)
}

fn get(name: &str) -> Result<Option<Value>, String> {
    options::get(name).map_err(why)
}

fn put(name: &str, value: Value) -> Result<(), String> {
    options::set(name, &value, None).map(|_| ()).map_err(why)
}

/// The stored values of `names`, in order.
fn read<const N: usize>(names: [&str; N]) -> Result<[Option<Value>; N], String> {
    let mut out = [const { None }; N];
    for (slot, name) in out.iter_mut().zip(names) {
        *slot = get(name)?;
    }
    Ok(out)
}

/// `empty( $installed_version )`.
fn is_empty(value: Option<&Value>) -> bool {
    match value {
        None | Some(Value::Null | Value::Bool(false) | Value::Int(0)) => true,
        Some(Value::Text(text)) => empty(text),
        Some(_) => false,
    }
}

/// A JSON string literal.
pub(crate) fn quote(text: &str) -> String {
    let mut out = String::from("\"");
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c < ' ' => out.push_str(&format!("\\u{:04x}", u32::from(c))),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

/// What `array_diff( $list, [ 'post_format' ] )` leaves of the stored
/// taxonomies list, keeping its keys, and whether `post_format` was in it.
fn without_post_format(stored: Option<Value>) -> Result<Option<String>, String> {
    let item = |json: &Json| match json {
        Json::Str(s) => Ok(s.clone()),
        Json::Int(n) => Ok(format!("{n}")),
        _ => Err(unserved(Unserved("a taxonomy that is not text"))),
    };
    let entries: Vec<(String, String)> = match stored {
        None | Some(Value::Null | Value::Bool(false) | Value::Int(0)) => return Ok(None),
        Some(Value::Json(text)) => match parse(&text).ok_or("an unreadable list")? {
            Json::List(items) => items
                .iter()
                .enumerate()
                .map(|(i, j)| item(j).map(|s| (format!("{i}"), s)))
                .collect::<Result<_, _>>()?,
            Json::Map(map) => map
                .iter()
                .map(|(k, j)| item(j).map(|s| (k.clone(), s)))
                .collect::<Result<_, _>>()?,
            _ => return Err(unserved(Unserved("not a list"))),
        },
        Some(Value::Text(text)) if empty(&text) => return Ok(None),
        Some(other) => alloc::vec![(String::from("0"), text_of(Some(&other)).map_err(unserved)?)],
    };
    if !entries.iter().any(|(_, s)| s == "post_format") {
        return Ok(None);
    }
    let kept: Vec<&(String, String)> = entries.iter().filter(|(_, s)| s != "post_format").collect();
    let sequential = kept
        .iter()
        .enumerate()
        .all(|(i, (k, _))| *k == format!("{i}"));
    let rows: Vec<String> = kept
        .iter()
        .map(|(k, s)| {
            if sequential {
                quote(s)
            } else {
                format!("{}:{}", quote(k), quote(s))
            }
        })
        .collect();
    let (open, close) = if sequential { ('[', ']') } else { ('{', '}') };
    Ok(Some(format!("{open}{}{close}", rows.join(","))))
}

/// The `Show links in` options of version 3 folded into one array.
fn migrate_show_links_in(stored: [Option<Value>; 4]) -> Result<(), String> {
    let mut rows = Vec::new();
    for ((old, new), stored) in [
        ("duplicate_post_show_row", "row"),
        ("duplicate_post_show_adminbar", "adminbar"),
        ("duplicate_post_show_submitbox", "submitbox"),
        ("duplicate_post_show_bulkactions", "bulkactions"),
    ]
    .into_iter()
    .zip(stored)
    {
        let value = match stored.as_ref() {
            None => String::from("1"),
            other => text_of(other).map_err(unserved)?,
        };
        options::delete(old).map_err(why)?;
        rows.push(format!("{}:{}", quote(new), quote(&value)));
    }
    put(
        "duplicate_post_show_link_in",
        Value::Json(format!("{{{}}}", rows.join(","))),
    )
}

/// Runs the routine: nothing when the stored version is current.
pub fn run() -> Result<(), String> {
    let [
        installed,
        taxonomies,
        blacklist,
        row,
        adminbar,
        submitbox,
        bulkactions,
    ] = read([
        VERSION_OPTION,
        "duplicate_post_taxonomies_blacklist",
        "duplicate_post_blacklist",
        "duplicate_post_show_row",
        "duplicate_post_show_adminbar",
        "duplicate_post_show_submitbox",
        "duplicate_post_show_bulkactions",
    ])?;
    let installed_text = text_of(installed.as_ref()).map_err(unserved)?;
    if installed.is_some() && installed_text == VERSION {
        return Ok(());
    }
    if is_empty(installed.as_ref()) {
        for role in ROLES {
            roles::add_cap(role, "copy_posts", true).map_err(why)?;
        }
        options::add("duplicate_post_show_notice", &Value::Text("1".into()), None).map_err(why)?;
    } else {
        put("duplicate_post_show_notice", Value::Text("0".into()))?;
    }
    for (name, value) in defaults() {
        options::add(name, &value, None).map_err(why)?;
    }
    if let Some(list) = without_post_format(taxonomies)? {
        for (name, value) in [
            ("duplicate_post_copyformat", Value::Text("0".into())),
            ("duplicate_post_taxonomies_blacklist", Value::Json(list)),
        ] {
            put(name, value)?;
        }
    }
    if matches!(blacklist, Some(Value::Json(_))) {
        return Err(unserved(Unserved("an array in the meta list")));
    }
    let text = text_of(blacklist.as_ref()).map_err(unserved)?;
    let mut list: Vec<&str> = text.split(',').map(trim).collect();
    for (key, option) in [
        ("_wp_page_template", "duplicate_post_copytemplate"),
        ("_thumbnail_id", "duplicate_post_copythumbnail"),
    ] {
        if list.contains(&key) {
            put(option, Value::Text("0".into()))?;
            list.retain(|entry| *entry != key);
        }
    }
    put("duplicate_post_blacklist", Value::Text(list.join(",")))?;
    if version_compare(&installed_text, "4.0.0") == Ordering::Less {
        migrate_show_links_in([row, adminbar, submitbox, bulkactions])?;
    }
    options::delete(VERSION_OPTION).map_err(why)?;
    put(VERSION_OPTION, Value::Text(VERSION.into()))
}

#[cfg(test)]
mod tests;
