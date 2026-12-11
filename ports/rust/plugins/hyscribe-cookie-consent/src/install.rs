// SPDX-License-Identifier: AGPL-3.0-or-later

//! Activation: what CookieYes 3.5.10 stores the first time it runs after its
//! activation (`Activator::install()`, `Settings::load_default()` and the
//! three controllers' `install_tables()` and `load_default()`): `cky_settings`,
//! the tables `cky_banners`, `cky_cookie_categories` and `cky_cookies`
//! through `dbDelta()`, the GDPR and CCPA banners and the five cookie
//! categories in them, and the template of the banner. A site that has the
//! rows keeps them, as the original keeps them.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db};
use hyscribe_sdk::{SdkError, Value, clock, options};

use crate::data;
use crate::json::Json;

/// The version of the banners' settings the plugin creates them with.
const BANNER_VERSION: &str = "6.2.0";

/// The default language: the plugin's settings default to English.
const LANGUAGE: &str = "en";

/// `wp_json_encode()`.
fn encoded(value: &Json) -> String {
    value.encode(false, false)
}

fn failed(db: &Db) -> SdkError {
    SdkError::Failed(db.last_error.clone())
}

/// Whether `table` has no row: `data_exist()` false.
fn empty(db: &mut Db, table: &str) -> bool {
    let count = db.get_var(format!("SELECT COUNT(*) FROM {table}").as_str(), 0, 0);
    count.as_deref().unwrap_or(b"0") == b"0"
}

/// A scalar number of the settings as the string the plugin's sanitizing
/// stores it as.
fn stringified(value: &Json) -> Json {
    match value {
        Json::Num(number) => Json::Str(number.clone()),
        Json::List(items) => Json::List(items.iter().map(stringified).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(key, value)| (key.clone(), stringified(value)))
                .collect(),
        ),
        other => other.clone(),
    }
}

/// `Settings::get_defaults()`: the plugin's settings of a new install.
fn settings(site: &str, installed: i64) -> Json {
    let text = |value: &str| Json::Str(value.to_string());
    let map = |entries: Vec<(&str, Json)>| {
        Json::Map(
            entries
                .into_iter()
                .map(|(key, value)| (key.to_string(), value))
                .collect(),
        )
    };
    map(vec![
        (
            "site",
            map(vec![
                ("url", text(site)),
                ("installed", Json::Num(installed.to_string())),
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
                ("selected", Json::List(vec![text(LANGUAGE)])),
                ("default", text(LANGUAGE)),
            ]),
        ),
        ("onboarding", map(vec![("step", Json::Num("2".into()))])),
    ])
}

/// `current_time( 'mysql' )`.
fn now() -> Result<String, SdkError> {
    Ok(clock::current_time("mysql", false)?
        .text()
        .map(String::from)
        .unwrap_or_default())
}

/// The banner rows the plugin creates: its name, its law, whether it is the
/// active and the default one.
const BANNERS: [(&str, &str, bool); 2] = [("GDPR", "gdpr", true), ("CCPA", "ccpa", false)];

