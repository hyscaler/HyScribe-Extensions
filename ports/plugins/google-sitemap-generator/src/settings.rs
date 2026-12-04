// SPDX-License-Identifier: AGPL-3.0-or-later

//! `sm_options` as the plugin reads it: the stored keys it knows over its
//! defaults (`init_options()`, `load_options()`), the ones the sitemaps and
//! the robots.txt lines follow. A setting the port does not serve is refused.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::json::Json;

/// How a post's priority is worked out (`sm_b_prio_provider`).
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Provider {
    /// The share of all approved comments.
    Count,
    /// The comments against the average per post.
    Average,
    /// None: the fixed priority.
    Fixed,
}

/// The settings the port follows.
#[derive(Clone, Debug, PartialEq)]
pub struct Settings {
    /// `sm_b_prio_provider`.
    pub provider: Provider,
    /// `sm_b_robots` is exactly true.
    pub robots: bool,
    /// The `robots_txt` filter is hooked: `sm_b_robots` is stored as true
    /// (or nothing is stored yet, as every request after the first finds it).
    pub fence: bool,
    /// `sm_b_html` is truthy.
    pub html: bool,
    /// `sm_b_sitemap_name`.
    pub name: String,
    /// `sm_b_style_default` is exactly true.
    pub style_default: bool,
    /// `sm_b_style`.
    pub style: String,
    /// `sm_b_ping` is truthy.
    pub ping: bool,
    /// `sm_b_exclude`: the post IDs above 0, once each.
    pub exclude: Vec<u64>,
    /// `sm_b_exclude_cats`: the term IDs above 0.
    pub exclude_cats: Vec<u64>,
    /// `sm_in_home`.
    pub in_home: bool,
    /// `sm_in_posts`.
    pub in_posts: bool,
    /// `sm_in_pages`.
    pub in_pages: bool,
    /// `sm_in_cats`.
    pub in_cats: bool,
    /// `sm_in_arch`.
    pub in_arch: bool,
    /// `sm_in_auth`.
    pub in_auth: bool,
    /// `sm_in_tags`.
    pub in_tags: bool,
    /// `sm_in_tax`: more taxonomies.
    pub in_tax: Vec<String>,
    /// `sm_in_customtypes`.
    pub custom_types: Vec<String>,
    /// `sm_in_lastmod` is not exactly false.
    pub lastmod: bool,
    /// `sm_links_page` clamped as `gsg_clamp_links_per_page()` clamps it.
    pub links_page: u64,
    /// `sm_pr_posts_min`.
    pub posts_min: f64,
    /// The change frequencies by key without `sm_cf_`.
    frequencies: Vec<(String, String)>,
    /// The priorities by key without `sm_pr_`.
    priorities: Vec<(String, f64)>,
}

const FREQUENCIES: [(&str, &str); 9] = [
    ("home", "daily"),
    ("posts", "monthly"),
    ("pages", "weekly"),
    ("cats", "weekly"),
    ("auth", "weekly"),
    ("arch_curr", "daily"),
    ("arch_old", "yearly"),
    ("tags", "weekly"),
    ("product_cat", "weekly"),
];
const PRIORITIES: [(&str, f64); 8] = [
    ("home", 1.0),
    ("posts", 0.6),
    ("pages", 0.6),
    ("cats", 0.3),
    ("arch", 0.3),
    ("auth", 0.3),
    ("tags", 0.3),
    ("product_cat", 0.3),
];

/// `(float)` of a stored value.
fn float(value: &Json) -> Option<f64> {
    match value {
        Json::Number(n) => n.parse().ok(),
        Json::Str(text) => text.trim().parse().ok(),
        Json::Bool(on) => Some(f64::from(u8::from(*on))),
        _ => None,
    }
}

/// `array_filter( array_map( 'intval', (array) $value ) )` above 0, once each.
fn ids(value: Option<&Json>) -> Vec<u64> {
    let mut found: Vec<u64> = Vec::new();
    for item in value.map(Json::values).unwrap_or_default() {
        let id = match item {
            Json::Number(n) => n.parse::<f64>().ok().map(|n| n as i64),
            Json::Str(text) => text.trim().parse::<i64>().ok(),
            Json::Bool(on) => Some(i64::from(*on)),
            _ => Some(0),
        };
        let id = id
            .and_then(|id| u64::try_from(id).ok())
            .filter(|id| *id > 0);
        if let Some(id) = id
            && !found.contains(&id)
        {
            found.push(id);
        }
    }
    found
}

fn names(value: Option<&Json>) -> Vec<String> {
    value
        .map(Json::values)
        .unwrap_or_default()
        .into_iter()
        .filter_map(|v| match v {
            Json::Str(text) => Some(text.clone()),
            _ => None,
        })
        .collect()
}

