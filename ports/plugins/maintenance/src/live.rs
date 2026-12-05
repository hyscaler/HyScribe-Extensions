// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: the maintenance page answered from
//! `template_redirect`, where WordPress's template loader would have run
//! `template_include`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, auth, context, format, hooks, options, rewrite, superglobals};

use crate::decide::{Request, shows};
use crate::json::{Json, parse};
use crate::markup::Wp;
use crate::page::{Site, render};
use crate::{Callback, Maintenance};

/// `template_redirect`'s priority: after core's callbacks, as `template_include` runs after it.
const PRIORITY: i32 = 99;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The host's own functions.
pub(crate) struct Live;

impl Wp for Live {
    fn esc_url(&self, url: &str) -> String {
        format::esc_url(url, None).unwrap_or_default()
    }

    fn strip_tags(&self, text: &str) -> String {
        format::wp_strip_all_tags(text, false).unwrap_or_default()
    }
}

/// The query vars the plugin reads as `$_GET`, and the callback.
pub(crate) fn init() -> Result<(), String> {
    for name in ["maintenance-preview", "mainwpsignature"] {
        rewrite::add_query_var(name).map_err(why)?;
    }
    hooks::on_action("template_redirect", Callback::Redirect, PRIORITY, 0).map_err(why)
}

/// A text option, empty when it is not stored.
fn setting(name: &str) -> String {
    match options::get(name) {
        Ok(Some(value)) => value.text().map(String::from).unwrap_or_default(),
        _ => String::new(),
    }
}

/// A `$_SERVER` entry, empty when unset or not granted.
fn server(name: &str) -> String {
    let bytes = superglobals::server(name)
        .ok()
        .flatten()
        .unwrap_or_default();
    String::from_utf8_lossy(&bytes).into_owned()
}

/// The requests WordPress never gives a template: feeds, `robots.txt`, the favicon, trackbacks.
fn templated() -> bool {
    ["is_feed", "is_robots", "is_favicon", "is_trackback"]
        .iter()
        .all(|tag| !context::is(tag, &[]).unwrap_or(false))
}

/// The option's `options` array, when the plugin has stored it.
fn stored() -> Option<Json> {
    let Ok(Some(Value::Json(text))) = options::get("mtnc-options") else {
        return None;
    };
    parse(&text)?.get("options").cloned()
}

/// `template_redirect`: the page for a request that gets it.
pub(crate) fn redirect(_: Vec<Value>) -> Result<Value, String> {
    let Some(stored) = stored().filter(|_| templated()) else {
        return Ok(Value::Null);
    };
    let uri = context::request_uri().map_err(why)?;
    let (home, siteurl) = (setting("home"), setting("siteurl"));
    let preview = rewrite::query_var("maintenance-preview");
    let request = Request {
        home: &home,
        siteurl: &siteurl,
        uri: &uri,
        ip: &server("REMOTE_ADDR"),
        agent: &server("HTTP_USER_AGENT"),
        logged_in: auth::current_user() != 0,
        preview: preview.is_some(),
        mainwp: rewrite::query_var("mainwpsignature").is_some(),
    };
    let force = |value| hooks::filter::<Maintenance>("mtnc_force_display", value, &[]);
    if !shows(&stored, &request, force) {
        return Ok(Value::Null);
    }
    let (name, tagline) = (setting("blogname"), setting("blogdescription"));
    let locale = context::get_locale().map_err(why)?;
    let site = Site {
        home: &home,
        siteurl: &siteurl,
        name: &name,
        tagline: &tagline,
        locale: &locale,
        rtl: context::is("is_rtl", &[]).unwrap_or(false),
        request_uri: &uri,
        nonce: &auth::create_nonce("mtnc_login"),
    };
    let answer = render(&Live, &site, &stored, preview.as_deref());
    rewrite::respond(answer.status, &answer.headers, answer.body.as_bytes()).map_err(why)?;
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
