// SPDX-License-Identifier: AGPL-3.0-or-later

//! Redirection 5.10.1 ported to HyScribe (ADR 0022): its URL matching, the
//! front end's redirect decision, its tables and its CSV import.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value};

pub mod csv;
pub mod install;
pub mod options;
pub mod pcre;
pub mod php;
pub mod redirect;
pub mod regex;
pub mod url;

/// `REDIRECTION_VERSION`.
pub const VERSION: &str = "5.10.1";

/// What the port does not answer, where guessing PHP's answer would be
/// wrong: a regex feature, a match type or a URL form it does not run.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Unsupported;

fn why(error: SdkError) -> String {
    alloc::format!("{error:?}")
}

/// The plugin component.
pub struct Redirection;

impl Plugin for Redirection {
    fn init() -> Result<(), String> {
        Ok(())
    }

    fn activate() -> Result<(), String> {
        install::activate().map_err(why)
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn uninstall() -> Result<(), String> {
        install::uninstall().map_err(why)
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::Redirection);
}

#[cfg(test)]
mod golden;
#[cfg(test)]
mod tests;
