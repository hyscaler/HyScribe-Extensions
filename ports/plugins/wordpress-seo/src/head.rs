// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's front end head with its default settings, as a visitor without
//! the toolbar gets it: the document title (`pre_get_document_title`), the
//! robots directives (`wp_robots`) and the block `wpseo_head` prints on
//! `wp_head` at priority 1, from what WordPress answers for the page.
//! Indexables are built for the page as Yoast builds them when they are
//! not stored, which gives the same head.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use crate::json::{Json, Parsed, id};
use crate::text::{
    article_word_count, reading_minutes, replace, smart_strip_tags, standardize_whitespace, trim,
};
use hyscribe_sdk::{i18n, json};

/// The WordPress functions the head calls that the host answers.
pub trait Wp {
    /// `wp_strip_all_tags( $text, $remove_breaks )`.
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String;
    /// `esc_attr( $text )`, which is `esc_html()`'s escaping.
    fn esc_attr(&self, text: &str) -> String;
    /// `esc_url( $url, null, 'attribute' )`.
    fn esc_url(&self, url: &str) -> String;
    /// `strip_shortcodes( $text )`.
    fn strip_shortcodes(&self, text: &str) -> String;
}

/// The site: `home_url( '/' )`, `get_bloginfo()`'s name, description and
/// language, and `get_locale()`.
#[derive(Clone, Debug, Default)]
pub struct Site {
    /// `home_url( '/' )`.
    pub url: String,
    /// `get_bloginfo( 'name' )`.
    pub name: String,
    /// `get_bloginfo( 'description' )`.
    pub description: String,
    /// `get_locale()`.
    pub locale: String,
    /// `get_bloginfo( 'language' )`.
    pub language: String,
}

/// A user, as an author or an author archive's.
#[derive(Clone, Debug, Default)]
pub struct User {
    /// `wp_hash( $user->user_login . $user->ID )`.
    pub hash: String,
    /// `display_name`.
    pub name: String,
    /// `user_url`.
    pub url: String,
    /// `get_avatar_url( $id, array( 'size' => 96 ) )`.
    pub avatar: String,
    /// `get_avatar_url( $id, array( 'size' => 500 ) )`.
    pub avatar_large: String,
    /// `get_author_posts_url( $id )`.
    pub archive: String,
    /// `count_user_posts( $id, 'post', true )`.
    pub posts: u64,
    /// The `description` user meta.
    pub description: String,
    /// The `wpseo_pronouns` user meta.
    pub pronouns: String,
    /// The contact methods of [`PROFILES`], by name.
    pub profiles: Vec<(String, String)>,
}

/// The contact methods Yoast adds, in the order the Person piece lists them.
pub const PROFILES: [&str; 10] = [
    "facebook",
    "instagram",
    "linkedin",
    "pinterest",
    "twitter",
    "myspace",
    "youtube",
    "soundcloud",
    "tumblr",
    "wikipedia",
];

impl User {
    /// The contact method `name`, empty when not set.
    fn profile(&self, name: &str) -> &str {
        let found = self.profiles.iter().find(|(key, _)| key == name);
        found.map_or("", |(_, value)| value)
    }
}

/// PHP's `! empty()` of a string.
fn filled(text: &str) -> bool {
    !text.is_empty() && text != "0"
}

/// A post of a type the default install has, as `get_post()` gives it.
#[derive(Clone, Debug, Default)]
pub struct Post {
    /// Whether it is a page rather than a post.
    pub page: bool,
    /// `post_title`.
    pub title: String,
    /// `get_permalink()`.
    pub permalink: String,
    /// `get_the_excerpt()`.
    pub excerpt: String,
    /// `post_content`.
    pub content: String,
    /// `post_date_gmt`.
    pub date_gmt: String,
    /// `post_modified_gmt`.
    pub modified_gmt: String,
    /// Whether `comment_status` is `open`.
    pub comments_open: bool,
    /// `comment_count`.
    pub comment_count: u64,
    /// The names of its categories and of its tags, `get_the_terms()`.
    pub categories: Vec<String>,
    /// The names of its tags.
    pub tags: Vec<String>,
    /// Its author.
    pub author: User,
}

