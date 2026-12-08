// SPDX-License-Identifier: AGPL-3.0-or-later

//! All in One SEO's front end head with its default settings, as a visitor
//! gets it: the document title (`pre_get_document_title`) and the block
//! `Head::output()` prints on `wp_head` at priority 1, from what WordPress
//! answers for the page. The settings are the plugin's defaults, which
//! `live` checks the site still has.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::cell::RefCell;

use crate::schema::{self, w3c};
use crate::text::{self, collapse, decode, decode_all, fill, specialchars, trim, trim_words};
use hyscribe_sdk::format::esc_attr;

/// The WordPress functions the head calls that the host answers.
pub trait Wp {
    /// `wp_strip_all_tags( $text, $remove_breaks )`.
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String;
    /// `strip_shortcodes( $text )`.
    fn strip_shortcodes(&self, text: &str) -> String;
}

/// The site: `home_url( '/' )` and the options `blogname` and
/// `blogdescription`, as stored.
#[derive(Clone, Debug, Default)]
pub struct Site {
    /// `home_url( '/' )`.
    pub url: String,
    /// `get_bloginfo( 'name' )`.
    pub name: String,
    /// `get_bloginfo( 'description' )`.
    pub description: String,
}

/// A user, as an author or an author archive's.
#[derive(Clone, Debug, Default)]
pub struct Author {
    /// `display_name`.
    pub name: String,
    /// `get_author_posts_url()`.
    pub archive: String,
    /// The `description` user meta.
    pub bio: String,
    /// `get_avatar_url( $id, array( 'size' => 96 ) )`.
    pub avatar: String,
    /// `user_registered`.
    pub registered: String,
}

/// A label and the link it points to.
#[derive(Clone, Debug, Default)]
pub struct Link {
    /// What is shown.
    pub label: String,
    /// Where it leads.
    pub link: String,
}

