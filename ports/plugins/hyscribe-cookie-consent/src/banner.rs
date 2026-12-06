// SPDX-License-Identifier: AGPL-3.0-or-later

//! A banner row as the plugin's `Banner` class reads it
//! (`lite/admin/modules/banners/includes/class-banner.php`): its settings
//! merged with the defaults of its version and law and sanitized, and its
//! texts, per language, filled in from the plugin's translations.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::data;
use crate::json::Json;
use crate::php::{Wp, kses, sanitize_bool, sanitize_color, sanitize_text};
use crate::settings::Settings;

/// A key of an array that PHP keeps as a string (not an integer).
fn is_string_key(key: &str) -> bool {
    key.parse::<i64>().map_or(true, |n| n.to_string() != key)
}

/// `Banner::sanitize_option()`.
fn sanitize_option(wp: &impl Wp, option: &str, value: &Json) -> Json {
    match option {
        "enableBanner" | "enableConsentLog" | "title" | "enable" | "isLink" | "noFollow"
        | "newTab" | "minimizeOnClick" | "categoryInNotice" | "brandLogo" | "cookieyesLogo"
        | "text" | "activeText" | "inActiveText" | "alwaysEnabledText" | "poweredByLogo"
        | "noticeToggler" | "reloadOnAccept" | "enableCallbacks" | "status" => {
            Json::Bool(sanitize_bool(value))
        }
        "background-color" => sanitize_color(wp, value),
        _ => sanitize_text(wp, value),
    }
}

/// `Banner::sanitize_settings()`: the values of `settings` under the keys
/// of `defaults`, a key's default where it has none, as it does it: scalar
/// values under integer keys are left out, and a key in the excluded list
/// ends its array.
pub fn sanitize_settings(wp: &impl Wp, settings: &Json, defaults: &Json) -> Json {
    let mut result = Vec::new();
    for (key, data) in defaults.entries() {
        let value = settings
            .get(&key)
            .filter(|value| value.is_set())
            .unwrap_or(data);
        if matches!(
            key.as_str(),
            "selected" | "headers" | "locations" | "regions" | "country"
        ) {
            result.push((key.clone(), sanitize_option(wp, &key, value)));
            return Json::Map(result);
        }
        if value.is_array() {
            result.push((key, sanitize_settings(wp, value, data)));
        } else if is_string_key(&key) {
            result.push((key.clone(), sanitize_option(wp, &key, value)));
        }
    }
    Json::Map(result)
}

/// `Banner::get_defaults_for_settings()`.
fn defaults_for(settings: &Json) -> Json {
    let version = match settings.at(&["settings", "versionID"]) {
        Some(value) if value.is_set() => value.scalar_text().unwrap_or_default(),
        _ => String::from("6.2.0"),
    };
    let version = if version.is_empty() || version == "default" {
        String::from("6.0.0")
    } else {
        version
    };
    let law = match settings.at(&["settings", "applicableLaw"]) {
        Some(value) if value.is_set() => value.scalar_text().unwrap_or_default(),
        _ => String::from("gdpr"),
    };
    data::config(&version, &law)
}

/// `Banner::compare()`: the values of `contents` in the structure of the
/// default contents.
fn compare(contents: &Json, defaults: &Json, result: &mut Vec<Json>) {
    for (key, data) in defaults.entries() {
        let value = contents.get(&key).filter(|v| v.is_set()).unwrap_or(data);
        if value.is_array() {
            compare(value, data, result);
        } else {
            result.push(value.clone());
        }
    }
}

/// PHP's truthiness of a value.
fn truthy(value: &Json) -> bool {
    match value {
        Json::Null | Json::Bool(false) => false,
        Json::Str(text) => !text.is_empty() && text != "0",
        Json::Num(n) => n.parse::<f64>().is_ok_and(|n| n != 0.0),
        Json::Bool(true) => true,
        Json::List(items) => !items.is_empty(),
        Json::Map(entries) => !entries.is_empty(),
    }
}