/// A term of `category`, `post_tag` or `post_format`.
#[derive(Clone, Debug, Default)]
pub struct Term {
    /// Its name.
    pub name: String,
    /// Its taxonomy.
    pub taxonomy: String,
    /// `get_term_link()`.
    pub link: String,
}

/// The page the main query is for, as Yoast's current page helper finds it.
#[derive(Clone, Debug)]
pub enum Page {
    /// The home page listing the latest posts.
    Home,
    /// A single post or page.
    Single(alloc::boxed::Box<Post>),
    /// A term archive.
    Term(Term),
    /// An author archive.
    Author(User),
    /// A search: `get_query_var( 's' )` and `get_search_link()`.
    Search {
        /// The phrase.
        phrase: String,
        /// `get_search_link()`.
        link: String,
    },
    /// A 404.
    NotFound,
}

/// A robots directive's value in the `wp_robots` array.
#[derive(Clone, Debug, PartialEq)]
pub enum Robot {
    /// `null`, which `array_filter()` drops.
    Null,
    /// A boolean.
    Flag(bool),
    /// A string, printed after its key and a colon.
    Text(String),
}

/// What Yoast prints and answers on a page.
#[derive(Clone, Debug)]
pub struct Head {
    /// `pre_get_document_title`'s answer.
    pub title: String,
    /// The block `wpseo_head` prints.
    pub block: String,
}

const MARKER: &str = "<!-- This site is optimized with the Yoast SEO plugin v28.9 - https://yoast.com/product/yoast-seo-wordpress/ -->";
const SEP: &str = "-";

/// `wpseo_titles`' default title templates.
fn title_template(page: &Page) -> Result<&'static str, String> {
    Ok(match page {
        Page::Home => "%%sitename%% %%page%% %%sep%% %%sitedesc%%",
        Page::Single(_) => "%%title%% %%page%% %%sep%% %%sitename%%",
        Page::Term(term) => match term.taxonomy.as_str() {
            "category" | "post_tag" | "post_format" => {
                "%%term_title%% Archives %%page%% %%sep%% %%sitename%%"
            }
            other => return Err(format!("the taxonomy {other}'s templates are not ported")),
        },
        Page::Author(_) => "%%name%%, Author at %%sitename%% %%page%%",
        Page::Search { .. } => "You searched for %%searchphrase%% %%page%% %%sep%% %%sitename%%",
        Page::NotFound => "Page not found %%sep%% %%sitename%%",
    })
}

/// Text as a replacement, none when it is empty.
fn some(text: &str) -> Option<String> {
    (!text.is_empty()).then(|| text.to_string())
}

struct Request<'a> {
    site: &'a Site,
    page: &'a Page,
    paged: u64,
    wp: &'a dyn Wp,
}

impl Request<'_> {
    /// `retrieve_*()` for the variables the default templates use.
    fn variable(&self, name: &str) -> Result<Option<String>, String> {
        let wp = self.wp;
        Ok(match (name, self.page) {
            ("sitename", _) => some(&self.site_name()),
            ("sitedesc", _) => some(&wp.strip_all_tags(&self.site.description, false)),
            ("sep", _) => some(SEP),
            ("page", _) if self.paged > 1 => return Err("paged titles are not ported".into()),
            ("page", _) => None,
            ("title", Page::Single(post)) => some(&post.title),
            ("term_title", Page::Term(term)) => some(&term.name),
            ("name", Page::Author(user)) => some(&user.name),
            ("name", Page::Single(post)) => some(&post.author.name),
            ("searchphrase", Page::Search { phrase, .. }) => some(&wp.esc_attr(phrase)),
            ("title" | "term_title" | "name" | "searchphrase", _) => None,
            (other, _) => return Err(format!("the variable %%{other}%% is not ported")),
        })
    }

    fn replace(&self, template: &str) -> Result<String, String> {
        replace(template, |name| self.variable(name), self.wp)
    }

    /// `Site_Helper::get_site_name()`.
    fn site_name(&self) -> String {
        self.wp.strip_all_tags(&self.site.name, true)
    }

    /// The title before the presenters strip it: the context's title.
    fn title(&self) -> Result<String, String> {
        self.replace(title_template(self.page)?)
    }

    /// `Indexable_Presentation::$permalink`, and the context's for a search.
    fn permalink(&self) -> Result<String, String> {
        Ok(match self.page {
            Page::Home => self.site.url.clone(),
            Page::Single(post) => post.permalink.clone(),
            Page::Term(term) => term.link.clone(),
            Page::Author(user) => user.archive.clone(),
            Page::Search { phrase, .. } => self.search_url(phrase)?,
            Page::NotFound => String::new(),
        })
    }

    /// `site_url . '?s=' . rawurlencode( get_search_query() )`.
    fn search_url(&self, phrase: &str) -> Result<String, String> {
        if self.site.url.contains('?') {
            return Err("a home URL with a query is not ported".into());
        }
        Ok(format!(
            "{}?s={}",
            self.site.url,
            rawurlencode(&self.wp.esc_attr(phrase))
        ))
    }

    /// The presentation's canonical, given the permalink.
    fn canonical(&self, permalink: &str) -> String {
        match self.page {
            Page::Search { .. } | Page::NotFound => String::new(),
            _ => permalink.into(),
        }
    }
}

