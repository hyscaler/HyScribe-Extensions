// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: the head through `wp_head`, `pre_get_document_title`
//! and `wp_robots`. A page or setting the port does not cover is left to core.

use alloc::boxed::Box;
use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::cell::{Cell, RefCell};

use hyscribe_sdk::db::{self, Db};
use hyscribe_sdk::query::Found;
use hyscribe_sdk::{
    ObjectKind, SdkError, Value, context, format, hooks, meta, options, query, reads, rewrite,
};

use crate::Callback;
use crate::head::{self, Author, Link, Page, Post, Site, Urls, Wp};
use crate::json::{Parsed, parse};
use crate::{text, url};

/// No posts: `Found` has no `Default` in the wasm bindings, so build it by field.
fn no_posts() -> Found {
    Found {
        posts: Vec::new(),
        total: 0,
        max_pages: 0,
    }
}

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// AIOSEO's hooks: name, callback, priority and whether an action.
const HOOKS: [(&str, Callback, i32, bool); 4] = [
    ("wp_head", Callback::HeadSetup, 0, true),
    ("wp_head", Callback::Head, 1, true),
    ("pre_get_document_title", Callback::Title, 99999, false),
    ("wp_robots", Callback::Robots, i32::MAX, false),
];

pub(crate) fn init() -> Result<(), String> {
    for (hook, callback, priority, action) in HOOKS {
        let added = match action {
            true => hooks::on_action(hook, callback, priority, 0),
            false => hooks::on_filter(hook, callback, priority, 1),
        };
        added.map_err(why)?;
    }
    Ok(())
}

