// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's indexables as its builders make them (`src/builders`): the home
//! page, the search and 404 pages, the date archive, the terms, posts and
//! users, each a row of `yoast_indexable` from what WordPress answers, with
//! the ancestors for `yoast_indexable_hierarchy`. A case the port does not
//! build is refused, not guessed: images set by a user or found in content,
//! links in it, and objects with Yoast settings of their own.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

/// The columns of `yoast_indexable` a builder writes, in the table's
/// order, without `id` and the timestamps the database keeps.
pub const COLUMNS: [&str; 52] = [
    "permalink",
    "permalink_hash",
    "object_id",
    "object_type",
    "object_sub_type",
    "author_id",
    "post_parent",
    "title",
    "description",
    "breadcrumb_title",
    "post_status",
    "is_public",
    "is_protected",
    "has_public_posts",
    "number_of_pages",
    "canonical",
    "primary_focus_keyword",
    "primary_focus_keyword_score",
    "readability_score",
    "is_cornerstone",
    "is_robots_noindex",
    "is_robots_nofollow",
    "is_robots_noarchive",
    "is_robots_noimageindex",
    "is_robots_nosnippet",
    "twitter_title",
    "twitter_image",
    "twitter_description",
    "twitter_image_id",
    "twitter_image_source",
    "open_graph_title",
    "open_graph_description",
    "open_graph_image",
    "open_graph_image_id",
    "open_graph_image_source",
    "open_graph_image_meta",
    "link_count",
    "incoming_link_count",
    "prominent_words_version",
    "blog_id",
    "language",
    "region",
    "schema_page_type",
    "schema_article_type",
    "has_ancestors",
    "estimated_reading_time_minutes",
    "version",
    "object_last_modified",
    "object_published_at",
    "inclusive_language_score",
    "seo_title_score",
    "meta_description_score",
];

/// The columns' defaults in the table, for those a builder leaves unset.
const DEFAULTS: [(&str, &str); 10] = [
    ("is_protected", "0"),
    ("is_cornerstone", "0"),
    ("is_robots_noindex", "0"),
    ("is_robots_nofollow", "0"),
    ("is_robots_noarchive", "0"),
    ("is_robots_noimageindex", "0"),
    ("is_robots_nosnippet", "0"),
    ("blog_id", "1"),
    ("has_ancestors", "0"),
    ("version", "1"),
];

/// The fields a builder set, as the model stores them: text, `NULL` as none.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Indexable(BTreeMap<&'static str, Option<String>>);

impl Indexable {
    fn set(&mut self, column: &'static str, value: Option<&str>) {
        self.0.insert(column, value.map(ToString::to_string));
    }

    fn text(&mut self, column: &'static str, value: &str) {
        self.set(column, Some(value));
    }

    /// A boolean column, as the model writes `true` and `false`.
    fn flag(&mut self, column: &'static str, on: bool) {
        self.text(column, if on { "1" } else { "0" });
    }

    /// The row the table holds once it is saved: each column of [`COLUMNS`]
    /// but `permalink_hash`, which the database computes.
    pub fn row(&self) -> Vec<(&'static str, Option<String>)> {
        let default = |column: &str| {
            let found = DEFAULTS.iter().find(|(name, _)| *name == column);
            found.map(|(_, value)| value.to_string())
        };
        let columns = COLUMNS.iter().filter(|column| **column != "permalink_hash");
        let row = columns.map(|column| {
            let value = self.0.get(column).cloned();
            (*column, value.unwrap_or_else(|| default(column)))
        });
        row.collect()
    }

    /// `permalink_hash` as `Indexable::save()` makes it: the length in
    /// bytes, `:` and the MD5, which the statement asks of the database.
    pub fn permalink(&self) -> Option<&str> {
        self.0.get("permalink").and_then(Option::as_deref)
    }
}

/// What a builder reads of Yoast's settings: its value as text, booleans
/// as `1` or `0`; none when the port does not know it.
pub trait Options {
    /// `WPSEO_Options::get( $key )`.
    fn get(&self, key: &str) -> Option<String>;
}

/// The site as the builders read it.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Site {
    /// `home_url()`.
    pub home: String,
    /// `get_bloginfo( 'description' )`.
    pub description: String,
    /// `get_option( 'blog_public' )`.
    pub blog_public: String,
    /// `get_option( 'permalink_structure' )`.
    pub permalink_structure: String,
}