/// A post's dates as `Date_Helper::format()` writes them: its published
/// date, and its modified date when it is later.
struct Dates {
    published: String,
    modified: Option<String>,
}

impl Dates {
    fn of(post: &Post) -> Result<Dates, String> {
        let modified = match post.modified_gmt > post.date_gmt {
            true => Some(w3c(&post.modified_gmt)?),
            false => None,
        };
        Ok(Dates {
            published: w3c(&post.date_gmt)?,
            modified,
        })
    }
}

/// PHP's `rawurlencode()`.
pub fn rawurlencode(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for b in text.bytes() {
        if b.is_ascii_alphanumeric() || matches!(b, b'-' | b'_' | b'.' | b'~') {
            out.push(char::from(b));
        } else {
            out.push_str(&format!("%{b:02X}"));
        }
    }
    out
}

/// PHP's `urldecode()`, as UTF-8 or nothing, as `esc_attr()` prints it.
pub fn urldecode(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        let hex = bytes
            .get(at + 1..at + 3)
            .and_then(|h| core::str::from_utf8(h).ok())
            .filter(|h| h.bytes().all(|c| c.is_ascii_hexdigit()))
            .and_then(|h| u8::from_str_radix(h, 16).ok());
        match (b, hex) {
            (b'%', Some(decoded)) => {
                out.push(decoded);
                at += 3;
            }
            (b'+', _) => {
                out.push(b' ');
                at += 1;
            }
            (b, _) => {
                out.push(b);
                at += 1;
            }
        }
    }
    String::from_utf8(out).unwrap_or_default()
}

/// PHP's `stripslashes()`.
pub fn stripslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        match (c, c == '\\') {
            (_, true) => match chars.next() {
                Some('0') => out.push('\0'),
                Some(next) => out.push(next),
                None => {}
            },
            (c, false) => out.push(c),
        }
    }
    out
}

/// `Date_Helper::format()` of a GMT date as `Y-m-d H:i:s`.
pub(crate) fn w3c(date: &str) -> Result<String, String> {
    let shape = date.len() == 19
        && date.bytes().enumerate().all(|(at, b)| match at {
            4 | 7 => b == b'-',
            10 => b == b' ',
            13 | 16 => b == b':',
            _ => b.is_ascii_digit(),
        });
    match (shape, date.get(..10), date.get(11..)) {
        (true, Some(day), Some(time)) => Ok(format!("{day}T{time}+00:00")),
        _ => Err(format!("the date {date:?} is not ported")),
    }
}

/// Whether the presentation's robots say `noindex` with default settings.
fn noindex(page: &Page) -> bool {
    match page {
        Page::Search { .. } | Page::NotFound => true,
        Page::Term(term) => term.taxonomy == "post_format",
        Page::Author(user) => user.posts == 0,
        Page::Home | Page::Single(_) => false,
    }
}