/// What a setting must hold in AIOSEO's defaults.
enum Is {
    Text(&'static str),
    Flag(bool),
    Blank,
}

/// The robots meta of a page type left at the defaults.
const ROBOTS: [(&str, Is); 10] = [
    ("noarchive", Is::Flag(false)),
    ("noimageindex", Is::Flag(false)),
    ("notranslate", Is::Flag(false)),
    ("nosnippet", Is::Flag(false)),
    ("noodp", Is::Flag(false)),
    ("nofollow", Is::Flag(false)),
    ("maxSnippet", Is::Text("-1")),
    ("maxVideoPreview", Is::Text("-1")),
    ("maxImagePreview", Is::Text("large")),
    ("noindex", Is::Flag(false)),
];

/// The settings of `aioseo_options` the head follows.
const MAIN: [(&str, Is); 52] = [
    ("searchAppearance.global.separator", Is::Text("-")),
    (
        "searchAppearance.global.siteTitle",
        Is::Text("#site_title #separator_sa #tagline"),
    ),
    (
        "searchAppearance.global.metaDescription",
        Is::Text("#tagline"),
    ),
    ("searchAppearance.global.keywords", Is::Blank),
    (
        "searchAppearance.global.schema.websiteName",
        Is::Text("#site_title"),
    ),
    (
        "searchAppearance.global.schema.websiteAlternateName",
        Is::Blank,
    ),
    (
        "searchAppearance.global.schema.siteRepresents",
        Is::Text("organization"),
    ),
    ("searchAppearance.global.schema.person", Is::Blank),
    (
        "searchAppearance.global.schema.organizationName",
        Is::Text("#site_title"),
    ),
    (
        "searchAppearance.global.schema.organizationDescription",
        Is::Text("#tagline"),
    ),
    ("searchAppearance.global.schema.organizationLogo", Is::Blank),
    ("searchAppearance.global.schema.phone", Is::Blank),
    ("searchAppearance.global.schema.email", Is::Blank),
    ("searchAppearance.global.schema.foundingDate", Is::Blank),
    (
        "searchAppearance.advanced.globalRobotsMeta.default",
        Is::Flag(true),
    ),
    ("searchAppearance.advanced.noIndexEmptyCat", Is::Flag(true)),
    ("searchAppearance.advanced.removeStopWords", Is::Flag(false)),
    ("searchAppearance.advanced.useKeywords", Is::Flag(false)),
    ("searchAppearance.advanced.runShortcodes", Is::Flag(false)),
    (
        "searchAppearance.advanced.crawlCleanup.enable",
        Is::Flag(false),
    ),
    (
        "searchAppearance.advanced.searchCleanup.enable",
        Is::Flag(false),
    ),
    (
        "searchAppearance.advanced.removeCategoryBase",
        Is::Flag(false),
    ),
    ("searchAppearance.archives.author.show", Is::Flag(true)),
    (
        "searchAppearance.archives.author.title",
        Is::Text("#author_name #separator_sa #site_title"),
    ),
    (
        "searchAppearance.archives.author.metaDescription",
        Is::Text("#author_bio"),
    ),
    (
        "searchAppearance.archives.author.advanced.robotsMeta.default",
        Is::Flag(true),
    ),
    ("searchAppearance.archives.search.show", Is::Flag(false)),
    (
        "searchAppearance.archives.search.title",
        Is::Text("#search_term #separator_sa #site_title"),
    ),
    (
        "searchAppearance.archives.search.metaDescription",
        Is::Blank,
    ),
    (
        "searchAppearance.archives.search.advanced.robotsMeta.default",
        Is::Flag(false),
    ),
    (
        "searchAppearance.archives.search.advanced.robotsMeta.noindex",
        Is::Flag(true),
    ),
    ("breadcrumbs.separator", Is::Text("\u{bb}")),
    ("breadcrumbs.homepageLink", Is::Flag(true)),
    ("breadcrumbs.homepageLabel", Is::Text("Home")),
    ("breadcrumbs.breadcrumbPrefix", Is::Blank),
    ("breadcrumbs.showCurrentItem", Is::Flag(true)),
    ("breadcrumbs.linkCurrentItem", Is::Flag(false)),
    ("social.facebook.general.enable", Is::Flag(true)),
    ("social.facebook.general.showAuthor", Is::Flag(true)),
    ("social.facebook.general.defaultImagePosts", Is::Blank),
    ("social.facebook.general.customFieldImagePosts", Is::Blank),
    ("social.facebook.homePage.image", Is::Blank),
    ("social.facebook.homePage.title", Is::Blank),
    ("social.facebook.homePage.description", Is::Blank),
    ("social.facebook.advanced.enable", Is::Flag(false)),
    ("social.twitter.general.enable", Is::Flag(true)),
    ("social.twitter.general.useOgData", Is::Flag(false)),
    (
        "social.twitter.general.defaultCardType",
        Is::Text("summary_large_image"),
    ),
    ("social.twitter.general.defaultImagePosts", Is::Blank),
    ("social.twitter.general.customFieldImagePosts", Is::Blank),
    ("social.twitter.homePage.image", Is::Blank),
    ("social.profiles.sameUsername.enable", Is::Flag(false)),
];

/// The image source of posts on Facebook and X: `auto`, the default since
/// 5.0.7 (the first available image), or `default`, which earlier versions
/// stored (the default image, which stays empty).
const IMAGE_SOURCES: [&str; 2] = [
    "social.facebook.general.defaultImageSourcePosts",
    "social.twitter.general.defaultImageSourcePosts",
];

/// The webmaster verification settings, which all stay empty.
const VERIFICATION: [&str; 8] = [
    "google",
    "bing",
    "yandex",
    "baidu",
    "pinterest",
    "microsoftClarityProjectId",
    "norton",
    "miscellaneousVerification",
];

/// The host's answers to what the head reads; the first call that fails is
/// kept, and the head is then not used.
#[derive(Default)]
struct Live {
    failed: RefCell<Option<String>>,
    /// Whether an image source is `auto`, which reads a post's attached images.
    auto_image: Cell<bool>,
}

impl Live {
    /// `answer`, or `fallback` after the host failed the call.
    fn ask<T>(&self, answer: Result<T, SdkError>, fallback: T) -> T {
        answer.unwrap_or_else(|error| {
            self.failed.borrow_mut().get_or_insert(why(error));
            fallback
        })
    }

    /// `get_option( $name )` as text: none when it is not stored.
    fn text_option(&self, name: &str) -> Result<Option<String>, String> {
        match self.ask(options::get(name), None) {
            None => Ok(None),
            Some(Value::Text(text)) => Ok(Some(text)),
            Some(Value::Json(json)) if json == "[]" => Ok(None),
            Some(other) => Err(format!("{name} is {other:?}")),
        }
    }