/// A published post or page of a type the default install has.
#[derive(Clone, Debug, Default)]
pub struct Post {
    /// Whether it is a page rather than a post.
    pub page: bool,
    /// `get_the_title()`.
    pub title: String,
    /// `get_permalink()`.
    pub permalink: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_content`.
    pub content: String,
    /// `post_date` and `post_date_gmt`.
    pub date: (String, String),
    /// `post_modified` and `post_modified_gmt`.
    pub modified: (String, String),
    /// The approved comments.
    pub comments: u64,
    /// The names of its terms of every taxonomy.
    pub terms: Vec<String>,
    /// Its first category, which its breadcrumb shows.
    pub category: Option<Link>,
    /// Its author.
    pub author: Author,
}

/// The page the main query is for.
#[derive(Clone, Debug)]
pub enum Page {
    /// The home page listing the latest posts, with the first of them.
    Home(Option<alloc::boxed::Box<Post>>),
    /// A single post or page.
    Single(alloc::boxed::Box<Post>),
    /// A category or tag archive: its name and `get_term_link()`.
    Term(Link),
    /// An author archive.
    Author(Author),
    /// A search: the phrase and `get_search_link()`.
    Search(Link),
    /// A 404.
    NotFound,
}

/// The URLs of the request, from `url`.
#[derive(Clone, Debug, Default)]
pub struct Urls {
    /// `getUrl()`.
    pub request: String,
    /// `canonicalUrl()`, none where the plugin prints no canonical link.
    pub canonical: String,
}

/// What the plugin prints and answers on a page.
#[derive(Clone, Debug)]
pub struct Head {
    /// `pre_get_document_title`'s answer, none where core's stands.
    pub title: Option<String>,
    /// The text `wp_head` prints.
    pub block: String,
}

const VERSION: &str = "5.0.6.1";
const SEPARATOR: &str = "-";
const TITLE: &str = "#post_title #separator_sa #site_title";
const SITE_NAME: &str = "#site_title #separator_sa #tagline";
const SEARCH_ROBOTS: &str =
    "noindex, max-snippet:-1, max-image-preview:large, max-video-preview:-1";

/// The values a page's text is built from, checked to hold no smart tag.
pub(crate) struct Texts<'a> {
    pub(crate) site: &'a Site,
    pub(crate) wp: &'a dyn Wp,
    pub(crate) name: String,
    pub(crate) tagline: String,
    /// The first text the port cannot reproduce, which ends the head.
    pub(crate) failed: RefCell<Option<String>>,
}

impl Texts<'_> {
    /// `answer`, or `fallback` once the text is one the port cannot reproduce.
    pub(crate) fn keep<T>(&self, answer: Result<T, String>, fallback: T) -> T {
        answer.unwrap_or_else(|failed| {
            self.failed.borrow_mut().get_or_insert(failed);
            fallback
        })
    }

    /// `sanitize()` of text whose tags are replaced.
    fn sanitize(&self, value: &str) -> String {
        let value = self.keep(decode_all(value), String::new());
        let value = value.replace("<3", "&lt;3");
        let value = self
            .wp
            .strip_all_tags(&self.wp.strip_shortcodes(&value), false);
        collapse(&self.keep(decode(&value), String::new()))
    }

    /// `prepare()` of a template, its tags given in `tags`.
    fn prepare(&self, template: &str, tags: &[(&str, &str)]) -> String {
        let mut all = alloc::vec![
            ("site_title", self.name.as_str()),
            ("separator_sa", SEPARATOR),
            ("tagline", self.tagline.as_str()),
        ];
        all.extend_from_slice(tags);
        self.sanitize(&fill(template, &all))
    }

    /// `getDescriptionFromContent()` of a post without a password, images or shortcodes.
    fn of_content(&self, post: &Post) -> String {
        let content = post.content.replace("]]>", "]]&gt;");
        let stripped = trim(
            &self
                .wp
                .strip_all_tags(&self.wp.strip_shortcodes(&content), false),
        )
        .to_string();
        trim_words(&stripped, 55)
    }

    /// The meta description of a post, `getPostDescription()`.
    fn post_description(&self, post: &Post) -> String {
        let template = if post.page {
            "#post_content"
        } else {
            "#post_excerpt"
        };
        let content = self.of_content(post);
        let value = match (post.page, post.excerpt.is_empty()) {
            (false, false) => post.excerpt.as_str(),
            _ => content.as_str(),
        };
        let tag = if post.page {
            "post_content"
        } else {
            "post_excerpt"
        };
        let mut description = self.sanitize(&fill(template, &[(tag, value)]));
        if description.is_empty() {
            let excerpt = self.sanitize(&post.excerpt);
            description = match excerpt.is_empty() && !post.content.is_empty() {
                true => self.sanitize(&content),
                false => excerpt,
            };
        }
        match description.is_empty() {
            true => description,
            false => self.sanitize(&description),
        }
    }

    fn post_title(&self, post: &Post) -> String {
        let title = self.prepare(TITLE, &[("post_title", &post.title)]);
        match title.is_empty() {
            true => self.keep(
                decode(&format!("{} - {}", post.title, self.site.name)),
                String::new(),
            ),
            false => title,
        }
    }

    /// `$value` printed in an attribute.
    fn attr(&self, value: &str) -> String {
        esc_attr(&self.keep(specialchars(value), String::new()))
    }
}

/// Whether text holds a `#` and a letter or underscore after it, which could be a smart tag.
fn tagged(texts: &[&str]) -> bool {
    let start = |at: usize, text: &str| {
        text.get(at + 1..)
            .and_then(|rest| rest.chars().next())
            .is_some_and(|c| c.is_ascii_alphabetic() || c == '_')
    };
    texts
        .iter()
        .any(|text| text.match_indices('#').any(|(at, _)| start(at, text)))
}

/// The robots directives of a page.
fn robots(page: &Page) -> &'static str {
    match page {
        Page::Search(_) => SEARCH_ROBOTS,
        Page::NotFound => "noindex",
        _ => "max-image-preview:large",
    }
}

