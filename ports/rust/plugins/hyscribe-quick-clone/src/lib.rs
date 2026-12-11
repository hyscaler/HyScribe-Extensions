// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Quick Clone, a drop-in port for Duplicate Page 4.5.9: the copy
//! of a post with its fields, terms and meta, the links that start it and
//! the settings page, as pure code over the WordPress calls the host must
//! offer (`copy::Wp`), tested against PHP's own calls and output. The
//! component wires what the SDK reaches today, the options Duplicate Page
//! stores on activation; the action, its links and the settings page wait
//! for host calls the README lists.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value, options};

pub mod copy;
mod entities;
pub mod links;
pub mod page;
pub mod php;
pub mod settings;

/// The plugin.
pub struct QuickClone;

impl Plugin for QuickClone {
    fn init() -> Result<(), String> {
        Ok(())
    }

    /// `duplicate_page_install()`: the default settings, unless a status is stored.
    fn activate() -> Result<(), String> {
        let stored = match options::get(settings::OPTION).map_err(|e| format!("{e:?}"))? {
            Some(Value::Json(json)) => Some(json),
            _ => None,
        };
        if settings::needs_defaults(stored.as_deref()) {
            let value = Value::Json(String::from(settings::DEFAULTS));
            options::set(settings::OPTION, &value, None).map_err(|e| format!("{e:?}"))?;
        }
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Err(String::from("no such callback"))
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::QuickClone);
}

#[cfg(test)]
mod tests;
