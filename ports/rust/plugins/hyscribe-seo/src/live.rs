// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site (SDK 0.6): its head through `wp_head`,
//! `pre_get_document_title` and `wp_robots`, and its sitemaps' routes
//! through the `rewrite` interface. A page the SDK does not let the port
//! read is left to core. The sitemaps' routes stay off ([`SITEMAPS`]) until
//! the host serves what every sitemap needs, so core's serve the site meanwhile.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::cell::RefCell;

use alloc::boxed::Box;

use hyscribe_sdk::{
    ObjectKind, SdkError, Value, clock, context, format, hooks, meta, options, query, reads,
    rewrite,
};

use crate::Callback;
use crate::head::{self, Head, PROFILES, Page, Post, Site, Term, User, Wp, urldecode};
use crate::json::{Parsed, parse};
use crate::sitemap;

/// `WPSEO_Sitemaps_Router::add_rewrite_rules()`, each on top.
const RULES: [(&str, &str); 4] = [
    ("sitemap_index\\.xml$", "index.php?sitemap=1"),
    (
        "([^/]+?)-sitemap([0-9]+)?\\.xml$",
        "index.php?sitemap=$matches[1]&sitemap_n=$matches[2]",
    ),
    (
        "([a-z]+)?-?sitemap\\.xsl$",
        "index.php?yoast-sitemap-xsl=$matches[1]",
    ),
    ("main-sitemap\\.css$", "index.php?yoast-sitemap-css=1"),
];

/// `WPSEO_Sitemaps_Router::add_query_vars()`.
const QUERY_VARS: [&str; 4] = [
    "sitemap",
    "sitemap_n",
    "yoast-sitemap-xsl",
    "yoast-sitemap-css",
];

/// The type of the answers WordPress prints when no other is sent.
const HTML: (&str, &str) = ("Content-Type", "text/html; charset=UTF-8");

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// Whether Yoast's sitemaps replace core's: not until the host serves what
/// each needs, as a site must never be left without a sitemap (README).
pub(crate) const SITEMAPS: bool = false;

