// SPDX-License-Identifier: AGPL-3.0-or-later

//! The goldens of `reference/golden.sh`: each page's head and each sitemap
//! as PHP wrote it, built from what WordPress answered in the same run.

use std::collections::BTreeMap;

use crate::head::{Author, Head, Page, Post, PostMeta, Site, Term, head};
use crate::json::{Parsed, parse};
use crate::settings::Settings;
use crate::sitemap::{Listed, PostRow, TermRow, index, posts, terms};
use crate::text::{self, Wp};

pub(crate) const HEADS: &str = include_str!("../tests/golden/heads.tsv");
const FACTS: &str = include_str!("../tests/golden/facts.tsv");
pub(crate) const OPTIONS: &str = include_str!("../tests/golden/options.tsv");

/// `wp_strip_all_tags()` over `strip_tags()` for tags that close.
pub(crate) struct TestWp;

fn strip_tags(text: &str) -> String {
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
    out
}

fn without_blocks(text: &str) -> String {
    let lower = text.to_ascii_lowercase();
    for name in ["script", "style"] {
        let close = format!("</{name}>");
        let Some(open) = lower.find(&format!("<{name}")) else {
            continue;
        };
        let Some(end) = lower.get(open..).and_then(|rest| rest.find(&close)) else {
            continue;
        };
        return without_blocks(&format!(
            "{}{}",
            text.get(..open).unwrap(),
            text.get(open + end + close.len()..).unwrap()
        ));
    }
    text.to_string()
}

impl Wp for TestWp {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        let mut text = strip_tags(&without_blocks(text));
        if remove_breaks {
            text = text
                .split([' ', '\t', '\n', '\r'])
                .filter(|s| !s.is_empty())
                .collect::<Vec<_>>()
                .join(" ");
        }
        text::trim(&text).to_string()
    }
}

/// A field as the recording scripts escape it, unescaped.
pub(crate) fn unescape(field: &str) -> String {
    let mut out = String::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next().unwrap() {
            't' => out.push('\t'),
            'n' => out.push('\n'),
            'r' => out.push('\r'),
            other => out.push(other),
        }
    }
    out
}

/// The facts of one page: key to value.
pub(crate) type Facts = BTreeMap<String, String>;

pub(crate) fn facts(state: &str, path: &str) -> Facts {
    FACTS
        .lines()
        .filter_map(|line| {
            let f: Vec<&str> = line.splitn(4, '\t').collect();
            (f[0] == state && f[1] == path).then(|| (f[2].to_string(), unescape(f[3])))
        })
        .collect()
}

pub(crate) fn site(f: &Facts) -> Site {
    Site {
        url: f["site.url"].clone(),
        home: f["site.home"].clone(),
        canonical: f["site.canonical"].clone(),
        name: f["site.name"].clone(),
        description: f["site.description"].clone(),
        language: f["site.language"].clone(),
        locale: f["site.locale"].clone(),
        public: f["site.public"] == "1",
    }
}

fn list(value: &str) -> Vec<String> {
    match value.is_empty() {
        true => Vec::new(),
        false => value.split('\u{1f}').map(String::from).collect(),
    }
}

fn robots(value: &str) -> Vec<String> {
    match parse(value) {
        Some(Parsed::List(items)) => items
            .iter()
            .filter_map(|i| i.text().map(String::from))
            .collect(),
        _ => Vec::new(),
    }
}

fn post(f: &Facts) -> Post {
    let meta = |k: &str| f[&format!("meta.{k}")].clone();
    Post {
        page: f["post.type"] == "page",
        title: f["post.title"].clone(),
        link: f["post.link"].clone(),
        excerpt: f["post.excerpt"].clone(),
        content: f["post.content"].clone(),
        date: f["post.date"].clone(),
        modified: f["post.modified"].clone(),
        protected: f["post.protected"] == "1",
        author: Author {
            name: f["author.name"].clone(),
            url: f["author.url"].clone(),
            site: f["author.site"].clone(),
            avatar: f["author.avatar"].clone(),
            facebook: f["author.facebook"].clone(),
            twitter: f["author.twitter"].clone(),
            extra: f["author.extra"].clone(),
        },
        categories: list(&f["cats"]),
        tags: list(&f["tags"]),
        meta: PostMeta {
            title: meta("title"),
            description: meta("description"),
            facebook_title: meta("facebook_title"),
            facebook_description: meta("facebook_description"),
            canonical: meta("canonical_url"),
            robots: robots(&meta("robots")),
        },
    }
}

pub(crate) fn page(f: &Facts) -> Page {
    match f["type"].as_str() {
        "singular" => Page::Singular(Box::new(post(f))),
        "term" => Page::Term(Term {
            name: f["term.name"].clone(),
            taxonomy: f["term.taxonomy"].clone(),
            description: f["term.description"].clone(),
            link: f["term.link"].clone(),
            count: f["term.count"].parse().unwrap(),
            children: f["term.children"] == "1",
        }),
        "search" => Page::Search {
            query: f["search.query"].clone(),
            link: f["search.link"].clone(),
        },
        "404" => Page::NotFound,
        _ => Page::Home,
    }
}

