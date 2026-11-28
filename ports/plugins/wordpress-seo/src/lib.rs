// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast SEO 28.9 ported to HyScribe (ADR 0022): its front end head with
//! default settings ([`head`]) and its XML sitemaps ([`sitemap`]), checked
//! against PHP's pages and sitemaps. The component
//! registers nothing yet: the plugin world has no conditional tags, no
//! queried object and no way to replace core's title, robots and
//! canonical, and Yoast's activation needs tables of its own and the clock,
//! which the SDK does not give; activating it is refused until it does.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod head;
pub mod json;
pub mod sitemap;
pub mod text;
pub mod url;

/// The plugin.
pub struct Yoast;

impl Plugin for Yoast {
    fn init() -> Result<(), String> {
        Ok(())
    }

    fn activate() -> Result<(), String> {
        Err(String::from(
            "Yoast SEO's activation needs its own tables and the time, which the SDK does not give",
        ))
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(_: u32, _: Vec<Value>) -> Result<Value, String> {
        Err(String::from("no such callback"))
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
