// SPDX-License-Identifier: AGPL-3.0-or-later

//! CookieYes 3.5.10 ported to HyScribe (ADR 0022): the consent banner of a
//! site that runs the plugin on its own, without the CookieYes web app. The
//! port reads what the original stored (its three tables and its options)
//! and hands the banner script what the original hands it. The admin
//! screens and the template's generation are not ported; activation makes
//! the tables, the default banners and categories and the default template.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod banner;
pub mod config;
pub mod data;
mod entities;
mod install;
pub mod json;
mod live;
pub mod php;
pub mod settings;
pub mod shortcodes;
pub mod store;

/// The plugin's install id.
pub(crate) const ID: &str = "hyscribe-cookie-consent";
/// The version of CookieYes this ports.
pub(crate) const VERSION: &str = "3.5.10";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Enqueue => live::enqueue,
        Head => live::head,
        Footer => live::footer,
    }
}

/// The plugin.
pub struct CookieConsent;

impl Plugin for CookieConsent {
    fn init() -> Result<(), String> {
        live::init()
    }

    fn activate() -> Result<(), String> {
        install::activate().map_err(|error| alloc::format!("{error:?}"))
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
    hyscribe_sdk::plugin!(super::CookieConsent);
}

#[cfg(test)]
mod tests;