    /// AIOSEO's option `name`: its JSON, none when it is not stored.
    fn stored(&self, name: &str) -> Result<Parsed, String> {
        match self.text_option(name)? {
            None => Ok(Parsed::Null),
            Some(json) => parse(&json)
                .filter(|value| matches!(value, Parsed::Map(_)))
                .ok_or_else(|| format!("{name} is not an array")),
        }
    }

    /// Whether the stored settings and the site's options are those the port follows.
    fn settings(&self) -> Result<(), String> {
        let main = self.stored("aioseo_options")?;
        for (path, is) in &MAIN {
            check(&main, "aioseo_options", path, is)?;
        }
        for key in VERIFICATION {
            let path = format!("webmasterTools.{key}");
            check(&main, "aioseo_options", &path, &Is::Blank)?;
        }
        for (key, is) in &ROBOTS {
            let path = format!("searchAppearance.advanced.globalRobotsMeta.{key}");
            check(&main, "aioseo_options", &path, is)?;
        }
        for path in IMAGE_SOURCES {
            match main.at(path) {
                None => self.auto_image.set(true),
                Some(Parsed::Str(source)) if source == "auto" => self.auto_image.set(true),
                Some(Parsed::Str(source)) if source == "default" => {}
                Some(_) => return Err(format!("the setting aioseo_options[{path}] is not ported")),
            }
        }
        dynamic(&self.stored("aioseo_options_dynamic")?)?;
        let plain = |name: &str, allowed: &[&str]| match self.text_option(name)? {
            Some(value) if !allowed.contains(&value.as_str()) => {
                Err(format!("the option {name} is not ported"))
            }
            _ => Ok(()),
        };
        plain("blog_public", &["1"])?;
        plain("show_on_front", &["posts"])?;
        plain("timezone_string", &["", "UTC"])?;
        plain("gmt_offset", &["", "0"])?;
        plain("show_avatars", &["1"])?;
        plain("site_icon", &["", "0"])?;
        plain("site_logo", &["", "0"])?;
        plain("sticky_posts", &[])?;
        let locale = self.ask(context::get_locale(), String::new());
        if locale != "en_US" {
            return Err(format!("the language of {locale} is not ported"));
        }
        // `getSiteLogoId()` reads the `custom_logo` theme mod of a theme with
        // custom logo support, which a plugin cannot read: core answers the
        // `site_logo` option in its place once it is stored.
        let logo = self.ask(context::current_theme_supports("custom-logo", &[]), false);
        match logo && self.ask(options::get("site_logo"), None).is_none() {
            true => Err(String::from("a theme's custom logo is not ported")),
            false => Ok(()),
        }
    }

    /// The terms of the post in `taxonomy`: names and ids.
    fn terms(&self, post: u64, taxonomy: &str) -> Result<Vec<(String, u64)>, String> {
        let found = self.ask(reads::get_the_terms(post, taxonomy), Value::Null);
        match (&found, parse_list(&found)) {
            (Value::Bool(false), _) => Ok(Vec::new()),
            (_, Some(list)) => Ok(list
                .iter()
                .map(|term| {
                    let id = field(term, "term_id").parse().unwrap_or(0);
                    (field(term, "name"), id)
                })
                .collect()),
            _ => Err(format!("the terms of {taxonomy} are not a list")),
        }
    }

    /// A user as an author: a name no filter changes and an avatar.
    fn author(&self, id: u64) -> Result<Author, String> {
        let meta = |key: &str| self.ask(reads::get_the_author_meta(key, id), String::new());
        let size = Some(96);
        let user = Value::Int(i64::try_from(id).unwrap_or(0));
        let author = Author {
            name: meta("display_name"),
            archive: self.ask(reads::get_author_posts_url(id), String::new()),
            bio: meta("description"),
            avatar: self.ask(format::get_avatar_url(&user, size), String::new()),
            registered: meta("user_registered"),
        };
        match text::name(&author.name) && !author.avatar.is_empty() {
            true => Ok(author),
            false => Err(String::from(
                "an author with this name or no avatar is not ported",
            )),
        }
    }

    /// Whether `select` from `table` finds a row for the post, or the table cannot be read.
    fn finds(&self, table: &str, select: &str, id: u64) -> bool {
        let table = self.ask(db::table(table), String::new());
        let statement = db::prepare(
            &select.replace("{table}", &table),
            &[Value::Int(i64::try_from(id).unwrap_or(0))],
        );
        let mut db = Db::default();
        let row = db.get_row(statement, 0);
        row.is_some() || !db.last_error.is_empty()
    }