/// A hook: name, callback, priority and whether an action.
type Added = (&'static str, Callback, i32, bool);

/// Yoast's head hooks.
const HOOKS: [Added; 4] = [
    ("wp_head", Callback::HeadSetup, 0, true),
    ("wp_head", Callback::Head, 1, true),
    ("pre_get_document_title", Callback::Title, 15, false),
    // `PHP_INT_MAX` in Yoast.
    ("wp_robots", Callback::Robots, i32::MAX, false),
];

/// Yoast's sitemaps' hooks.
const SITEMAP_HOOKS: [Added; 2] = [
    ("wp_sitemaps_enabled", Callback::CoreSitemaps, 10, false),
    ("template_redirect", Callback::Sitemaps, 0, true),
];

/// The hooks Yoast adds, with `sitemaps` its sitemaps' rules and query
/// vars, and with `watching` its indexable watchers.
pub(crate) fn init(sitemaps: bool, watching: bool) -> Result<(), String> {
    let mut added: Vec<Added> = HOOKS.to_vec();
    if sitemaps {
        added.extend(SITEMAP_HOOKS);
        for (regex, query) in RULES {
            rewrite::add_rule(regex, query, true).map_err(why)?;
        }
        for name in QUERY_VARS {
            rewrite::add_query_var(name).map_err(why)?;
        }
    }
    let mut added: Vec<(&str, Callback, i32, bool, u32)> = added
        .into_iter()
        .map(|(hook, callback, priority, action)| {
            (hook, callback, priority, action, u32::from(!action))
        })
        .collect();
    if watching {
        let watchers = crate::watch::WATCHERS.into_iter();
        added.extend(
            watchers.map(|(hook, callback, priority, args)| (hook, callback, priority, true, args)),
        );
    }
    for (hook, callback, priority, action, args) in added {
        let added = match action {
            true => hooks::on_action(hook, callback, priority, args),
            false => hooks::on_filter(hook, callback, priority, args),
        };
        added.map_err(why)?;
    }
    Ok(())
}

/// What a setting must hold, as Yoast's activation stores it in `en_US`.
enum Is {
    Text(&'static str),
    Flag(bool),
    Int(&'static str),
}

/// The settings the live head and sitemaps follow, by option and key; a
/// key that is not stored holds its default, which is the same.
const SETTINGS: [(&str, &str, Is); 69] = [
    ("wpseo", "enable_xml_sitemap", Is::Flag(true)),
    ("wpseo_titles", "disable-attachment", Is::Flag(true)),
    ("wpseo_titles", "disable-post_format", Is::Flag(false)),
    ("wpseo_titles", "noindex-tax-post_format", Is::Flag(true)),
    ("wpseo_titles", "forcerewritetitle", Is::Flag(false)),
    ("wpseo_titles", "separator", Is::Text("sc-dash")),
    (
        "wpseo_titles",
        "title-home-wpseo",
        Is::Text("%%sitename%% %%page%% %%sep%% %%sitedesc%%"),
    ),
    (
        "wpseo_titles",
        "title-404-wpseo",
        Is::Text("Page not found %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-home-wpseo", Is::Text("")),
    (
        "wpseo_titles",
        "open_graph_frontpage_title",
        Is::Text("%%sitename%%"),
    ),
    ("wpseo_titles", "open_graph_frontpage_desc", Is::Text("")),
    ("wpseo_titles", "open_graph_frontpage_image", Is::Text("")),
    ("wpseo_titles", "website_name", Is::Text("")),
    ("wpseo_titles", "alternate_website_name", Is::Text("")),
    ("wpseo_titles", "company_or_person", Is::Text("company")),
    ("wpseo_titles", "company_name", Is::Text("")),
    ("wpseo_titles", "company_logo", Is::Text("")),
    ("wpseo_titles", "breadcrumbs-home", Is::Text("Home")),
    ("wpseo_social", "opengraph", Is::Flag(true)),
    ("wpseo_social", "twitter", Is::Flag(true)),
    (
        "wpseo_social",
        "twitter_card_type",
        Is::Text("summary_large_image"),
    ),
    ("wpseo_social", "twitter_site", Is::Text("")),
    ("wpseo_social", "facebook_site", Is::Text("")),
    ("wpseo_social", "og_default_image", Is::Text("")),
    ("wpseo_social", "og_frontpage_title", Is::Text("")),
    ("wpseo_social", "og_frontpage_desc", Is::Text("")),
    ("wpseo_social", "og_frontpage_image", Is::Text("")),
    (
        "wpseo_titles",
        "title-search-wpseo",
        Is::Text("You searched for %%searchphrase%% %%page%% %%sep%% %%sitename%%"),
    ),
    (
        "wpseo_titles",
        "breadcrumbs-searchprefix",
        Is::Text("You searched for"),
    ),
    ("wpseo_titles", "breadcrumbs-prefix", Is::Text("")),
    ("wpseo_titles", "stripcategorybase", Is::Flag(false)),
    (
        "wpseo_titles",
        "title-page",
        Is::Text("%%title%% %%page%% %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-page", Is::Text("")),
    ("wpseo_titles", "noindex-page", Is::Flag(false)),
    ("wpseo_titles", "schema-page-type-page", Is::Text("WebPage")),
    ("wpseo_titles", "schema-article-type-page", Is::Text("None")),
    ("wpseo_titles", "social-title-page", Is::Text("%%title%%")),
    ("wpseo_titles", "social-description-page", Is::Text("")),
    ("wpseo_titles", "social-image-url-page", Is::Text("")),
    (
        "wpseo_titles",
        "title-tax-category",
        Is::Text("%%term_title%% Archives %%page%% %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-tax-category", Is::Text("")),
    ("wpseo_titles", "noindex-tax-category", Is::Flag(false)),
    (
        "wpseo_titles",
        "social-title-tax-category",
        Is::Text("%%term_title%% Archives"),
    ),
    (
        "wpseo_titles",
        "social-description-tax-category",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "social-image-url-tax-category",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "title-tax-post_tag",
        Is::Text("%%term_title%% Archives %%page%% %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-tax-post_tag", Is::Text("")),
    ("wpseo_titles", "noindex-tax-post_tag", Is::Flag(false)),
    (
        "wpseo_titles",
        "social-title-tax-post_tag",
        Is::Text("%%term_title%% Archives"),
    ),
    (
        "wpseo_titles",
        "social-description-tax-post_tag",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "social-image-url-tax-post_tag",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "title-post",
        Is::Text("%%title%% %%page%% %%sep%% %%sitename%%"),
    ),
    ("wpseo_titles", "metadesc-post", Is::Text("")),
    ("wpseo_titles", "noindex-post", Is::Flag(false)),
    ("wpseo_titles", "schema-page-type-post", Is::Text("WebPage")),
    (
        "wpseo_titles",
        "schema-article-type-post",
        Is::Text("Article"),
    ),
    ("wpseo_titles", "social-title-post", Is::Text("%%title%%")),
    ("wpseo_titles", "social-description-post", Is::Text("")),
    ("wpseo_titles", "social-image-url-post", Is::Text("")),
    ("wpseo_titles", "post_types-post-maintax", Is::Int("0")),
    (
        "wpseo_titles",
        "title-author-wpseo",
        Is::Text("%%name%%, Author at %%sitename%% %%page%%"),
    ),
    ("wpseo_titles", "metadesc-author-wpseo", Is::Text("")),
    ("wpseo_titles", "noindex-author-wpseo", Is::Flag(false)),
    (
        "wpseo_titles",
        "noindex-author-noposts-wpseo",
        Is::Flag(true),
    ),
    ("wpseo_titles", "disable-author", Is::Flag(false)),
    (
        "wpseo_titles",
        "social-title-author-wpseo",
        Is::Text("%%name%%"),
    ),
    (
        "wpseo_titles",
        "social-description-author-wpseo",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "social-image-url-author-wpseo",
        Is::Text(""),
    ),
    (
        "wpseo_titles",
        "breadcrumbs-archiveprefix",
        Is::Text("Archives for"),
    ),
];

/// The prefixes of `wpseo`'s crawl settings, which all stay off.
const CRAWL: [&str; 4] = ["remove_", "clean_", "search_cleanup", "deny_"];

/// Yoast's options the settings are in.
const OPTIONS: [&str; 3] = ["wpseo", "wpseo_titles", "wpseo_social"];

/// `get_option( $name )`.
fn option(name: &str) -> Result<Option<Value>, String> {
    options::get(name).map_err(why)
}

/// Yoast's option `name` as stored: none when it is not.
pub(crate) fn stored(name: &str) -> Result<Option<Parsed>, String> {
    let parsed = |value| match value {
        None => Ok(None),
        Some(Value::Json(json)) => parse(&json)
            .filter(|value| matches!(value, Parsed::Map(_)))
            .map(Some)
            .ok_or_else(|| format!("{name} is not an array")),
        Some(_) => Err(format!("{name} is not an array")),
    };
    option(name).and_then(parsed)
}

/// Whether Yoast's stored settings are those the port follows.
fn settings() -> Result<(), String> {
    let mut held = Vec::new();
    for name in OPTIONS {
        held.push((name, stored(name)?));
    }
    let of = |option: &str| {
        held.iter()
            .find(|(name, _)| *name == option)
            .and_then(|h| h.1.as_ref())
    };
    for (option, key, is) in &SETTINGS {
        let same = match (of(option).and_then(|held| held.get(key)), is) {
            (None, _) => true,
            (Some(Parsed::Str(text)), Is::Text(expected)) => text == expected,
            (Some(Parsed::Bool(on)), Is::Flag(expected)) => on == expected,
            (Some(Parsed::Number(n)), Is::Int(expected)) => n == expected,
            _ => false,
        };
        if !same {
            return Err(format!("the setting {option}[{key}] is not ported"));
        }
    }
    if let Some(Parsed::Map(entries)) = of("wpseo") {
        let on = |(key, value): &&(String, Parsed)| {
            CRAWL.iter().any(|prefix| key.starts_with(prefix)) && !value.is_empty()
        };
        if let Some((key, _)) = entries.iter().find(on) {
            return Err(format!("the crawl setting {key} is not ported"));
        }
    }
    Ok(())
}

/// The host's answers to the head's calls; the first that fails is kept,
/// and the head is then not used.
#[derive(Default)]
struct Live {
    failed: RefCell<Option<String>>,
}

impl Live {
    fn answer(&self, answer: Result<String, SdkError>) -> String {
        answer.unwrap_or_else(|error| {
            self.failed.borrow_mut().get_or_insert(why(error));
            String::new()
        })
    }
}

impl Wp for Live {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        self.answer(format::wp_strip_all_tags(text, remove_breaks))
    }

    fn esc_attr(&self, text: &str) -> String {
        format::esc_attr(text)
    }

    /// The attribute context leaves out the display one's `&#038;` and
    /// `&#039;`, which only a URL with `;` could hold before.
    fn esc_url(&self, url: &str) -> String {
        if url.contains(';') && url.contains(['&', '\'']) {
            let why = SdkError::Failed("esc_url in the attribute context is not served".into());
            return self.answer(Err(why));
        }
        let shown = self.answer(format::esc_url(url, None));
        shown.replace("&#038;", "&").replace("&#039;", "'")
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        self.answer(format::strip_shortcodes(text))
    }
}

/// What the port leaves to core: why, as an error.
fn unported(why: &str) -> Result<Page, String> {
    Err(String::from(why))
}

/// The page the request renders, when the port can read it: the home page
/// of the latest posts, a post or a page, a category, tag or author
/// archive, a search and the 404 page.
fn page() -> Result<Page, String> {
    if context::is_404().map_err(why)? {
        return Ok(Page::NotFound);
    }
    // Yoast's comment link fixer makes such a page noindex.
    if replytocom(&context::request_uri().map_err(why)?) {
        return unported("a page with replytocom is not ported");
    }
    if context::is_paged().map_err(why)? {
        return unported("paged titles are not ported");
    }
    let (archive, singular) = (
        context::is_archive().map_err(why)?,
        context::is_singular(&[]).map_err(why)?,
    );
    if context::is_search().map_err(why)? {
        return match archive || singular {
            true => unported("a search within an archive is not ported"),
            false => search(),
        };
    }
    let front = context::is_front_page().map_err(why)?;
    if context::is_home().map_err(why)? {
        return match front {
            true => Ok(Page::Home),
            false => unported("the posts page is not ported"),
        };
    }
    if singular {
        return match front {
            true => unported("a static front page is not ported"),
            false => single(),
        };
    }
    if context::is_category().map_err(why)? || context::is_tag().map_err(why)? {
        return term();
    }
    if context::is_author().map_err(why)? {
        return author();
    }
    unported("date and post type archives are not ported")
}

/// Whether the query string names `replytocom`, as `$_GET` reads it.
fn replytocom(uri: &str) -> bool {
    let query = uri.split_once('?').map_or("", |(_, query)| query);
    query
        .split('&')
        .map(|pair| urldecode(pair.split_once('=').map_or(pair, |(key, _)| key)))
        .any(|key| key.split('[').next() == Some("replytocom"))
}

/// A search, of a phrase whose slashes, quotes and line breaks
/// `WP_Query` does not change.
fn search() -> Result<Page, String> {
    let phrase = rewrite::query_var("s").unwrap_or_default();
    let changed = |c: char| matches!(c, '\\' | '\'' | '"' | '%' | '+') || c.is_control();
    if phrase.is_empty() || phrase.contains(changed) {
        return unported("the search phrase is not served or is not ported");
    }
    let link = reads::get_search_link(&phrase).map_err(why)?;
    Ok(Page::Search { phrase, link })
}

/// `_yoast_wpseo_` meta that changes a post's head from the defaults.
const POST_META: [&str; 19] = [
    "title",
    "metadesc",
    "meta-robots-noindex",
    "meta-robots-nofollow",
    "meta-robots-adv",
    "bctitle",
    "canonical",
    "redirect",
    "opengraph-title",
    "opengraph-description",
    "opengraph-image",
    "opengraph-image-id",
    "twitter-title",
    "twitter-description",
    "twitter-image",
    "twitter-image-id",
    "schema_page_type",
    "schema_article_type",
    "estimated-reading-time-minutes",
];

/// Whether `get_the_title()`'s filters leave `title` as it is.
fn plain_title(title: &str) -> bool {
    let safe = |c: char| c.is_alphanumeric() || matches!(c, ' ' | '!' | '?' | ',' | ':' | ';');
    let times = title
        .as_bytes()
        .windows(2)
        .any(|pair| matches!(pair, [digit, b'x'] if digit.is_ascii_digit()));
    title.chars().all(safe)
        && title.trim() == title
        && !title.contains("  ")
        && !times
        && !title.to_lowercase().contains("ordpress")
        && !title.is_empty()
}

/// A published post or page without a parent, a password, images, page
/// breaks or Yoast settings of its own.
fn single() -> Result<Page, String> {
    let id = context::get_queried_object_id().map_err(why)?;
    let Some(post) = query::get_post(id).map_err(why)? else {
        return unported("the queried post is not found");
    };
    let page = match post.post_type.as_str() {
        "page" => true,
        "post" => false,
        _ => return unported("a single post of another type is not ported"),
    };
    let has_meta = |key: &str| {
        meta::get(ObjectKind::Post, id, key)
            .map(|values| {
                values
                    .iter()
                    .any(|value| !matches!(value, Value::Text(t) if t.is_empty()))
            })
            .map_err(why)
    };
    let keys = POST_META.iter().map(|key| format!("_yoast_wpseo_{key}"));
    let held: Vec<bool> = keys
        .chain([String::from("_thumbnail_id")])
        .map(|key| has_meta(&key))
        .collect::<Result<_, _>>()?;
    let own = held.contains(&true);
    let protected = query::Query::new()
        .var("post_type", &hyscribe_sdk::json::string(&post.post_type))
        .var("title", &hyscribe_sdk::json::string(&post.title))
        .var("has_password", "true")
        .posts()
        .map_err(why)?
        .posts
        .iter()
        .any(|found| found.id == id);
    if own
        || protected
        || post.status != "publish"
        || post.parent != 0
        || !plain_title(&post.title)
        || post.content.contains("<!--nextpage-->")
        || post.content.to_ascii_lowercase().contains("<img")
    {
        return unported(
            "a page with images, settings, a parent, a password or pages of its own is not ported",
        );
    }
    let Some(permalink) = reads::get_permalink(id).map_err(why)? else {
        return unported("the page has no permalink");
    };
    let mut single = Post {
        page,
        excerpt: format::get_the_excerpt(id).map_err(why)?,
        title: post.title,
        permalink,
        content: post.content,
        date_gmt: post.date_gmt,
        modified_gmt: post.modified_gmt,
        ..Post::default()
    };
    // A page's head reads neither its comments, its terms nor its author.
    if !page {
        single.author = user(post.author)?;
        single.comments_open = reads::comment_status(id).map_err(why)? == "open";
        single.comment_count = reads::comment_count(id).map_err(why)?.unwrap_or(0);
        single.categories = term_names(id, "category")?;
        single.tags = term_names(id, "post_tag")?;
    }
    Ok(Page::Single(Box::new(single)))
}

/// The names of the post's terms of `taxonomy`, as `get_the_terms()` orders them.
fn term_names(post: u64, taxonomy: &str) -> Result<Vec<String>, String> {
    let terms = match reads::get_the_terms(post, taxonomy).map_err(why)? {
        Value::Bool(false) => return Ok(Vec::new()),
        Value::Json(json) => parse(&json),
        _ => None,
    };
    match terms {
        Some(Parsed::List(terms)) => Ok(terms.iter().map(|term| field(term, "name")).collect()),
        _ => Err(format!("the terms of {taxonomy} are not a list")),
    }
}

/// A user, as an author or an author archive's, on a site showing avatars.
fn user(id: u64) -> Result<User, String> {
    // The schema's ids hash the login (`[users] logins`); the login itself
    // is never printed, kept or put in an error.
    let login = reads::get_the_author_meta("user_login", id).map_err(why)?;
    let avatars = matches!(option("show_avatars"), Ok(Some(Value::Text(on))) if on == "1");
    if login.is_empty() || !avatars {
        return Err(String::from(
            "the user or a site without avatars is not ported",
        ));
    }
    let meta = |key: &str| reads::get_the_author_meta(key, id).map_err(why);
    let avatar = |size| {
        let id = Value::Int(i64::try_from(id).unwrap_or(i64::MAX));
        format::get_avatar_url(&id, Some(size)).map_err(why)
    };
    let profiles = PROFILES
        .iter()
        .map(|key| Ok((String::from(*key), meta(key)?)))
        .collect::<Result<_, String>>()?;
    let user = User {
        hash: format::wp_hash(&format!("{login}{id}")).map_err(why)?,
        name: meta("display_name")?,
        url: meta("user_url")?,
        description: meta("description")?,
        pronouns: meta("wpseo_pronouns")?,
        profiles,
        avatar: avatar(96)?,
        avatar_large: avatar(500)?,
        archive: reads::get_author_posts_url(id).map_err(why)?,
        posts: reads::count_user_posts(id, &["post"]).map_err(why)?,
    };
    match user.avatar.is_empty() || user.avatar_large.is_empty() {
        true => Err(String::from("a user without an avatar is not ported")),
        false => Ok(user),
    }
}

/// Yoast's own user meta that changes an author archive's head.
const USER_META: [&str; 3] = ["wpseo_title", "wpseo_metadesc", "wpseo_noindex_author"];

/// An author with published posts and no Yoast settings of their own.
fn author() -> Result<Page, String> {
    let id = context::get_queried_object_id().map_err(why)?;
    let user = user(id)?;
    for key in USER_META {
        let value = reads::get_user_meta(id, key).map_err(why)?;
        if !matches!(value, Value::Text(none) if none.is_empty()) {
            return unported("an author with settings of their own is not ported");
        }
    }
    // Yoast builds no archive for an author without posts.
    match user.posts {
        0 => unported("an author without posts is not ported"),
        _ => Ok(Page::Author(user)),
    }
}

/// The query vars that name each taxonomy's term.
const TERM_VARS: [(&str, [&str; 2]); 2] = [
    ("category", ["cat", "category_name"]),
    ("post_tag", ["tag", "tag_id"]),
];

/// The text at `key` of a JSON object.
pub(crate) fn field(object: &Parsed, key: &str) -> String {
    match object.get(key) {
        Some(Parsed::Str(text) | Parsed::Number(text)) => text.clone(),
        _ => String::new(),
    }
}

/// Whether `wpseo_taxonomy_meta`, which holds Yoast's settings of each term
/// by taxonomy and ID, holds some of the term's; one it cannot read is taken as holding some.
pub(crate) fn own_settings(taxonomy: &str, id: u64) -> bool {
    let settings = match option("wpseo_taxonomy_meta") {
        Ok(None) => Parsed::Null,
        Ok(Some(Value::Json(json))) => parse(&json).unwrap_or(Parsed::Bool(true)),
        _ => Parsed::Bool(true),
    };
    match settings.get(taxonomy) {
        Some(terms @ Parsed::Map(_)) => terms.get(&format!("{id}")).is_some(),
        Some(other) => !other.is_empty(),
        None => !matches!(settings, Parsed::Map(_)) && !settings.is_empty(),
    }
}

/// A category or tag without a parent, a description or Yoast settings of
/// its own, its archive asked for by one term.
fn term() -> Result<Page, String> {
    let queried = match context::get_queried_object().map_err(why)? {
        Value::Json(json) => parse(&json),
        _ => None,
    };
    let queried = queried.unwrap_or(Parsed::Null);
    let taxonomy = field(&queried, "taxonomy");
    let Some((_, vars)) = TERM_VARS.iter().find(|(name, _)| *name == taxonomy) else {
        return unported("the queried term is not ported");
    };
    let named: Vec<String> = vars
        .iter()
        .filter_map(|var| rewrite::query_var(var))
        .collect();
    let several = |value: &String| value.contains([',', '+', ' ']) || value.starts_with('-');
    if named.is_empty() || named.iter().any(several) {
        return unported(
            "an archive of several terms, or one the query vars do not name, is not ported",
        );
    }
    let id: u64 = field(&queried, "term_id").parse().unwrap_or(0);
    let term = match reads::get_term(id, &taxonomy).map_err(why)? {
        Value::Json(json) => parse(&json).unwrap_or(Parsed::Null),
        _ => Parsed::Null,
    };
    let own = own_settings(&taxonomy, id);
    let name = field(&term, "name");
    let plain = field(&term, "parent") == "0" && field(&term, "description").is_empty();
    match reads::get_term_link(id, &taxonomy).map_err(why)? {
        Some(link) if plain && !own && !name.is_empty() => Ok(Page::Term(Term {
            name,
            taxonomy,
            link,
        })),
        _ => unported("a term with a parent, a description or settings of its own is not ported"),
    }
}

/// The site, as `get_bloginfo()` and `home_url()` give it.
fn site() -> Result<Site, String> {
    let text = |name: &str| {
        option(name).and_then(|value| match value {
            Some(Value::Text(text)) => Ok(text),
            None => Ok(String::new()),
            Some(other) => Err(format!("{name} is {other:?}")),
        })
    };
    let locale = context::get_locale().map_err(why)?;
    // `get_bloginfo( 'language' )`, which has no translation in en_US.
    if locale != "en_US" {
        return Err(format!("the language of {locale} is not ported"));
    }
    Ok(Site {
        url: context::home_url("/").map_err(why)?,
        name: text("blogname")?,
        description: text("blogdescription")?,
        language: String::from("en-US"),
        locale,
    })
}

/// Yoast's head for the request, and the page it is for.
fn current() -> Result<(Head, Page), String> {
    settings()?;
    let page = page()?;
    let live = Live::default();
    let head = head::head(&site()?, &page, 1, &live)?;
    match live.failed.into_inner() {
        Some(failed) => Err(failed),
        None => Ok((head, page)),
    }
}

/// The filtered value, the first argument.
fn given(args: Vec<Value>) -> Value {
    args.into_iter().next().unwrap_or(Value::Null)
}

/// `wp_head` at 0: core's canonical off where Yoast prints its own. Core's title
/// tag stays: a block theme adds it after Yoast's removal, and `title-tag` is unread.
/// A page the port does not follow is an error, which the host logs with the
/// hook's name, and core's head stands.
pub(crate) fn head_setup(_: Vec<Value>) -> Result<Value, String> {
    current()?;
    hooks::remove_core("wp_head", "rel_canonical", 10).map_err(why)?;
    Ok(Value::Null)
}

/// `wp_head` at 1: the block `wpseo_head` prints.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Text(current()?.0.block))
}

/// `pre_get_document_title` at 15: Yoast's title, or an error the host logs
/// and core's title stands.
pub(crate) fn title(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Text(current()?.0.title))
}

/// `wp_robots` last: Yoast's directives over core's; a page the port does not
/// follow is an error the host logs, and core's stand.
pub(crate) fn robots(args: Vec<Value>) -> Result<Value, String> {
    let value = given(args);
    let core = match &value {
        Value::Json(json) => parse(json).as_ref().and_then(head::robots_from),
        _ => None,
    };
    let (_, page) = current()?;
    Ok(match core {
        Some(core) => Value::Json(head::robots_json(&head::robots(&page, &core))),
        None => value,
    })
}

/// `wp_sitemaps_enabled`: core's sitemaps off, as Yoast's are on; an error
/// the host logs leaves core's.
pub(crate) fn core_sitemaps(_: Vec<Value>) -> Result<Value, String> {
    settings()?;
    Ok(Value::Bool(false))
}

/// The sitemap `name` at `page`, built from the site's rows.
fn serve(name: &str, page: u64) -> Result<String, sitemap::Error> {
    let site = sitemap::source::site()?;
    let rows = sitemap::source::rows(&site, name, page)?;
    sitemap::build(&site, &rows, name, page, &sitemap::source::Host)
}

/// A query var as PHP's `empty()` reads it: none when empty.
fn var(name: &str) -> Option<String> {
    rewrite::query_var(name).filter(|value| !value.is_empty() && value != "0")
}

/// `template_redirect` at 0: `WPSEO_Sitemaps::redirect()`, which Yoast
/// runs on `pre_get_posts`, then `Disable_Core_Sitemaps::template_redirect()`.
pub(crate) fn sitemaps(_: Vec<Value>) -> Result<Value, String> {
    if settings().is_err() {
        return Ok(Value::Null);
    }
    if var("yoast-sitemap-css").is_some() {
        let now = clock::time().map_err(why)?;
        let now = u64::try_from(now).map_err(|_| format!("the time {now} is not ported"))?;
        let headers = sitemap::css_headers(now);
        let headers: Vec<(&str, &str)> = headers.iter().map(|(k, v)| (*k, v.as_str())).collect();
        rewrite::respond(200, &headers, sitemap::CSS.as_bytes()).map_err(why)?;
        return Ok(Value::Null);
    }
    if let Some(xsl) = var("yoast-sitemap-xsl") {
        // Only `main` has a stylesheet, which 28.9 answers with a 404.
        let status = if xsl == "main" { 404 } else { 200 };
        rewrite::respond(status, &[HTML], b"").map_err(why)?;
        return Ok(Value::Null);
    }
    let number = rewrite::query_var("sitemap_n");
    let unbuilt = match var("sitemap") {
        Some(name) if matches!(number.as_deref(), Some("0" | "1")) => {
            let to = context::home_url(&format!("/{name}-sitemap.xml")).map_err(why)?;
            rewrite::redirect(&to, 301, "Yoast SEO").map_err(why)?;
            return Ok(Value::Null);
        }
        // `set_n()`: a page number above 0, else the first page.
        Some(name) => {
            let n = crate::images::php_int(number.as_deref().unwrap_or_default()).unwrap_or(0);
            let page = u64::try_from(n).ok().filter(|n| *n > 0).unwrap_or(1);
            match serve(&name, page) {
                Ok(xml) => {
                    rewrite::respond(200, &sitemap::HEADERS, xml.as_bytes()).map_err(why)?;
                    return Ok(Value::Null);
                }
                Err(sitemap::Error::NotFound) => {
                    rewrite::set_404().map_err(why)?;
                    false
                }
                Err(sitemap::Error::Unported(_)) => true,
            }
        }
        None => false,
    };
    // PHP sends a sitemap it builds before this redirect, and redirects after one it cannot.
    if let Some(path) = sitemap::core_redirect(&context::request_uri().map_err(why)?) {
        let to = context::home_url(&path).map_err(why)?;
        rewrite::redirect(&to, 301, "Yoast SEO").map_err(why)?;
    } else if unbuilt {
        rewrite::respond(501, &[HTML], b"").map_err(why)?;
    }
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
