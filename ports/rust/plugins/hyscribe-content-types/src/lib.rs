// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Content Types: Custom Post Type UI 1.19.3 ported to HyScribe
//! (ADR 0022). Its stored post types and taxonomies are registered on every
//! request as the original registers them, and its saves, deletes, import and
//! export are ported as pure code over the options. Its forms, listings and
//! Get Code tab, and what an admin page cannot yet read of its request, are
//! not ported (README).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod json;
mod live;
pub mod php;
pub mod register;
pub mod save;
pub mod tools;

mod entities;

/// The plugin.
pub struct ContentTypes;

impl Plugin for ContentTypes {
    fn init() -> Result<(), String> {
        live::init()
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    /// The plugin adds no hooks, so the host has no callback to run.
    fn invoke(callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Err(alloc::format!("no callback {callback}"))
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::ContentTypes);
}

#[cfg(test)]
mod tests;
