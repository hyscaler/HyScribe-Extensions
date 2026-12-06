// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast SEO 28.9 ported to HyScribe (ADR 0022): its front end head with
//! default settings ([`head`]) and its XML sitemaps ([`sitemap`]), checked
//! against PHP's pages and sitemaps, and wired to a site where the SDK
//! lets it read what they need (`live`). Activation and upgrades make
//! Yoast's own tables as its migrations leave them (`migrations`), and
//! activation stores its settings, roles and events (`activation`). Its
//! indexable watchers (`watch`) wait for the host to fire save hooks.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

mod activation;
pub mod head;
pub mod images;
pub mod indexable;
pub mod json;
mod live;
mod migrations;
mod pending;
pub mod sitemap;
pub mod text;
pub mod url;
mod watch;

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        HeadSetup => live::head_setup,
        Head => live::head,
        Title => live::title,
        Robots => live::robots,
        CoreSitemaps => live::core_sitemaps,
        Sitemaps => live::sitemaps,
        SavedPost => watch::saved_post_hook,
        DeletedPost => watch::deleted_post_hook,
        SavedPrimaryTerms => watch::saved_primary_terms_hook,
        DeletedPrimaryTerms => watch::deleted_primary_terms_hook,
        SavedTerm => watch::saved_term_hook,
        DeletedTerm => watch::deleted_term_hook,
        SavedUser => watch::saved_user_hook,
        DeletedUser => watch::deleted_user_hook,
        General => watch::general_hook,
    }
}

/// The plugin.
pub struct Yoast;

impl Plugin for Yoast {
    fn init() -> Result<(), String> {
        live::init(live::SITEMAPS, watch::WATCHING)
    }

    fn activate() -> Result<(), String> {
        migrations::run()?;
        activation::run(pending::SERVED)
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
