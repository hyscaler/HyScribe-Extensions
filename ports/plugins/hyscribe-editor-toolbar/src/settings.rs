// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's two settings arrays as `load_settings()` reads them, and the
//! migration `update_settings()` runs on them.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

pub use crate::fields::Fields;

/// The version the settings are migrated to (`$plugin_version`).
pub const VERSION: i64 = 51010;

/// The options an old release left behind, which the 4.0 migration and the
/// uninstall delete.
pub const OLD_OPTIONS: [&str; 8] = [
    "tadv_options",
    "tadv_toolbars",
    "tadv_plugins",
    "tadv_btns1",
    "tadv_btns2",
    "tadv_btns3",
    "tadv_btns4",
    "tadv_allbtns",
];

const TABLE_OPTIONS: &str = "table_resize_bars,table_grid,table_tab_navigation,table_advtab";

/// `get_default_user_settings()`.
pub fn default_user() -> Fields {
    Fields::of(&[
        ("options", "menubar,advlist,menubar_block,merge_toolbars"),
        (
            "plugins",
            "anchor,code,insertdatetime,nonbreaking,print,searchreplace,table,visualblocks,visualchars,advlist,wptadv",
        ),
        (
            "toolbar_1",
            "formatselect,bold,italic,blockquote,bullist,numlist,alignleft,aligncenter,alignright,link,unlink,undo,redo",
        ),
        (
            "toolbar_2",
            "fontselect,fontsizeselect,outdent,indent,pastetext,removeformat,charmap,wp_more,forecolor,table,wp_help",
        ),
        ("toolbar_3", ""),
        ("toolbar_4", ""),
        (
            "toolbar_classic_block",
            "formatselect,bold,italic,blockquote,bullist,numlist,alignleft,aligncenter,alignright,link,forecolor,backcolor,table,wp_help",
        ),
    ])
}

/// `get_default_admin_settings()`.
pub fn default_admin() -> Fields {
    Fields::of(&[(
        "options",
        "classic_paragraph_block,table_resize_bars,table_grid,table_tab_navigation,table_advtab",
    )])
}

/// A stored settings option: none where `get_option()` answers `false`
/// (missing, or stored as `false`), the array otherwise. Anything that is
/// not an object reads as an empty array.
pub fn stored(value: Option<&crate::Value>) -> Option<Fields> {
    match value? {
        crate::Value::Null | crate::Value::Bool(false) => None,
        crate::Value::Json(text) => Some(Fields::parse(text).unwrap_or_default()),
        _ => Some(Fields::default()),
    }
}

/// PHP's `empty()` of a settings string: `''` and `'0'`.
fn blank(text: &str) -> bool {
    text.is_empty() || text == "0"
}

fn text(map: &Fields, key: &str) -> String {
    map.text(key).unwrap_or_default()
}

/// `! empty( $x[ $key ] ) ? explode( ',', $x[ $key ] ) : array()`.
pub fn list(map: &Fields, key: &str) -> Vec<String> {
    let text = text(map, key);
    if blank(&text) {
        Vec::new()
    } else {
        text.split(',').map(String::from).collect()
    }
}

/// The settings after `load_settings()`.
pub struct Settings {
    /// `tadv_settings`.
    pub user: Fields,
    /// `tadv_admin_settings`.
    pub admin: Fields,
}

impl Settings {
    /// Defaults for an option that is missing, and for the toolbars left empty.
    pub fn load(user: Option<Fields>, admin: Option<Fields>) -> Settings {
        let defaults = default_user();
        let mut user = user.unwrap_or_else(|| defaults.clone());
        for key in defaults
            .keys()
            .filter(|key| ["toolbar_1", "toolbar_classic_block"].contains(key))
        {
            if blank(&text(&user, key)) {
                user.set_raw(key, defaults.raw(key).unwrap_or_default());
            }
        }
        Settings {
            user,
            admin: admin.unwrap_or_else(default_admin),
        }
    }
}

/// What `update_settings()` does.
#[derive(Debug, PartialEq)]
pub enum Migration {
    /// The settings are current.
    Current,
    /// Before 4.0: the defaults, and the old options deleted.
    Fresh,
    /// The settings to store; none for `false`, which stays unwritten.
    Update {
        /// `tadv_admin_settings`.
        admin: Option<Fields>,
        /// `tadv_settings`.
        user: Option<Fields>,
    },
}

/// `(int)` of a stored `tadv_version`: a number, or the digits a text starts with.
pub fn version_of(value: Option<&crate::Value>) -> i64 {
    match value {
        Some(crate::Value::Int(n)) => *n,
        Some(crate::Value::Text(text)) => {
            let text = text.trim_start();
            let sign = usize::from(text.starts_with(['-', '+']));
            let digits = text
                .chars()
                .skip(sign)
                .take_while(char::is_ascii_digit)
                .count();
            text.get(..sign + digits)
                .and_then(|n| n.parse().ok())
                .unwrap_or(0)
        }
        _ => 0,
    }
}

/// `update_settings()` over the stored version and settings.
pub fn migrate(version: i64, admin: Option<Fields>, user: Option<Fields>) -> Migration {
    if version >= VERSION {
        return Migration::Current;
    }
    if version < 4000 {
        return Migration::Fresh;
    }
    let (mut admin, mut user) = (admin, user);
    if version < 5000 {
        let admin_options = text_of(&admin);
        let user_options = text_of(&user);
        let admin_5000 = if blank(&admin_options) {
            "hybrid_mode,classic_paragraph_block".to_string()
        } else if admin_options.contains("no_hybrid_mode") {
            admin_options.replace("no_hybrid_mode", "classic_paragraph_block")
        } else {
            format!("{admin_options},hybrid_mode,classic_paragraph_block")
        };
        let user_5000 = if blank(&user_options) {
            "menubar_block,merge_toolbars".to_string()
        } else if user_options.contains("no_merge_toolbars") {
            user_options.replace("no_merge_toolbars", "menubar_block")
        } else {
            format!("{user_options},menubar_block,merge_toolbars")
        };
        admin
            .get_or_insert_with(Fields::default)
            .set_text("options", &admin_5000);
        user.get_or_insert_with(Fields::default)
            .set_text("options", &user_5000);
    }
    if version < 5200 {
        match admin.as_mut().filter(|map| !map.is_empty()) {
            None => admin = Some(Fields::of(&[("options", TABLE_OPTIONS)])),
            Some(map) => {
                let options = match map.text("options").filter(|o| !blank(o)) {
                    None => TABLE_OPTIONS.to_string(),
                    Some(options) => format!("{options},{TABLE_OPTIONS}"),
                };
                map.set_text("options", &options);
            }
        }
    }
    Migration::Update { admin, user }
}

/// The `options` text of settings, `''` where there are none.
fn text_of(map: &Option<Fields>) -> String {
    map.as_ref().map(|m| text(m, "options")).unwrap_or_default()
}

#[cfg(test)]
mod tests;
