// SPDX-License-Identifier: AGPL-3.0-or-later

//! `duplicate_page::dt_duplicate_post_as_draft()` and
//! `duplicate_edit_post()`: the checks, the new post's fields, its terms and
//! meta, and where the click goes. The WordPress calls it makes are the
//! [`Wp`] trait's, so each is a call the host must offer; the order PHP
//! makes them in is tested against PHP's own calls.
//!
//! One thing differs from PHP on purpose. PHP lets anyone with
//! `edit_others_posts` copy any post of any type, whatever its status or
//! its type's rules, and publish the copy: a user may read a private post
//! of a type they have no rights to, or publish without `publish_posts`.
//! Here the copy also needs the right to read the source, the type's right
//! to create posts and a type with a screen of its own, and a status the
//! user may publish (else `pending`).

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::php::{Param, sanitize_text_field, serialized_object, wp_slash};
use crate::settings::{Editor, Settings};

/// The source post's fields, as `WP_Post` holds them.
#[derive(Clone, Debug, PartialEq)]
pub struct Source {
    /// `post_author`.
    pub author: u64,
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `post_content`.
    pub content: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_parent`.
    pub parent: u64,
    /// `post_password`.
    pub password: String,
    /// `post_title`.
    pub title: String,
    /// `post_type`.
    pub post_type: String,
    /// `to_ping`.
    pub to_ping: String,
    /// `menu_order`.
    pub menu_order: i64,
}

/// What `wp_insert_post()` is given: the twelve fields Duplicate Page sets,
/// in its order, `post_content` as passed (slashed for the block editor).
#[derive(Clone, Debug, PartialEq)]
pub struct NewPost {
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `post_author`: the current user.
    pub author: u64,
    /// `post_content`.
    pub content: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_parent`.
    pub parent: u64,
    /// `post_password`.
    pub password: String,
    /// `post_status`.
    pub status: String,
    /// `post_title`, with the suffix.
    pub title: String,
    /// `post_type`.
    pub post_type: String,
    /// `to_ping`.
    pub to_ping: String,
    /// `menu_order`.
    pub menu_order: i64,
}

/// What `get_post_type_object()` says of a type.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct TypeInfo {
    /// `show_ui`.
    pub show_ui: bool,
    /// `cap->create_posts`.
    pub create_posts: String,
    /// `cap->publish_posts`.
    pub publish_posts: String,
}

/// The request's parameters Duplicate Page reads.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Request {
    /// `$_GET['post']`.
    pub get_post: Param,
    /// `$_POST['post']`.
    pub post_post: Param,
    /// `$_REQUEST['nonce']`.
    pub nonce: Param,
}

/// How the click ends.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Outcome {
    /// `wp_redirect( $url )` then `exit`.
    Redirect(String),
    /// `wp_die( $message )`.
    Die(String),
}

/// The WordPress calls a copy makes, each named for its function.
pub trait Wp {
    /// `wp_verify_nonce()`: whether the nonce is valid for the action.
    fn verify_nonce(&mut self, nonce: &str, action: &str) -> bool;
    /// `wp_create_nonce( $action )`.
    fn create_nonce(&mut self, action: &str) -> String;
    /// `get_current_user_id()`.
    fn user(&mut self) -> u64;
    /// `current_user_can( $cap, $post )`.
    fn can(&mut self, cap: &str, post: Option<i64>) -> bool;
    /// `get_post( $id )`: `None` for no post. Never asked for 0, whose PHP
    /// answer would be the global post, which an action has none of.
    fn get_post(&mut self, id: u64) -> Option<Source>;
    /// `get_post_type_object( $type )`, `None` for an unregistered type.
    fn post_type(&mut self, name: &str) -> Option<TypeInfo>;
    /// `wp_insert_post( $args )`: the new id, 0 where it failed without an
    /// error, or the error's message.
    fn insert_post(&mut self, post: &NewPost) -> Result<u64, String>;
    /// `get_object_taxonomies( $type )`.
    fn taxonomies(&mut self, post_type: &str) -> Vec<String>;
    /// `wp_get_object_terms( $id, $taxonomy, [ 'fields' => 'slugs' ] )`.
    fn term_slugs(&mut self, id: u64, taxonomy: &str) -> Vec<String>;
    /// `wp_set_object_terms( $id, $slugs, $taxonomy, false )`.
    fn set_terms(&mut self, id: u64, slugs: &[String], taxonomy: &str);
    /// `get_post_custom_keys( $id )`.
    fn meta_keys(&mut self, id: u64) -> Vec<String>;
    /// `get_post_meta( $id, $key )`: every value, unserialized.
    fn meta_values(&mut self, id: u64, key: &str) -> Vec<Value>;
    /// `update_post_meta( $id, $key, wp_slash( $value ) )`: stores `value`.
    fn update_meta(&mut self, id: u64, key: &str, value: &Value);
    /// `apply_filters( 'duplicate_page_safe_meta_prefixes', $prefixes )`.
    fn safe_meta_prefixes(&mut self, prefixes: Vec<String>) -> Vec<String>;
    /// `admin_url( $path )`.
    fn admin_url(&mut self, path: &str) -> String;
    /// `esc_url_raw( $url )`.
    fn esc_url_raw(&mut self, url: &str) -> String;
    /// `__( $text, 'duplicate-page' )`.
    fn translate(&mut self, text: &str) -> String;
}

