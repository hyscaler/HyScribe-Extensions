// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings of Rank Math's Titles and Meta and General screens the head
//! follows, read from the options `rank-math-options-titles` and
//! `rank-math-options-general`. A setting that changes what the port does
//! not yet do is refused, not guessed.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::json::Parsed;

/// The templates and robots of a post type or a taxonomy.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Archetype {
    /// `pt_<type>_title` or `tax_<taxonomy>_title`.
    pub title: String,
    /// `pt_<type>_description` or `tax_<taxonomy>_description`.
    pub description: String,
    /// `*_custom_robots`.
    pub custom_robots: bool,
    /// `*_robots`.
    pub robots: Vec<String>,
    /// `*_slack_enhanced_sharing`.
    pub slack: bool,
}

/// The settings the head follows.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Settings {
    /// `title_separator`.
    pub separator: String,
    /// `homepage_title`.
    pub homepage_title: String,
    /// `homepage_description`.
    pub homepage_description: String,
    /// `search_title`.
    pub search_title: String,
    /// `404_title`.
    pub not_found_title: String,
    /// `noindex_search`.
    pub noindex_search: bool,
    /// `noindex_empty_taxonomies`.
    pub noindex_empty: bool,
    /// `website_name`, empty when not set.
    pub website_name: String,
    /// `twitter_card_type`.
    pub twitter_card: String,
    /// `knowledgegraph_name`, empty when not set.
    pub organization_name: String,
    /// Whether `knowledgegraph_type` is `company`.
    pub company: bool,
    /// `pt_post_*`.
    pub post: Archetype,
    /// `pt_page_*`.
    pub page: Archetype,
    /// `tax_category_*`.
    pub category: Archetype,
    /// `tax_post_tag_*`.
    pub tag: Archetype,
}

/// `on` as Rank Math's toggles store it, or a boolean.
fn on(options: &Parsed, key: &str) -> bool {
    match options.get(key) {
        Some(Parsed::Str(text)) => text == "on",
        Some(Parsed::Bool(flag)) => *flag,
        Some(other) => !other.is_empty(),
        None => false,
    }
}

fn text(options: &Parsed, key: &str, default: &str) -> String {
    options
        .get(key)
        .and_then(Parsed::text)
        .unwrap_or(default)
        .to_string()
}

fn list(options: &Parsed, key: &str) -> Vec<String> {
    match options.get(key) {
        Some(Parsed::List(items)) => items
            .iter()
            .filter_map(|i| i.text().map(String::from))
            .collect(),
        _ => Vec::new(),
    }
}

fn archetype(options: &Parsed, prefix: &str, title: &str) -> Archetype {
    Archetype {
        title: text(options, &format!("{prefix}_title"), title),
        description: text(options, &format!("{prefix}_description"), ""),
        custom_robots: on(options, &format!("{prefix}_custom_robots")),
        robots: list(options, &format!("{prefix}_robots")),
        slack: on(options, &format!("{prefix}_slack_enhanced_sharing")),
    }
}

/// Titles settings that must be empty or off for the head to be ported.
const TITLES: [&str; 32] = [
    "capitalize_titles",
    "homepage_custom_robots",
    "homepage_facebook_title",
    "homepage_facebook_description",
    "homepage_facebook_image",
    "social_url_facebook",
    "twitter_author_names",
    "facebook_author_urls",
    "facebook_app_id",
    "facebook_admin_id",
    "knowledgegraph_logo",
    "knowledgegraph_logo_id",
    "website_alternate_name",
    "email",
    "phone",
    "url",
    "local_address",
    "social_additional_profiles",
    "robots_global",
    "advanced_robots_global",
    "noindex_archive_subpages",
    "noindex_paginated_pages",
    "noindex_password_protected",
    "local_seo_about_page",
    "local_seo_contact_page",
    "open_graph_image",
    "open_graph_image_id",
    "homepage_facebook_image_id",
    "pt_post_facebook_image_id",
    "pt_page_facebook_image_id",
    "remove_category_snippet_data",
    "remove_post_tag_snippet_data",
];

/// General settings that must be empty or off.
const GENERAL: [&str; 8] = [
    "breadcrumbs",
    "google_verify",
    "bing_verify",
    "baidu_verify",
    "yandex_verify",
    "pinterest_verify",
    "norton_verify",
    "custom_webmaster_tags",
];

impl Settings {
    /// The settings from the decoded options `titles` and `general`.
    pub fn parse(titles: &Parsed, general: &Parsed) -> Result<Settings, String> {
        for (options, keys) in [(titles, &TITLES[..]), (general, &GENERAL[..])] {
            if let Some(key) = keys.iter().find(|key| {
                options
                    .get(key)
                    .is_some_and(|v| !v.is_empty() && v.text() != Some("off"))
            }) {
                return Err(format!("the setting {key} is not ported"));
            }
        }
        for kind in ["post", "page"] {
            for (key, expected) in [
                ("default_snippet_name", "%seo_title%"),
                ("default_snippet_desc", "%seo_description%"),
            ] {
                if text(titles, &format!("pt_{kind}_{key}"), expected) != expected {
                    return Err(format!("the setting pt_{kind}_{key} is not ported"));
                }
            }
        }
        let separator = text(titles, "title_separator", "-");
        if !matches!(separator.as_str(), "-" | "|" | "~" | "*" | ":" | ".") {
            return Err(format!("the separator {separator} is not ported"));
        }
        Ok(Settings {
            separator,
            homepage_title: text(titles, "homepage_title", ""),
            homepage_description: text(titles, "homepage_description", ""),
            search_title: text(
                titles,
                "search_title",
                "Searched for %search_query% %page% %sep% %sitename%",
            ),
            not_found_title: text(titles, "404_title", "Page not found"),
            noindex_search: on(titles, "noindex_search"),
            noindex_empty: on(titles, "noindex_empty_taxonomies"),
            website_name: text(titles, "website_name", ""),
            twitter_card: text(titles, "twitter_card_type", "summary"),
            organization_name: text(titles, "knowledgegraph_name", ""),
            company: text(titles, "knowledgegraph_type", "person") == "company",
            post: archetype(titles, "pt_post", "%title% %sep% %sitename%"),
            page: archetype(titles, "pt_page", "%title% %sep% %sitename%"),
            category: archetype(titles, "tax_category", ""),
            tag: archetype(titles, "tax_post_tag", ""),
        })
    }
}

#[cfg(test)]
mod tests;