/// `Robots_Presenter::get()`: the presentation's robots as the presenter
/// gives them, after `filter_robots()` and its string round trip.
fn presented_robots(noindex: bool) -> Vec<(String, String)> {
    let pairs: &[(&str, &str)] = if noindex {
        &[("index", "noindex"), ("follow", "follow")]
    } else {
        &[
            ("index", "index"),
            ("follow", "follow"),
            ("max-snippet", "max-snippet:-1"),
            ("max-image-preview", "max-image-preview:large"),
            ("max-video-preview", "max-video-preview:-1"),
        ]
    };
    pairs
        .iter()
        .map(|(k, v)| (String::from(*k), String::from(*v)))
        .collect()
}

/// `$array[ $key ] = $value`, in place for a key it has.
fn set(robots: &mut Vec<(String, Robot)>, key: &str, value: Robot) {
    match robots.iter_mut().find(|(k, _)| k == key) {
        Some(entry) => entry.1 = value,
        None => robots.push((String::from(key), value)),
    }
}

/// `! empty( $value )`.
fn truthy(value: &Robot) -> bool {
    match value {
        Robot::Null => false,
        Robot::Flag(on) => *on,
        Robot::Text(text) => !text.is_empty() && text != "0",
    }
}

fn on(robots: &[(String, Robot)], key: &str) -> bool {
    robots.iter().any(|(k, v)| k == key && truthy(v))
}

/// `WP_Robots_Integration::add_robots( $robots )` on `wp_robots`, over the
/// array core's filters made.
fn add_robots(core: &[(String, Robot)], noindex: bool) -> Vec<(String, Robot)> {
    let mut yoast: Vec<(String, Robot)> = Vec::new();
    for (key, value) in presented_robots(noindex) {
        if let Some((_, after)) = value.split_once(':') {
            set(&mut yoast, &key, Robot::Text(after.into()));
        } else if value.starts_with("no") {
            set(&mut yoast, &key, Robot::Flag(false));
            set(&mut yoast, &value, Robot::Flag(true));
        } else {
            // `index` and `follow`, each its own key.
            set(&mut yoast, &key, Robot::Flag(true));
        }
    }
    let mut robots = core.to_vec();
    for (key, value) in yoast {
        set(&mut robots, &key, value);
    }
    let pairs = [
        ("nofollow", "follow"),
        ("noarchive", "archive"),
        ("noimageindex", "imageindex"),
        ("nosnippet", "snippet"),
    ];
    for (no, yes) in pairs {
        if on(&robots, no) {
            set(&mut robots, yes, Robot::Null);
            // Yoast's own `max-image-preview` is always set here, or is
            // dropped below with `noindex`, so `isset()` always holds.
            if no == "noimageindex" {
                set(&mut robots, "max-image-preview", Robot::Text("none".into()));
            }
        }
    }
    if on(&robots, "noindex") {
        let dropped = [
            "index",
            "imageindex",
            "noimageindex",
            "archive",
            "noarchive",
            "snippet",
            "nosnippet",
            "max-snippet",
            "max-image-preview",
            "max-video-preview",
        ];
        for key in dropped {
            set(&mut robots, key, Robot::Null);
        }
    }
    let rank = |key: &str| match key {
        "index" => 0,
        "noindex" => 1,
        "follow" => 2,
        "nofollow" => 3,
        _ => 4,
    };
    robots.sort_by_key(|(key, _)| rank(key));
    robots.retain(|(_, value)| truthy(value));
    robots
}

/// The `wp_robots` filter's answer on `page`, given core's array.
pub fn robots(page: &Page, core: &[(String, Robot)]) -> Vec<(String, Robot)> {
    add_robots(core, noindex(page))
}

/// The `wp_robots` array the host sends as JSON, none for one holding
/// anything but booleans, strings and nulls.
pub fn robots_from(json: &Parsed) -> Option<Vec<(String, Robot)>> {
    let entries = match json {
        Parsed::List(items) if items.is_empty() => return Some(Vec::new()),
        Parsed::Map(entries) => entries,
        _ => return None,
    };
    let robot = |value: &Parsed| match value {
        Parsed::Null => Some(Robot::Null),
        Parsed::Bool(on) => Some(Robot::Flag(*on)),
        Parsed::Str(text) => Some(Robot::Text(text.clone())),
        _ => None,
    };
    entries
        .iter()
        .map(|(key, value)| Some((key.clone(), robot(value)?)))
        .collect()
}

