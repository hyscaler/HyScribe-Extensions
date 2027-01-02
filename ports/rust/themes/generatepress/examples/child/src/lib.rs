// SPDX-License-Identifier: AGPL-3.0-or-later

//! A child theme of GeneratePress's port (ADR 0023, "Child classic
//! themes"), its `functions.php` and GeneratePress's in one component, as PHP
//! loads both: GeneratePress's hooks, which enqueue the child's `style.css`
//! as `generate-child` after GeneratePress's stylesheet, then the child's
//! one, which adds a theme support. Every template is the parent's.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Theme, Value, hooks, theme};
use hyscribe_theme_generatepress::GeneratePress;

hyscribe_sdk::callbacks! {
    enum Own {
        Setup => setup,
    }
}

/// A callback's answer.
type Answer = Result<Value, String>;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// `add_theme_support( 'responsive-embeds' )` on `after_setup_theme`, after
/// GeneratePress's own setup.
fn setup(_: Vec<Value>) -> Answer {
    theme::add_support("responsive-embeds", &[]).map_err(why)?;
    Ok(Value::Null)
}

/// The theme: GeneratePress with the child's hooks.
pub struct Child;

impl Plugin for Child {
    fn init() -> Result<(), String> {
        GeneratePress::init()?;
        let setup = GeneratePress::child_callback(Own::Setup);
        hooks::on_action("after_setup_theme", setup, 11, 0).map_err(why)
    }

    fn activate() -> Result<(), String> {
        GeneratePress::activate()
    }

    fn deactivate() -> Result<(), String> {
        GeneratePress::deactivate()
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        GeneratePress::invoke_with(callback, args, Own::invoke)
    }
}

impl Theme for Child {
    fn render(file: &str) -> Result<Vec<u8>, String> {
        GeneratePress::render(file)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::theme!(super::Child);
}

#[cfg(test)]
mod tests;
