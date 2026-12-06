// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the Clone, New Draft and Rewrite and Republish actions copy:
//! the post array of the copy, the meta keys and the taxonomies, as
//! `duplicate_post_create_duplicate()` and `Post_Duplicator` decide them.
//! Creating the post and its terms and meta is the host's to do.

use alloc::string::String;
use alloc::vec::Vec;

use crate::php::{Unserved, empty, sanitize_text_field, trim};
use crate::settings::Settings;

/// The original post's fields the copy reads.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Source {
    /// `post_type`.
    pub post_type: String,
    /// `post_status`.
    pub status: String,
    /// `post_title`.
    pub title: String,
    /// `post_content`.
    pub content: String,
    /// `post_content_filtered`.
    pub content_filtered: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_name`.
    pub name: String,
    /// `post_mime_type`.
    pub mime_type: String,
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `post_password`.
    pub password: String,
    /// `post_date`.
    pub date: String,
    /// `post_author`.
    pub author: u64,
    /// `post_parent`.
    pub parent: i64,
    /// `menu_order`.
    pub menu_order: i64,
    /// `is_post_type_hierarchical()` of its type.
    pub hierarchical: bool,
}

/// The acting user: their id and the four capabilities the copy asks.
#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct User {
    /// `get_current_user_id()`.
    pub id: u64,
    /// `current_user_can( 'publish_posts' )`.
    pub publish_posts: bool,
    /// `current_user_can( 'publish_pages' )`.
    pub publish_pages: bool,
    /// `current_user_can( 'edit_others_posts' )`.
    pub edit_others_posts: bool,
    /// `current_user_can( 'edit_others_pages' )`.
    pub edit_others_pages: bool,
}

/// The post array handed to `wp_insert_post()`.
#[derive(Clone, Debug, PartialEq)]
pub struct Plan {
    /// `menu_order`.
    pub menu_order: i64,
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `post_author`.
    pub author: u64,
    /// `post_content`.
    pub content: String,
    /// `post_content_filtered`.
    pub content_filtered: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_mime_type`.
    pub mime_type: String,
    /// `post_parent`.
    pub parent: i64,
    /// `post_password`.
    pub password: String,
    /// `post_status`.
    pub status: String,
    /// `post_title`.
    pub title: String,
    /// `post_type`.
    pub post_type: String,
    /// `post_name`.
    pub name: String,
    /// `post_date`, whose `post_date_gmt` is `get_gmt_from_date()` of it.
    pub date: Option<String>,
}

/// Why no copy is planned.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Refusal {
    /// The type is not in `duplicate_post_types_enabled`: PHP dies with it.
    NotEnabled(String),
    /// A case the port does not follow.
    Unserved(Unserved),
}

impl Refusal {
    /// The text `wp_die()` is given.
    pub fn message(&self) -> Option<String> {
        match self {
            Refusal::NotEnabled(post_type) => Some(alloc::format!(
                "Copy features for this post type are not enabled in options page: {post_type}"
            )),
            Refusal::Unserved(_) => None,
        }
    }
}

impl From<Unserved> for Refusal {
    fn from(unserved: Unserved) -> Refusal {
        Refusal::Unserved(unserved)
    }
}

/// `get_default_filtered_meta_names()`.
const FILTERED_META: [&str; 7] = [
    "_edit_lock",
    "_edit_last",
    "_dp_original",
    "_dp_is_rewrite_republish_copy",
    "_dp_has_rewrite_republish_copy",
    "_dp_has_been_republished",
    "_dp_creation_date_gmt",
];

fn author_of(source: &Source, user: &User, copy_author: bool) -> u64 {
    let allowed = if source.hierarchical {
        user.edit_others_pages
    } else {
        user.edit_others_posts
    };
    if copy_author && allowed {
        source.author
    } else {
        user.id
    }
}

fn can_publish(source: &Source, user: &User) -> bool {
    if source.hierarchical {
        user.publish_pages
    } else {
        user.publish_posts
    }
}