/// A `wp_robots` array as the JSON the host reads back.
pub fn robots_json(robots: &[(String, Robot)]) -> String {
    if robots.is_empty() {
        return String::from("[]");
    }
    let values: Vec<String> = robots
        .iter()
        .map(|(_, value)| match value {
            Robot::Null => String::from("null"),
            Robot::Flag(on) => on.to_string(),
            Robot::Text(text) => json::string(text),
        })
        .collect();
    let entries: Vec<(&str, &str)> = robots
        .iter()
        .zip(&values)
        .map(|((key, _), value)| (key.as_str(), value.as_str()))
        .collect();
    json::object(&entries)
}

/// A `<meta>` or `<link>` tag of the presenters' formats.
fn tag(kind: &str, name: &str, content: &str) -> String {
    match kind {
        "link" => format!("<link rel=\"{name}\" href=\"{content}\" />"),
        "property" => format!("<meta property=\"{name}\" content=\"{content}\" />"),
        _ => format!("<meta name=\"{name}\" content=\"{content}\" />"),
    }
}

/// The head for `page`, page `paged` of it, over `site`.
pub fn head(site: &Site, page: &Page, paged: u64, wp: &dyn Wp) -> Result<Head, String> {
    let request = Request {
        site,
        page,
        paged,
        wp,
    };
    let title = request.title()?;
    let permalink = request.permalink()?;
    let canonical = request.canonical(&permalink);
    let dates = match page {
        Page::Single(post) => Some(Dates::of(post)?),
        _ => None,
    };
    let document_title = wp.esc_attr(trim(&wp.strip_all_tags(&title, false)));
    let mut tags: Vec<String> = vec![String::from(MARKER)];
    if !canonical.is_empty() && !noindex(page) {
        tags.push(tag("link", "canonical", &wp.esc_url(&canonical)));
    }
    tags.push(tag(
        "property",
        "og:locale",
        &wp.esc_attr(&locale(&site.locale)?),
    ));
    // The home page's `%%sitename%%`; elsewhere the title's own template.
    let og_title = match page {
        Page::Home => standardize_whitespace(&request.site_name()),
        _ => title.clone(),
    };
    let og_title = wp.strip_all_tags(&og_title, false);
    let found = !matches!(page, Page::NotFound);
    if found {
        let og_type = match page {
            Page::Home => "website",
            Page::Author(_) => "profile",
            _ => "article",
        };
        tags.push(tag("property", "og:type", og_type));
    }
    tags.push(tag("property", "og:title", &wp.esc_attr(&og_title)));
    if let Page::Single(post) = page {
        let excerpt = wp.strip_shortcodes(&wp.strip_all_tags(&post.excerpt, false));
        let description = request.replace(&excerpt)?;
        let description = wp.strip_all_tags(&stripslashes(&description), false);
        let description = trim(&description);
        if !description.is_empty() {
            tags.push(tag("property", "og:description", &wp.esc_attr(description)));
        }
    }
    let og_url = match page {
        Page::Search { link, .. } => urldecode(link),
        _ => urldecode(&canonical),
    };
    if !og_url.is_empty() {
        tags.push(tag("property", "og:url", &wp.esc_attr(&og_url)));
    }
    let site_name = request.site_name();
    let site_name = trim(&site_name);
    if !site_name.is_empty() {
        tags.push(tag("property", "og:site_name", &wp.esc_attr(site_name)));
    }
    let author = match page {
        Page::Single(post) if !post.page => Some(&post.author),
        _ => None,
    };
    let facebook = author.map_or("", |user| user.profile("facebook"));
    if filled(facebook) && !trim(facebook).is_empty() {
        let facebook = wp.esc_attr(trim(facebook));
        tags.push(tag("property", "article:author", &facebook));
    }
    if let (Page::Single(post), Some(dates)) = (page, &dates) {
        if !post.page {
            let published = wp.esc_attr(&dates.published);
            tags.push(tag("property", "article:published_time", &published));
        }
        if let Some(modified) = &dates.modified {
            let modified = wp.esc_attr(modified);
            tags.push(tag("property", "article:modified_time", &modified));
        }
    }
    if let Page::Author(user) = page {
        tags.push(format!(
            "<meta property=\"og:image\" content=\"{}\" />",
            wp.esc_url(&user.avatar_large)
        ));
    }
    if let Page::Single(post) = page {
        let author = smart_strip_tags(&post.author.name, wp);
        let author = trim(&author);
        if !post.page && !author.is_empty() {
            tags.push(tag("name", "author", &wp.esc_attr(author)));
        }
    }
    if found {
        tags.push(tag("name", "twitter:card", "summary_large_image"));
    }
    if matches!(page, Page::Search { .. }) {
        tags.push(tag("name", "twitter:title", &wp.esc_attr(trim(&title))));
    }
    let twitter = author.map_or("", |user| user.profile("twitter"));
    let creator = trim(twitter).trim_start_matches('@');
    if !creator.is_empty() {
        let creator = wp.esc_attr(&format!("@{creator}"));
        tags.push(tag("name", "twitter:creator", &creator));
    }
    if let Page::Single(post) = page {
        let mut data: Vec<(String, String)> = Vec::new();
        if !post.page {
            data.push((i18n::translate("Written by"), post.author.name.clone()));
        }
        let minutes = reading_minutes(&post.content, wp);
        if minutes > 0 {
            let unit = i18n::plural("%s minute", "%s minutes", minutes);
            let reading = unit.replace("%s", &minutes.to_string());
            data.push((i18n::translate("Est. reading time"), reading));
        }
        let lines: Vec<String> = data
            .iter()
            .enumerate()
            .map(|(n, (label, value))| {
                let n = n + 1;
                format!(
                    "{}\n\t{}",
                    tag("name", &format!("twitter:label{n}"), &wp.esc_attr(label)),
                    tag("name", &format!("twitter:data{n}"), &wp.esc_attr(value)),
                )
            })
            .collect();
        if !lines.is_empty() {
            tags.push(lines.join("\n\t"));
        }
    }
    let graph = graph(&request, &title, &permalink, &canonical, dates.as_ref())?;
    tags.push(format!(
        "<script type=\"application/ld+json\" class=\"yoast-schema-graph\">{}</script>",
        graph.encode()
    ));
    tags.push(String::from("<!-- / Yoast SEO plugin. -->"));
    let block: String = tags.iter().map(|tag| format!("\t{tag}\n")).collect();
    Ok(Head {
        title: document_title,
        block: format!("\n{block}\n\n"),
    })
}

