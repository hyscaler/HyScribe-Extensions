// SPDX-License-Identifier: AGPL-3.0-or-later

//! Maintenance 4.33 ported to HyScribe (ADR 0022): the maintenance page
//! visitors get while the site is under maintenance, its status and
//! headers, and which requests it lets through. The settings page, the
//! status switch of the admin bar and the page's login are not ported:
//! the SDK has no admin AJAX, no media library picker, no cookies for the
//! plugin and no sign in for it.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod decide;
mod entities;
mod fonts;
pub mod json;
mod live;
pub mod markup;
pub mod page;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Redirect => live::redirect,
    }
}

/// The plugin.
pub struct Maintenance;

impl Plugin for Maintenance {
    fn init() -> Result<(), String> {
        live::init()
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::Maintenance);
}

#[cfg(test)]
mod tests;