/// `gsg_clamp_links_per_page()`.
fn links_page(value: Option<&Json>) -> u64 {
    let n = match value.and_then(float) {
        Some(n) if n.is_finite() => n as i64,
        _ => 0,
    };
    match n {
        n if n <= 0 => 1000,
        n => n.clamp(100, 50_000).unsigned_abs(),
    }
}

impl Settings {
    /// The settings for `stored`, the decoded `sm_options` (none when it is
    /// not stored or not an array, which PHP answers with its defaults).
    pub fn load(stored: Option<&Json>) -> Result<Settings, String> {
        let stored = stored.filter(|s| matches!(s, Json::Map(_)));
        let get = |key: &str| stored.and_then(|s| s.get(&format!("sm_{key}")));
        let flag = |key: &str, default: bool| get(key).map_or(default, Json::truthy);
        let exact = |key: &str, default: bool| match get(key) {
            Some(Json::Bool(on)) => *on,
            Some(_) => false,
            None => default,
        };
        let text = |key: &str, default: &str| match get(key) {
            Some(Json::Str(text)) => text.clone(),
            _ => default.to_string(),
        };
        let provider = match get("b_prio_provider") {
            None => Provider::Count,
            Some(Json::Str(name)) => match name.as_str() {
                "GoogleSitemapGeneratorPrioByCountProvider" => Provider::Count,
                "GoogleSitemapGeneratorPrioByAverageProvider" => Provider::Average,
                "" => Provider::Fixed,
                other => return Err(format!("the priority provider {other} is not ported")),
            },
            Some(_) => return Err("the priority provider is not a name".into()),
        };
        if get("b_baseurl").is_some_and(Json::truthy) {
            return Err("a base URL is not ported".into());
        }
        let in_tax = names(get("in_tax"));
        let mut frequencies: Vec<(String, String)> = FREQUENCIES
            .iter()
            .map(|(k, v)| (k.to_string(), v.to_string()))
            .collect();
        let mut priorities: Vec<(String, f64)> = PRIORITIES
            .iter()
            .map(|(k, v)| (k.to_string(), *v))
            .collect();
        for tax in &in_tax {
            frequencies.push((tax.clone(), "weekly".into()));
            priorities.push((tax.clone(), 0.3));
        }
        for (key, value) in &mut frequencies {
            if let Some(Json::Str(stored)) = get(&format!("cf_{key}")) {
                *value = stored.clone();
            }
        }
        for (key, value) in &mut priorities {
            if let Some(stored) = get(&format!("pr_{key}")).and_then(float) {
                *value = stored;
            }
        }
        Ok(Settings {
            provider,
            robots: exact("b_robots", true),
            fence: stored.is_none() || matches!(get("b_robots"), Some(Json::Bool(true))),
            html: flag("b_html", true),
            name: text("b_sitemap_name", "sitemap"),
            style_default: exact("b_style_default", true),
            style: text("b_style", ""),
            ping: flag("b_ping", true),
            exclude: ids(get("b_exclude")),
            exclude_cats: ids(get("b_exclude_cats")),
            in_home: flag("in_home", true),
            in_posts: flag("in_posts", true),
            in_pages: flag("in_pages", true),
            in_cats: flag("in_cats", false),
            in_arch: flag("in_arch", false),
            in_auth: flag("in_auth", false),
            in_tags: flag("in_tags", false),
            in_tax,
            custom_types: names(get("in_customtypes")),
            lastmod: !matches!(get("in_lastmod"), Some(Json::Bool(false))),
            links_page: links_page(get("links_page")),
            posts_min: get("pr_posts_min").and_then(float).unwrap_or(0.2),
            frequencies,
            priorities,
        })
    }

    /// `get_option( 'cf_' . $key )`.
    pub fn frequency(&self, key: &str) -> &str {
        self.frequencies
            .iter()
            .find(|(k, _)| k == key)
            .map_or("", |(_, v)| v)
    }

    /// `get_option( 'pr_' . $key )`.
    pub fn priority(&self, key: &str) -> f64 {
        self.priorities
            .iter()
            .find(|(k, _)| k == key)
            .map_or(0.0, |(_, v)| *v)
    }

    /// `get_enabled_taxonomies()`.
    pub fn taxonomies(&self) -> Vec<String> {
        let mut found = self.in_tax.clone();
        if self.in_tags {
            found.push("post_tag".into());
        }
        if self.in_cats {
            found.push("category".into());
        }
        found
    }

    /// `get_active_post_types()` of the registered types: the custom types,
    /// then post and page.
    pub fn post_types(&self) -> Vec<String> {
        let mut found: Vec<String> = self
            .custom_types
            .iter()
            .filter(|t| !t.is_empty())
            .cloned()
            .collect();
        if self.in_posts {
            found.push("post".into());
        }
        if self.in_pages {
            found.push("page".into());
        }
        found
    }
}

#[cfg(test)]
mod tests;
