// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site (SDK 0.6): the head through `wp_head`,
//! `pre_get_document_title` and `wp_robots`. A page the SDK does not let the
//! port read, or a setting it does not follow, is left to core.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{
    ObjectKind, SdkError, Value, context, format as sdk, hooks, meta, options, query, reads,
    rewrite,
};

use crate::Callback;
use crate::head::{self, Author, Head, Page, Post, PostMeta, Site, Term};
use crate::json::{Parsed, parse};
use crate::settings::Settings;
use crate::text::Wp;

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The hooks Rank Math adds for the head.
pub(crate) fn init() -> Result<(), String> {
    hooks::on_action("wp_head", Callback::Head, 1, 0)
        .and_then(|()| hooks::on_filter("pre_get_document_title", Callback::Title, 15, 1))
        .and_then(|()| hooks::on_filter("wp_robots", Callback::Robots, i32::MAX, 1))
        .map_err(why)
}

/// The host's answers to the head's calls; the first that fails is kept,
/// and the head is then not used.
#[derive(Default)]
struct Live {
    failed: core::cell::RefCell<Option<String>>,
}

impl Wp for Live {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        sdk::wp_strip_all_tags(text, remove_breaks).unwrap_or_else(|error| {
            self.failed.borrow_mut().get_or_insert(why(error));
            String::new()
        })
    }
}

/// What Rank Math's activation stores for a default install: the options
/// `rank-math-options-general`, `-titles` and `-sitemap` as `add_option()`
/// saves them (recorded by `reference/golden.sh` in `tests/golden/options.tsv`),
/// with the site's address and name where Rank Math writes them.
const DEFAULTS: [(&str, &str); 3] = [
    (
        "rank-math-options-general",
        include_str!("defaults/general.json"),
    ),
    (
        "rank-math-options-titles",
        include_str!("defaults/titles.json"),
    ),
    (
        "rank-math-options-sitemap",
        include_str!("defaults/sitemap.json"),
    ),
];

/// Activation and an update: the options Rank Math adds when it is activated,
/// left as they are where the site already holds them, as `add_option()` does.
pub(crate) fn add_defaults() -> Result<(), String> {
    let mut defaults = DEFAULTS.map(|(option, json)| (option, String::from(json)));
    // HyScribe 0.2.10 has no `home_url()` in an activation.
    for (option, mark) in [("home", "\"@home@\""), ("blogname", "\"@name@\"")] {
        let text = match options::get(option).map_err(why)? {
            Some(Value::Text(text)) => text,
            _ => String::new(),
        };
        let text = hyscribe_sdk::json::string(&text);
        for (_, json) in &mut defaults {
            *json = json.replace(mark, &text);
        }
    }
    for (option, json) in defaults {
        options::add(option, &Value::Json(json), None).map_err(why)?;
    }
    Ok(())
}

/// The options the head reads, which a request fetches together.
const OPTIONS: [&str; 10] = [
    "rank_math_registration_skip",
    "rank_math_connect_data",
    "rank-math-options-titles",
    "rank-math-options-general",
    "permalink_structure",
    "blogname",
    "blogdescription",
    "blog_public",
    "timezone_string",
    "gmt_offset",
];

