// SPDX-License-Identifier: AGPL-3.0-or-later

//! Rank Math SEO 1.0.283 ported to HyScribe (ADR 0022): its front end head
//! ([`head`]) and XML sitemaps ([`sitemap`]), checked against PHP's pages and
//! sitemaps, and wired to a site where the SDK lets it read what they need
//! (`live`).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod head;
pub mod json;
mod live;
pub mod settings;
pub mod sitemap;
pub mod text;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Head => live::head,
        Title => live::title,
        Robots => live::robots,
    }
}

/// The plugin.
pub struct RankMath;

impl Plugin for RankMath {
    fn init() -> Result<(), String> {
        live::init()
    }

    fn activate() -> Result<(), String> {
        live::add_defaults()
    }

    fn upgrade(_previous: &str) -> Result<(), String> {
        live::add_defaults()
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
    hyscribe_sdk::plugin!(super::RankMath);
}

#[cfg(test)]
mod tests;