/// `Controller::load_default()`: a GDPR and a CCPA banner, each created
/// and then saved again with its slug, which ends with its id.
fn banners(db: &mut Db, table: &str) -> Result<(), SdkError> {
    for (name, law, first) in BANNERS {
        let settings = encoded(&stringified(&data::config(BANNER_VERSION, law)));
        let contents = Json::Map(vec![(
            LANGUAGE.to_string(),
            data::translations(LANGUAGE, law),
        )]);
        let (status, default) = (i64::from(first), i64::from(first));
        let created = now()?;
        let row = [
            ("name", Value::Text(name.into())),
            ("slug", Value::Text(String::new())),
            ("status", Value::Int(status)),
            ("settings", Value::Text(settings.clone())),
            ("banner_default", Value::Int(default)),
            ("contents", Value::Text(encoded(&contents))),
            ("date_created", Value::Text(created.clone())),
            ("date_modified", Value::Text(created)),
        ];
        let formats = ["%s", "%s", "%d", "%s", "%d", "%s", "%s", "%s"];
        db.insert(table, &row, &formats).ok_or_else(|| failed(db))?;
        let id = db.insert_id;
        let slug = format!("{}-{id}", crate::php::sanitize_title(name));
        let [name, _, status, settings, default, contents, ..] = row;
        let changed = [
            name,
            ("slug", Value::Text(slug)),
            status,
            settings,
            default,
            contents,
        ];
        let formats = ["%s", "%s", "%d", "%s", "%d", "%s"];
        let id = i64::try_from(id).unwrap_or(0);
        db.update(
            table,
            &changed,
            &[("banner_id", Value::Int(id))],
            &formats,
            &[],
        )
        .ok_or_else(|| failed(db))?;
    }
    Ok(())
}

/// `Category_Controller::load_default()`: the default categories, the
/// necessary one allowed before consent.
fn categories(db: &mut Db, table: &str) -> Result<(), SdkError> {
    for (slug, name, description) in data::default_categories() {
        let language =
            |text: String| encoded(&Json::Map(vec![(LANGUAGE.to_string(), Json::Str(text))]));
        let created = now()?;
        let prior = i64::from(slug == "necessary");
        let row = [
            ("name", Value::Text(language(name))),
            ("slug", Value::Text(slug)),
            ("description", Value::Text(language(description))),
            ("prior_consent", Value::Int(prior)),
            ("visibility", Value::Int(1)),
            ("priority", Value::Int(0)),
            ("sell_personal_data", Value::Int(1)),
            ("meta", Value::Text("[]".into())),
            ("date_created", Value::Text(created.clone())),
            ("date_modified", Value::Text(created)),
        ];
        let formats = ["%s", "%s", "%s", "%d", "%d", "%d", "%d", "%s", "%s", "%s"];
        db.insert(table, &row, &formats).ok_or_else(|| failed(db))?;
    }
    Ok(())
}

/// `cky_banner_template`: the markup and styles the plugin generates for
/// its default banner, with the site's address in the images' URLs.
fn template(site: &str) -> String {
    let (html, styles) = data::template();
    let entry = Json::Map(vec![
        ("html".to_string(), Json::Str(html.replace("@site@", site))),
        ("styles".to_string(), Json::Str(styles.into())),
    ]);
    encoded(&Json::Map(vec![(LANGUAGE.to_string(), entry)]))
}

/// The option `name` as text, empty when it is not text.
fn text_option(name: &str) -> Result<String, SdkError> {
    Ok(options::get(name)?
        .and_then(|value| value.text().map(String::from))
        .unwrap_or_default())
}

/// The first run after the activation.
pub(crate) fn activate() -> Result<(), SdkError> {
    let site = text_option("siteurl")?;
    if options::get("cky_settings")?.is_none() {
        let defaults = encoded(&settings(&site, clock::time()?));
        options::add("cky_settings", &Value::Json(defaults), None)?;
    }
    let (prefix, collate) = (db::prefix()?, db::charset_collate()?);
    for schema in data::schemas() {
        let queries = schema
            .replace("{prefix}", &prefix)
            .replace("{collate}", &collate);
        db::delta(&queries)?;
    }
    let mut wpdb = Db::default();
    let tables = ["cky_banners", "cky_cookie_categories"].map(|name| format!("{prefix}{name}"));
    let [banner_table, category_table] = tables;
    if empty(&mut wpdb, &banner_table) {
        banners(&mut wpdb, &banner_table)?;
        options::set("cky_banner_template", &Value::Json(template(&site)), None)?;
    }
    if empty(&mut wpdb, &category_table) {
        categories(&mut wpdb, &category_table)?;
    }
    Ok(())
}

#[cfg(test)]
mod tests;
