// SPDX-License-Identifier: AGPL-3.0-or-later

//! The head against the pages PHP printed, state by state, and its paths
//! the goldens do not reach.

use std::collections::BTreeMap;

use super::*;
use crate::url;

/// What the host answers for the two calls: `wp_strip_all_tags()` over
/// tags that close, and shortcodes left alone.
pub(crate) struct TestWp;

impl Wp for TestWp {
    fn strip_all_tags(&self, text: &str, _: bool) -> String {
        let mut out = String::new();
        let mut inside = false;
        for c in text.chars() {
            match (inside, c) {
                (false, '<') => inside = true,
                (true, '>') => inside = false,
                (false, c) => out.push(c),
                (true, _) => {}
            }
        }
        trim(&out).to_string()
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        text.to_string()
    }
}

/// A field as the recording scripts escape it, unescaped.
pub(crate) fn unescape(field: &str) -> String {
    let mut out = String::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        match c {
            '\\' => match chars.next().unwrap() {
                't' => out.push('\t'),
                'n' => out.push('\n'),
                'r' => out.push('\r'),
                other => out.push(other),
            },
            c => out.push(c),
        }
    }
    out
}

/// `state` -> `key` -> value of the context golden.
pub(crate) fn contexts() -> BTreeMap<String, BTreeMap<String, String>> {
    let mut all: BTreeMap<String, BTreeMap<String, String>> = BTreeMap::new();
    for line in include_str!("../../tests/golden/context.tsv").lines() {
        let mut fields = line.splitn(3, '\t');
        let (state, key, value) = (
            fields.next().unwrap(),
            fields.next().unwrap(),
            fields.next().unwrap(),
        );
        all.entry(state.to_string())
            .or_default()
            .insert(key.to_string(), unescape(value));
    }
    all
}

pub(crate) fn author(c: &BTreeMap<String, String>) -> Author {
    Author {
        name: c["user.1.display_name"].clone(),
        archive: c["user.1.archive"].clone(),
        bio: c["user.1.description"].clone(),
        avatar: c["user.1.avatar96"].clone(),
        registered: c["user.1.registered"].clone(),
    }
}

pub(crate) fn post(c: &BTreeMap<String, String>, id: u32) -> Post {
    let field = |name: &str| c[&format!("post.{id}.{name}")].clone();
    let names: Vec<String> = ["category", "post_tag", "post_format"]
        .iter()
        .flat_map(|taxonomy| {
            field(taxonomy)
                .split(',')
                .filter(|n| !n.is_empty())
                .map(String::from)
                .collect::<Vec<_>>()
        })
        .collect();
    Post {
        page: field("type") == "page",
        title: field("shown_title"),
        permalink: field("permalink"),
        excerpt: field("excerpt"),
        content: field("content"),
        date: (field("date"), field("date_gmt")),
        modified: (field("modified"), field("modified_gmt")),
        comments: field("comment_count").parse().unwrap(),
        terms: names,
        category: (!field("category").is_empty()).then(|| Link {
            label: c["term.1.name"].clone(),
            link: c["term.1.link"].clone(),
        }),
        author: author(c),
    }
}

pub(crate) fn site(c: &BTreeMap<String, String>) -> Site {
    Site {
        url: c["site.url"].clone(),
        name: c["site.name"].clone(),
        description: c["site.description"].clone(),
    }
}

/// The page and URLs of a golden path in a state.
pub(crate) fn page(c: &BTreeMap<String, String>, path: &str, structure: &str) -> (Page, Urls) {
    let home = c["site.url"].trim_end_matches('/').to_string();
    let request = url::request(&home, path, structure).unwrap();
    let term = |key: &str| Link {
        label: c[&format!("term.{key}.name")].clone(),
        link: c[&format!("term.{key}.link")].clone(),
    };
    let (page, canonical) = match path.trim_end_matches('/') {
        "" => (Page::Home(Some(Box::new(post(c, 1)))), request.clone()),
        "/?p=1" | "/hello-world" => (
            Page::Single(Box::new(post(c, 1))),
            c["post.1.permalink"].clone(),
        ),
        "/?page_id=2" | "/sample-page" => (
            Page::Single(Box::new(post(c, 2))),
            c["post.2.permalink"].clone(),
        ),
        "/?cat=1" | "/category/uncategorized" => (Page::Term(term("1")), c["term.1.link"].clone()),
        "/?tag=news" | "/tag/news" => (Page::Term(term("news")), c["term.news.link"].clone()),
        "/?author=1" | "/author/admin" => (Page::Author(author(c)), request.clone()),
        search if search.starts_with("/?s=") => {
            let phrase = search.trim_start_matches("/?s=");
            let link = c["search.hello.link"].replace("hello", phrase);
            (
                Page::Search(Link {
                    label: phrase.to_string(),
                    link,
                }),
                String::new(),
            )
        }
        _ => (Page::NotFound, String::new()),
    };
    let home_page = matches!(page, Page::Home(_));
    let canonical = if canonical.is_empty() {
        canonical
    } else {
        url::canonical(&canonical, structure, home_page)
    };
    (page, Urls { request, canonical })
}

