// SPDX-License-Identifier: AGPL-3.0-or-later

//! XML Sitemap Generator for Google 4.1.26 ported to HyScribe (ADR 0022):
//! its sitemap index and sitemaps ([`sitemap`]) as pure functions of what a
//! [`sitemap::Source`] reads, its robots.txt lines ([`robots`]) and its
//! IndexNow ping ([`ping`]), checked against PHP's answers, and wired to a
//! site (`live`) where SDK 0.7 serves what they read.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod entry;
pub mod json;
mod live;
pub mod php;
pub mod ping;
pub mod robots;
pub mod route;
pub mod settings;
pub mod sitemap;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Route => live::template_redirect,
        CoreSitemaps => live::core_sitemaps,
        Robots => live::robots_txt,
        Transition => live::transition,
        Ping => live::ping,
    }
}

/// The plugin.
pub struct SitemapGenerator;

impl Plugin for SitemapGenerator {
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

#[cfg(test)]
mod tests;

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::SitemapGenerator);
}
