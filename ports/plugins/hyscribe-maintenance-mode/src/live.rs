// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: the maintenance page answered from
//! `template_redirect`, where WordPress's template loader would have run
//! `template_include`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::cell::RefCell;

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

/// The host's own functions; the first call that fails is kept for the
/// log, and the page is sent as the answers the host did give make it.
#[derive(Default)]
pub(crate) struct Live {
    failed: RefCell<Option<String>>,
}

impl Live {
    /// The answer, or the type's default once an error is kept.
    fn ask<T: Default>(&self, answer: Result<T, SdkError>) -> T {
        answer.unwrap_or_else(|error| {
            self.failed.borrow_mut().get_or_insert(why(error));
            T::default()
        })
    }

    /// A text option, empty when it is not stored.
    fn setting(&self, name: &str) -> String {
        let held = options::get(name).map(|held| {
            held.and_then(|value| value.text().map(String::from))
                .unwrap_or_default()
        });
        self.ask(held)
    }

    /// A `$_SERVER` entry, empty when it is not set.
    fn server(&self, name: &str) -> String {
        let held = superglobals::server(name)
            .map(|bytes| String::from_utf8_lossy(&bytes.unwrap_or_default()).into_owned());
        self.ask(held)
    }
}

impl Wp for Live {
    fn esc_url(&self, url: &str) -> String {
        self.ask(format::esc_url(url, None))
    }

    fn strip_tags(&self, text: &str) -> String {
        self.ask(format::wp_strip_all_tags(text, false))
    }
}

/// The query vars the plugin reads as `$_GET`, and the callback.
pub(crate) fn init() -> Result<(), String> {
    for name in ["maintenance-preview", "mainwpsignature"] {
        rewrite::add_query_var(name).map_err(why)?;
    }
    hooks::on_action("template_redirect", Callback::Redirect, PRIORITY, 0).map_err(why)
}

/// The requests WordPress never gives a template: feeds, `robots.txt`, the favicon, trackbacks.
fn templated(live: &Live) -> bool {
    ["is_feed", "is_robots", "is_favicon", "is_trackback"]
        .iter()
        .all(|tag| !live.ask(context::is(tag, &[])))
}

/// The option's `options` array, when the plugin has stored it.
fn stored() -> Result<Option<Json>, String> {
    let Some(Value::Json(text)) = options::get("mtnc-options").map_err(why)? else {
        return Ok(None);
    };
    Ok(parse(&text).and_then(|stored| stored.get("options").cloned()))
}

/// `template_redirect`: the page for a request that gets it. A call of the
/// host's that failed is returned for the log once the page is sent.
pub(crate) fn redirect(_: Vec<Value>) -> Result<Value, String> {
    let Some(stored) = stored()? else {
        return Ok(Value::Null);
    };
    let live = Live::default();
    if !templated(&live) {
        return Ok(Value::Null);
    }
    let uri = context::request_uri().map_err(why)?;
    let (home, siteurl) = (live.setting("home"), live.setting("siteurl"));
    let preview = rewrite::query_var("maintenance-preview");
    let request = Request {
        home: &home,
        siteurl: &siteurl,
        uri: &uri,
        ip: &live.server("REMOTE_ADDR"),
        agent: &live.server("HTTP_USER_AGENT"),
        logged_in: auth::current_user() != 0,
        preview: preview.is_some(),
        mainwp: rewrite::query_var("mainwpsignature").is_some(),
    };
    let force = |value| hooks::filter::<Maintenance>("mtnc_force_display", value, &[]);
    if !shows(&stored, &request, force) {
        return Ok(Value::Null);
    }
    let (name, tagline) = (live.setting("blogname"), live.setting("blogdescription"));
    let locale = context::get_locale().map_err(why)?;
    let site = Site {
        home: &home,
        siteurl: &siteurl,
        name: &name,
        tagline: &tagline,
        locale: &locale,
        rtl: live.ask(context::is("is_rtl", &[])),
        request_uri: &uri,
        nonce: &auth::create_nonce("mtnc_login"),
    };
    let answer = render(&live, &site, &stored, preview.as_deref());
    rewrite::respond(answer.status, &answer.headers, answer.body.as_bytes()).map_err(why)?;
    live.failed.take().map_or(Ok(Value::Null), Err)
}

#[cfg(test)]
mod tests;