    /// Whether the post has a row of its own in AIOSEO's table.
    fn has_settings(&self, id: u64) -> bool {
        self.finds(
            "aioseo_posts",
            "SELECT post_id FROM {table} WHERE post_id = %d",
            id,
        )
    }

    /// Whether the post has an attached image, which the `auto` image source
    /// makes its Open Graph and X image on its own page (not on the home
    /// page): `get_children()` of its image attachments, as
    /// `getFirstAttachedImage()` reads them.
    fn has_attached_image(&self, id: u64) -> bool {
        self.auto_image.get()
            && self.finds(
                "posts",
                "SELECT ID FROM {table} WHERE post_parent = %d AND post_type = 'attachment' \
                 AND post_status = 'inherit' AND post_mime_type LIKE 'image/%%' LIMIT 1",
                id,
            )
    }

    /// Whether the post has a featured image.
    fn has_thumbnail(&self, id: u64) -> bool {
        let values = self.ask(meta::get(ObjectKind::Post, id, "_thumbnail_id"), Vec::new());
        values
            .iter()
            .any(|value| !matches!(value, Value::Text(text) if text.is_empty()))
    }

    /// A published post or page without a parent, a password, a featured
    /// image, markup its description would read or settings of its own.
    fn post(&self, id: u64) -> Result<Post, String> {
        let Some(found) = self.ask(query::get_post(id), None) else {
            return Err(String::from("the post is not found"));
        };
        let page = match found.post_type.as_str() {
            "page" => true,
            "post" => false,
            _ => return Err(String::from("a post of another type is not ported")),
        };
        let protected = query::Query::new()
            .var("post_type", &hyscribe_sdk::json::string(&found.post_type))
            .var("p", &format!("{id}"))
            .var("has_password", "true")
            .posts();
        let protected = self.ask(protected, no_posts()).total > 0;
        let plain = plain_post(&found.title, &found.content);
        if protected || found.status != "publish" || found.parent != 0 || !plain {
            return Err(String::from(
                "a post with a password, parent or markup is not ported",
            ));
        }
        if self.has_thumbnail(id) || self.has_settings(id) {
            return Err(String::from(
                "a post with a featured image or settings is not ported",
            ));
        }
        let permalink = self
            .ask(reads::get_permalink(id), None)
            .ok_or_else(|| String::from("the post has no permalink"))?;
        let mut terms_of = Vec::new();
        let mut category = None;
        for taxonomy in ["category", "post_tag", "post_format"] {
            for (position, (name, term)) in self.terms(id, taxonomy)?.into_iter().enumerate() {
                if !text::name(&name) {
                    return Err(String::from("a term name is not ported"));
                }
                if taxonomy == "category" && position == 0 {
                    let link = self.ask(reads::get_term_link(term, taxonomy), None);
                    category = link.map(|link| Link {
                        label: name.clone(),
                        link,
                    });
                }
                terms_of.push(name);
            }
        }
        let gmt = |gmt: &str| (String::from(gmt), String::from(gmt));
        Ok(Post {
            page,
            title: found.title,
            permalink,
            excerpt: found.excerpt,
            content: found.content,
            date: gmt(&found.date_gmt),
            modified: gmt(&found.modified_gmt),
            comments: self.ask(reads::comment_count(id), None).unwrap_or(0),
            terms: terms_of,
            category,
            author: self.author(found.author)?,
        })
    }

    /// The first of the latest posts, which the home page's breadcrumb shows.
    fn first(&self) -> Result<Option<Box<Post>>, String> {
        let latest = query::Query::new()
            .var("post_type", "\"post\"")
            .var("posts_per_page", "1")
            .posts();
        let found = self.ask(latest, no_posts());
        let first = found.posts.first();
        first
            .map(|first| self.post(first.id).map(Box::new))
            .transpose()
    }

    /// A search for a phrase `WP_Query` leaves as it is.
    fn search(&self) -> Result<Page, String> {
        let phrase = rewrite::query_var("s").unwrap_or_default();
        if !text::title(&phrase) {
            return Err(String::from(
                "the search phrase is not served or is not ported",
            ));
        }
        let link = self.ask(reads::get_search_link(&phrase), String::new());
        Ok(Page::Search(Link {
            label: phrase,
            link,
        }))
    }

