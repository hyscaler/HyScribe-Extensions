// SPDX-License-Identifier: AGPL-3.0-or-later

//! Rank Math's front end head as a visitor gets it: the document title
//! (`pre_get_document_title`) and the block `wp_head` prints at priority 1,
//! from what WordPress answers for the page and Rank Math's settings. A page
//! whose head the port does not follow is an error, not a guess.

use alloc::boxed::Box;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use crate::json::{Json, encode, id};
use crate::settings::{Archetype, Settings};
use crate::text::{self, Wp, trim};
use hyscribe_sdk::format as sdk;

/// The site.
#[derive(Clone, Debug, Default)]
pub struct Site {
    /// `home_url( '/' )`.
    pub url: String,
    /// `home_url()`.
    pub home: String,
    /// `user_trailingslashit( home_url() )`.
    pub canonical: String,
    /// `get_bloginfo( 'name' )`.
    pub name: String,
    /// `get_bloginfo( 'description' )`.
    pub description: String,
    /// `get_bloginfo( 'language' )`.
    pub language: String,
    /// `get_locale()`.
    pub locale: String,
    /// Whether `blog_public` is not 0.
    pub public: bool,
}

/// A post's author.
#[derive(Clone, Debug, Default)]
pub struct Author {
    /// `display_name`.
    pub name: String,
    /// `get_author_posts_url()`.
    pub url: String,
    /// `user_url`.
    pub site: String,
    /// `get_avatar_url()`.
    pub avatar: String,
    /// The `facebook` user meta.
    pub facebook: String,
    /// The `twitter` user meta.
    pub twitter: String,
    /// The `additional_profile_urls` user meta.
    pub extra: String,
}

/// The Rank Math meta of a post that the head follows.
#[derive(Clone, Debug, Default)]
pub struct PostMeta {
    /// `rank_math_title`.
    pub title: String,
    /// `rank_math_description`.
    pub description: String,
    /// `rank_math_facebook_title`.
    pub facebook_title: String,
    /// `rank_math_facebook_description`.
    pub facebook_description: String,
    /// `rank_math_canonical_url`.
    pub canonical: String,
    /// `rank_math_robots`.
    pub robots: Vec<String>,
}

