// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's data files, as CookieYes 3.5.10 ships them under
//! `lite/admin/modules/banners/includes/` (the default settings of a banner
//! by version and law, and the default and translated contents),
//! `lite/admin/modules/cookies/includes/contents/categories/` (the category
//! names) and `lite/frontend/modules/shortcodes/versions/` (the shortcodes'
//! markup): copies of those files, kept as they are.

use alloc::string::String;
use alloc::vec::Vec;

use crate::json::{Json, parse};

/// The default contents' structure.
const DEFAULT_CONTENTS: &str = include_str!("data/contents/default.json");

/// The banner texts of each language the plugin ships, English first.
const CONTENTS: [(&str, &str); 10] = [
    ("en", include_str!("data/contents/en.json")),
    ("de", include_str!("data/contents/de.json")),
    ("es", include_str!("data/contents/es.json")),
    ("fi", include_str!("data/contents/fi.json")),
    ("fr", include_str!("data/contents/fr.json")),
    ("hu", include_str!("data/contents/hu.json")),
    ("it", include_str!("data/contents/it.json")),
    ("pl", include_str!("data/contents/pl.json")),
    ("pt-br", include_str!("data/contents/pt-br.json")),
    ("pt", include_str!("data/contents/pt.json")),
];

/// The category names and descriptions of each language the plugin ships.
const CATEGORIES: [(&str, &str); 10] = [
    ("en", include_str!("data/categories/en.json")),
    ("de", include_str!("data/categories/de.json")),
    ("es", include_str!("data/categories/es.json")),
    ("fi", include_str!("data/categories/fi.json")),
    ("fr", include_str!("data/categories/fr.json")),
    ("hu", include_str!("data/categories/hu.json")),
    ("it", include_str!("data/categories/it.json")),
    ("pl", include_str!("data/categories/pl.json")),
    ("pt-br", include_str!("data/categories/pt-br.json")),
    ("pt", include_str!("data/categories/pt.json")),
];

/// A banner's default settings, `Controller::get_default_configs()`: an
/// empty array for a version or law the plugin has no file for.
pub fn config(version: &str, law: &str) -> Json {
    let file = match (version, law) {
        ("6.0.0", "gdpr") => include_str!("data/configs/6.0.0/gdpr.json"),
        ("6.0.0", "ccpa") => include_str!("data/configs/6.0.0/ccpa.json"),
        ("6.2.0", "gdpr") => include_str!("data/configs/6.2.0/gdpr.json"),
        ("6.2.0", "ccpa") => include_str!("data/configs/6.2.0/ccpa.json"),
        _ => "",
    };
    parse(file).unwrap_or(Json::List(alloc::vec::Vec::new()))
}

/// `Banner::get_default_contents()`.
pub fn default_contents() -> Json {
    parse(DEFAULT_CONTENTS).unwrap_or(Json::Null)
}

/// The file of `files` for `lang`, English for a language it has none for.
fn file<'a>(files: &[(&str, &'a str); 10], lang: &str) -> &'a str {
    let found = files.iter().find(|(name, _)| *name == lang);
    found.or(files.first()).map_or("", |(_, text)| text)
}

/// `Banner::get_translations()`: the texts of `law` in `lang`.
pub fn translations(lang: &str, law: &str) -> Json {
    let all = parse(file(&CONTENTS, lang)).unwrap_or(Json::Null);
    all.get(law)
        .cloned()
        .unwrap_or(Json::List(alloc::vec::Vec::new()))
}

/// `Cookie_Categories::get_translations()` of `key` for the category `slug`.
pub fn category_text(lang: &str, slug: &str, key: &str) -> String {
    let all = parse(file(&CATEGORIES, lang)).unwrap_or(Json::Null);
    all.at(&[slug, key])
        .and_then(Json::scalar_text)
        .unwrap_or_default()
}

/// The shortcodes of a banner version: a list of `key`, `content`, `uiTag`.
pub fn shortcodes(version: &str) -> Json {
    let file = match version {
        "6.0.0" => include_str!("data/shortcodes/6.0.0/shortcodes.json"),
        "6.2.0" => include_str!("data/shortcodes/6.2.0/shortcodes.json"),
        _ => "",
    };
    parse(file).unwrap_or(Json::List(alloc::vec::Vec::new()))
}

/// The banner template CookieYes stores for English once its default
/// banners exist, `cky_banner_template`'s `en` entry: its markup, with the
/// site's address as `@site@`, and its styles.
pub fn template() -> (&'static str, &'static str) {
    (
        include_str!("data/template/en.html"),
        include_str!("data/template/en.css"),
    )
}

/// The tables' schemas as the controllers hand them to `dbDelta()`, with the
/// table prefix as `{prefix}` and the collation as `{collate}`: banners,
/// cookie categories, cookies.
pub fn schemas() -> [&'static str; 3] {
    [
        include_str!("data/schema/banners.sql"),
        include_str!("data/schema/categories.sql"),
        include_str!("data/schema/cookies.sql"),
    ]
}

/// `Cookie_Category_Controller::get_defaults()`: the English default
/// categories as slug, name and description, in the order the plugin
/// creates them.
pub fn default_categories() -> Vec<(String, String, String)> {
    let all = parse(file(&CATEGORIES, "en")).unwrap_or(Json::Null);
    let text = |entry: &Json, key: &str| entry.get(key).and_then(Json::scalar_text);
    all.entries()
        .into_iter()
        .map(|(slug, entry)| {
            let name = text(entry, "name").unwrap_or_default();
            let description = text(entry, "description").unwrap_or_default();
            (slug, name, description)
        })
        .collect()
}

#[cfg(test)]
mod tests;
