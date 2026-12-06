// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's three tables as its controllers read them
//! (`class-controller.php`, `class-category-controller.php`,
//! `class-cookie-controller.php`): banners, cookie categories and cookies.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db, Output, Results, Row, prepare};

use crate::json::{Json, parse};
use crate::php::{Wp, absint, kses, sanitize_text_field, sanitize_textarea_field, sanitize_title};

/// A cookie category.
pub struct Category {
    /// The row id.
    pub id: i64,
    /// The category slug.
    pub slug: String,
    /// The names by language.
    pub names: Json,
    /// Whether the category is allowed before consent.
    pub prior_consent: bool,
    /// Whether the category sells personal data.
    pub sell_personal_data: bool,
}

/// A cookie.
pub struct Cookie {
    /// The cookie name.
    pub name: String,
    /// The cookie domain.
    pub domain: String,
    /// The script URL pattern that sets it.
    pub url_pattern: String,
    /// The id of its category.
    pub category: i64,
}

/// A row of `cky_banners`.
pub struct BannerRow {
    /// Whether the banner is active.
    pub status: bool,
    /// The stored banner settings.
    pub settings: Option<Json>,
    /// The stored contents by language.
    pub contents: Option<Json>,
}

fn rows(table: &str) -> Vec<Row> {
    let Ok(name) = db::table(table) else {
        return Vec::new();
    };
    let query = prepare(&alloc::format!("SELECT * FROM `{name}`"), &[]);
    rows_of(Db::default().get_results(query, Output::ArrayA))
}

/// The rows of an `ARRAY_A` answer.
fn rows_of(results: Results) -> Vec<Row> {
    match results {
        Results::Rows(rows) => rows,
        _ => Vec::new(),
    }
}

fn text(row: &Row, column: &str) -> String {
    String::from(row.text(column).unwrap_or_default())
}

fn int(row: &Row, column: &str) -> i64 {
    absint(&Json::Str(text(row, column)))
}

fn decoded(row: &Row, column: &str) -> Option<Json> {
    row.text(column).and_then(parse)
}

/// `cky_sanitize_content()` of a decoded value: each string through KSES.
fn sanitize_content(value: &Json) -> Json {
    match value {
        Json::Str(text) => Json::Str(kses(text)),
        Json::List(items) => Json::List(items.iter().map(sanitize_content).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(k, v)| (k.clone(), sanitize_content(v)))
                .collect(),
        ),
        other => other.clone(),
    }
}

/// `Controller::get_items()` of the banners.
pub fn banners() -> Vec<BannerRow> {
    rows("cky_banners")
        .iter()
        .map(|row| BannerRow {
            status: int(row, "status") > 0,
            settings: decoded(row, "settings"),
            contents: decoded(row, "contents"),
        })
        .collect()
}

/// `Category_Controller::get_items()`.
pub fn categories(wp: &impl Wp) -> Vec<Category> {
    rows("cky_cookie_categories")
        .iter()
        .map(|row| Category {
            id: int(row, "category_id"),
            slug: sanitize_title(&sanitize_text_field(wp, &text(row, "slug"))),
            names: decoded(row, "name")
                .map(|names| sanitize_content(&names))
                .unwrap_or(Json::Str(String::new())),
            prior_consent: int(row, "prior_consent") > 0,
            sell_personal_data: row.get("sell_personal_data").is_none()
                || int(row, "sell_personal_data") > 0,
        })
        .collect()
}

/// `Cookie_Controller::get_items_by_category()` of every category.
pub fn cookies(wp: &impl Wp) -> Vec<Cookie> {
    rows("cky_cookies")
        .iter()
        .map(|row| Cookie {
            name: sanitize_text_field(wp, &text(row, "name")),
            domain: sanitize_text_field(wp, &text(row, "domain")),
            url_pattern: sanitize_text_field(
                wp,
                &sanitize_textarea_field(wp, &text(row, "url_pattern")),
            ),
            category: int(row, "category"),
        })
        .collect()
}

#[cfg(test)]
mod tests;
