// SPDX-License-Identifier: AGPL-3.0-or-later

//! Getwid 3.0.4's front end ported to HyScribe (ADR 0022): the stylesheets
//! and scripts of its Media & Text Slider, Testimonial and Banner blocks,
//! enqueued when a block renders as WordPress enqueues a block's `style` and
//! `viewScript`, its disabled blocks setting, and the common stylesheet it
//! loads on every page with the inline rules of its settings; and its
//! settings screen, Settings > Getwid.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod admin;
pub mod blocks;
mod live;
pub mod php;
pub mod settings;

/// The version of Getwid this ports, also its common stylesheet's version.
pub(crate) const VERSION: &str = "3.0.4";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Enqueue => live::enqueue,
        Slider => live::slider,
        Testimonial => live::testimonial,
        Banner => live::banner,
        Page => admin::on_page,
        Width => admin::on_width,
        Animation => admin::on_animation,
        Token => admin::on_token,
        Timeout => admin::on_timeout,
        Google => admin::on_google,
        Email => admin::on_email,
        SiteKey => admin::on_site_key,
        SecretKey => admin::on_secret_key,
        Mailchimp => admin::on_mailchimp,
        Blocks => admin::on_blocks,
        Sanitize => admin::on_sanitize,
        Notices => admin::on_notices,
        TokenSaved => admin::on_token_saved,
    }
}

/// The plugin.
pub struct BlockKit;

impl Plugin for BlockKit {
    fn init() -> Result<(), String> {
        live::init().and_then(|()| admin::init())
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
    hyscribe_sdk::plugin!(super::BlockKit);
}

#[cfg(test)]
mod tests;
