// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the front end hands the banner script: `_ckyConfig`, as
//! `Frontend::get_store_data()` builds it
//! (`lite/frontend/class-frontend.php`), and `wp_localize_script()`'s
//! script for it.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use crate::banner::Banner;
use crate::data;
use crate::json::Json;
use crate::php::{Wp, absint, html_entity_decode, kses, stripslashes};
use crate::settings::Settings;
use crate::shortcodes::{Shortcodes, array_search};
use crate::store::{Category, Cookie};

/// What the configuration depends on besides the banner.
pub struct Site<'a> {
    /// `get_site_url()`.
    pub site_url: &'a str,
    /// The URL of the plugin's folder, with its closing slash.
    pub plugin_url: &'a str,
    /// The plugin's version.
    pub version: &'a str,
    /// `apply_filters( 'cky_cookie_domain', '' )`.
    pub root_domain: &'a str,
    /// `cky_current_language()`.
    pub language: &'a str,
}

fn map(entries: Vec<(&str, Json)>) -> Json {
    Json::Map(
        entries
            .into_iter()
            .map(|(k, v)| (String::from(k), v))
            .collect(),
    )
}

fn text(value: &str) -> Json {
    Json::Str(String::from(value))
}

fn at(json: &Json, path: &[&str]) -> Json {
    json.at(path).cloned().unwrap_or(Json::Null)
}

/// `$value ?? array()`.
fn or_empty(json: &Json, path: &[&str]) -> Json {
    match json.at(path) {
        Some(value) if value.is_set() => value.clone(),
        _ => Json::List(Vec::new()),
    }
}

/// `array_merge()` of two arrays with string keys.
fn merge(left: &Json, right: &Json) -> Json {
    let mut entries: Vec<(String, Json)> = Vec::new();
    for (key, value) in left.entries().into_iter().chain(right.entries()) {
        match entries.iter_mut().find(|(k, _)| *k == key) {
            Some(entry) => entry.1 = value.clone(),
            None => entries.push((key, value.clone())),
        }
    }
    Json::Map(entries)
}

/// `Frontend::prepare_config()`.
fn banner_config(settings: &Json) -> Json {
    let kind = at(settings, &["settings", "type"]);
    let center = if kind.str() == Some("classic") {
        text("pushdown")
    } else {
        at(settings, &["settings", "preferenceCenterType"])
    };
    let video_styles = merge(
        &at(settings, &["config", "videoPlaceholder", "styles"]),
        &at(
            settings,
            &["config", "videoPlaceholder", "elements", "title", "styles"],
        ),
    );
    let accessibility = |name: &str| {
        or_empty(
            settings,
            &[
                "config",
                "accessibilityOverrides",
                "elements",
                "preferenceCenter",
                "elements",
                name,
            ],
        )
    };
    map(vec![
        (
            "settings",
            map(vec![
                ("type", kind),
                ("preferenceCenterType", center),
                ("position", at(settings, &["settings", "position"])),
                (
                    "applicableLaw",
                    at(settings, &["settings", "applicableLaw"]),
                ),
            ]),
        ),
        (
            "behaviours",
            map(vec![
                (
                    "reloadBannerOnAccept",
                    at(settings, &["behaviours", "reloadBannerOnAccept", "status"]),
                ),
                (
                    "loadAnalyticsByDefault",
                    at(
                        settings,
                        &["behaviours", "loadAnalyticsByDefault", "status"],
                    ),
                ),
                ("animations", at(settings, &["behaviours", "animations"])),
            ]),
        ),
        (
            "config",
            map(vec![
                (
                    "revisitConsent",
                    at(settings, &["config", "revisitConsent"]),
                ),
                (
                    "preferenceCenter",
                    map(vec![(
                        "toggle",
                        at(
                            settings,
                            &[
                                "config",
                                "preferenceCenter",
                                "elements",
                                "categories",
                                "elements",
                                "toggle",
                            ],
                        ),
                    )]),
                ),
                (
                    "categoryPreview",
                    map(vec![
                        (
                            "status",
                            at(settings, &["config", "categoryPreview", "status"]),
                        ),
                        (
                            "toggle",
                            at(
                                settings,
                                &["config", "categoryPreview", "elements", "toggle"],
                            ),
                        ),
                    ]),
                ),
                (
                    "videoPlaceholder",
                    map(vec![
                        (
                            "status",
                            at(settings, &["config", "videoPlaceholder", "status"]),
                        ),
                        ("styles", video_styles),
                    ]),
                ),
                (
                    "readMore",
                    at(
                        settings,
                        &[
                            "config", "notice", "elements", "buttons", "elements", "readMore",
                        ],
                    ),
                ),
                ("showMore", accessibility("showMore")),
                ("showLess", accessibility("showLess")),
                ("alwaysActive", accessibility("alwaysActive")),
                (
                    "manualLinks",
                    or_empty(
                        settings,
                        &[
                            "config",
                            "accessibilityOverrides",
                            "elements",
                            "manualLinks",
                        ],
                    ),
                ),
                (
                    "auditTable",
                    map(vec![(
                        "status",
                        at(settings, &["config", "auditTable", "status"]),
                    )]),
                ),
                (
                    "optOption",
                    map(vec![
                        (
                            "status",
                            at(
                                settings,
                                &["config", "optoutPopup", "elements", "optOption", "status"],
                            ),
                        ),
                        (
                            "toggle",
                            at(
                                settings,
                                &[
                                    "config",
                                    "optoutPopup",
                                    "elements",
                                    "optOption",
                                    "elements",
                                    "toggle",
                                ],
                            ),
                        ),
                    ]),
                ),
            ]),
        ),
    ])
}

