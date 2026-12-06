// SPDX-License-Identifier: AGPL-3.0-or-later

//! All in One SEO 5.0.6.1 ported to HyScribe (ADR 0022): its front end
//! head ([`head`]) and JSON-LD schema with the plugin's default settings,
//! checked against PHP's pages, and wired to a site where the SDK lets it
//! read what they need (`live`). A page or setting outside what is ported is
//! left to core.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod head;
pub mod json;
mod live;
mod schema;
pub mod text;
pub mod url;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        HeadSetup => live::head_setup,
        Head => live::head,
        Title => live::title,
        Robots => live::robots,
    }
}

/// The plugin.
pub struct SearchOptimizer;

impl Plugin for SearchOptimizer {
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
    hyscribe_sdk::plugin!(super::SearchOptimizer);
}
