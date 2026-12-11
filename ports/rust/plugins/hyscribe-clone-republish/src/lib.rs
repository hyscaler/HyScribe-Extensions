// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Clone and Republish: Duplicate Post 4.7's copy logic as pure
//! code (the post array, meta keys and taxonomies of a clone, a new draft
//! and a Rewrite and Republish copy, the checks of the three link handlers
//! and `Permissions_Helper`'s decisions), and its first-load options and
//! `copy_posts` capability, run on activation. Its row actions, admin bar,
//! settings page and the writes of a copy need hooks and calls the SDK does
//! not have, and are not wired (README).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod copy;
pub mod handler;
pub mod json;
pub mod permissions;
pub mod php;
pub mod settings;
pub mod upgrade;
pub mod version;

#[cfg(test)]
mod testing;

/// The plugin.
pub struct CloneRepublish;

impl Plugin for CloneRepublish {
    fn init() -> Result<(), String> {
        Ok(())
    }

    /// What the first admin load of the PHP plugin stores.
    fn activate() -> Result<(), String> {
        upgrade::run()
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    /// A new version of the plugin runs the same routine.
    fn upgrade(_previous: &str) -> Result<(), String> {
        upgrade::run()
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Err(String::from("no such callback"))
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::CloneRepublish);
}

#[cfg(test)]
mod tests;