/// The newest change and the first publication of the public posts an
/// object holds, as the builders' `get_object_timestamps()` select them.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Dates {
    /// `MAX( post_modified_gmt )`.
    pub last_modified: Option<String>,
    /// `MIN( post_date_gmt )`.
    pub published_at: Option<String>,
}

/// A term as the term builder reads it.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Term {
    /// `term_id`.
    pub id: u64,
    /// Its taxonomy.
    pub taxonomy: String,
    /// Its name.
    pub name: String,
    /// Its description.
    pub description: String,
    /// `get_term_link()`.
    pub link: String,
    /// Whether `wpseo_taxonomy_meta` holds settings of its own.
    pub settings: bool,
    /// Its public posts' dates.
    pub dates: Dates,
}

fn option(options: &dyn Options, key: &str) -> Result<String, String> {
    options
        .get(key)
        .ok_or_else(|| format!("the setting {key} is not ported"))
}

/// `Indexable::sanitize_permalink()` with plain permalinks, for the URLs
/// WordPress makes: a URL without a path gets `/`.
fn sanitized(permalink: &str, site: &Site) -> Result<String, String> {
    if !site.permalink_structure.is_empty() || permalink.contains(['#', '@']) {
        return Err(format!("the permalink {permalink} is not ported"));
    }
    let after_host = permalink.find("://").map_or(0, |at| at + 3);
    let (url, query) = permalink.split_at(permalink.find('?').unwrap_or(permalink.len()));
    let has_path = url.get(after_host..).is_some_and(|rest| rest.contains('/'));
    Ok(match has_path {
        true => permalink.into(),
        false => format!("{url}/{query}"),
    })
}

/// `Indexable_Home_Page_Builder::build()`.
pub fn home_page(options: &dyn Options, site: &Site, dates: &Dates) -> Result<Indexable, String> {
    let mut built = Indexable::default();
    built.text("object_type", "home-page");
    built.text("title", &option(options, "title-home-wpseo")?);
    built.text("breadcrumb_title", &option(options, "breadcrumbs-home")?);
    built.text("permalink", &sanitized(&site.home, site)?);
    built.text("blog_id", "1");
    let description = option(options, "metadesc-home-wpseo")?;
    let description = match description.is_empty() || description == "0" {
        true => site.description.clone(),
        false => description,
    };
    built.text("description", &description);
    built.flag("is_robots_noindex", site.blog_public == "0");
    built.text(
        "open_graph_title",
        &option(options, "open_graph_frontpage_title")?,
    );
    let image = option(options, "open_graph_frontpage_image")?;
    let image_id = option(options, "open_graph_frontpage_image_id")?;
    if !(image.is_empty() || image == "0") || !(image_id.is_empty() || image_id == "0") {
        return Err(String::from("a front page image is not ported"));
    }
    built.text("open_graph_image", &image);
    built.text("open_graph_image_id", &image_id);
    built.text(
        "open_graph_description",
        &option(options, "open_graph_frontpage_desc")?,
    );
    built.set("open_graph_image_source", None);
    built.set("open_graph_image_meta", None);
    built.set("object_published_at", dates.published_at.as_deref());
    built.set("object_last_modified", dates.last_modified.as_deref());
    built.text("version", "2");
    Ok(built)
}

/// `Indexable_System_Page_Builder::build()` for `search-result` and `404`.
pub fn system_page(options: &dyn Options, kind: &str) -> Result<Indexable, String> {
    let (title, crumb) = match kind {
        "search-result" => ("title-search-wpseo", None),
        "404" => ("title-404-wpseo", Some("breadcrumbs-404crumb")),
        _ => return Err(format!("the system page {kind} is not ported")),
    };
    let mut built = Indexable::default();
    built.text("object_type", "system-page");
    built.text("object_sub_type", kind);
    built.text("title", &option(options, title)?);
    built.flag("is_robots_noindex", true);
    built.text("blog_id", "1");
    if let Some(crumb) = crumb {
        built.text("breadcrumb_title", &option(options, crumb)?);
    }
    built.text("version", "1");
    Ok(built)
}

/// `Indexable_Date_Archive_Builder::build()`.
pub fn date_archive(options: &dyn Options) -> Result<Indexable, String> {
    let mut built = Indexable::default();
    built.text("object_type", "date-archive");
    built.text("title", &option(options, "title-archive-wpseo")?);
    built.text("description", &option(options, "metadesc-archive-wpseo")?);
    let noindex = option(options, "noindex-archive-wpseo")? == "1";
    built.flag("is_robots_noindex", noindex);
    built.flag("is_public", !noindex);
    built.text("blog_id", "1");
    built.set("permalink", None);
    built.text("version", "1");
    Ok(built)
}

