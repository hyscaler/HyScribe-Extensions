// SPDX-License-Identifier: AGPL-3.0-or-later

//! The honeypot of CF7 Apps 3.10.0 ported to HyScribe (ADR 0022), on
//! HyScribe Contact Forms: the `[honeypot]` form-tag, a field people do
//! not see and bots fill in, with its optional time check; the spam
//! check on `wpcf7_spam` that refuses a submission that filled it in or
//! came too fast, counting each one; the silent answer that tells such a
//! bot its message was sent; and the front end's stylesheet. Its
//! settings are read from CF7 Apps' options as PHP keeps them. The other
//! apps of CF7 Apps, its settings screens and the dynamic honeypot are
//! not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{Plugin, SdkError, Value, context, hooks, options};

pub mod config;
pub mod php;
pub mod spam;
pub mod tag;

use php::Val;

/// CF7 Apps' version, `CF7APPS_VERSION`.
pub const VERSION: &str = "3.10.0";

hyscribe_sdk::callbacks! {
    enum Cb {
        Types => on_types,
        Html => on_html,
        Spam => spam::on_spam,
        Silent => spam::on_silent,
        Style => on_style,
    }
}

type Answer = Result<Value, String>;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// PHP's truthiness of what a filter answered.
fn truthy(value: &Value) -> bool {
    Val::of(value).truthy()
}

/// The argument at `n`, null where there is none.
fn arg(args: &[Value], n: usize) -> Val {
    args.get(n).map_or(Val::Null, Val::of)
}

/// `honeypot4cf7_add_form_tag()` on `wpcf7_init`, through Contact Forms'
/// `hyscribe_wpcf7_form_tag_types`: the `honeypot` type with `name-attr`
/// and `not-for-mail`, and `do-not-store` unless the settings store it.
fn on_types(args: Vec<Value>) -> Answer {
    let mut types = match arg(&args, 0) {
        types @ Val::Arr(_) => types,
        _ => Val::Arr(Vec::new()),
    };
    let settings = config::option(config::SETTINGS)?;
    let config = config::config(&settings)?;
    let features = Val::map(Vec::from([
        ("name-attr", Val::Bool(true)),
        (
            "do-not-store",
            Val::Bool(!config.at("store_honeypot").truthy()),
        ),
        ("not-for-mail", Val::Bool(true)),
    ]));
    types.set(tag::TYPE, features);
    Ok(types.value())
}

/// `honeypot4cf7_form_tag_handler()` through Contact Forms'
/// `hyscribe_wpcf7_form_tag_html`: the field of a `honeypot` form-tag,
/// any other type's markup as it came.
fn on_html(mut args: Vec<Value>) -> Answer {
    let tag = tag::Tag::of(&arg(&args, 1));
    if tag.kind != tag::TYPE {
        return Ok(match args.is_empty() {
            true => Value::Text(String::new()),
            false => args.swap_remove(0),
        });
    }
    let tip = arg(&args, 3).text();
    Ok(Value::Text(tag::html(&tag, &tip)?))
}

/// `honeypot4cf7_enqueue_frontend_styles()` on `wpcf7_enqueue_scripts`:
/// its (empty) stylesheet, on the front end only.
fn on_style(_: Vec<Value>) -> Answer {
    if context::is_admin().map_err(why)? {
        return Ok(Value::Null);
    }
    let style = Asset {
        kind: AssetKind::Style,
        handle: "cf7apps-honeypot-frontend".into(),
        src: "legacy-honeypot/includes/css/honeypot-frontend.css".into(),
        deps: Vec::new(),
        version: Some(VERSION.into()),
        placement: "all".into(),
    };
    assets::register(&style).map_err(why)?;
    assets::enqueue(AssetKind::Style, &style.handle).map_err(why)?;
    Ok(Value::Null)
}

/// The plugin.
pub struct Honeypot;

impl Plugin for Honeypot {
    fn init() -> Result<(), String> {
        let done = [
            hooks::on_filter("hyscribe_wpcf7_form_tag_types", Cb::Types, 10, 1),
            hooks::on_filter("hyscribe_wpcf7_form_tag_html", Cb::Html, 10, 4),
            hooks::on_filter("wpcf7_spam", Cb::Spam, 10, 3),
            hooks::on_filter("wpcf7_feedback_response", Cb::Silent, 20, 3),
            hooks::on_action("wpcf7_enqueue_scripts", Cb::Style, 10, 0),
        ];
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map(|_| ())
            .map_err(why)
    }

    fn activate() -> Result<(), String> {
        config::activate()
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    /// `honeypot4cf7_uninstall()`: the older settings deleted.
    fn uninstall() -> Result<(), String> {
        options::delete(config::LEGACY).map(|_| ()).map_err(why)
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::Honeypot);
}

#[cfg(test)]
mod tests;