/// A published post or page.
#[derive(Clone, Debug, Default)]
pub struct Post {
    /// Whether it is a page rather than a post.
    pub page: bool,
    /// `post_title`.
    pub title: String,
    /// `get_permalink()`.
    pub link: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_content`.
    pub content: String,
    /// `post_date` as `DATE_W3C`.
    pub date: String,
    /// `post_modified` as `DATE_W3C`.
    pub modified: String,
    /// `post_password_required()`.
    pub protected: bool,
    /// Its author.
    pub author: Author,
    /// The names `get_the_category()` gives.
    pub categories: Vec<String>,
    /// The names `get_the_tags()` gives.
    pub tags: Vec<String>,
    /// Its Rank Math meta.
    pub meta: PostMeta,
}

/// A category or tag archive's term.
#[derive(Clone, Debug, Default)]
pub struct Term {
    /// Its name.
    pub name: String,
    /// `category` or `post_tag`.
    pub taxonomy: String,
    /// `description`.
    pub description: String,
    /// `get_term_link()`.
    pub link: String,
    /// `count`.
    pub count: u64,
    /// Whether it has child terms.
    pub children: bool,
}

/// The page a request renders.
#[derive(Clone, Debug)]
pub enum Page {
    /// The home page of the latest posts.
    Home,
    /// A post or a page.
    Singular(Box<Post>),
    /// A category or tag archive.
    Term(Term),
    /// A search: `get_search_query()` and `get_search_link()`.
    Search {
        /// The escaped phrase.
        query: String,
        /// The link of the search.
        link: String,
    },
    /// The 404 page.
    NotFound,
}

/// What the head prints.
#[derive(Clone, Debug, PartialEq)]
pub struct Head {
    /// The document title, as `pre_get_document_title` answers.
    pub title: String,
    /// The block of `wp_head`, with its credit comments.
    pub block: String,
}

/// A robots directive list in PHP's key order.
type Robots = Vec<(String, String)>;

fn put(robots: &mut Robots, key: &str, value: &str) {
    match robots.iter_mut().find(|(k, _)| k == key) {
        Some(entry) => entry.1 = value.to_string(),
        None => robots.push((key.to_string(), value.to_string())),
    }
}

fn front(robots: &mut Robots, key: &str, value: &str) {
    robots.retain(|(k, _)| k != key);
    robots.insert(0, (key.to_string(), value.to_string()));
}

/// `Paper::robots_combine( $robots, $default )`.
fn combine(values: &[String], default: bool) -> Robots {
    let mut robots = Robots::new();
    if values.is_empty() {
        if default {
            front(&mut robots, "index", "index");
            robots.push(("follow".into(), "follow".into()));
        }
        return robots;
    }
    for value in values {
        put(&mut robots, value, value);
    }
    for (from, to) in [("noindex", "index"), ("nofollow", "follow")] {
        if let Some(at) = robots.iter().position(|(k, _)| k == from) {
            let (_, value) = robots.remove(at);
            front(&mut robots, to, &value);
        }
    }
    robots
}

/// A URL the head prints as it is: ASCII without what `esc_url()` changes.
fn safe_url(url: &str) -> Result<(), String> {
    let plain = |c: char| c.is_ascii_alphanumeric() || "-._~:/?#=+,;@%$*()!".contains(c);
    match url.chars().all(plain) {
        true => Ok(()),
        false => Err(String::from(
            "a URL with characters esc_url() changes is not ported",
        )),
    }
}

/// `filter_var( $value, FILTER_VALIDATE_URL )` for an HTTP URL.
fn is_url(value: &str) -> bool {
    let Some(rest) = value
        .strip_prefix("http://")
        .or_else(|| value.strip_prefix("https://"))
    else {
        return false;
    };
    let host = rest.split(['/', '?', '#']).next().unwrap_or_default();
    let name = host.split(':').next().unwrap_or_default();
    !name.is_empty()
        && name
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '.' || c == '-')
        && !value.contains(' ')
}

/// What the head works out for one page.
struct Paper<'a> {
    site: &'a Site,
    page: &'a Page,
    settings: &'a Settings,
    wp: &'a dyn Wp,
}

impl Paper<'_> {
    fn archetype(&self) -> Option<&Archetype> {
        match self.page {
            Page::Singular(post) if post.page => Some(&self.settings.page),
            Page::Singular(_) => Some(&self.settings.post),
            Page::Term(term) if term.taxonomy == "category" => Some(&self.settings.category),
            Page::Term(_) => Some(&self.settings.tag),
            _ => None,
        }
    }

    /// The value of a template variable on this page, as the replacer gets it.
    fn variable(&self, name: &str, extra: &[(&str, &str)]) -> Result<Option<String>, String> {
        if let Some((_, value)) = extra.iter().find(|(key, _)| *key == name) {
            return Ok(Some((*value).to_string()));
        }
        let none = || Ok(Some(String::new()));
        match name {
            "sitename" => Ok(Some(self.wp.strip_all_tags(&self.site.name, true))),
            "sitedesc" => Ok(Some(self.wp.strip_all_tags(&self.site.description, false))),
            "page" => none(),
            "title" => match self.page {
                Page::Singular(post) => Ok(Some(post.title.clone())),
                _ => none(),
            },
            "excerpt" => match self.page {
                Page::Singular(post) => self.excerpt(post).map(Some),
                _ => none(),
            },
            "term" => match self.page {
                Page::Term(term) => Ok(Some(term.name.clone())),
                _ => none(),
            },
            "term_description" => match self.page {
                Page::Term(term) => Ok(Some(term.description.clone())),
                _ => none(),
            },
            "search_query" => match self.page {
                Page::Search { query, .. } => Ok(Some(query.clone())),
                _ => none(),
            },
            other => Err(format!("the variable %{other}% is not ported")),
        }
    }

    /// `%excerpt%` of a post.
    fn excerpt(&self, post: &Post) -> Result<String, String> {
        if post.protected {
            return Ok(String::new());
        }
        match post.excerpt.as_str() {
            "" | "0" => text::excerpt_of(&post.content, self.wp),
            excerpt => Ok(self.wp.strip_all_tags(excerpt, false)),
        }
    }

    fn replace(&self, template: &str, extra: &[(&str, &str)]) -> Result<String, String> {
        // `Paper::get_from_options()` reads the SEO variables as the plain ones.
        let template = template
            .replace("%seo_title%", "%title%")
            .replace("%seo_description%", "%excerpt%");
        self.replace_raw(&template, extra)
    }

    fn replace_raw(&self, template: &str, extra: &[(&str, &str)]) -> Result<String, String> {
        let sep = sep_of(self.settings);
        text::replace(template, &sep, |name| self.variable(name, extra), self.wp)
    }

    fn raw_title(&self) -> Result<String, String> {
        match self.page {
            Page::Home => self.replace(&self.settings.homepage_title, &[]),
            Page::Singular(post) => {
                if !post.meta.title.is_empty() {
                    let title = self.replace(&post.meta.title, &[])?;
                    if !title.is_empty() {
                        return Ok(title);
                    }
                }
                let archetype = self
                    .archetype()
                    .map(|a| a.title.as_str())
                    .unwrap_or_default();
                self.replace(archetype, &[])
            }
            Page::Term(_) => self.replace(
                self.archetype()
                    .map(|a| a.title.as_str())
                    .unwrap_or_default(),
                &[],
            ),
            Page::Search { .. } => self.replace(&self.settings.search_title, &[]),
            Page::NotFound => self.replace(&self.settings.not_found_title, &[]),
        }
    }

    /// `Paper::get_title()`.
    fn title(&self) -> Result<String, String> {
        let raw = self.raw_title()?;
        if raw.is_empty() {
            return Ok(raw);
        }
        if raw.contains('\\') {
            return Err(String::from("a title with a backslash is not ported"));
        }
        let title = sdk::esc_html(&self.wp.strip_all_tags(&text::spaces(&raw), true));
        match text::has_smilie(&title) {
            true => Err(String::from("a title with a smilie is not ported")),
            false => Ok(title),
        }
    }

    fn raw_description(&self) -> Result<String, String> {
        match self.page {
            Page::Home => {
                let template = match self.settings.homepage_description.as_str() {
                    "" => self.site.description.as_str(),
                    template => template,
                };
                self.replace(template, &[])
            }
            Page::Singular(post) => {
                if !post.meta.description.is_empty() {
                    let description = self.replace(&post.meta.description, &[])?;
                    if !description.is_empty() {
                        return Ok(description);
                    }
                }
                if !matches!(post.excerpt.as_str(), "" | "0") && !post.protected {
                    return Ok(post.excerpt.clone());
                }
                let template = self
                    .archetype()
                    .map(|a| a.description.as_str())
                    .unwrap_or_default();
                Ok(text::truncate(&self.replace(template, &[])?, 160, self.wp))
            }
            Page::Term(_) => {
                let template = self
                    .archetype()
                    .map(|a| a.description.as_str())
                    .unwrap_or_default();
                self.replace(template, &[])
            }
            Page::Search { .. } | Page::NotFound => Ok(String::new()),
        }
    }

    /// `Paper::get_description()`.
    fn description(&self) -> Result<String, String> {
        let raw = self.raw_description()?;
        let raw = trim(&raw);
        if raw.is_empty() {
            return Ok(String::new());
        }
        if raw.contains('\\') {
            return Err(String::from("a description with a backslash is not ported"));
        }
        Ok(sdk::esc_attr(&self.wp.strip_all_tags(raw, true)))
    }

    /// `Paper::get_robots()`.
    fn robots(&self) -> Result<Robots, String> {
        let custom_robots = self.archetype().is_some_and(|a| a.custom_robots);
        let mut robots = match self.page {
            Page::Home => Robots::new(),
            Page::Search { .. } if self.settings.noindex_search => {
                vec![("index".into(), "noindex".into())]
            }
            Page::Search { .. } => Robots::new(),
            Page::NotFound => vec![("index".into(), "noindex".into())],
            Page::Singular(post) => {
                let robots = combine(&post.meta.robots, false);
                if robots.is_empty() && custom_robots {
                    return Err(String::from("custom robots of a post type are not ported"));
                }
                robots
            }
            Page::Term(term) => {
                let archetype = self
                    .archetype()
                    .map(|a| a.robots.clone())
                    .unwrap_or_default();
                let mut robots = if custom_robots {
                    combine(&archetype, true)
                } else {
                    Robots::new()
                };
                if term.count == 0 && self.settings.noindex_empty && !term.children {
                    put(&mut robots, "index", "noindex");
                }
                robots
            }
        };
        if robots.is_empty() {
            robots = vec![
                ("index".into(), "index".into()),
                ("follow".into(), "follow".into()),
            ];
        } else {
            robots.retain(|(k, _)| {
                ["index", "follow", "noarchive", "noimageindex", "nosnippet"].contains(&k.as_str())
            });
            for key in ["index", "follow"] {
                if !robots.iter().any(|(k, _)| k == key) {
                    front(&mut robots, key, key);
                }
            }
        }
        if !self.site.public {
            put(&mut robots, "index", "noindex");
            put(&mut robots, "follow", "nofollow");
        }
        let value = |key: &str| {
            robots
                .iter()
                .find(|(k, _)| k == key)
                .map(|(_, v)| v.clone())
        };
        if value("index").as_deref() == Some("noindex")
            || value("nosnippet").as_deref() == Some("nosnippet")
        {
            return Ok(robots);
        }
        // Home, search and 404 answer an empty advanced list, which adds nothing.
        if !matches!(self.page, Page::Home | Page::Search { .. } | Page::NotFound) {
            if custom_robots {
                return Err(String::from("advanced robots of a type are not ported"));
            }
            for (key, value) in [
                ("max-snippet", "-1"),
                ("max-video-preview", "-1"),
                ("max-image-preview", "large"),
            ] {
                put(&mut robots, key, &format!("{key}:{value}"));
            }
        }
        Ok(robots)
    }

    /// `Paper::get_canonical()`: `None` for what PHP leaves `false`.
    fn canonical(&self) -> Result<Option<String>, String> {
        let canonical = match self.page {
            Page::Home => Some(self.site.canonical.clone()),
            Page::Singular(post) if !post.meta.canonical.is_empty() => {
                Some(post.meta.canonical.clone())
            }
            Page::Singular(post) => Some(post.link.clone()),
            Page::Term(term) => Some(term.link.clone()),
            Page::Search { query, link } => Some(if is_paged_phrase(query) {
                String::new()
            } else {
                link.clone()
            }),
            Page::NotFound => None,
        };
        if let Some(url) = &canonical {
            safe_url(url)?;
            if url.starts_with('/') {
                return Err(String::from("a relative canonical URL is not ported"));
            }
        }
        Ok(canonical)
    }
}

/// `preg_match( '|^page/\d+$|', $search_query )`.
fn is_paged_phrase(query: &str) -> bool {
    query
        .strip_prefix("page/")
        .is_some_and(|n| !n.is_empty() && n.bytes().all(|b| b.is_ascii_digit()))
}

/// `Replacer`'s separator: `htmlentities()` of the setting.
fn sep_of(settings: &Settings) -> String {
    settings.separator.clone()
}

/// One `<meta>` of the Open Graph or Twitter set, as `OpenGraph::tag()` prints it.
fn tag(attribute: &str, property: &str, content: &str) -> Result<String, String> {
    if content.is_empty() || content == "0" {
        return Ok(String::new());
    }
    let value = match is_url(content) {
        true => {
            safe_url(content)?;
            content.to_string()
        }
        false if content.contains("://") => {
            return Err(String::from("an odd URL in a tag is not ported"));
        }
        false => sdk::esc_attr(content),
    };
    Ok(fixed(attribute, property, &value))
}

/// A `<meta>` whose content is plain ASCII that needs no checking or escaping.
fn fixed(attribute: &str, property: &str, content: &str) -> String {
    format!("<meta {attribute}=\"{property}\" content=\"{content}\" />\n")
}

/// The number of the author id in a W3C date's order: whether `modified` is later.
fn later(modified: &str, date: &str) -> Result<bool, String> {
    let zone = |d: &str| d.get(19..).map(String::from);
    if modified.len() != 25 || zone(modified) != zone(date) {
        return Err(String::from("dates in several offsets are not ported"));
    }
    Ok(modified > date)
}

/// Rank Math's head of `page`.
pub fn head(
    site: &Site,
    page: &Page,
    paged: u64,
    pages: u64,
    settings: &Settings,
    wp: &dyn Wp,
) -> Result<Head, String> {
    if paged > 1 || (pages > 1 && !matches!(page, Page::Singular(_))) {
        return Err(String::from("a paged archive is not ported"));
    }
    if settings.company {
        return Err(String::from("a company as the publisher is not ported"));
    }
    if site.locale != "en_US" {
        return Err(format!("the locale {} is not ported", site.locale));
    }
    if let Page::Singular(post) = page {
        if post.content.contains("<!--nextpage-->") {
            return Err(String::from("a post with pages is not ported"));
        }
        if post.content.to_ascii_lowercase().contains("<img") {
            return Err(String::from("a post with images is not ported"));
        }
    }
    let paper = Paper {
        site,
        page,
        settings,
        wp,
    };
    let title = paper.title()?;
    let description = paper.description()?;
    let robots = paper.robots()?;
    let canonical = paper.canonical()?;
    let mut block = String::from(
        "\n<!-- Search Engine Optimization by Rank Math - https://rankmath.com/ -->\n",
    );
    if !description.is_empty() {
        block.push_str(&format!(
            "<meta name=\"description\" content=\"{description}\"/>\n"
        ));
    }
    let printed: Vec<&str> = robots.iter().map(|(_, v)| v.as_str()).collect();
    block.push_str(&format!(
        "<meta name=\"robots\" content=\"{}\"/>\n",
        sdk::esc_attr(&printed.join(", "))
    ));
    let noindex = robots.iter().any(|(k, v)| k == "index" && v == "noindex");
    if let (Some(url), false) = (&canonical, noindex)
        && !url.is_empty()
    {
        block.push_str(&format!("<link rel=\"canonical\" href=\"{url}\" />\n"));
    }
    let facebook = social_title(&paper, &title)?;
    let social_description = social_description(&paper, &description)?;
    block.push_str(&facebook_tags(
        &paper,
        &facebook,
        &social_description,
        canonical.as_deref(),
    )?);
    block.push_str(&twitter_tags(&paper, &facebook, &social_description)?);
    block.push_str(&slack_tags(&paper)?);
    let graph = graph(&paper, &title, &description, canonical.as_deref())?;
    block.push_str(&format!(
        "<script type=\"application/ld+json\" class=\"rank-math-schema\">{}</script>\n",
        encode(&graph)
    ));
    block.push_str("<!-- /Rank Math WordPress SEO plugin -->\n\n");
    Ok(Head { title, block })
}

/// `OpenGraph::get_title()`: the network's own title, else the page's.
fn social_title(paper: &Paper, title: &str) -> Result<String, String> {
    if let Page::Singular(post) = paper.page {
        let meta = &post.meta.facebook_title;
        if !meta.is_empty() {
            let replaced = paper.replace(meta, &[])?;
            if !replaced.is_empty() && replaced != "0" {
                return Ok(replaced);
            }
        }
    }
    Ok(title.to_string())
}

/// `OpenGraph::get_description()`.
fn social_description(paper: &Paper, description: &str) -> Result<String, String> {
    if let Page::Singular(post) = paper.page {
        let meta = &post.meta.facebook_description;
        if !meta.is_empty() {
            let replaced = paper.replace(meta, &[])?;
            if !replaced.is_empty() && replaced != "0" {
                return Ok(replaced);
            }
        }
    }
    if description.is_empty() {
        let own = match paper.page {
            Page::Singular(post) => !post.content.is_empty() || !post.excerpt.is_empty(),
            Page::Term(term) => !term.description.is_empty(),
            _ => false,
        };
        if own {
            return Err(String::from(
                "the excerpt of a page with no description is not ported",
            ));
        }
    }
    Ok(description.to_string())
}

fn facebook_tags(
    paper: &Paper,
    title: &str,
    description: &str,
    canonical: Option<&str>,
) -> Result<String, String> {
    let kind = match paper.page {
        Page::Home => "website",
        _ => "article",
    };
    let mut out = String::new();
    out.push_str(&fixed("property", "og:locale", "en_US"));
    out.push_str(&fixed("property", "og:type", kind));
    out.push_str(&tag("property", "og:title", trim(title))?);
    out.push_str(&tag("property", "og:description", trim(description))?);
    out.push_str(&tag("property", "og:url", canonical.unwrap_or_default())?);
    let name = match paper.settings.website_name.as_str() {
        "" => paper.site.name.as_str(),
        name => name,
    };
    out.push_str(&tag("property", "og:site_name", name)?);
    if let Page::Singular(post) = paper.page {
        out.push_str(&tag("property", "article:author", &post.author.facebook)?);
        for name in &post.tags {
            out.push_str(&tag("property", "article:tag", name)?);
        }
        if let Some(section) = post.categories.first() {
            out.push_str(&tag("property", "article:section", section)?);
        }
        let updated = later(&post.modified, &post.date)?;
        if updated {
            out.push_str(&tag("property", "og:updated_time", &post.modified)?);
        }
        out.push_str(&tag("property", "article:published_time", &post.date)?);
        if updated {
            // The same content passed as `og:updated_time` above.
            let modified = tag("property", "article:modified_time", &post.modified);
            out.push_str(&modified.unwrap_or_default());
        }
    }
    Ok(out)
}

/// The modified time the schema uses: not before the published one.
fn modified_of(post: &Post) -> String {
    match later(&post.modified, &post.date) {
        Ok(false) | Err(_) => post.date.clone(),
        Ok(true) => post.modified.clone(),
    }
}

fn twitter_tags(paper: &Paper, title: &str, description: &str) -> Result<String, String> {
    let card = match paper.settings.twitter_card.as_str() {
        card @ ("summary" | "summary_large_image" | "app" | "player") => card,
        _ => "summary",
    };
    if matches!(card, "app" | "player") {
        return Err(String::from("a Twitter card of this type is not ported"));
    }
    let mut out = String::new();
    out.push_str(&fixed("name", "twitter:card", card));
    // Open Graph's tags of the same content were checked before these.
    out.push_str(&tag("name", "twitter:title", trim(title)).unwrap_or_default());
    let described = tag("name", "twitter:description", trim(description));
    out.push_str(&described.unwrap_or_default());
    if let Page::Singular(post) = paper.page
        && let Some(handle) = twitter_handle(post.author.twitter.trim_start_matches('@').trim())
    {
        out.push_str(&fixed("name", "twitter:creator", &format!("@{handle}")));
    }
    Ok(out)
}

/// `get_twitter_id()`: the last 25 characters or fewer of a handle.
fn twitter_handle(id: &str) -> Option<String> {
    let word = |c: char| c.is_ascii_alphanumeric() || c == '_';
    let tail: Vec<char> = id.chars().rev().take_while(|c| word(*c)).collect();
    let tail: String = tail.into_iter().rev().collect();
    let tail: String = tail
        .chars()
        .skip(tail.chars().count().saturating_sub(25))
        .collect();
    (!tail.is_empty()).then_some(tail)
}

fn slack_tags(paper: &Paper) -> Result<String, String> {
    let mut data: Vec<(String, String)> = Vec::new();
    match paper.page {
        Page::Singular(post) if post.page => {
            if paper.settings.page.slack && !post.protected {
                data.push((
                    "Time to read".into(),
                    text::time_to_read(&post.content, paper.wp),
                ));
            }
        }
        Page::Singular(post) => {
            if paper.settings.post.slack {
                data.push(("Written by".into(), post.author.name.clone()));
                if !post.protected {
                    data.push((
                        "Time to read".into(),
                        text::time_to_read(&post.content, paper.wp),
                    ));
                }
            }
        }
        Page::Term(term) if paper.archetype().is_some_and(|a| a.slack) => {
            data.push(("Posts".into(), term.count.to_string()));
        }
        _ => {}
    }
    let mut out = String::new();
    let mut count = 0;
    for (label, value) in data {
        if value.is_empty() || value == "0" {
            continue;
        }
        count += 1;
        out.push_str(&fixed("name", &format!("twitter:label{count}"), &label));
        out.push_str(&tag("name", &format!("twitter:data{count}"), &value)?);
    }
    Ok(out)
}

fn graph(
    paper: &Paper,
    title: &str,
    description: &str,
    canonical: Option<&str>,
) -> Result<Json, String> {
    let site = paper.site;
    let language = site.language.as_str();
    let person_id = format!("{}#person", site.url);
    let singular = matches!(paper.page, Page::Singular(_));
    let organization = match paper.settings.organization_name.as_str() {
        "" => site.name.as_str(),
        name => name,
    };
    let website_name = match paper.settings.website_name.as_str() {
        "" => organization,
        name => name,
    };
    let publisher_type = match singular {
        true => Json::List(vec!["Person".into(), "Organization".into()]),
        false => "Person".into(),
    };
    let mut graph = vec![Json::Map(vec![
        ("@type", publisher_type),
        ("@id", person_id.clone().into()),
        ("name", organization.into()),
    ])];
    let mut website = vec![
        ("@type", "WebSite".into()),
        ("@id", format!("{}#website", site.url).into()),
        ("url", site.home.clone().into()),
        ("name", website_name.into()),
        ("publisher", id(person_id.clone())),
        ("inLanguage", language.into()),
    ];
    if matches!(paper.page, Page::Home) {
        website.push((
            "potentialAction",
            Json::Map(vec![
                ("@type", "SearchAction".into()),
                (
                    "target",
                    format!("{}?s={{search_term_string}}", site.url).into(),
                ),
                ("query-input", "required name=search_term_string".into()),
            ]),
        ));
    }
    graph.push(Json::Map(website));
    let page_url = canonical.unwrap_or_default().to_string();
    let page_type = match paper.page {
        Page::Search { .. } => "SearchResultsPage",
        Page::Home | Page::Term(_) => "CollectionPage",
        _ => "WebPage",
    };
    let mut webpage = vec![
        ("@type", page_type.into()),
        ("@id", format!("{page_url}#webpage").into()),
        ("url", page_url.clone().into()),
        ("name", title.into()),
    ];
    if let Page::Singular(post) = paper.page {
        webpage.push(("datePublished", post.date.clone().into()));
        webpage.push(("dateModified", modified_of(post).into()));
    }
    if matches!(paper.page, Page::Home) {
        webpage.push(("about", id(person_id.clone())));
    }
    webpage.push(("isPartOf", id(format!("{}#website", site.url))));
    webpage.push(("inLanguage", language.into()));
    graph.push(Json::Map(webpage));
    if let Page::Singular(post) = paper.page
        && !post.protected
    {
        graph.push(profile(post, language));
        graph.push(article(
            paper,
            post,
            title,
            description,
            &page_url,
            &person_id,
        )?);
    }
    Ok(Json::Map(vec![
        ("@context", "https://schema.org".into()),
        ("@graph", Json::List(graph)),
    ]))
}

fn profile(post: &Post, language: &str) -> Json {
    let author = &post.author;
    let mut same_as: Vec<String> = vec![author.site.clone(), author.facebook.clone()];
    if !author.twitter.is_empty() {
        same_as.push(format!("https://twitter.com/{}", author.twitter));
    }
    same_as.extend(author.extra.split(' ').map(String::from));
    same_as.retain(|url| !matches!(url.as_str(), "" | "0"));
    let mut entries = vec![
        ("@type", "Person".into()),
        ("@id", author.url.clone().into()),
        ("name", author.name.clone().into()),
        ("url", author.url.clone().into()),
        (
            "image",
            Json::Map(vec![
                ("@type", "ImageObject".into()),
                ("@id", author.avatar.clone().into()),
                ("url", author.avatar.clone().into()),
                ("caption", author.name.clone().into()),
                ("inLanguage", language.into()),
            ]),
        ),
    ];
    if !same_as.is_empty() {
        entries.push((
            "sameAs",
            Json::List(same_as.into_iter().map(Json::from).collect()),
        ));
    }
    Json::Map(entries)
}

fn article(
    paper: &Paper,
    post: &Post,
    title: &str,
    description: &str,
    page_url: &str,
    person_id: &str,
) -> Result<Json, String> {
    let kind = match post.page {
        true => "Article",
        false => "BlogPosting",
    };
    let headline = {
        // Only the given variable is in the template, which cannot fail.
        let replaced = paper
            .replace_raw("%seo_title%", &[("seo_title", title)])
            .unwrap_or_default();
        text::truncate(
            if replaced.is_empty() {
                title
            } else {
                &replaced
            },
            110,
            paper.wp,
        )
    };
    let schema_description = {
        let replaced = paper
            .replace_raw("%seo_description%", &[("seo_description", description)])
            .unwrap_or_default();
        match replaced.is_empty() {
            false => replaced,
            true => match post.meta.description.is_empty() {
                true => paper.excerpt(post)?,
                false => post.meta.description.clone(),
            },
        }
    };
    let mut entries = vec![
        ("@type", kind.into()),
        ("headline", headline.clone().into()),
        ("datePublished", post.date.clone().into()),
        ("dateModified", modified_of(post).into()),
    ];
    if !post.page && !post.categories.is_empty() {
        entries.push(("articleSection", post.categories.join(", ").into()));
    }
    entries.push((
        "author",
        Json::Map(vec![
            ("@id", post.author.url.clone().into()),
            ("name", post.author.name.clone().into()),
        ]),
    ));
    entries.push(("publisher", id(person_id)));
    if !schema_description.is_empty() {
        entries.push(("description", schema_description.into()));
    }
    entries.push(("name", headline.into()));
    entries.push(("@id", format!("{page_url}#richSnippet").into()));
    entries.push(("isPartOf", id(format!("{page_url}#webpage"))));
    entries.push(("inLanguage", paper.site.language.clone().into()));
    entries.push(("mainEntityOfPage", id(format!("{page_url}#webpage"))));
    Ok(Json::Map(entries))
}

#[cfg(test)]
mod tests;
