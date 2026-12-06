// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Classic Editing, a drop-in port for Classic Editor 1.7.0
//! (ADR 0022): its two options, their values at activation and uninstall, and
//! the filter that gives every post type the classic editor while users may
//! not choose their own. The rest of the plugin (the Writing settings, the
//! per-user and per-post choice, the edit links and the editor switch) needs
//! calls and hooks the SDK and the host do not have (README).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value, hooks, options};

/// The option holding the default editor.
const EDITOR: &str = "classic-editor-replace";
/// The option saying whether users may choose their own editor.
const ALLOW_USERS: &str = "classic-editor-allow-users";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        PostTypeEditor => post_type_editor,
    }
}

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The text of an option; none when it is missing or not a string.
fn option_text(name: &str) -> Result<Option<String>, String> {
    Ok(match options::get(name).map_err(why)? {
        Some(Value::Text(text)) => Some(text),
        _ => None,
    })
}

/// `use_block_editor_for_post_type` as `__return_false` at priority 100,
/// which `init_actions()` adds when the default editor is the classic one
/// and users may not switch. With switching allowed PHP adds
/// `choose_editor()` to another hook instead, which is not ported.
fn post_type_editor(args: Vec<Value>) -> Result<Value, String> {
    let given = args.into_iter().next().unwrap_or(Value::Null);
    let (allow, editor) = option_text(ALLOW_USERS)
        .and_then(|allow| option_text(EDITOR).map(|editor| (allow, editor)))?;
    let allow_users = allow.as_deref() == Some("allow");
    let block = matches!(editor.as_deref(), Some("block" | "no-replace"));
    Ok(if allow_users || block {
        given
    } else {
        Value::Bool(false)
    })
}

/// The plugin.
pub struct ClassicEditing;

impl Plugin for ClassicEditing {
    fn init() -> Result<(), String> {
        hooks::on_filter(
            "use_block_editor_for_post_type",
            Callback::PostTypeEditor,
            100,
            1,
        )
        .map_err(why)
    }

    /// `Classic_Editor::activate()`'s `add_option()` calls.
    fn activate() -> Result<(), String> {
        for (name, value) in [(EDITOR, "classic"), (ALLOW_USERS, "disallow")] {
            options::add(name, &Value::Text(value.into()), None).map_err(why)?;
        }
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }

    /// `Classic_Editor::uninstall()`'s `delete_option()` calls.
    fn uninstall() -> Result<(), String> {
        for name in [EDITOR, ALLOW_USERS] {
            options::delete(name).map_err(why)?;
        }
        Ok(())
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::ClassicEditing);
}

#[cfg(test)]
mod tests;