/// `duplicate_post_create_duplicate( $post, $status, $parent_id )`, up to
/// the call of `wp_insert_post()`. `parent_id` is 0 for none.
pub fn clone_plan(
    settings: &Settings,
    source: &Source,
    status: &str,
    parent_id: i64,
    user: &User,
) -> Result<Plan, Refusal> {
    let enabled = settings.types_enabled.contains(&source.post_type);
    if !enabled && source.post_type != "attachment" {
        return Err(Refusal::NotEnabled(source.post_type.clone()));
    }
    let mut new_status = if empty(status) {
        source.status.clone()
    } else {
        status.into()
    };
    let mut title = String::from(" ");
    if source.post_type != "attachment" {
        let mut prefix = sanitize_text_field(&settings.title_prefix)?;
        let mut suffix = sanitize_text_field(&settings.title_suffix)?;
        if settings.copy_title {
            title = source.title.clone();
            if !empty(&prefix) {
                prefix.push(' ');
            }
            if !empty(&suffix) {
                suffix.insert(0, ' ');
            }
        }
        title = trim(&alloc::format!("{prefix}{title}{suffix}")).into();
        if settings.status_is_draft {
            new_status = "draft".into();
        } else if matches!(new_status.as_str(), "publish" | "future") && !can_publish(source, user)
        {
            new_status = "pending".into();
        }
    }
    let base = if settings.copy_menu_order {
        source.menu_order
    } else {
        0
    };
    let menu_order = base
        .checked_add(settings.menu_order_increase)
        .ok_or(Unserved("a menu order past the integer range"))?;
    Ok(Plan {
        menu_order,
        comment_status: source.comment_status.clone(),
        ping_status: source.ping_status.clone(),
        author: author_of(source, user, settings.copy_author),
        content: kept(settings.copy_content, &source.content),
        content_filtered: kept(settings.copy_content, &source.content_filtered),
        excerpt: kept(settings.copy_excerpt, &source.excerpt),
        mime_type: source.mime_type.clone(),
        parent: if parent_id == 0 {
            source.parent
        } else {
            parent_id
        },
        password: kept(settings.copy_password, &source.password),
        status: new_status,
        title,
        post_type: source.post_type.clone(),
        name: kept(settings.copy_slug, &source.name),
        date: settings.copy_date.then(|| source.date.clone()),
    })
}

fn kept(keep: bool, value: &str) -> String {
    if keep { value.into() } else { String::new() }
}

/// `Post_Duplicator::create_duplicate_for_rewrite_and_republish()`, up to
/// the call of `wp_insert_post()`: the options the action fixes, whatever
/// the settings say.
pub fn rewrite_plan(source: &Source, user: &User) -> Plan {
    let attachment = source.post_type == "attachment";
    Plan {
        menu_order: source.menu_order,
        comment_status: source.comment_status.clone(),
        ping_status: source.ping_status.clone(),
        author: author_of(source, user, true),
        content: source.content.clone(),
        content_filtered: source.content_filtered.clone(),
        excerpt: source.excerpt.clone(),
        mime_type: source.mime_type.clone(),
        parent: source.parent,
        password: String::new(),
        status: if attachment {
            source.status.clone()
        } else {
            "draft".into()
        },
        title: if attachment {
            String::new()
        } else {
            trim(&source.title).into()
        },
        post_type: source.post_type.clone(),
        name: String::new(),
        date: Some(source.date.clone()),
    }
}