/// The taxonomies whose terms Yoast builds on a site with its defaults.
const TAXONOMIES: [&str; 3] = ["category", "post_tag", "post_format"];

/// `Indexable_Term_Builder::build()` for a term with Yoast's default
/// settings (`WPSEO_Taxonomy_Meta::$defaults_per_term`).
pub fn term(term: &Term, site: &Site) -> Result<Indexable, String> {
    if !TAXONOMIES.contains(&term.taxonomy.as_str()) {
        return Err(format!("the taxonomy {} is not ported", term.taxonomy));
    }
    if term.settings {
        return Err(String::from(
            "a term with Yoast settings of its own is not ported",
        ));
    }
    if term.description.to_ascii_lowercase().contains("<img") {
        return Err(String::from(
            "a term with an image in its description is not ported",
        ));
    }
    let mut built = Indexable::default();
    built.text("object_id", &format!("{}", term.id));
    built.text("object_type", "term");
    built.text("object_sub_type", &term.taxonomy);
    built.text("permalink", &sanitized(&term.link, site)?);
    built.text("blog_id", "1");
    // The builder sets these to `null`, over the table's defaults.
    for column in [
        "is_robots_noindex",
        "is_robots_nofollow",
        "is_robots_noarchive",
        "is_robots_noimageindex",
        "is_robots_nosnippet",
    ] {
        built.set(column, None);
    }
    built.text("breadcrumb_title", &term.name);
    built.flag("is_cornerstone", false);
    built.set("object_published_at", term.dates.published_at.as_deref());
    built.set("object_last_modified", term.dates.last_modified.as_deref());
    built.text("version", "2");
    built.text("link_count", "0");
    Ok(built)
}

/// A post as the post builder and the link builder read it.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Post {
    /// `ID`.
    pub id: u64,
    /// `post_type`.
    pub post_type: String,
    /// `post_status`.
    pub status: String,
    /// `post_author`.
    pub author: u64,
    /// `post_parent`.
    pub parent: u64,
    /// Whether `post_password` is set.
    pub protected: bool,
    /// `post_date_gmt`.
    pub date_gmt: String,
    /// `post_modified_gmt`.
    pub modified_gmt: String,
    /// `get_the_title()`.
    pub title: String,
    /// `get_permalink()`.
    pub link: String,
    /// Whether it has `_yoast_wpseo_` meta.
    pub settings: bool,
    /// `has_post_thumbnail()`.
    pub thumbnail: bool,
    /// `post_content`.
    pub content: String,
    /// `post_content` through `the_content` for the post; none while the
    /// host cannot filter it.
    pub rendered: Option<String>,
}

/// Core's post types that are not public, whose posts Yoast never builds.
const HIDDEN_TYPES: [&str; 13] = [
    "revision",
    "nav_menu_item",
    "custom_css",
    "customize_changeset",
    "oembed_cache",
    "user_request",
    "wp_block",
    "wp_template",
    "wp_template_part",
    "wp_global_styles",
    "wp_navigation",
    "wp_font_family",
    "wp_font_face",
];

/// `Indexable_Post_Builder::build()` for a post without Yoast settings,
/// with the link count `Indexable_Link_Builder::build()` gives a published
/// one without links or images; none for a post Yoast does not build.
pub fn post(post: &Post, site: &Site) -> Result<Option<Indexable>, String> {
    if HIDDEN_TYPES.contains(&post.post_type.as_str()) || post.status == "auto-draft" {
        return Ok(None);
    }
    if !["post", "page"].contains(&post.post_type.as_str()) {
        return Err(format!("the post type {} is not ported", post.post_type));
    }
    if post.settings {
        return Err(String::from(
            "a post with Yoast settings of its own is not ported",
        ));
    }
    let Some(rendered) = post.rendered.as_deref() else {
        return Err(String::from("the post's filtered content is not served"));
    };
    let lower = rendered.to_ascii_lowercase();
    if post.thumbnail || post.content.contains("[gallery") || lower.contains("<img") {
        return Err(String::from("a post with images is not ported"));
    }
    let published = post.status == "publish";
    if published && lower.contains("href") {
        return Err(String::from("a post with links is not ported"));
    }
    if post.title.contains(['<', '\0']) {
        return Err(String::from("a title with tags is not ported"));
    }
    let mut built = Indexable::default();
    built.text("object_id", &format!("{}", post.id));
    built.text("object_type", "post");
    built.text("object_sub_type", &post.post_type);
    built.text("permalink", &sanitized(&post.link, site)?);
    for column in [
        "readability_score",
        "inclusive_language_score",
        "seo_title_score",
        "meta_description_score",
    ] {
        built.text(column, "0");
    }
    for column in [
        "is_robots_noindex",
        "is_robots_noimageindex",
        "is_robots_noarchive",
        "is_robots_nosnippet",
    ] {
        built.set(column, None);
    }
    let words = post
        .title
        .split([' ', '\t', '\n', '\r'])
        .filter(|w| !w.is_empty());
    let title = words.collect::<Vec<_>>().join(" ");
    built.text("breadcrumb_title", crate::text::trim(&title));
    built.text("author_id", &format!("{}", post.author));
    built.text("post_parent", &format!("{}", post.parent));
    let pages = post.content.matches("<!--nextpage-->").count() + 1;
    built.set(
        "number_of_pages",
        (pages > 1).then(|| format!("{pages}")).as_deref(),
    );
    built.text("post_status", &post.status);
    built.flag("is_protected", post.protected);
    if post.protected || !published {
        built.flag("is_public", false);
    }
    built.text("blog_id", "1");
    built.text("object_last_modified", &post.modified_gmt);
    built.text("object_published_at", &post.date_gmt);
    built.text("version", "2");
    if published {
        built.text("link_count", "0");
    }
    Ok(Some(built))
}