struct Options(Vec<(&'static str, Value)>);

impl Options {
    fn load() -> Result<Options, String> {
        let read = |name: &&'static str| {
            let held = options::get(name).map_err(why)?;
            Ok(held.map(|value| (*name, value)))
        };
        let held: Result<Vec<Option<_>>, String> = OPTIONS.iter().map(read).collect();
        held.map(|held| Options(held.into_iter().flatten().collect()))
    }

    fn get(&self, name: &str) -> Option<&Value> {
        let named = self.0.iter().find(|(held, _)| *held == name);
        named.map(|(_, value)| value)
    }

    fn text(&self, name: &str) -> Result<String, String> {
        match self.get(name) {
            Some(Value::Text(text)) => Ok(text.clone()),
            None => Ok(String::new()),
            Some(other) => Err(format!("{name} is {other:?}")),
        }
    }

    fn stored(&self, name: &str) -> Result<Parsed, String> {
        match self.get(name) {
            Some(Value::Json(json)) => parse(json).ok_or_else(|| format!("{name} is not JSON")),
            _ => Err(format!("{name} is not an array")),
        }
    }
}

/// Rank Math's settings, when its front end runs: once the site is registered or skipped.
fn settings(options: &Options) -> Result<Settings, String> {
    let skipped = match options.get("rank_math_registration_skip") {
        Some(Value::Text(text)) => !matches!(text.as_str(), "" | "0"),
        Some(Value::Int(number)) => *number != 0,
        Some(Value::Bool(flag)) => *flag,
        _ => false,
    };
    let connected = match options.get("rank_math_connect_data") {
        Some(Value::Json(json)) => parse(json).is_some_and(|data| {
            data.get("connected").is_some_and(|v| !v.is_empty())
                && data.get("api_key").is_some_and(|v| !v.is_empty())
        }),
        _ => false,
    };
    if !skipped && !connected {
        return Err(String::from("the site is not registered with Rank Math"));
    }
    Settings::parse(
        &options.stored("rank-math-options-titles")?,
        &options.stored("rank-math-options-general")?,
    )
}

/// The site, as `get_bloginfo()` and `home_url()` give it.
fn site(options: &Options) -> Result<Site, String> {
    let home = context::home_url("").map_err(why)?;
    let structure = options.text("permalink_structure")?;
    let canonical = match structure.ends_with('/') {
        true => format!("{home}/"),
        false => home.clone(),
    };
    Ok(Site {
        url: context::home_url("/").map_err(why)?,
        home,
        canonical,
        name: options.text("blogname")?,
        description: options.text("blogdescription")?,
        language: String::from("en-US"),
        locale: context::get_locale().map_err(why)?,
        public: options.text("blog_public")? != "0",
    })
}

/// `post_date` and `post_modified` follow GMT only on a UTC site.
fn utc_site(options: &Options) -> Result<(), String> {
    let zone = options.text("timezone_string")?;
    let offset = options.text("gmt_offset")?;
    match matches!(zone.as_str(), "" | "UTC") && matches!(offset.as_str(), "" | "0") {
        true => Ok(()),
        false => Err(String::from("a site outside UTC is not ported")),
    }
}

/// A GMT `Y-m-d H:i:s` as `DATE_W3C` on a UTC site.
fn w3c(date: &str) -> String {
    format!("{}+00:00", date.replacen(' ', "T", 1))
}

/// Rank Math's own meta that changes a head the port follows only in part.
const OWN_META: [&str; 20] = [
    "focus_keyword",
    "advanced_robots",
    "twitter_use_facebook",
    "twitter_title",
    "twitter_description",
    "twitter_card_type",
    "facebook_image",
    "facebook_image_id",
    "twitter_image",
    "twitter_image_id",
    "facebook_enable_image_overlay",
    "twitter_enable_image_overlay",
    "rich_snippet",
    "snippet_name",
    "snippet_desc",
    "snippet_url",
    "snippet_author",
    "schema_Article",
    "schema_BlogPosting",
    "schema_WebPage",
];

/// The meta `key` as text, empty when none.
fn first(kind: ObjectKind, id: u64, key: &str) -> Result<Value, String> {
    let values = meta::get(kind, id, key).map_err(why)?;
    Ok(values.into_iter().next().unwrap_or(Value::Null))
}

fn plain(kind: ObjectKind, id: u64, key: &str) -> Result<String, String> {
    match first(kind, id, key)? {
        Value::Null => Ok(String::new()),
        Value::Text(text) => Ok(text),
        other => Err(format!("{key} is {other:?}")),
    }
}

fn names(post: u64, taxonomy: &str) -> Result<Vec<String>, String> {
    let terms = match reads::get_the_terms(post, taxonomy).map_err(why)? {
        Value::Bool(false) => return Ok(Vec::new()),
        Value::Json(json) => parse(&json),
        _ => None,
    };
    match terms {
        Some(Parsed::List(terms)) => Ok(terms
            .iter()
            .filter_map(|term| term.get("name").and_then(Parsed::text).map(String::from))
            .collect()),
        _ => Err(format!("the terms of {taxonomy} are not a list")),
    }
}

fn author(id: u64) -> Result<Author, String> {
    let field = |key: &str| reads::get_the_author_meta(key, id).map_err(why);
    for key in [
        "rank_math_description",
        "rank_math_facebook_author",
        "rank_math_twitter_author",
    ] {
        if !field(key)?.is_empty() {
            return Err(String::from(
                "an author with Rank Math settings of their own is not ported",
            ));
        }
    }
    if !field("description")?.is_empty() {
        return Err(String::from("an author with a biography is not ported"));
    }
    let avatar =
        sdk::get_avatar_url(&Value::Int(i64::try_from(id).unwrap_or(0)), Some(96)).map_err(why)?;
    if avatar.is_empty() {
        return Err(String::from("a user without an avatar is not ported"));
    }
    Ok(Author {
        name: field("display_name")?,
        url: reads::get_author_posts_url(id).map_err(why)?,
        site: field("user_url")?,
        avatar,
        facebook: field("facebook")?,
        twitter: field("twitter")?,
        extra: field("additional_profile_urls")?,
    })
}

/// A published post or page without a parent, a password, images, page
/// breaks or Rank Math settings beyond the ones the head follows.
fn singular(options: &Options) -> Result<Post, String> {
    let id = context::get_queried_object_id().map_err(why)?;
    let Some(post) = query::get_post(id).map_err(why)? else {
        return Err(String::from("the queried post is not found"));
    };
    let is_page = match post.post_type.as_str() {
        "page" => true,
        "post" => false,
        _ => return Err(String::from("a single post of another type is not ported")),
    };
    if post.status != "publish" || context::is_front_page().map_err(why)? {
        return Err(String::from(
            "an unpublished post or the front page is not ported",
        ));
    }
    utc_site(options)?;
    for key in OWN_META {
        if !plain(ObjectKind::Post, id, &format!("rank_math_{key}"))?.is_empty() {
            return Err(String::from(
                "a post with Rank Math settings of its own is not ported",
            ));
        }
    }
    if !plain(ObjectKind::Post, id, "_thumbnail_id")?.is_empty() {
        return Err(String::from("a post with a featured image is not ported"));
    }
    let robots = first(ObjectKind::Post, id, "rank_math_robots").and_then(robots_of)?;
    let protected = query::Query::new()
        .var("post_type", &hyscribe_sdk::json::string(&post.post_type))
        .var("title", &hyscribe_sdk::json::string(&post.title))
        .var("has_password", "true")
        .posts()
        .map_err(why)?
        .posts
        .iter()
        .any(|found| found.id == id);
    let link = reads::get_permalink(id)
        .map_err(why)?
        .ok_or("the post has no permalink")?;
    Ok(Post {
        page: is_page,
        title: post.title,
        link,
        excerpt: post.excerpt,
        content: post.content,
        date: w3c(&post.date_gmt),
        modified: w3c(&post.modified_gmt),
        protected,
        author: author(post.author)?,
        categories: if is_page {
            Vec::new()
        } else {
            names(id, "category")?
        },
        tags: if is_page {
            Vec::new()
        } else {
            names(id, "post_tag")?
        },
        meta: PostMeta {
            title: plain(ObjectKind::Post, id, "rank_math_title")?,
            description: plain(ObjectKind::Post, id, "rank_math_description")?,
            facebook_title: plain(ObjectKind::Post, id, "rank_math_facebook_title")?,
            facebook_description: plain(ObjectKind::Post, id, "rank_math_facebook_description")?,
            canonical: plain(ObjectKind::Post, id, "rank_math_canonical_url")?,
            robots,
        },
    })
}

/// The directives of `rank_math_robots`, which Rank Math stores as a list.
fn robots_of(value: Value) -> Result<Vec<String>, String> {
    let not_a_list = || String::from("rank_math_robots is not a list");
    match value {
        Value::Null => Ok(Vec::new()),
        Value::Json(json) => match parse(&json) {
            Some(Parsed::List(items)) => Ok(items
                .iter()
                .filter_map(|i| i.text().map(String::from))
                .collect()),
            _ => Err(not_a_list()),
        },
        _ => Err(not_a_list()),
    }
}

/// A category or tag with no Rank Math settings of its own.
fn term() -> Result<Term, String> {
    let queried = match context::get_queried_object().map_err(why)? {
        Value::Json(json) => parse(&json),
        _ => None,
    }
    .ok_or("the queried term is not read")?;
    let field = |object: &Parsed, key: &str| {
        object
            .get(key)
            .and_then(Parsed::text)
            .unwrap_or_default()
            .to_string()
    };
    let taxonomy = field(&queried, "taxonomy");
    let id: u64 = field(&queried, "term_id")
        .parse()
        .map_err(|_| "the term has no id")?;
    if !matches!(taxonomy.as_str(), "category" | "post_tag") {
        return Err(String::from("the queried term is not ported"));
    }
    for key in [
        "title",
        "description",
        "robots",
        "canonical_url",
        "facebook_title",
        "facebook_description",
        "focus_keyword",
        "twitter_title",
        "twitter_description",
        "twitter_use_facebook",
        "advanced_robots",
    ] {
        if first(ObjectKind::Term, id, &format!("rank_math_{key}"))? != Value::Null {
            return Err(String::from(
                "a term with Rank Math settings of its own is not ported",
            ));
        }
    }
    let term = match reads::get_term(id, &taxonomy).map_err(why)? {
        Value::Json(json) => parse(&json).ok_or("the term is not JSON")?,
        _ => return Err(String::from("the term is not read")),
    };
    let children = match reads::get_terms(&format!(
        "{{\"taxonomy\":{},\"parent\":{id},\"number\":1,\"fields\":\"ids\"}}",
        hyscribe_sdk::json::string(&taxonomy)
    ))
    .map_err(why)?
    {
        Value::Json(json) => !matches!(parse(&json), Some(Parsed::List(items)) if items.is_empty()),
        _ => true,
    };
    Ok(Term {
        name: field(&term, "name"),
        description: field(&term, "description"),
        link: reads::get_term_link(id, &taxonomy)
            .map_err(why)?
            .ok_or("the term has no link")?,
        count: field(&term, "count").parse().unwrap_or(0),
        children,
        taxonomy,
    })
}

/// A search for a phrase WP_Query leaves as it is.
fn search() -> Result<Page, String> {
    let phrase = rewrite::query_var("s").unwrap_or_default();
    let changed = |c: char| matches!(c, '\\' | '\'' | '"' | '%' | '+') || c.is_control();
    if phrase.is_empty() || phrase.contains(changed) {
        return Err(String::from(
            "the search phrase is not served or is not ported",
        ));
    }
    Ok(Page::Search {
        link: reads::get_search_link(&phrase).map_err(why)?,
        query: sdk::esc_attr(&phrase),
    })
}

/// The page the request renders, and the pages of its query.
fn page(options: &Options) -> Result<(Page, u64), String> {
    if context::is_404().map_err(why)? {
        return Ok((Page::NotFound, 0));
    }
    let request = context::request_uri().map_err(why)?;
    let query_string = request.split_once('?').map_or("", |(_, q)| q);
    if query_string
        .split('&')
        .any(|pair| pair.split('=').next() == Some("replytocom"))
    {
        return Err(String::from("a page with replytocom is not ported"));
    }
    if context::is_search().map_err(why)? {
        let page = search()?;
        let phrase = rewrite::query_var("s").unwrap_or_default();
        let found = query::Query::new()
            .var("s", &hyscribe_sdk::json::string(&phrase))
            .posts()
            .map_err(why)?;
        return Ok((page, u64::from(found.max_pages)));
    }
    if context::is_singular(&[]).map_err(why)? {
        let post = singular(options)?;
        return Ok((Page::Singular(alloc::boxed::Box::new(post)), 1));
    }
    if context::is_home().map_err(why)? && context::is_front_page().map_err(why)? {
        let found = query::Query::new().posts().map_err(why)?;
        return Ok((Page::Home, u64::from(found.max_pages)));
    }
    if context::is_category().map_err(why)? || context::is_tag().map_err(why)? {
        let found = term()?;
        let id = context::get_queried_object_id().map_err(why)?;
        let var = if found.taxonomy == "category" {
            "cat"
        } else {
            "tag_id"
        };
        let posts = query::Query::new()
            .var(var, &format!("{id}"))
            .posts()
            .map_err(why)?;
        return Ok((Page::Term(found), u64::from(posts.max_pages)));
    }
    Err(String::from("this kind of page is not ported"))
}

/// Rank Math's head for the request.
fn current() -> Result<Head, String> {
    let options = Options::load()?;
    let settings = settings(&options)?;
    let paged = u64::from(context::is_paged().map_err(why)?) * 2;
    let (page, pages) = page(&options)?;
    let live = Live::default();
    let head = head::head(&site(&options)?, &page, paged, pages, &settings, &live)?;
    match live.failed.into_inner() {
        Some(failed) => Err(failed),
        None => Ok(head),
    }
}

/// `wp_head` at 1: core's own links off, then the block Rank Math prints.
/// A page the port does not follow is an error, which the host logs with the
/// hook's name, and core's head stands.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    let head = current()?;
    for function in ["rel_canonical", "adjacent_posts_rel_link_wp_head"] {
        hooks::remove_core("wp_head", function, 10).map_err(why)?;
    }
    Ok(Value::Text(head.block))
}

/// `pre_get_document_title` at 15: Rank Math's title, or an error the host
/// logs and core's title stands.
pub(crate) fn title(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Text(current()?.title))
}

/// `wp_robots`: Rank Math prints its own tag and removes core's; an error
/// the host logs leaves core's.
pub(crate) fn robots(_: Vec<Value>) -> Result<Value, String> {
    current().map(|_| Value::Json(String::from("[]")))
}

#[cfg(test)]
mod tests;