    /// A category or tag without a parent or description, with posts.
    fn term(&self) -> Result<Page, String> {
        let queried = object(self.ask(context::get_queried_object(), Value::Null));
        let taxonomy = field(&queried, "taxonomy");
        if !matches!(taxonomy.as_str(), "category" | "post_tag") {
            return Err(String::from("the queried term is not ported"));
        }
        let id: u64 = field(&queried, "term_id").parse().unwrap_or(0);
        let term = object(self.ask(reads::get_term(id, &taxonomy), Value::Null));
        let empty = taxonomy == "category" && field(&term, "count") == "0";
        let plain = field(&term, "parent") == "0" && field(&term, "description").is_empty();
        let name = field(&term, "name");
        match self.ask(reads::get_term_link(id, &taxonomy), None) {
            Some(link) if plain && !empty && text::name(&name) => {
                Ok(Page::Term(Link { label: name, link }))
            }
            _ => Err(String::from(
                "a term with a parent, a description or no posts is not ported",
            )),
        }
    }

    /// The page the request renders, when the port can read it.
    fn page(&self) -> Result<Page, String> {
        let is = |tag: Result<bool, SdkError>| self.ask(tag, false);
        if is(context::is_404()) {
            return Ok(Page::NotFound);
        }
        if is(context::is_paged()) {
            return Err(String::from("paged requests are not ported"));
        }
        if is(context::is_search()) {
            return self.search();
        }
        if is(context::is_home()) {
            return match is(context::is_front_page()) {
                true => Ok(Page::Home(self.first()?)),
                false => Err(String::from("the posts page is not ported")),
            };
        }
        let queried = || self.ask(context::get_queried_object_id(), 0);
        if is(context::is_singular(&[])) {
            let id = queried();
            if self.has_attached_image(id) {
                return Err(String::from("a post with an attached image is not ported"));
            }
            return Ok(Page::Single(Box::new(self.post(id)?)));
        }
        if is(context::is_category()) || is(context::is_tag()) {
            return self.term();
        }
        if is(context::is_author()) {
            return Ok(Page::Author(self.author(queried())?));
        }
        Err(String::from("this page is not ported"))
    }

    /// The site as `home_url()` and the options give it.
    fn site(&self) -> Result<Site, String> {
        Ok(Site {
            url: self.ask(context::home_url("/"), String::new()),
            name: self.text_option("blogname")?.unwrap_or_default(),
            description: self.text_option("blogdescription")?.unwrap_or_default(),
        })
    }

    /// The URLs of `page`: the request's and the canonical one.
    fn urls(&self, site: &Site, page: &Page) -> Result<Urls, String> {
        let structure = self.text_option("permalink_structure")?.unwrap_or_default();
        let home = site.url.trim_end_matches('/');
        let uri = self.ask(context::request_uri(), String::new());
        let request = url::request(home, &uri, &structure);
        let (request, link) = match page {
            Page::NotFound | Page::Search(_) => (request.unwrap_or_default(), String::new()),
            Page::Single(post) => (request?, post.permalink.clone()),
            Page::Term(term) => (request?, term.link.clone()),
            Page::Home(_) | Page::Author(_) => {
                let request = request?;
                (request.clone(), request)
            }
        };
        let canonical = match link.is_empty() {
            true => link,
            false => url::canonical(&link, &structure, matches!(page, Page::Home(_))),
        };
        Ok(Urls { request, canonical })
    }

    /// AIOSEO's head for the request.
    fn head(&self) -> Result<head::Head, String> {
        self.settings()?;
        let page = self.page()?;
        let site = self.site()?;
        head::head(&site, &page, &self.urls(&site, &page)?, self)
    }
}

impl Wp for Live {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        self.ask(
            format::wp_strip_all_tags(text, remove_breaks),
            String::new(),
        )
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        self.ask(format::strip_shortcodes(text), String::new())
    }
}