/// A user as the author builder reads it.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct User {
    /// `ID`.
    pub id: u64,
    /// `get_author_posts_url()`.
    pub link: String,
    /// The user meta `wpseo_title`.
    pub title: String,
    /// The user meta `wpseo_metadesc`.
    pub description: String,
    /// The user meta `wpseo_noindex_author`.
    pub noindex: String,
    /// `get_avatar_url()` at 500 pixels over https.
    pub avatar: String,
    /// `Author_Archive_Helper::author_has_public_posts_wp()`.
    pub public_posts_wp: bool,
    /// `author_has_public_posts()`, which reads `yoast_indexable`: whether
    /// a public post is there, or none when only posts of no setting are.
    pub public_posts: Option<bool>,
    /// The dates of their public posts.
    pub dates: Dates,
}

/// `Indexable_Author_Builder::build()`: none when Yoast builds no row,
/// with author archives off or for an author without public posts.
pub fn user(options: &dyn Options, user: &User, site: &Site) -> Result<Option<Indexable>, String> {
    let noposts = option(options, "noindex-author-noposts-wpseo")? == "1";
    if option(options, "disable-author")? == "1" || noposts && !user.public_posts_wp {
        return Ok(None);
    }
    let mut built = Indexable::default();
    built.text("object_id", &format!("{}", user.id));
    built.text("object_type", "user");
    built.text("permalink", &sanitized(&user.link, site)?);
    let meta = |value: &str| (!value.is_empty()).then(|| value.to_string());
    built.set("title", meta(&user.title).as_deref());
    built.set("description", meta(&user.description).as_deref());
    built.flag("is_cornerstone", false);
    let noindex = user.noindex == "on";
    built.flag("is_robots_noindex", noindex);
    for column in [
        "is_robots_nofollow",
        "is_robots_noarchive",
        "is_robots_noimageindex",
        "is_robots_nosnippet",
    ] {
        built.set(column, None);
    }
    if noindex {
        built.flag("is_public", false);
    }
    match user.public_posts {
        Some(public) => built.flag("has_public_posts", public),
        None => built.set("has_public_posts", None),
    }
    built.text("blog_id", "1");
    if !user.avatar.is_empty() {
        for (image, source) in [
            ("open_graph_image", "open_graph_image_source"),
            ("twitter_image", "twitter_image_source"),
        ] {
            built.text(image, &user.avatar);
            built.text(source, "gravatar-image");
        }
    }
    built.set("object_published_at", user.dates.published_at.as_deref());
    built.set("object_last_modified", user.dates.last_modified.as_deref());
    built.text("version", "2");
    Ok(Some(built))
}

/// `Indexable_Hierarchy_Builder::save_ancestors()`: each ancestor and its
/// depth, the farthest deepest, from `parents` nearest first; none is
/// noted as ancestor 0 at depth 0.
pub fn ancestors(parents: &[u64]) -> Vec<(u64, usize)> {
    if parents.is_empty() {
        return Vec::from([(0, 0)]);
    }
    let depth = parents.len();
    let farthest = parents.iter().rev().enumerate();
    farthest.map(|(at, id)| (*id, depth - at)).collect()
}

#[cfg(test)]
mod tests;
