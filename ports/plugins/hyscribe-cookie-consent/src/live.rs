// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: the banner's script and styles on
//! `wp_enqueue_scripts` and `wp_head`, and its template on `wp_footer`, as
//! `Frontend` adds them (`lite/frontend/class-frontend.php`), for a site
//! that is not connected to the CookieYes web app.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{SdkError, Value, format, hooks, options, rewrite, superglobals};

use crate::banner::Banner;
use crate::config::{Site, localize, store_data};
use crate::json::{Json, parse};
use crate::php::Wp;
use crate::settings::Settings;
use crate::store;
use crate::{Callback, CookieConsent, ID, VERSION};

/// The host's own functions.
pub(crate) struct Live;

impl Wp for Live {
    fn strip_tags(&self, text: &str) -> String {
        format::wp_strip_all_tags(text, false).unwrap_or_default()
    }

    fn esc_url(&self, url: &str) -> String {
        format::esc_url(url, None).unwrap_or_default()
    }
}

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The query vars the plugin reads as `$_GET`, and the callbacks.
pub(crate) fn init() -> Result<(), String> {
    for name in ["et_fb", "elementor-preview"] {
        rewrite::add_query_var(name).map_err(why)?;
    }
    for (hook, callback, priority) in [
        ("wp_enqueue_scripts", Callback::Enqueue, 1),
        ("wp_head", Callback::Head, 10),
        ("wp_footer", Callback::Footer, 10),
    ] {
        hooks::on_action(hook, callback, priority, 0).map_err(why)?;
    }
    Ok(())
}

/// An option as PHP's arrays, `None` where it is not stored or not an array.
fn array_option(name: &str) -> Option<Json> {
    match options::get(name) {
        Ok(Some(Value::Json(text))) => parse(&text),
        _ => None,
    }
}

fn text_option(name: &str) -> String {
    match options::get(name) {
        Ok(Some(value)) => value.text().map(String::from).unwrap_or_default(),
        _ => String::new(),
    }
}

/// `cky_disable_banner()`: the page builders' previews. The customizer's
/// `$wp_customize` and the `ET_FB_ENABLED` constant are not reachable.
fn disabled() -> bool {
    let preview = superglobals::post()
        .ok()
        .and_then(|post| parse(&post))
        .is_some_and(|post| post.get("cs_preview_state").is_some_and(Json::is_set));
    rewrite::query_var("et_fb").is_some()
        || rewrite::query_var("elementor-preview").is_some()
        || preview
}

/// What a filter of a text answers.
fn filtered(hook: &str, value: &str) -> String {
    match hooks::filter::<CookieConsent>(hook, Value::from(value), &[]) {
        Value::Text(text) => text,
        _ => String::from(value),
    }
}

/// `cky_current_language()`.
fn language(wp: &impl Wp, settings: &Settings) -> String {
    filtered("cky_current_language", &settings.current_language(wp))
}

/// `Controller::get_active_banner()`.
fn active_banner(wp: &impl Wp, settings: &Settings, language: &str) -> Option<Banner> {
    store::banners()
        .into_iter()
        .find(|row| row.status)
        .map(|row| {
            Banner::read(
                wp,
                settings,
                row.status,
                row.settings,
                row.contents,
                language,
            )
        })
}

/// The images the stored template names, in this plugin's folder.
fn retarget(text: &str) -> String {
    text.replace(
        "/plugins/cookie-law-info/lite/frontend/images/",
        &format!("/plugins/{ID}/lite/frontend/images/"),
    )
}

/// The stored template of `language`: its markup and its styles.
fn template(language: &str) -> Option<(String, String)> {
    let stored = array_option("cky_banner_template")?;
    let entry = stored.get(language)?;
    let html = entry.get("html").and_then(Json::str).unwrap_or_default();
    let styles = entry.get("styles").and_then(Json::str).unwrap_or_default();
    let unsafe_markup = html.to_ascii_lowercase().contains("<script")
        || html.to_ascii_lowercase().contains("</script");
    (!unsafe_markup).then(|| (html.into(), styles.into()))
}

/// The banner to show for this request, with its template.
fn shown(wp: &impl Wp) -> Option<(Settings, String, Banner, (String, String))> {
    let settings = Settings(array_option("cky_settings"));
    if disabled() || settings.is_connected(wp) {
        return None;
    }
    let language = language(wp, &settings);
    let banner = active_banner(wp, &settings, &language)?;
    let template = template(&language)?;
    Some((settings, language, banner, template))
}

/// `wp_enqueue_scripts`: the script, with `_ckyConfig` and `_ckyStyles`.
pub(crate) fn enqueue(_: Vec<Value>) -> Result<Value, String> {
    enqueue_with(&Live)
}

fn enqueue_with(wp: &impl Wp) -> Result<Value, String> {
    let Some((settings, language, banner, (_, styles))) = shown(wp) else {
        return Ok(Value::Null);
    };
    let site_url = text_option("siteurl");
    let plugin_url = format!("{site_url}/wp-content/plugins/{ID}/");
    let root_domain = filtered("cky_cookie_domain", "");
    let site = Site {
        site_url: &site_url,
        plugin_url: &plugin_url,
        version: VERSION,
        root_domain: &root_domain,
        language: &language,
    };
    let data = store_data(
        wp,
        &site,
        &settings,
        &banner,
        &store::categories(wp),
        &store::cookies(wp),
    );
    let css = Json::Map(alloc::vec![(
        String::from("css"),
        Json::Str(retarget(&styles)),
    )]);
    let code = format!(
        "{}\n{}",
        localize("_ckyConfig", &data),
        localize("_ckyStyles", &css)
    );
    let asset = Asset {
        kind: AssetKind::Script,
        handle: "cookie-law-info".into(),
        src: "lite/frontend/js/script.js".into(),
        deps: Vec::new(),
        version: Some(VERSION.into()),
        placement: String::new(),
    };
    assets::register(&asset).map_err(why)?;
    assets::enqueue(AssetKind::Script, "cookie-law-info").map_err(why)?;
    assets::add_inline(AssetKind::Script, "cookie-law-info", &code, true).map_err(why)?;
    Ok(Value::Null)
}

/// `wp_head`: the rule that hides the banner's markup until the script
/// has built it.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    head_with(&Live)
}

fn head_with(wp: &impl Wp) -> Result<Value, String> {
    let settings = Settings(array_option("cky_settings"));
    if disabled() || settings.is_connected(wp) {
        return Ok(Value::Null);
    }
    Ok(Value::from(
        "<style id=\"cky-style-inline\" data-noptimize nitro-exclude>[data-cky-tag]{visibility:hidden;}</style>",
    ))
}

/// `wp_footer`: the banner's template, which the script reads.
pub(crate) fn footer(_: Vec<Value>) -> Result<Value, String> {
    footer_with(&Live)
}

fn footer_with(wp: &impl Wp) -> Result<Value, String> {
    let Some((_, _, _, (html, _))) = shown(wp) else {
        return Ok(Value::Null);
    };
    Ok(Value::from(format!(
        "<script id=\"ckyBannerTemplate\" type=\"text/template\" nitro-exclude>{}</script>",
        retarget(&html)
    )))
}

#[cfg(test)]
mod tests;
