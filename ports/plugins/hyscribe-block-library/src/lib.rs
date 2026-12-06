// SPDX-License-Identifier: AGPL-3.0-or-later

//! Spectra Legacy 2.20.7 ported to HyScribe (ADR 0022): the front end styles
//! of the blocks of a post, as PHP builds them from the blocks' attributes.
//! [`page::of`] reads a post's content and gives the stylesheet Spectra
//! prints for it. What the port does not print is refused, not guessed.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod block;
pub mod blocks;
pub mod css;
mod live;
pub mod page;
pub mod php;

/// The version of Spectra this ports, also its assets' version.
pub(crate) const VERSION: &str = "2.20.7";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Enqueue => live::enqueue,
        Head => live::head,
    }
}

/// The plugin.
pub struct BlockLibrary;

impl Plugin for BlockLibrary {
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
    hyscribe_sdk::plugin!(super::BlockLibrary);
}

#[cfg(test)]
mod tests;