/// `Open_Graph_Locale_Generator::generate()` for the locales it keeps.
fn locale(locale: &str) -> Result<String, String> {
    match locale {
        "en_US" => Ok(locale.into()),
        other => Err(format!("the Open Graph locale of {other} is not ported")),
    }
}

/// The schema graph's pieces Yoast needs on the page, in its order.
fn graph(
    request: &Request<'_>,
    title: &str,
    main_id: &str,
    canonical: &str,
    dates: Option<&Dates>,
) -> Result<Json, String> {
    let (site, page, wp) = (request.site, request.page, request.wp);
    let website_id = format!("{}#website", site.url);
    let language = || ("inLanguage", Json::from(site.language.as_str()));
    let person_id = |user: &User| format!("{}#/schema/person/{}", site.url, user.hash);
    let mut pieces = Vec::new();
    if let (Page::Single(post), Some(dates)) = (page, dates)
        && !post.page
    {
        let ids = [canonical, main_id, &person_id(&post.author)];
        pieces.push(article(request, post, ids, dates)?);
    }
    if !matches!(page, Page::NotFound) {
        let page_type = match page {
            Page::Home | Page::Term(_) => Json::from("CollectionPage"),
            Page::Author(_) => Json::from("ProfilePage"),
            Page::Search { .. } => {
                Json::List(vec!["CollectionPage".into(), "SearchResultsPage".into()])
            }
            Page::Single(_) | Page::NotFound => Json::from("WebPage"),
        };
        let collection = matches!(page, Page::Home | Page::Term(_) | Page::Search { .. });
        // A search's URL is its permalink, `build_search_url()`.
        let url = match page {
            Page::Search { .. } => main_id,
            _ => canonical,
        };
        let mut webpage = vec![
            ("@type", page_type),
            ("@id", Json::from(main_id)),
            ("url", Json::from(url)),
            ("name", Json::from(smart_strip_tags(title, wp))),
            ("isPartOf", id(website_id.as_str())),
        ];
        if let (Page::Single(post), Some(dates)) = (page, dates) {
            webpage.push(("datePublished", dates.published.as_str().into()));
            if let Some(modified) = &dates.modified {
                webpage.push(("dateModified", modified.as_str().into()));
            }
            if !post.page {
                webpage.push(("author", id(person_id(&post.author))));
            }
        }
        webpage.push(("breadcrumb", id(format!("{canonical}#breadcrumb"))));
        webpage.push(language());
        if !collection {
            let read = Json::Map(vec![
                ("@type", "ReadAction".into()),
                ("target", Json::List(vec![canonical.into()])),
            ]);
            webpage.push(("potentialAction", Json::List(vec![read])));
        }
        pieces.push(Json::Map(webpage));
        pieces.push(breadcrumbs(request, canonical));
    }
    pieces.push(website(request, &website_id));
    let author = match page {
        Page::Single(post) if !post.page => Some(&post.author),
        Page::Author(user) => Some(user),
        _ => None,
    };
    if let Some(user) = author {
        pieces.push(person(request, user, &person_id(user), canonical));
    }
    Ok(Json::Map(vec![
        ("@context", "https://schema.org".into()),
        ("@graph", Json::List(pieces)),
    ]))
}

