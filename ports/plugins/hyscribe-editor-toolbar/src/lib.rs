// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Editor Toolbar, a drop-in port for Advanced Editor Tools 5.10.1
//! (ADR 0022): its settings options with their migration and uninstall, and
//! the filters that apply them to the classic editor's buttons, plugins and
//! options. The settings screen, the block editor's scripts and the saves
//! need calls and hooks the host does not have (README).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value, hooks, options};

pub mod editor;
pub mod fields;
pub mod settings;

use editor::Editor;
use fields::Fields;
use settings::{Migration, OLD_OPTIONS, VERSION};

/// The user toolbar settings.
const USER: &str = "tadv_settings";
/// The administrator settings.
const ADMIN: &str = "tadv_admin_settings";
/// The settings version.
const VERSION_OPTION: &str = "tadv_version";
/// This package's folder of the editor's plugin files, as a URL path.
const MCE_PATH: &str = "/wp-content/plugins/hyscribe-editor-toolbar/mce/";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Buttons1 => buttons_1,
        Buttons2 => buttons_2,
        Buttons3 => buttons_3,
        Buttons4 => buttons_4,
        Init => init,
        ExternalPlugins => external_plugins,
        TinyMcePlugins => tiny_mce_plugins,
        ExcerptBlocks => excerpt_blocks,
        BlockEditor => block_editor,
    }
}

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The values of the options, in order, none for a missing one.
fn read<const N: usize>(names: [&str; N]) -> Result<alloc::vec::IntoIter<Option<Value>>, String> {
    let values: Result<Vec<_>, _> = names
        .iter()
        .map(|name| options::get(name).map_err(why))
        .collect();
    values.map(Vec::into_iter)
}

fn build(user: Option<Value>, admin: Option<Value>) -> Editor {
    Editor::new(
        settings::stored(user.as_ref()),
        settings::stored(admin.as_ref()),
    )
}

fn editor() -> Result<Editor, String> {
    let mut values = read([USER, ADMIN])?;
    Ok(build(values.next().flatten(), values.next().flatten()))
}

/// The text of a JSON argument, and the editor's id when the hook gives one.
fn arguments(args: &[Value]) -> (Option<&str>, &str) {
    let json = match args.first() {
        Some(Value::Json(text)) => Some(text.as_str()),
        _ => None,
    };
    (json, args.get(1).and_then(Value::text).unwrap_or(""))
}

/// The answer of a filter: the new JSON, or the value as it was given.
fn answer(args: &[Value], new: Option<String>) -> Value {
    match new {
        Some(json) => Value::Json(json),
        None => args.first().cloned().unwrap_or(Value::Null),
    }
}

/// `array_keys( apply_filters( 'tadv_allowed_buttons', $buttons ) )`.
fn known_buttons() -> Vec<String> {
    let given = Value::Json(editor::all_buttons());
    match hooks::filter::<ToolbarPlugin>("tadv_allowed_buttons", given, &[]) {
        Value::Json(text) => Fields::parse(&text)
            .map(|map| map.keys().map(String::from).collect())
            .unwrap_or_default(),
        _ => Vec::new(),
    }
}

fn buttons(row: u8, args: &[Value]) -> Result<Value, String> {
    let (json, editor_id) = arguments(args);
    let new = match json {
        Some(json) => editor()?.buttons(row, json, editor_id, &known_buttons()),
        None => None,
    };
    Ok(answer(args, new))
}

fn buttons_1(args: Vec<Value>) -> Result<Value, String> {
    buttons(1, &args)
}

fn buttons_2(args: Vec<Value>) -> Result<Value, String> {
    buttons(2, &args)
}

fn buttons_3(args: Vec<Value>) -> Result<Value, String> {
    buttons(3, &args)
}

fn buttons_4(args: Vec<Value>) -> Result<Value, String> {
    buttons(4, &args)
}

fn init(args: Vec<Value>) -> Result<Value, String> {
    let (json, editor_id) = arguments(&args);
    let new = match json {
        Some(json) => editor()?.init(json, editor_id),
        None => None,
    };
    Ok(answer(&args, new))
}

