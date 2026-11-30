// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site (SDK 0.6): its head through `wp_head`,
//! `pre_get_document_title` and `wp_robots`, and its sitemaps' routes
//! through the `rewrite` interface. A page the SDK does not let the port
//! read is left to core. The sitemaps' routes stay off ([`SITEMAPS`]) until
//! the port builds their XML, so core's sitemaps serve the site meanwhile.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::cell::RefCell;

use hyscribe_sdk::{SdkError, Value, clock, context, format, hooks, options, rewrite};

use crate::Callback;
use crate::head::{self, Head, Page, Site, Wp};
use crate::json::{Parsed, parse};
use crate::sitemap;

/// `WPSEO_Sitemaps_Router::add_rewrite_rules()`, each on top.
const RULES: [(&str, &str); 4] = [
    ("sitemap_index\\.xml$", "index.php?sitemap=1"),
    (
        "([^/]+?)-sitemap([0-9]+)?\\.xml$",
        "index.php?sitemap=$matches[1]&sitemap_n=$matches[2]",
    ),
    (
        "([a-z]+)?-?sitemap\\.xsl$",
        "index.php?yoast-sitemap-xsl=$matches[1]",
    ),
    ("main-sitemap\\.css$", "index.php?yoast-sitemap-css=1"),
];

/// `WPSEO_Sitemaps_Router::add_query_vars()`.
const QUERY_VARS: [&str; 4] = [
    "sitemap",
    "sitemap_n",
    "yoast-sitemap-xsl",
    "yoast-sitemap-css",
];

/// The type of the answers WordPress prints when no other is sent.
const HTML: (&str, &str) = ("Content-Type", "text/html; charset=UTF-8");

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// Whether Yoast's sitemaps replace core's: not until the port can build
/// their XML, as a site must never be left without a sitemap.
pub(crate) const SITEMAPS: bool = false;

