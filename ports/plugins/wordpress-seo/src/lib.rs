// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast SEO 28.9 ported to HyScribe (ADR 0022): its front end head with
//! default settings ([`head`]) and its XML sitemaps ([`sitemap`]), checked
//! against PHP's pages and sitemaps, and wired to a site where the SDK
//! lets it read what they need (`live`). Activation and upgrades make
//! Yoast's own tables as its migrations leave them (`migrations`).

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod head;
pub mod indexable;
pub mod json;
mod live;
mod migrations;
pub mod sitemap;
pub mod text;
pub mod url;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        HeadSetup => live::head_setup,
        Head => live::head,
        Title => live::title,
        Robots => live::robots,
        CoreSitemaps => live::core_sitemaps,
        Sitemaps => live::sitemaps,
    }
}

/// The plugin.
pub struct Yoast;

impl Plugin for Yoast {
    fn init() -> Result<(), String> {
        live::init(live::SITEMAPS)
    }

    fn activate() -> Result<(), String> {
        migrations::run()
    }

    fn upgrade(_previous: &str) -> Result<(), String> {
        migrations::run()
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
    hyscribe_sdk::plugin!(super::Yoast);
}

#[cfg(test)]
mod tests;