fn external_plugins(args: Vec<Value>) -> Result<Value, String> {
    let (json, editor_id) = arguments(&args);
    let mut values = read([USER, ADMIN, "siteurl"])?;
    let editor = build(values.next().flatten(), values.next().flatten());
    let site = match values.next().flatten() {
        Some(Value::Text(url)) => url,
        _ => String::new(),
    };
    let base = format!("{}{MCE_PATH}", site.trim_end_matches('/'));
    let new = json.and_then(|json| editor.external_plugins(json, editor_id, &base));
    Ok(answer(&args, new))
}

fn tiny_mce_plugins(args: Vec<Value>) -> Result<Value, String> {
    let (json, editor_id) = arguments(&args);
    let new = match json {
        Some(json) => editor()?.tiny_mce_plugins(json, editor_id),
        None => None,
    };
    Ok(answer(&args, new))
}

fn excerpt_blocks(args: Vec<Value>) -> Result<Value, String> {
    let new = arguments(&args).0.and_then(editor::excerpt_blocks);
    Ok(answer(&args, new))
}

/// `__return_false` at 1000 when the settings replace the block editor.
fn block_editor(args: Vec<Value>) -> Result<Value, String> {
    if editor()?.replaces_block_editor() {
        return Ok(Value::Bool(false));
    }
    Ok(args.into_iter().next().unwrap_or(Value::Null))
}

fn json(fields: Fields) -> Value {
    Value::Json(fields.to_json())
}

/// `update_settings()`, which PHP runs on the admin's `plugins_loaded`.
fn update_settings() -> Result<(), String> {
    let mut values = read([VERSION_OPTION, ADMIN, USER])?;
    let version = settings::version_of(values.next().flatten().as_ref());
    let admin = settings::stored(values.next().flatten().as_ref());
    let user = settings::stored(values.next().flatten().as_ref());
    let mut writes = Vec::new();
    let mut old = Vec::new();
    match settings::migrate(version, admin, user) {
        Migration::Current => return Ok(()),
        Migration::Fresh => {
            writes.push((USER, json(settings::default_user())));
            writes.push((ADMIN, json(settings::default_admin())));
            old.extend(OLD_OPTIONS);
        }
        Migration::Update { admin, user } => {
            writes.extend(admin.map(|admin| (ADMIN, json(admin))));
            writes.extend(user.map(|user| (USER, json(user))));
        }
    }
    writes.push((VERSION_OPTION, Value::Int(VERSION)));
    for (name, value) in &writes {
        options::set(name, value, None).map_err(why)?;
    }
    for name in old {
        options::delete(name).map_err(why)?;
    }
    Ok(())
}

/// The plugin.
pub struct ToolbarPlugin;

impl Plugin for ToolbarPlugin {
    fn init() -> Result<(), String> {
        for (hook, callback, priority, args) in [
            ("mce_buttons", Callback::Buttons1, 999, 2),
            ("mce_buttons_2", Callback::Buttons2, 999, 2),
            ("mce_buttons_3", Callback::Buttons3, 999, 2),
            ("mce_buttons_4", Callback::Buttons4, 999, 2),
            ("tiny_mce_before_init", Callback::Init, 10, 2),
            ("mce_external_plugins", Callback::ExternalPlugins, 999, 2),
            ("tiny_mce_plugins", Callback::TinyMcePlugins, 999, 2),
            ("excerpt_allowed_blocks", Callback::ExcerptBlocks, 10, 1),
            (
                "use_block_editor_for_post_type",
                Callback::BlockEditor,
                1000,
                1,
            ),
        ] {
            hooks::on_filter(hook, callback, priority, args).map_err(why)?;
        }
        Ok(())
    }

    /// The migration PHP runs when the admin loads, once, as the plugin goes active.
    fn activate() -> Result<(), String> {
        update_settings()
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }

    /// `uninstall.php`'s `delete_option()` calls.
    fn uninstall() -> Result<(), String> {
        for name in [USER, ADMIN, VERSION_OPTION].into_iter().chain(OLD_OPTIONS) {
            options::delete(name).map_err(why)?;
        }
        Ok(())
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::ToolbarPlugin);
}

#[cfg(test)]
mod tests;