/// The `Article` piece; `ids` are the canonical, the main id and the
/// author's.
fn article(
    request: &Request<'_>,
    post: &Post,
    [canonical, main_id, person_id]: [&str; 3],
    dates: &Dates,
) -> Result<Json, String> {
    let wp = request.wp;
    let mut data = vec![
        ("@type", Json::from("Article")),
        ("@id", Json::from(format!("{canonical}#article"))),
        ("isPartOf", id(main_id)),
        (
            "author",
            Json::Map(vec![
                ("name", smart_strip_tags(&post.author.name, wp).into()),
                ("@id", person_id.into()),
            ]),
        ),
        ("headline", smart_strip_tags(&post.title, wp).into()),
        ("datePublished", dates.published.as_str().into()),
    ];
    if let Some(modified) = &dates.modified {
        data.push(("dateModified", modified.as_str().into()));
    }
    data.push(("mainEntityOfPage", id(main_id)));
    let words = article_word_count(&post.content, &post.title, wp)?;
    data.push(("wordCount", Json::Int(words)));
    if post.comments_open {
        data.push(("commentCount", Json::Int(post.comment_count)));
    }
    for (key, names) in [
        ("keywords", &post.tags),
        ("articleSection", &post.categories),
    ] {
        // `array_filter()` keeps the keys, so a gap makes an object.
        let kept: Vec<(usize, Json)> = names
            .iter()
            .enumerate()
            .filter(|(_, name)| *name != "Uncategorized")
            .map(|(at, name)| (at, name.as_str().into()))
            .collect();
        let listed = kept.iter().enumerate().all(|(n, (at, _))| n == *at);
        match (kept.is_empty(), listed) {
            (true, _) => {}
            (false, true) => data.push((key, Json::List(kept.into_iter().map(|e| e.1).collect()))),
            (false, false) => data.push((key, Json::Indexed(kept))),
        }
    }
    data.push(("inLanguage", request.site.language.as_str().into()));
    if post.comments_open {
        let comment = Json::Map(vec![
            ("@type", "CommentAction".into()),
            ("name", "Comment".into()),
            (
                "target",
                Json::List(vec![format!("{canonical}#respond").into()]),
            ),
        ]);
        data.push(("potentialAction", Json::List(vec![comment])));
    }
    Ok(Json::Map(data))
}