/// Whether `options` holds `is` at `path`; a setting not stored is at its default.
fn holds(options: &Parsed, path: &str, is: &Is) -> bool {
    match (options.at(path), is) {
        (None, _) => true,
        (Some(value), Is::Blank) => value.is_empty(),
        (Some(Parsed::Str(text) | Parsed::Number(text)), Is::Text(expected)) => text == expected,
        (Some(Parsed::Bool(on)), Is::Flag(expected)) => on == expected,
        _ => false,
    }
}

fn check(options: &Parsed, name: &str, path: &str, is: &Is) -> Result<(), String> {
    match holds(options, path, is) {
        true => Ok(()),
        false => Err(format!("the setting {name}[{path}] is not ported")),
    }
}

/// The settings of post types and taxonomies in `aioseo_options_dynamic`.
fn dynamic(held: &Parsed) -> Result<(), String> {
    let title = "#post_title #separator_sa #site_title";
    let term = "#taxonomy_title #separator_sa #site_title";
    let types = [
        ("postTypes.post", title, "#post_excerpt"),
        ("postTypes.page", title, "#post_content"),
        ("taxonomies.category", term, "#taxonomy_description"),
        ("taxonomies.post_tag", term, "#taxonomy_description"),
    ];
    for (kind, title, description) in types {
        let at = |key: &str| format!("searchAppearance.{kind}.{key}");
        let name = "aioseo_options_dynamic";
        check(held, name, &at("show"), &Is::Flag(true))?;
        check(held, name, &at("title"), &Is::Text(title))?;
        check(held, name, &at("metaDescription"), &Is::Text(description))?;
        // Content from custom fields, which an image in the content could come from.
        check(held, name, &at("customFields"), &Is::Blank)?;
        let robots = at("advanced.robotsMeta");
        check(held, name, &format!("{robots}.default"), &Is::Flag(true))?;
        for (key, is) in &ROBOTS {
            check(held, name, &format!("{robots}.{key}"), is)?;
        }
    }
    Ok(())
}

/// The text at `key` of a JSON object.
fn field(object: &Parsed, key: &str) -> String {
    match object.get(key) {
        Some(Parsed::Str(text) | Parsed::Number(text)) => text.clone(),
        _ => String::new(),
    }
}

fn object(value: Value) -> Parsed {
    match value {
        Value::Json(json) => parse(&json).unwrap_or(Parsed::Null),
        _ => Parsed::Null,
    }
}

fn parse_list(value: &Value) -> Option<Vec<Parsed>> {
    match value {
        Value::Json(json) => match parse(json) {
            Some(Parsed::List(list)) => Some(list),
            _ => None,
        },
        _ => None,
    }
}

/// A title and content that need none of the filters the port leaves out.
fn plain_post(title: &str, content: &str) -> bool {
    text::title(title) && plain_content(content)
}

/// Content AIOSEO's description would read as more than its text.
fn plain_content(content: &str) -> bool {
    let lower = content.to_ascii_lowercase();
    !["<img", "<figure", "<div", "<!--nextpage", "["]
        .iter()
        .any(|part| lower.contains(part))
}

/// AIOSEO's head for the request, none when the port leaves the page to core.
fn current() -> Result<head::Head, String> {
    let live = Live::default();
    let head = live.head();
    match live.failed.take() {
        Some(failed) => Err(failed),
        None => head,
    }
}

/// `wp_head` at 0: core's canonical link off where AIOSEO prints its own. A
/// page the port leaves to core is an error, which the host logs with the
/// hook's name.
pub(crate) fn head_setup(_: Vec<Value>) -> Result<Value, String> {
    current()?;
    hooks::remove_core("wp_head", "rel_canonical", 10).map_err(why)?;
    Ok(Value::Null)
}

/// `wp_head` at 1: the block AIOSEO prints.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Text(current()?.block))
}

/// `pre_get_document_title` last: AIOSEO's title, core's for a 404 or an
/// error the host logs.
pub(crate) fn title(args: Vec<Value>) -> Result<Value, String> {
    Ok(match current()? {
        head::Head {
            title: Some(title), ..
        } => Value::Text(title),
        _ => args.into_iter().next().unwrap_or(Value::Null),
    })
}

/// `wp_robots`: AIOSEO prints its own robots tag, so core's directives go;
/// an error the host logs leaves core's.
pub(crate) fn robots(_: Vec<Value>) -> Result<Value, String> {
    current()?;
    Ok(Value::Json(String::from("[]")))
}

#[cfg(test)]
mod tests;