/// `Banner::sanitize_contents()`.
fn sanitize_contents(wp: &impl Wp, contents: &Json, defaults: &Json) -> Json {
    let mut result = Vec::new();
    for (key, data) in defaults.entries() {
        let value = contents.get(&key).filter(|v| v.is_set()).unwrap_or(data);
        if value.is_array() {
            result.push((key, sanitize_contents(wp, value, data)));
        } else if is_string_key(&key) {
            let clean = if matches!(key.as_str(), "description" | "subtext") {
                Json::Str(kses(&value.scalar_text().unwrap_or_default()))
            } else {
                sanitize_text(wp, value)
            };
            result.push((key, clean));
        }
    }
    Json::Map(result)
}

/// A banner.
pub struct Banner {
    /// Whether it is the active one.
    pub status: bool,
    /// `Banner::get_settings()`.
    pub settings: Json,
    /// The language it is shown in.
    pub language: String,
    contents: Vec<(String, Json)>,
}

impl Banner {
    /// The banner of a `cky_banners` row's `settings` and `contents` columns
    /// (`Controller::prepare_item()`, then `Banner::set_data()`).
    pub fn read(
        wp: &impl Wp,
        site: &Settings,
        status: bool,
        settings: Option<Json>,
        contents: Option<Json>,
        language: &str,
    ) -> Banner {
        let raw = match settings {
            Some(mut json) => {
                if json.at(&["settings", "type"]).and_then(Json::str) == Some("classic") {
                    set_pushdown(&mut json);
                }
                json
            }
            None => Json::Null,
        };
        let first = sanitize_settings(wp, &raw, &defaults_for(&raw));
        let settings = sanitize_settings(wp, &first, &defaults_for(&first));
        let law = law_of(&settings);
        let raw_contents = contents.unwrap_or(Json::Null);
        let contents = site
            .selected_languages(wp, "")
            .into_iter()
            .map(|lang| {
                let texts = match raw_contents.get(&lang).filter(|v| v.is_set()) {
                    Some(text) => sanitize_contents(wp, text, &data::translations(&lang, &law)),
                    None => Json::List(Vec::new()),
                };
                (lang, texts)
            })
            .collect();
        Banner {
            status,
            settings,
            language: String::from(language),
            contents,
        }
    }

    /// `Banner::get_law()`.
    pub fn law(&self) -> String {
        law_of(&self.settings)
    }

    /// `Banner::get_contents( $language )` for the banner's own language.
    pub fn contents(&self, wp: &impl Wp) -> Json {
        let stored = self
            .contents
            .iter()
            .find(|(lang, _)| *lang == self.language)
            .map(|(_, texts)| texts.clone())
            .unwrap_or(Json::List(Vec::new()));
        let defaults = data::default_contents();
        let mut values = Vec::new();
        compare(&stored, &defaults, &mut values);
        let content = if values.iter().any(truthy) {
            stored
        } else {
            data::translations(&self.language, &self.law())
        };
        sanitize_contents(wp, &content, &defaults)
    }
}

fn law_of(settings: &Json) -> String {
    settings
        .at(&["settings", "applicableLaw"])
        .and_then(Json::scalar_text)
        .unwrap_or_else(|| String::from("gdpr"))
}

/// Sets `preferenceCenterType` to `pushdown` in the settings.
fn set_pushdown(settings: &mut Json) {
    if let Json::Map(top) = settings
        && let Some((_, Json::Map(entries))) = top.iter_mut().find(|(key, _)| key == "settings")
    {
        let pushdown = Json::Str("pushdown".into());
        match entries
            .iter_mut()
            .find(|(key, _)| key == "preferenceCenterType")
        {
            Some(entry) => entry.1 = pushdown,
            None => entries.push(("preferenceCenterType".into(), pushdown)),
        }
    }
}

#[cfg(test)]
mod tests;