/// The meta entries of the original's keys that Clone copies, in order.
/// `keys` is `get_post_custom_keys()`.
pub fn clone_meta_keys<'a>(
    settings: &Settings,
    keys: &'a [String],
) -> Result<Vec<&'a str>, Unserved> {
    let mut excluded: Vec<String> = if settings.meta_blacklist.is_empty() {
        Vec::new()
    } else {
        settings
            .meta_blacklist
            .split(',')
            .filter(|entry| !empty(entry))
            .map(|entry| trim(entry).into())
            .collect()
    };
    excluded.extend(FILTERED_META.iter().take(2).map(|k| String::from(*k)));
    excluded.extend([
        "_dp_is_rewrite_republish_copy".into(),
        "_dp_has_rewrite_republish_copy".into(),
    ]);
    if settings.skip_template {
        excluded.push("_wp_page_template".into());
    }
    if settings.skip_thumbnail {
        excluded.push("_thumbnail_id".into());
    }
    if !excluded.iter().any(|entry| entry.contains('*')) {
        return Ok(keys
            .iter()
            .map(String::as_str)
            .filter(|k| !excluded.iter().any(|e| e == k))
            .collect());
    }
    if excluded.iter().any(|entry| {
        entry.contains([
            '\\', '^', '$', '.', '[', ']', '|', '(', ')', '?', '+', '{', '}', '#',
        ])
    }) {
        return Err(Unserved("a regular expression in the meta list"));
    }
    Ok(keys
        .iter()
        .map(String::as_str)
        .filter(|key| !excluded.iter().any(|entry| matches(entry, key)))
        .collect())
}

/// The key against one entry of the list as the pattern `#^(entry)$#`
/// reads it, `*` being `[a-zA-Z0-9_]*`; `$` also stops before a final
/// newline.
fn matches(entry: &str, key: &str) -> bool {
    glob(entry.as_bytes(), key.as_bytes())
        || key
            .strip_suffix('\n')
            .is_some_and(|k| glob(entry.as_bytes(), k.as_bytes()))
}

fn glob(pattern: &[u8], text: &[u8]) -> bool {
    match pattern.split_first() {
        None => text.is_empty(),
        Some((b'*', rest)) => {
            let run = text
                .iter()
                .take_while(|b| b.is_ascii_alphanumeric() || **b == b'_')
                .count();
            (0..=run).any(|n| text.get(n..).is_some_and(|tail| glob(rest, tail)))
        }
        Some((c, rest)) => text
            .split_first()
            .is_some_and(|(t, tail)| t == c && glob(rest, tail)),
    }
}

/// The meta keys Rewrite and Republish copies: all but the plugin's own.
pub fn rewrite_meta_keys(keys: &[String]) -> Vec<&str> {
    keys.iter()
        .map(String::as_str)
        .filter(|k| !FILTERED_META.contains(k))
        .collect()
}

/// The taxonomies Clone copies the terms of.
pub fn clone_taxonomies(
    settings: &Settings,
    object_taxonomies: &[String],
    supports_formats: bool,
) -> Vec<String> {
    let mut excluded = settings.taxonomies_blacklist.clone();
    if settings.skip_format {
        excluded.push("post_format".into());
    }
    taxonomies(object_taxonomies, supports_formats, &excluded)
}

/// The taxonomies Rewrite and Republish copies the terms of: every one.
pub fn rewrite_taxonomies(object_taxonomies: &[String], supports_formats: bool) -> Vec<String> {
    taxonomies(object_taxonomies, supports_formats, &[])
}

fn taxonomies(
    object_taxonomies: &[String],
    supports_formats: bool,
    excluded: &[String],
) -> Vec<String> {
    let mut all = object_taxonomies.to_vec();
    if supports_formats && !all.iter().any(|t| t == "post_format") {
        all.push("post_format".into());
    }
    all.retain(|t| !excluded.contains(t));
    all
}

/// The meta rows Rewrite and Republish adds after the copy: object id,
/// key and value, on the copy or on the original.
pub fn rewrite_meta_writes(
    original: u64,
    copy: u64,
    now_gmt: &str,
) -> [(u64, &'static str, String); 4] {
    [
        (copy, "_dp_original", alloc::format!("{original}")),
        (copy, "_dp_is_rewrite_republish_copy", "1".into()),
        (
            original,
            "_dp_has_rewrite_republish_copy",
            alloc::format!("{copy}"),
        ),
        (copy, "_dp_creation_date_gmt", now_gmt.into()),
    ]
}

#[cfg(test)]
mod tests;
