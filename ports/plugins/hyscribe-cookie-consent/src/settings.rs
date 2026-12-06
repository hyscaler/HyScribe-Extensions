// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's `cky_settings` option: `Settings::get()` and the language
//! helpers of `includes/class-i18n-helpers.php` that read it.

use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use crate::json::Json;
use crate::php::{Wp, absint, sanitize_bool, sanitize_text};

/// The option as the host hands it over; `None` where it is not stored.
pub struct Settings(pub Option<Json>);

/// `Settings::get_defaults()` without the site's address and the time.
fn defaults() -> Json {
    let map = |entries: Vec<(&str, Json)>| {
        Json::Map(entries.into_iter().map(|(k, v)| (k.into(), v)).collect())
    };
    let text = |text: &str| Json::Str(text.into());
    map(vec![
        (
            "site",
            map(vec![
                ("url", text("")),
                ("installed", Json::Num("0".into())),
            ]),
        ),
        ("api", map(vec![("token", text(""))])),
        (
            "account",
            map(vec![
                ("email", text("")),
                ("domain", text("")),
                ("connected", Json::Bool(false)),
                ("plan", text("free")),
                ("website_id", text("")),
                ("website_key", text("")),
            ]),
        ),
        ("consent_logs", map(vec![("status", Json::Bool(true))])),
        (
            "languages",
            map(vec![
                ("selected", Json::List(vec![text("en")])),
                ("default", text("en")),
            ]),
        ),
        ("onboarding", map(vec![("step", Json::Num("2".into()))])),
    ])
}

/// `Settings::sanitize( $settings, $defaults )`.
fn sanitize(wp: &impl Wp, settings: &Json, defaults: &Json) -> Json {
    let mut result = Vec::new();
    for (key, data) in defaults.entries() {
        let value = settings
            .get(&key)
            .filter(|value| value.is_set())
            .unwrap_or(data);
        if key == "selected" {
            result.push((key, sanitize_text(wp, value)));
        } else if value.is_array() {
            result.push((key, sanitize(wp, value, data)));
        } else {
            let clean = match key.as_str() {
                "connected" | "status" => Json::Bool(sanitize_bool(value)),
                "installed" | "step" => Json::Num(absint(value).to_string()),
                _ => sanitize_text(wp, value),
            };
            result.push((key, clean));
        }
    }
    Json::Map(result)
}

impl Settings {
    /// `Settings::get( $group, $key )`.
    pub fn get(&self, wp: &impl Wp, group: &str, key: &str) -> Json {
        let defaults = defaults();
        let stored = self.0.as_ref().unwrap_or(&defaults);
        let settings = sanitize(wp, stored, &defaults);
        settings
            .at(&[group, key])
            .cloned()
            .unwrap_or(Json::List(Vec::new()))
    }

    /// `Settings::is_connected()`: the site is tied to the CookieYes web app.
    pub fn is_connected(&self, wp: &impl Wp) -> bool {
        matches!(self.get(wp, "account", "connected"), Json::Bool(true))
    }

    /// `$settings['consent_logs']['status'] === true`, read as stored.
    pub fn logs_consent(&self) -> bool {
        let status = self
            .0
            .as_ref()
            .and_then(|s| s.at(&["consent_logs", "status"]));
        matches!(status, Some(Json::Bool(true)))
    }

    /// `cky_default_language()`.
    pub fn default_language(&self, wp: &impl Wp) -> String {
        match self
            .0
            .as_ref()
            .and_then(|s| s.at(&["languages", "default"]))
        {
            Some(value) if value.is_set() => sanitize_text(wp, value)
                .str()
                .map(String::from)
                .unwrap_or_default(),
            _ => String::from("en"),
        }
    }

    /// `cky_selected_languages( $language )`.
    pub fn selected_languages(&self, wp: &impl Wp, language: &str) -> Vec<String> {
        let stored = self
            .0
            .as_ref()
            .and_then(|s| s.at(&["languages", "selected"]));
        let mut languages: Vec<String> = stored
            .map(Json::entries)
            .unwrap_or_default()
            .iter()
            .filter_map(|(_, item)| sanitize_text(wp, item).str().map(String::from))
            .collect();
        let default = self.default_language(wp);
        if !languages.contains(&default) {
            languages.push(default);
        }
        if !language.is_empty() && !languages.iter().any(|known| known == language) {
            languages.push(String::from(language));
        }
        languages
    }

    /// `cky_current_language()` before its filter. Without a translation
    /// plugin it is the default language, mapped as `cky_get_lang_map()`
    /// maps `pt-pt`, when the banner has that language. The default is
    /// always one of the selected ones, so a region subtag is never cut.
    pub fn current_language(&self, wp: &impl Wp) -> String {
        let default = self.default_language(wp);
        let mapped = if default == "pt-pt" {
            "pt"
        } else {
            default.as_str()
        };
        if self
            .selected_languages(wp, "")
            .iter()
            .any(|known| known == mapped)
        {
            String::from(mapped)
        } else {
            default
        }
    }
}

#[cfg(test)]
mod tests;
