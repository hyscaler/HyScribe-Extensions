// SPDX-License-Identifier: AGPL-3.0-or-later

//! The JSON-LD graph All in One SEO prints, for the pages `head` serves:
//! the nodes of its default graphs, cleaned and sorted as its
//! `Helpers::getOutput()` does.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::head::{Author, Link, Page, Post, Texts, Urls};
use crate::json::{Json, id};
use crate::text::iso8601;

/// `inLanguage`: `en_US`'s BCP 47 code.
const LANGUAGE: &str = "en-US";

/// A node with its keys in the order the plugin writes them.
fn node(entries: Vec<(&'static str, Json)>) -> Json {
    Json::Map(entries)
}

fn text(value: &str) -> Json {
    Json::from(value)
}

/// A date in the site's time zone, which is UTC, as `DATE_W3C`.
pub(crate) fn w3c(date: &str) -> Result<String, String> {
    iso8601(date).ok_or_else(|| format!("the date {date} is not ported"))
}

fn date(texts: &Texts, value: &str) -> Json {
    Json::Str(texts.keep(w3c(value), String::new()))
}

/// `BreadcrumbList`: the trail as the plugin's `Frontend` builds it.
fn breadcrumbs(cu: &str, crumbs: &[Link]) -> Json {
    let total = crumbs.len();
    let mut items = Vec::new();
    for (at, crumb) in crumbs.iter().enumerate() {
        if crumb.link.is_empty() {
            continue;
        }
        let position = at + 1;
        let mut item = alloc::vec![
            ("@type", text("ListItem")),
            ("@id", Json::Str(format!("{}#listItem", crumb.link))),
            ("position", Json::Int(position as u64)),
            ("name", text(&crumb.label)),
        ];
        if position != total {
            item.push(("item", text(&crumb.link)));
        }
        let neighbour = |other: Option<&Link>| {
            other.filter(|other| !other.label.is_empty()).map(|other| {
                node(alloc::vec![
                    ("@type", text("ListItem")),
                    ("@id", Json::Str(format!("{}#listItem", other.link))),
                    ("name", text(&other.label)),
                ])
            })
        };
        if let Some(next) = neighbour(crumbs.get(position)) {
            item.push(("nextItem", next));
        }
        if let Some(previous) = position
            .checked_sub(2)
            .and_then(|at| neighbour(crumbs.get(at)))
        {
            item.push(("previousItem", previous));
        }
        items.push(node(item));
    }
    node(alloc::vec![
        ("@type", text("BreadcrumbList")),
        ("@id", Json::Str(format!("{cu}#breadcrumblist"))),
        ("itemListElement", Json::List(items)),
    ])
}

/// The trail of a page: the home page, then its own crumbs.
fn trail(texts: &Texts, page: &Page) -> Vec<Link> {
    let home = Link {
        label: String::from("Home"),
        link: texts.site.url.clone(),
    };
    let post = |post: &Post| {
        let mut crumbs = Vec::new();
        crumbs.extend(post.category.clone());
        crumbs.push(Link {
            label: post.title.clone(),
            link: post.permalink.clone(),
        });
        crumbs
    };
    let mut crumbs = alloc::vec![home];
    match page {
        Page::Home(first) => crumbs.extend(first.iter().flat_map(|first| post(first))),
        Page::Single(single) => crumbs.extend(post(single)),
        Page::Term(term) => crumbs.push(term.clone()),
        Page::Author(author) => {
            crumbs.push(Link {
                label: author.name.clone(),
                link: author.archive.clone(),
            });
        }
        // The crumb's `#breadcrumb_search_string`, resolved since 5.0.7.
        Page::Search(search) => crumbs.push(Link {
            label: format!("Search Results for '{}'", search.label),
            link: search.link.clone(),
        }),
        Page::NotFound => {
            crumbs.push(Link {
                label: String::from("404 - Page Not Found"),
                link: String::new(),
            });
        }
    }
    crumbs
}

fn person(cu: &str, author: &Author, profile: bool) -> Json {
    let mut entries = alloc::vec![
        ("@type", text("Person")),
        ("@id", Json::Str(format!("{}#author", author.archive))),
        ("url", text(&author.archive)),
        ("name", text(&author.name)),
        (
            "image",
            node(alloc::vec![
                ("@type", text("ImageObject")),
                ("@id", Json::Str(format!("{cu}#authorImage"))),
                ("url", text(&author.avatar)),
                ("width", Json::Int(96)),
                ("height", Json::Int(96)),
                ("caption", text(&author.name)),
            ]),
        ),
    ];
    if profile {
        entries.push(("mainEntityOfPage", id(format!("{cu}#profilepage"))));
    }
    node(entries)
}

/// The `WebPage` node of a type, with what the plugin adds for a post and the home page.
fn web_page(
    kind: &'static str,
    texts: &Texts,
    page: &Page,
    urls: &Urls,
    title: &str,
    description: &str,
) -> Json {
    let (cu, home) = (&urls.request, &texts.site.url);
    let mut entries = alloc::vec![
        ("@type", text(kind)),
        ("@id", Json::Str(format!("{cu}#{}", kind.to_lowercase()))),
        ("url", text(cu)),
        ("name", text(title)),
        ("description", text(description)),
        ("inLanguage", text(LANGUAGE)),
        ("isPartOf", id(format!("{home}#website"))),
        ("breadcrumb", id(format!("{cu}#breadcrumblist"))),
    ];
    match page {
        Page::Single(post) => {
            if !post.page {
                let author = format!("{}#author", post.author.archive);
                entries.push(("author", id(author.clone())));
                entries.push(("creator", id(author)));
            }
            entries.push(("datePublished", date(texts, &post.date.0)));
            entries.push(("dateModified", date(texts, &post.modified.0)));
        }
        Page::Home(_) => entries.push(("about", id(format!("{home}#organization")))),
        Page::Author(author) => {
            entries.push(("dateCreated", date(texts, &author.registered)));
            entries.push(("mainEntity", id(format!("{}#author", author.archive))));
        }
        _ => {}
    }
    node(entries)
}

fn blog_posting(texts: &Texts, post: &Post, urls: &Urls, title: &str) -> Json {
    let (cu, home) = (&urls.request, &texts.site.url);
    node(alloc::vec![
        ("@type", text("BlogPosting")),
        ("@id", Json::Str(format!("{cu}#blogposting"))),
        ("name", text(title)),
        ("headline", text(&post.title)),
        ("author", id(format!("{}#author", post.author.archive))),
        ("publisher", id(format!("{home}#organization"))),
        ("datePublished", date(texts, &post.date.0)),
        ("dateModified", date(texts, &post.modified.0)),
        ("inLanguage", text(LANGUAGE)),
        ("commentCount", Json::Int(post.comments)),
        ("mainEntityOfPage", id(format!("{cu}#webpage"))),
        ("isPartOf", id(format!("{cu}#webpage"))),
        ("articleSection", Json::Str(post.terms.join(", "))),
    ])
}

/// The `<script>` the plugin prints, with the graph encoded.
pub(crate) fn script(
    texts: &Texts,
    page: &Page,
    urls: &Urls,
    title: &str,
    description: &str,
) -> String {
    let (cu, home) = (&urls.request, &texts.site.url);
    let organization = node(alloc::vec![
        ("@type", text("Organization")),
        ("@id", Json::Str(format!("{home}#organization"))),
        ("name", Json::Str(texts.name.clone())),
        ("description", Json::Str(texts.tagline.clone())),
        ("url", text(home)),
    ]);
    let website = node(alloc::vec![
        ("@type", text("WebSite")),
        ("@id", Json::Str(format!("{home}#website"))),
        ("url", text(home)),
        ("name", Json::Str(texts.name.clone())),
        ("description", Json::Str(texts.tagline.clone())),
        ("inLanguage", text(LANGUAGE)),
        ("publisher", id(format!("{home}#organization"))),
    ]);
    let crumbs = trail(texts, page);
    let of = |kind: &'static str, description: &str| {
        (kind, web_page(kind, texts, page, urls, title, description))
    };
    let mut graph = alloc::vec![
        ("BreadcrumbList", breadcrumbs(cu, &crumbs)),
        ("Organization", organization),
        ("WebSite", website),
    ];
    match page {
        Page::Home(_) | Page::Term(_) => graph.push(of("CollectionPage", description)),
        Page::Single(post) => {
            if !post.page {
                graph.push(("BlogPosting", blog_posting(texts, post, urls, title)));
                graph.push(("Person", person(cu, &post.author, false)));
            }
            graph.push(of("WebPage", description));
        }
        Page::Author(author) => {
            let description = match description.is_empty() {
                true => author.bio.as_str(),
                false => description,
            };
            graph.push(("Person", person(cu, author, true)));
            graph.push(of("ProfilePage", description));
        }
        Page::Search(_) => graph.push(of("SearchResultsPage", description)),
        Page::NotFound => graph.push(of("WebPage", description)),
    }
    let mut strip = |value: &str| {
        let plain = texts.wp.strip_all_tags(value, false);
        String::from(crate::text::trim(&plain)).replace("&#35;", "#")
    };
    let mut cleaned: Vec<(&str, Json)> = graph
        .into_iter()
        .filter_map(|(kind, item)| item.clean(&mut strip).map(|item| (kind, item)))
        .collect();
    cleaned.sort_by_key(|(kind, _)| *kind);
    let cleaned: Vec<Json> = cleaned.into_iter().map(|(_, item)| item).collect();
    let all = node(alloc::vec![
        ("@context", text("https://schema.org")),
        ("@graph", Json::List(cleaned)),
    ]);
    format!(
        "\t\t<script type=\"application/ld+json\" class=\"aioseo-schema\">\n\t\t\t{}\n\t\t</script>\n",
        all.encode()
    )
}