/// A hook: name, callback, priority and whether an action.
type Added = (&'static str, Callback, i32, bool);

/// Yoast's head hooks.
const HOOKS: [Added; 4] = [
    ("wp_head", Callback::HeadSetup, 0, true),
    ("wp_head", Callback::Head, 1, true),
    ("pre_get_document_title", Callback::Title, 15, false),
    // `PHP_INT_MAX` in Yoast.
    ("wp_robots", Callback::Robots, i32::MAX, false),
];

/// Yoast's sitemaps' hooks.
const SITEMAP_HOOKS: [Added; 2] = [
    ("wp_sitemaps_enabled", Callback::CoreSitemaps, 10, false),
    ("template_redirect", Callback::Sitemaps, 0, true),
];

/// The hooks Yoast adds, and with `sitemaps` its sitemaps' rules and
/// query vars.
pub(crate) fn init(sitemaps: bool) -> Result<(), String> {
    let mut added: Vec<Added> = HOOKS.to_vec();
    if sitemaps {
        added.extend(SITEMAP_HOOKS);
        for (regex, query) in RULES {
            rewrite::add_rule(regex, query, true).map_err(why)?;
        }
        for name in QUERY_VARS {
            rewrite::add_query_var(name).map_err(why)?;
        }
    }
    for (hook, callback, priority, action) in added {
        let added = match action {
            true => hooks::on_action(hook, callback, priority, 0),
            false => hooks::on_filter(hook, callback, priority, 1),
        };
        added.map_err(why)?;
    }
    Ok(())
}

/// What a setting must hold, as Yoast's activation stores it in `en_US`.
enum Is {
    Text(&'static str),
    Flag(bool),
}

/// The settings the live head and sitemaps follow, by option and key; a
/// key that is not stored holds its default, which is the same.
const SETTINGS: [(&str, &str, Is); 24] = [
    ("wpseo", "enable_xml_sitemap", Is::Flag(true)),
    ("wpseo_titles", "forcerewritetitle", Is::Flag(false)),
    ("wpseo_titles", "separator", Is::Text("sc-dash")),
    (
        "wpseo_titles",
        "title-home-wpseo",
        Is::Text("%%sitename%% %%page%% %%sep%% %%sitedesc%%"),
    ),
    (
        "wpseo_titles",
        "title-404-wpseo",
        Is::Text("Page not found %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-home-wpseo", Is::Text("")),
    (
        "wpseo_titles",
        "open_graph_frontpage_title",
        Is::Text("%%sitename%%"),
    ),
    ("wpseo_titles", "open_graph_frontpage_desc", Is::Text("")),
    ("wpseo_titles", "open_graph_frontpage_image", Is::Text("")),
    ("wpseo_titles", "website_name", Is::Text("")),
    ("wpseo_titles", "alternate_website_name", Is::Text("")),
    ("wpseo_titles", "company_or_person", Is::Text("company")),
    ("wpseo_titles", "company_name", Is::Text("")),
    ("wpseo_titles", "company_logo", Is::Text("")),
    ("wpseo_titles", "breadcrumbs-home", Is::Text("Home")),
    ("wpseo_social", "opengraph", Is::Flag(true)),
    ("wpseo_social", "twitter", Is::Flag(true)),
    (
        "wpseo_social",
        "twitter_card_type",
        Is::Text("summary_large_image"),
    ),
    ("wpseo_social", "twitter_site", Is::Text("")),
    ("wpseo_social", "facebook_site", Is::Text("")),
    ("wpseo_social", "og_default_image", Is::Text("")),
    ("wpseo_social", "og_frontpage_title", Is::Text("")),
    ("wpseo_social", "og_frontpage_desc", Is::Text("")),
    ("wpseo_social", "og_frontpage_image", Is::Text("")),
];

/// The prefixes of `wpseo`'s crawl settings, which all stay off.
const CRAWL: [&str; 4] = ["remove_", "clean_", "search_cleanup", "deny_"];

/// Yoast's options the settings are in.
const OPTIONS: [&str; 3] = ["wpseo", "wpseo_titles", "wpseo_social"];

/// `get_option( $name )`.
fn option(name: &str) -> Result<Option<Value>, String> {
    options::get(name).map_err(why)
}

/// Yoast's option `name` as stored: none when it is not.
fn stored(name: &str) -> Result<Option<Parsed>, String> {
    let parsed = |value| match value {
        None => Ok(None),
        Some(Value::Json(json)) => parse(&json)
            .filter(|value| matches!(value, Parsed::Map(_)))
            .map(Some)
            .ok_or_else(|| format!("{name} is not an array")),
        Some(_) => Err(format!("{name} is not an array")),
    };
    option(name).and_then(parsed)
}

/// Whether Yoast's stored settings are those the port follows.
fn settings() -> Result<(), String> {
    let mut held = Vec::new();
    for name in OPTIONS {
        held.push((name, stored(name)?));
    }
    let of = |option: &str| {
        held.iter()
            .find(|(name, _)| *name == option)
            .and_then(|h| h.1.as_ref())
    };
    for (option, key, is) in &SETTINGS {
        let same = match (of(option).and_then(|held| held.get(key)), is) {
            (None, _) => true,
            (Some(Parsed::Str(text)), Is::Text(expected)) => text == expected,
            (Some(Parsed::Bool(on)), Is::Flag(expected)) => on == expected,
            _ => false,
        };
        if !same {
            return Err(format!("the setting {option}[{key}] is not ported"));
        }
    }
    if let Some(Parsed::Map(entries)) = of("wpseo") {
        let on = |(key, value): &&(String, Parsed)| {
            CRAWL.iter().any(|prefix| key.starts_with(prefix)) && !value.is_empty()
        };
        if let Some((key, _)) = entries.iter().find(on) {
            return Err(format!("the crawl setting {key} is not ported"));
        }
    }
    Ok(())
}

/// The host's answers to the head's calls; the first that fails is kept,
/// and the head is then not used.
#[derive(Default)]
struct Live {
    failed: RefCell<Option<String>>,
}

impl Live {
    fn answer(&self, answer: Result<String, SdkError>) -> String {
        answer.unwrap_or_else(|error| {
            self.failed.borrow_mut().get_or_insert(why(error));
            String::new()
        })
    }
}

impl Wp for Live {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        self.answer(format::wp_strip_all_tags(text, remove_breaks))
    }

    fn esc_attr(&self, text: &str) -> String {
        format::esc_attr(text)
    }

    /// The attribute context differs from the host's display one only
    /// where the URL holds `&` or `'`.
    fn esc_url(&self, url: &str) -> String {
        if url.contains(['&', '\'']) {
            let why = SdkError::Failed("esc_url in the attribute context is not served".into());
            return self.answer(Err(why));
        }
        self.answer(format::esc_url(url, None))
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        self.answer(format::strip_shortcodes(text))
    }
}

/// The page the request renders, when the port can read it: the home page
/// of the latest posts and the 404 page.
fn page() -> Result<(Page, u64), String> {
    if context::is_404().map_err(why)? {
        return Ok((Page::NotFound, 1));
    }
    if !(context::is_front_page().map_err(why)? && context::is_home().map_err(why)?) {
        return Err(String::from(
            "the head of a post, a term, an author or a search needs reads the SDK does not give",
        ));
    }
    // `WP_Query` has made `paged` a number by the time the head prints.
    let paged = match rewrite::query_var("paged") {
        None => 1,
        Some(paged) => paged
            .parse()
            .map_err(|_| format!("the page number {paged:?} is not ported"))?,
    };
    Ok((Page::Home, paged))
}

/// The site, as `get_bloginfo()` and `home_url()` give it.
fn site() -> Result<Site, String> {
    let text = |name: &str| {
        option(name).and_then(|value| match value {
            Some(Value::Text(text)) => Ok(text),
            None => Ok(String::new()),
            Some(other) => Err(format!("{name} is {other:?}")),
        })
    };
    let locale = context::get_locale().map_err(why)?;
    // `get_bloginfo( 'language' )`, which has no translation in en_US.
    if locale != "en_US" {
        return Err(format!("the language of {locale} is not ported"));
    }
    Ok(Site {
        url: context::home_url("/").map_err(why)?,
        name: text("blogname")?,
        description: text("blogdescription")?,
        language: String::from("en-US"),
        locale,
    })
}

/// Yoast's head for the request, and the page it is for.
fn current() -> Result<(Head, Page), String> {
    settings()?;
    let (page, paged) = page()?;
    let live = Live::default();
    let head = head::head(&site()?, &page, paged, &live)?;
    match live.failed.into_inner() {
        Some(failed) => Err(failed),
        None => Ok((head, page)),
    }
}

/// The filtered value, the first argument.
fn given(args: Vec<Value>) -> Value {
    args.into_iter().next().unwrap_or(Value::Null)
}

/// `wp_head` at 0: core's canonical off where Yoast prints its own. Core's title
/// tag stays: a block theme adds it after Yoast's removal, and `title-tag` is unread.
pub(crate) fn head_setup(_: Vec<Value>) -> Result<Value, String> {
    if current().is_ok() {
        hooks::remove_core("wp_head", "rel_canonical", 10).map_err(why)?;
    }
    Ok(Value::Null)
}

/// `wp_head` at 1: the block `wpseo_head` prints.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    Ok(current().map_or(Value::Null, |(head, _)| Value::Text(head.block)))
}

/// `pre_get_document_title` at 15: Yoast's title.
pub(crate) fn title(args: Vec<Value>) -> Result<Value, String> {
    Ok(match current() {
        Ok((head, _)) => Value::Text(head.title),
        Err(_) => given(args),
    })
}

/// `wp_robots` last: Yoast's directives over core's.
pub(crate) fn robots(args: Vec<Value>) -> Result<Value, String> {
    let value = given(args);
    let core = match &value {
        Value::Json(json) => parse(json).as_ref().and_then(head::robots_from),
        _ => None,
    };
    Ok(match (core, current()) {
        (Some(core), Ok((_, page))) => Value::Json(head::robots_json(&head::robots(&page, &core))),
        _ => value,
    })
}

/// `wp_sitemaps_enabled`: core's sitemaps off, as Yoast's are on.
pub(crate) fn core_sitemaps(args: Vec<Value>) -> Result<Value, String> {
    Ok(match settings() {
        Ok(()) => Value::Bool(false),
        Err(_) => given(args),
    })
}

/// A query var as PHP's `empty()` reads it: none when empty.
fn var(name: &str) -> Option<String> {
    rewrite::query_var(name).filter(|value| !value.is_empty() && value != "0")
}

/// `template_redirect` at 0: `WPSEO_Sitemaps::redirect()`, which Yoast
/// runs on `pre_get_posts`, then `Disable_Core_Sitemaps::template_redirect()`.
pub(crate) fn sitemaps(_: Vec<Value>) -> Result<Value, String> {
    if settings().is_err() {
        return Ok(Value::Null);
    }
    if var("yoast-sitemap-css").is_some() {
        let now = clock::time().map_err(why)?;
        let now = u64::try_from(now).map_err(|_| format!("the time {now} is not ported"))?;
        let headers = sitemap::css_headers(now);
        let headers: Vec<(&str, &str)> = headers.iter().map(|(k, v)| (*k, v.as_str())).collect();
        rewrite::respond(200, &headers, sitemap::CSS.as_bytes()).map_err(why)?;
        return Ok(Value::Null);
    }
    if let Some(xsl) = var("yoast-sitemap-xsl") {
        // Only `main` has a stylesheet, which 28.9 answers with a 404.
        let status = if xsl == "main" { 404 } else { 200 };
        rewrite::respond(status, &[HTML], b"").map_err(why)?;
        return Ok(Value::Null);
    }
    let unbuilt = match var("sitemap") {
        Some(name) if matches!(rewrite::query_var("sitemap_n").as_deref(), Some("0" | "1")) => {
            let to = context::home_url(&format!("/{name}-sitemap.xml")).map_err(why)?;
            rewrite::redirect(&to, 301, "Yoast SEO").map_err(why)?;
            return Ok(Value::Null);
        }
        Some(_) => true,
        None => false,
    };
    // PHP sends a sitemap it builds before this redirect, and redirects after one it cannot.
    if let Some(path) = sitemap::core_redirect(&context::request_uri().map_err(why)?) {
        let to = context::home_url(&path).map_err(why)?;
        rewrite::redirect(&to, 301, "Yoast SEO").map_err(why)?;
    } else if unbuilt {
        rewrite::respond(501, &[HTML], b"").map_err(why)?;
    }
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