/// The prefixes whose meta may hold a serialized object.
const SAFE_PREFIXES: [&str; 2] = ["breakdance_", "_breakdance_"];

/// Duplicates the post a request names, or says why not.
pub fn duplicate(wp: &mut impl Wp, settings: &Settings, request: &Request) -> Outcome {
    let id = if request.get_post.is_set() {
        request.get_post.intval()
    } else {
        request.post_post.intval()
    };
    let nonce = match &request.nonce {
        Param::Text(text) => sanitize_text_field(text).unwrap_or_default(),
        _ => String::new(),
    };
    if !wp.verify_nonce(&nonce, &format!("dt-duplicate-page-{id}")) {
        return die(wp, "Security check issue, Please try again.");
    }
    let found = u64::try_from(id)
        .ok()
        .filter(|n| *n > 0)
        .and_then(|n| Some((wp.get_post(n)?, n)));
    let user = wp.user();
    let author = found.as_ref().map_or(0, |(post, _)| post.author);
    let pending = if wp.can("manage_options", None) || wp.can("edit_others_posts", None) {
        false
    } else if wp.can("edit_posts", None) && !wp.can("publish_posts", None) && user == author {
        true
    } else if wp.can("edit_post", Some(id)) && user == author {
        false
    } else {
        return die(wp, "Unauthorized Access.");
    };
    let Some((post, source_id)) = found else {
        let message = wp.translate("Error! Post creation failed, could not find original post: ");
        return Outcome::Die(format!("{message}{id}"));
    };
    let Some(status) = allowed_status(wp, &post, id, settings, pending) else {
        return die(wp, "Unauthorized Access.");
    };
    let new = NewPost {
        comment_status: post.comment_status.clone(),
        ping_status: post.ping_status.clone(),
        author: user,
        content: match settings.editor() {
            Editor::Gutenberg => wp_slash(&post.content),
            _ => post.content.clone(),
        },
        excerpt: post.excerpt.clone(),
        parent: post.parent,
        password: post.password.clone(),
        status,
        title: format!("{}{}", post.title, settings.suffix()),
        post_type: post.post_type.clone(),
        to_ping: post.to_ping.clone(),
        menu_order: post.menu_order,
    };
    let new_id = match wp.insert_post(&new) {
        Ok(new_id) => new_id,
        Err(message) => return die(wp, &message),
    };
    if new_id == 0 {
        return die(wp, "Error! Post creation failed.");
    }
    copy_terms(wp, source_id, new_id, &post.post_type);
    copy_meta(wp, source_id, new_id);
    let page = if post.post_type == "post" {
        String::new()
    } else {
        format!("?post_type={}", post.post_type)
    };
    let path = match settings.redirect().as_str() {
        "to_page" => format!("post.php?action=edit&post={new_id}"),
        _ => format!("edit.php{page}"),
    };
    let url = wp.admin_url(&path);
    Outcome::Redirect(wp.esc_url_raw(&url))
}

fn die(wp: &mut impl Wp, message: &str) -> Outcome {
    Outcome::Die(wp.translate(message))
}

/// The status of the copy, `None` where the user may not make one: the
/// checks this port adds to PHP's (see the module's note).
fn allowed_status(
    wp: &mut impl Wp,
    post: &Source,
    id: i64,
    settings: &Settings,
    pending: bool,
) -> Option<String> {
    let kind = wp.post_type(&post.post_type)?;
    let readable = wp.can("read_post", Some(id));
    if !(kind.show_ui || post.post_type == "attachment")
        || !readable
        || !wp.can(&kind.create_posts, None)
    {
        return None;
    }
    let status = if pending {
        String::from("pending")
    } else {
        settings.status()
    };
    let published = matches!(status.as_str(), "publish" | "future" | "private");
    if published && !wp.can(&kind.publish_posts, None) {
        return Some(String::from("pending"));
    }
    Some(status)
}

fn copy_terms(wp: &mut impl Wp, source: u64, new: u64, post_type: &str) {
    for taxonomy in wp.taxonomies(post_type) {
        let slugs = wp.term_slugs(source, &taxonomy);
        wp.set_terms(new, &slugs, &taxonomy);
    }
}

/// Every meta value but a string that looks like a serialized object, which
/// only the safe prefixes may keep.
fn copy_meta(wp: &mut impl Wp, source: u64, new: u64) {
    for key in wp.meta_keys(source) {
        for value in wp.meta_values(source, &key) {
            if let Value::Text(text) = &value
                && serialized_object(text)
            {
                let defaults = SAFE_PREFIXES.iter().map(|p| String::from(*p)).collect();
                let prefixes = wp.safe_meta_prefixes(defaults);
                if !prefixes
                    .iter()
                    .any(|prefix| key.starts_with(prefix.as_str()))
                {
                    continue;
                }
            }
            wp.update_meta(new, &key, &value);
        }
    }
}