/// The head of `page`.
pub fn head(site: &Site, page: &Page, urls: &Urls, wp: &dyn Wp) -> Result<Head, String> {
    let name = decode(&site.name)?;
    let tagline = decode(&site.description)?;
    let texts = Texts {
        site,
        wp,
        name,
        tagline,
        failed: RefCell::default(),
    };
    let mut dynamic: Vec<&str> =
        alloc::vec![&texts.name, &texts.tagline, &urls.request, &urls.canonical];
    let fixed = |text: &str| match texts.sanitize(text).as_str() {
        "" => texts.name.clone(),
        other => String::from(other),
    };
    let (title, description) = match page {
        Page::Home(_) => (
            fixed(&fill(
                "#site_title #separator_sa #tagline",
                &[
                    ("site_title", &texts.name),
                    ("separator_sa", SEPARATOR),
                    ("tagline", &texts.tagline),
                ],
            )),
            match texts.prepare("#tagline", &[]).as_str() {
                "" => texts.tagline.clone(),
                other => String::from(other),
            },
        ),
        Page::Single(post) => {
            dynamic.extend([
                post.title.as_str(),
                post.excerpt.as_str(),
                post.content.as_str(),
            ]);
            (texts.post_title(post), texts.post_description(post))
        }
        Page::Term(term) => {
            dynamic.push(&term.label);
            let title = texts.prepare(
                "#taxonomy_title #separator_sa #site_title",
                &[("taxonomy_title", &term.label)],
            );
            (title, String::new())
        }
        Page::Author(author) => {
            dynamic.extend([author.name.as_str(), author.bio.as_str()]);
            let title = texts.prepare(
                "#author_name #separator_sa #site_title",
                &[("author_name", &author.name)],
            );
            let bio = texts.prepare("#author_bio", &[("author_bio", &author.bio)]);
            (title, bio)
        }
        Page::Search(search) => {
            dynamic.push(&search.label);
            let title = texts.prepare(
                "#search_term #separator_sa #site_title",
                &[("search_term", &search.label)],
            );
            (title, String::new())
        }
        Page::NotFound => (String::new(), String::new()),
    };
    if tagged(&dynamic) {
        return Err(String::from("text with a # is not ported"));
    }
    let mut block = format!("\n\t\t<!-- All in One SEO {VERSION} - aioseo.com -->\n");
    if !description.is_empty() {
        block += &format!(
            "\t<meta name=\"description\" content=\"{}\" />\n",
            texts.attr(&description)
        );
    }
    block += &format!("\t<meta name=\"robots\" content=\"{}\" />\n", robots(page));
    if let Page::Single(post) = page
        && !post.page
        && !post.author.name.is_empty()
    {
        block += &format!(
            "\t<meta name=\"author\" content=\"{}\"/>\n",
            esc_attr(&post.author.name)
        );
    }
    if !urls.canonical.is_empty() {
        block += &format!(
            "\t<link rel=\"canonical\" href=\"{}\" />\n",
            texts.keep(text::url(&urls.canonical).map(String::from), String::new())
        );
    }
    block +=
        &format!("\t\t<meta name=\"generator\" content=\"All in One SEO (AIOSEO) {VERSION}\" />\n");
    block += &social(&texts, page, urls, &title, &description);
    block += &schema::script(&texts, page, urls, &title, &description);
    block += "\t\t<!-- All in One SEO -->\n\n";
    let title = (!title.is_empty()).then(|| texts.keep(specialchars(&title), String::new()));
    match texts.failed.into_inner() {
        Some(failed) => Err(failed),
        None => Ok(Head { title, block }),
    }
}

/// The Open Graph and Twitter tags of the pages that have them.
fn social(texts: &Texts, page: &Page, urls: &Urls, title: &str, description: &str) -> String {
    let (kind, card, post) = match page {
        Page::Home(_) => ("website", "summary", None),
        Page::Single(post) => ("article", "summary_large_image", Some(post)),
        _ => return String::new(),
    };
    let special = |value: &str| texts.keep(specialchars(value), String::new());
    let site_name = fill(
        SITE_NAME,
        &[
            ("site_title", &texts.name),
            ("separator_sa", SEPARATOR),
            ("tagline", &texts.tagline),
        ],
    );
    let site_name = texts.keep(decode(&site_name), String::new());
    let site_name = match site_name.is_empty() {
        true => texts.name.clone(),
        false => site_name,
    };
    let site_name = texts.wp.strip_all_tags(&site_name, false);
    let mut property: Vec<(&str, String)> = alloc::vec![
        ("og:locale", String::from("en_US")),
        ("og:site_name", special(&site_name)),
        ("og:type", String::from(kind)),
        ("og:title", special(title)),
        ("og:description", special(description)),
        (
            "og:url",
            texts.keep(text::url(&urls.canonical).map(String::from), String::new())
        ),
    ];
    if let Some(post) = post {
        let times = [
            ("article:published_time", &post.date.1),
            ("article:modified_time", &post.modified.1),
        ];
        for (key, date) in times {
            property.push((key, texts.keep(w3c(date), String::new())));
        }
    }
    let mut out = String::new();
    for (key, value) in property.iter().filter(|(_, value)| !is_empty(value)) {
        out += &format!(
            "\t\t<meta property=\"{key}\" content=\"{}\" />\n",
            esc_attr(value)
        );
    }
    let name = [
        ("twitter:card", String::from(card)),
        ("twitter:title", special(title)),
        ("twitter:description", special(description)),
    ];
    for (key, value) in name.iter().filter(|(_, value)| !is_empty(value)) {
        out += &format!(
            "\t\t<meta name=\"{key}\" content=\"{}\" />\n",
            esc_attr(value)
        );
    }
    out
}

/// PHP's `empty()` of a string, which `array_filter()` drops.
fn is_empty(value: &str) -> bool {
    value.is_empty() || value == "0"
}

#[cfg(test)]
pub(crate) mod tests;