/// `Frontend::prepare_tags()`.
fn tags(settings: &Json) -> Json {
    let supported = [
        "accept-button",
        "reject-button",
        "settings-button",
        "readmore-button",
        "donotsell-button",
        "show-desc-button",
        "hide-desc-button",
        "cky-always-active",
        "cky-link",
        "accept-button",
        "revisit-consent",
    ];
    let configs = at(settings, &["config"]);
    Json::List(
        supported
            .iter()
            .map(|tag| {
                let config = array_search(&configs, "tag", tag);
                let styles = match config.get("styles") {
                    Some(styles) if styles.is_set() => styles.clone(),
                    _ => Json::List(Vec::new()),
                };
                map(vec![("tag", text(tag)), ("styles", styles)])
            })
            .collect(),
    )
}

/// `Frontend::prepare_shortcodes()`.
fn shortcodes(wp: &impl Wp, banner: &Banner) -> Json {
    let version = banner
        .settings
        .at(&["settings", "versionID"])
        .and_then(Json::scalar_text)
        .unwrap_or_default();
    let configs = at(&banner.settings, &["config"]);
    let codes = Shortcodes::new(
        wp,
        &version,
        banner.contents(wp),
        configs.clone(),
        &banner.law(),
    );
    let readmore = array_search(&configs, "tag", "readmore-button");
    let mut attributes = Vec::new();
    if readmore.at(&["meta", "noFollow"]) == Some(&Json::Bool(true)) {
        attributes.push((String::from("rel"), text("nofollow")));
    }
    if readmore.at(&["meta", "newTab"]) == Some(&Json::Bool(true)) {
        attributes.push((String::from("target"), text("_blank")));
    }
    let entry = |key: &str, tag: &str, status: bool, attributes: Json| {
        map(vec![
            ("key", text(key)),
            ("content", Json::Str(codes.expand(&format!("[{key}]")))),
            ("tag", text(tag)),
            ("status", Json::Bool(status)),
            ("attributes", attributes),
        ])
    };
    let none = || Json::List(Vec::new());
    let plain = |key: &str, tag: &str| entry(key, tag, true, none());
    Json::List(vec![
        entry(
            "cky_readmore",
            "readmore-button",
            readmore.get("status") == Some(&Json::Bool(true)),
            Json::Map(attributes),
        ),
        plain("cky_show_desc", "show-desc-button"),
        plain("cky_hide_desc", "hide-desc-button"),
        plain("cky_optout_show_desc", "optout-show-desc-button"),
        plain("cky_optout_hide_desc", "optout-hide-desc-button"),
        plain("cky_category_toggle_label", ""),
        plain("cky_enable_category_label", ""),
        plain("cky_disable_category_label", ""),
        plain("cky_video_placeholder", ""),
        plain("cky_enable_optout_label", ""),
        plain("cky_disable_optout_label", ""),
        plain("cky_optout_toggle_label", ""),
        plain("cky_optout_option_title", ""),
        plain("cky_optout_close_label", ""),
        plain("cky_preference_close_label", ""),
    ])
}

/// `Cookie_Categories::get_name( $language )`.
fn category_name(category: &Category, language: &str) -> String {
    let empty = |text: &str| text.is_empty() || text == "0";
    let stored = |lang: &str| {
        category
            .names
            .get(lang)
            .filter(|value| value.is_set())
            .and_then(Json::scalar_text)
            .unwrap_or_default()
    };
    let english = category.names.get("en").filter(|v| v.is_set());
    let default = match english {
        Some(value) => value.scalar_text().unwrap_or_default(),
        None => data::category_text("en", &category.slug, "name"),
    };
    let mut content = stored(language);
    if empty(&content) {
        content = data::category_text(language, &category.slug, "name");
    }
    if empty(&content) {
        content = default;
    }
    stripslashes(&kses(&content))
}