fn option(name: &str) -> Parsed {
    let line = OPTIONS.lines().find(|l| l.starts_with(name)).unwrap();
    parse(line.split_once('\t').unwrap().1).unwrap()
}

pub(crate) fn settings() -> Settings {
    Settings::parse(
        &option("rank-math-options-titles"),
        &option("rank-math-options-general"),
    )
    .unwrap()
}

/// The head of a recorded page.
pub(crate) fn run(state: &str, path: &str) -> Result<Head, String> {
    let f = facts(state, path);
    let paged: u64 = f["paged"].parse().unwrap();
    head(
        &site(&f),
        &page(&f),
        paged.max(1),
        f["count"].parse::<u64>().unwrap().div_ceil(10).max(1),
        &settings(),
        &TestWp,
    )
}

#[test]
fn heads_match_php() {
    let mut report = String::new();
    for line in HEADS.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let (state, path) = (f[0], f[1]);
        match run(state, path) {
            Err(why) => report.push_str(&format!("{state} {path}: {why}\n")),
            Ok(got) => {
                let title = format!("<title>{}</title>", got.title);
                let block = got.block.trim_matches('\n').to_string();
                if title != f[3] || block != unescape(f[4]).trim_matches('\n') {
                    report.push_str(&format!(
                        "{state} {path}: DIFFERS\n{title}\n{f3}\n{block}\n{want}\n",
                        f3 = f[3],
                        want = unescape(f[4]).trim_matches('\n')
                    ));
                }
            }
        }
    }
    assert_eq!(
        report,
        "plain /?page_id=2: content other than plain paragraphs is not ported
plain /?paged=2: a paged archive is not ported
content /: a paged archive is not ported
content /?p=106: the excerpt of a page with no description is not ported
pretty /: a paged archive is not ported
pretty /sample-page/: content other than plain paragraphs is not ported
"
    );
}

const SITEMAPS: &str = include_str!("../tests/golden/sitemaps.tsv");
const ROWS: &str = include_str!("../tests/golden/sitemap-rows.tsv");

/// The recorded rows of one kind, without their state and kind columns.
fn rows(kind: &str) -> Vec<Vec<String>> {
    ROWS.lines()
        .map(|l| l.split('\t').map(unescape).collect::<Vec<_>>())
        .filter(|f| f[1] == kind)
        .map(|f| f[2..].to_vec())
        .collect()
}

fn post_rows(kind: &str) -> Vec<PostRow> {
    rows("post")
        .into_iter()
        .filter(|f| f[0] == kind)
        .map(|f| PostRow {
            loc: f[1].clone(),
            date_gmt: f[2].clone(),
            modified_gmt: f[3].clone(),
            canonical: f[4].clone(),
        })
        .collect()
}

fn single(kind: &str, name: &str) -> String {
    let f = rows(kind).into_iter().find(|f| f[0] == name).unwrap();
    f[1].clone()
}

#[test]
fn sitemaps_match_php() {
    let sheet = "//127.0.0.1:18081/main-sitemap.xsl";
    let home = &rows("home")[0][0];
    let want = |path: &str| {
        let line = SITEMAPS
            .lines()
            .find(|l| l.split('\t').nth(1) == Some(path))
            .unwrap();
        unescape(line.split('\t').nth(6).unwrap())
    };
    let listed: Vec<Listed> = [("post", "count"), ("page", "count")]
        .iter()
        .map(|(name, kind)| Listed {
            name: name.to_string(),
            total: rows(kind).iter().find(|f| f[0] == *name).unwrap()[1]
                .parse()
                .unwrap(),
            modified: single("last", name),
        })
        .chain([Listed {
            name: "category".into(),
            total: rows("termcount")[0][1].parse().unwrap(),
            modified: rows("termlast")[0][1].clone(),
        }])
        .collect();
    let base = home.clone();
    assert_eq!(
        index(sheet, &base, &listed, 200).unwrap().unwrap(),
        want("/sitemap_index.xml")
    );
    for name in ["post", "page"] {
        let got = posts(sheet, home, &single("last", name), &post_rows(name), 200)
            .unwrap()
            .unwrap();
        assert_eq!(got, want(&format!("/{name}-sitemap.xml")));
    }
    let terms_rows: Vec<TermRow> = rows("term")
        .into_iter()
        .map(|f| TermRow {
            loc: f[1].clone(),
            modified: f[2].clone(),
            canonical: f[3].clone(),
        })
        .collect();
    assert_eq!(
        terms(sheet, &terms_rows, 200).unwrap().unwrap(),
        want("/category-sitemap.xml")
    );
}
