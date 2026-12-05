// SPDX-License-Identifier: AGPL-3.0-or-later

//! Disable Comments 2.9.2 ported to HyScribe (ADR 0022): the filters that
//! close comments and pings for the post types it lists, or everywhere, and
//! zero a post's comment count, over the settings it stores. Its settings
//! page, the delete tool, the REST, feed, header and admin parts need hooks
//! and calls the SDK does not have, and are not ported (README).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value, options};

pub mod json;
mod live;
pub mod settings;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        CommentsOpen => live::comments_open,
        CommentsNumber => live::comments_number,
    }
}

/// The plugin.
pub struct DisableComments;

impl Plugin for DisableComments {
    fn init() -> Result<(), String> {
        live::init()
    }

    /// The options the first load of the PHP plugin stores.
    fn activate() -> Result<(), String> {
        live::activate()
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }

    /// `uninstall.php`: its options go, `disable_comment_version` stays.
    fn uninstall() -> Result<(), String> {
        options::delete(live::OPTION)
            .map(|_| ())
            .map_err(|error| alloc::format!("{error:?}"))
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::DisableComments);
}

#[cfg(test)]
mod tests;