fn crumb(position: u64, name: String, item: Option<&str>) -> Json {
    let mut data = vec![
        ("@type", Json::from("ListItem")),
        ("position", Json::Int(position)),
        ("name", Json::from(name)),
    ];
    if let Some(item) = item {
        data.push(("item", item.into()));
    }
    Json::Map(data)
}

/// The `BreadcrumbList` piece, of a page that has one.
fn breadcrumbs(request: &Request<'_>, canonical: &str) -> Json {
    let wp = request.wp;
    let last = match request.page {
        Page::Home | Page::NotFound => None,
        Page::Single(post) => Some(post.title.clone()),
        Page::Term(term) => Some(term.name.clone()),
        Page::Author(user) => Some(format!("Archives for {}", user.name)),
        Page::Search { phrase, .. } => Some(format!(
            "You searched for {}",
            wp.esc_attr(&wp.esc_attr(phrase))
        )),
    };
    let home = request.site.url.as_str();
    let items = match last {
        None => vec![crumb(1, "Home".into(), None)],
        Some(last) => vec![
            crumb(1, "Home".into(), Some(home)),
            crumb(2, smart_strip_tags(&last, wp), None),
        ],
    };
    Json::Map(vec![
        ("@type", "BreadcrumbList".into()),
        ("@id", format!("{canonical}#breadcrumb").into()),
        ("itemListElement", Json::List(items)),
    ])
}

fn website(request: &Request<'_>, website_id: &str) -> Json {
    let site = request.site;
    let search = Json::Map(vec![
        ("@type", "SearchAction".into()),
        (
            "target",
            Json::Map(vec![
                ("@type", "EntryPoint".into()),
                (
                    "urlTemplate",
                    format!("{}?s={{search_term_string}}", site.url).into(),
                ),
            ]),
        ),
        (
            "query-input",
            Json::Map(vec![
                ("@type", "PropertyValueSpecification".into()),
                ("valueRequired", Json::Bool(true)),
                ("valueName", "search_term_string".into()),
            ]),
        ),
    ]);
    Json::Map(vec![
        ("@type", "WebSite".into()),
        ("@id", website_id.into()),
        ("url", site.url.as_str().into()),
        ("name", request.site_name().into()),
        (
            "description",
            request.wp.strip_all_tags(&site.description, false).into(),
        ),
        ("potentialAction", Json::List(vec![search])),
        ("inLanguage", site.language.as_str().into()),
    ])
}

fn person(request: &Request<'_>, user: &User, person_id: &str, canonical: &str) -> Json {
    let name = smart_strip_tags(&user.name, request.wp);
    let image = Json::Map(vec![
        ("@type", "ImageObject".into()),
        ("inLanguage", request.site.language.as_str().into()),
        ("@id", user.avatar.as_str().into()),
        ("url", user.avatar.as_str().into()),
        ("contentUrl", user.avatar.as_str().into()),
        ("caption", name.as_str().into()),
    ]);
    let mut data = vec![
        ("@type", Json::from("Person")),
        ("@id", person_id.into()),
        ("name", name.as_str().into()),
    ];
    let pronouns = smart_strip_tags(&user.pronouns, request.wp);
    if filled(&pronouns) {
        data.push(("pronouns", pronouns.into()));
    }
    data.push(("image", image));
    if filled(&user.description) {
        let description = smart_strip_tags(&user.description, request.wp);
        data.push(("description", description.into()));
    }
    let profiles = PROFILES.iter().map(|key| match (*key, user.profile(key)) {
        ("twitter", name) if filled(name) => format!("https://x.com/{name}"),
        (_, url) => url.into(),
    });
    let mut same_as: Vec<String> = Vec::new();
    for url in core::iter::once(user.url.clone()).chain(profiles) {
        if filled(&url) && !same_as.contains(&url) {
            same_as.push(url);
        }
    }
    if !same_as.is_empty() {
        let same_as = same_as.into_iter().map(Json::from).collect();
        data.push(("sameAs", Json::List(same_as)));
    }
    match request.page {
        Page::Author(_) => data.push(("mainEntityOfPage", id(canonical))),
        _ => data.push(("url", user.archive.as_str().into())),
    }
    Json::Map(data)
}

#[cfg(test)]
mod tests;