/// `Frontend::get_cookie_groups()` and the providers it collects.
fn groups(
    categories: &[Category],
    cookies: &[Cookie],
    language: &str,
) -> (Json, Vec<(String, Vec<String>)>) {
    let mut providers: Vec<(String, Vec<String>)> = Vec::new();
    let mut groups = Vec::new();
    for category in categories {
        let necessary = category.slug == "necessary";
        let mut listed = Vec::new();
        for cookie in cookies
            .iter()
            .filter(|cookie| cookie.category == category.id)
        {
            listed.push(map(vec![
                ("cookieID", text(&cookie.name)),
                ("domain", text(&cookie.domain)),
                ("provider", text(&cookie.url_pattern)),
            ]));
            if !cookie.url_pattern.is_empty() && !necessary {
                let at = match providers
                    .iter()
                    .position(|(name, _)| *name == cookie.url_pattern)
                {
                    Some(at) => at,
                    None => {
                        providers.push((cookie.url_pattern.clone(), Vec::new()));
                        providers.len() - 1
                    }
                };
                if let Some((_, slugs)) = providers.get_mut(at)
                    && !slugs.contains(&category.slug)
                {
                    slugs.push(category.slug.clone());
                }
            }
        }
        groups.push(map(vec![
            ("name", Json::Str(category_name(category, language))),
            ("slug", text(&category.slug)),
            ("isNecessary", Json::Bool(necessary)),
            ("ccpaDoNotSell", Json::Bool(category.sell_personal_data)),
            ("cookies", Json::List(listed)),
            ("active", Json::Bool(true)),
            (
                "defaultConsent",
                map(vec![
                    ("gdpr", Json::Bool(category.prior_consent)),
                    (
                        "ccpa",
                        Json::Bool(necessary || !category.sell_personal_data),
                    ),
                ]),
            ),
        ]));
    }
    (Json::List(groups), providers)
}

/// The days the consent lasts, a year unless the banner says.
fn expiry(settings: &Json) -> i64 {
    match settings.at(&["settings", "consentExpiry", "value"]) {
        Some(value) if value.is_set() => absint(value),
        _ => 365,
    }
}

/// `Frontend::get_store_data()`.
pub fn store_data(
    wp: &impl Wp,
    site: &Site<'_>,
    settings: &Settings,
    banner: &Banner,
    categories: &[Category],
    cookies: &[Cookie],
) -> Json {
    let (categories, providers) = groups(categories, cookies, site.language);
    let expiry = expiry(&banner.settings);
    let rtl = ["ar", "az", "dv", "he", "ku", "fa", "ur"].contains(&site.language);
    let providers = providers
        .into_iter()
        .map(|(re, slugs)| {
            map(vec![
                ("re", Json::Str(re)),
                (
                    "categories",
                    Json::List(slugs.into_iter().map(Json::Str).collect()),
                ),
            ])
        })
        .collect();
    map(vec![
        ("_ipData", Json::List(Vec::new())),
        (
            "_assetsURL",
            Json::Str(format!("{}lite/frontend/images/", site.plugin_url)),
        ),
        ("_publicURL", text(site.site_url)),
        ("_expiry", Json::Num(expiry.to_string())),
        ("_categories", categories),
        ("_activeLaw", text("gdpr")),
        ("_rootDomain", text(site.root_domain)),
        ("_block", Json::Bool(true)),
        ("_showBanner", Json::Bool(true)),
        ("_bannerConfig", banner_config(&banner.settings)),
        ("_version", text(site.version)),
        ("_logConsent", Json::Bool(settings.logs_consent())),
        ("_tags", tags(&banner.settings)),
        ("_shortCodes", shortcodes(wp, banner)),
        ("_rtl", Json::Bool(rtl)),
        ("_language", text(site.language)),
        ("_providersToBlock", Json::List(providers)),
    ])
}

/// `wp_localize_script()`'s code: the scalars turned into text, then
/// `var $name = <JSON>;`.
pub fn localize(name: &str, data: &Json) -> String {
    let converted = match data {
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(key, value)| match (value, value.scalar_text()) {
                    (Json::Null, _) | (_, None) => (key.clone(), value.clone()),
                    (_, Some(scalar)) => (key.clone(), Json::Str(html_entity_decode(&scalar))),
                })
                .collect(),
        ),
        other => other.clone(),
    };
    format!("var {name} = {};", converted.encode(true, true))
}

#[cfg(test)]
mod tests;