#[test]
fn the_heads_are_php_s_in_every_state() {
    let contexts = contexts();
    let mut checked = 0;
    for line in include_str!("../../tests/golden/head.tsv").lines() {
        let fields: Vec<String> = line.split('\t').map(unescape).collect();
        let (state, path, block) = (&fields[0], &fields[1], &fields[5]);
        let c = &contexts[state];
        let structure = if state == "pretty" {
            "/%postname%/"
        } else {
            ""
        };
        let (page, urls) = page(c, path, structure);
        let head =
            head(&site(c), &page, &urls, &TestWp).unwrap_or_else(|e| panic!("{state} {path}: {e}"));
        assert_eq!(&head.block, block, "{state} {path}");
        match head.title {
            Some(title) => assert_eq!(
                format!("<title>{title}</title>"),
                fields[4],
                "{state} {path}"
            ),
            None => assert!(matches!(page, Page::NotFound), "{state} {path}"),
        }
        checked += 1;
    }
    assert_eq!(checked, 27);
}

/// A change to what the head of the first post's page reads.
type Change = fn(&mut Site, &mut Post, &mut Urls);

/// The head of the first post's page with `edit` applied to what it reads.
fn edited(edit: impl Fn(&mut Site, &mut Post, &mut Urls)) -> Result<Head, String> {
    let all = contexts();
    let c = &all["default"];
    let (mut site, mut post) = (site(c), post(c, 1));
    let (_, mut urls) = page(c, "/?p=1", "");
    edit(&mut site, &mut post, &mut urls);
    head(&site, &Page::Single(Box::new(post)), &urls, &TestWp)
}

#[test]
fn text_the_port_cannot_reproduce_is_an_error() {
    let cases: [(&str, Change); 12] = [
        ("name entity", |s, _, _| s.name = "A &euro; B".into()),
        ("tagline entity", |s, _, _| {
            s.description = "A &euro; B".into()
        }),
        ("name tag", |s, _, _| s.name = "A #site_title".into()),
        ("title entity", |_, p, _| p.title = "A &euro; B".into()),
        ("empty title entity", |s, p, _| {
            p.title = "<b></b>".into();
            s.name = "x &amp;copy; y".into();
        }),
        ("excerpt entity", |_, p, _| p.excerpt = "&euro;".into()),
        ("content entity", |_, p, _| {
            p.content = "<p>&euro;</p>".into()
        }),
        ("canonical", |_, _, u| {
            u.canonical = "http://x.test/a b".into()
        }),
        ("published date", |_, p, _| p.date.0 = "bad".into()),
        ("social date", |_, p, _| p.date.1 = "bad".into()),
        ("modified date", |_, p, _| p.modified.0 = "bad".into()),
        ("entity left in the description", |_, p, _| {
            p.excerpt = "a &amp;amp; b &amp;x;".into()
        }),
    ];
    for (case, edit) in cases {
        assert!(edited(edit).is_err(), "{case}");
    }
}

#[test]
fn a_page_without_content_takes_its_excerpt() {
    let head = edited(|_, post, _| {
        post.page = true;
        post.content = String::new();
        post.excerpt = "Written by hand.".into();
    })
    .unwrap();
    assert!(head.block.contains("content=\"Written by hand.\""));
}

#[test]
fn an_author_without_a_biography_has_no_description() {
    let all = contexts();
    let c = &all["default"];
    let (page, urls) = page(c, "/?author=1", "");
    let Page::Author(mut author) = page else {
        panic!()
    };
    author.bio = String::new();
    let head = head(&site(c), &Page::Author(author), &urls, &TestWp).unwrap();
    assert!(!head.block.contains("name=\"description\""));
}

#[test]
fn an_author_with_a_biography_describes_the_page_with_it() {
    let all = contexts();
    let c = &all["default"];
    let (page, urls) = page(c, "/?author=1", "");
    let Page::Author(mut author) = page else {
        panic!()
    };
    author.bio = "Writes things.".into();
    let head = head(&site(c), &Page::Author(author), &urls, &TestWp).unwrap();
    assert!(head.block.contains("\"description\":\"Writes things.\""));
}

#[test]
fn an_excerpt_that_reads_as_empty_leaves_the_description_to_the_content() {
    let head = edited(|_, post, _| {
        post.excerpt = "<b></b>".into();
        post.content = "Hello world".into();
    })
    .unwrap();
    assert!(head.block.contains("content=\"Hello world\""));
    let page = edited(|_, post, _| {
        post.page = true;
        post.content = "<b></b>".into();
        post.excerpt = "Written by hand.".into();
    })
    .unwrap();
    assert!(page.block.contains("content=\"Written by hand.\""));
}
