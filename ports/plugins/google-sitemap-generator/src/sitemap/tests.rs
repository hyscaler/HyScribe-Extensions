// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemaps built from the rows PHP read (`reference/rows.php`) and
//! compared with the sitemaps PHP served (`reference/golden.sh`).

use std::cell::Cell;
use std::collections::BTreeMap;

use super::*;
use crate::json::parse;
use crate::route::{parse_options, required};

const ROWS: [&str; 2] = [
    include_str!("../../tests/golden/rows.tsv"),
    include_str!("../../tests/golden/rows-ttd.tsv"),
];
const SITEMAPS: [&str; 2] = [
    include_str!("../../tests/golden/sitemaps.tsv"),
    include_str!("../../tests/golden/sitemaps-ttd.tsv"),
];

/// The day the goldens were recorded, 2026-12-04.
const NOW: i64 = 1_796_400_000;

pub(crate) fn unescape(field: &str) -> String {
    let mut out = String::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next() {
            Some('t') => out.push('\t'),
            Some('n') => out.push('\n'),
            Some('r') => out.push('\r'),
            Some(other) => out.push(other),
            None => {}
        }
    }
    out
}

type Kinds = BTreeMap<String, Vec<Vec<String>>>;

fn rows_of(state: &str) -> Kinds {
    let mut rows: Kinds = BTreeMap::new();
    for line in ROWS.iter().flat_map(|rows| rows.lines()) {
        let fields: Vec<String> = line.split('\t').map(unescape).collect();
        if fields[1] == state {
            rows.entry(fields[0].clone())
                .or_default()
                .push(fields[2..].to_vec());
        }
    }
    rows
}

struct Golden {
    rows: Kinds,
}

impl Golden {
    fn kind(&self, kind: &str) -> &[Vec<String>] {
        self.rows.get(kind).map_or(&[], Vec::as_slice)
    }

    fn site(&self) -> &Vec<String> {
        &self.kind("site")[0]
    }

    fn terms_of(&self, taxonomy: &str) -> Vec<&Vec<String>> {
        self.kind("term")
            .iter()
            .filter(|t| t[0] == taxonomy)
            .collect()
    }
}

impl Source for Golden {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.to_string())
    }

    fn esc_url_raw(&self, url: &str) -> Result<String, Error> {
        Ok(url.to_string())
    }

    fn blog_lastmod(&self) -> Result<i64, Error> {
        Ok(mysql_timestamp(&self.site()[8]))
    }

    fn front(&self, _: u64) -> Result<Option<Front>, Error> {
        let site = self.site();
        Ok(Some(Front {
            modified_gmt: site[5].clone(),
            date_gmt: site[6].clone(),
        }))
    }

    fn comment_total(&self) -> Result<u64, Error> {
        Ok(self
            .kind("count")
            .first()
            .map_or(0, |c| c[3].parse().unwrap()))
    }

    fn type_summary(&self, post_type: &str, _: bool) -> Result<(u64, String), Error> {
        let row = self.kind("count").iter().find(|c| c[0] == post_type);
        Ok(row.map_or((0, String::new()), |r| {
            (r[1].parse().unwrap(), r[2].clone())
        }))
    }

    fn posts(&self, post_type: &str, offset: u64, limit: u64) -> Result<Vec<PostRow>, Error> {
        let page = (offset / limit + 1).to_string();
        Ok(self
            .kind("post")
            .iter()
            .filter(|p| p[0] == post_type && p[1] == page)
            .map(|p| PostRow {
                id: p[2].parse().unwrap(),
                permalink: Some(p[3].clone()).filter(|l| !l.is_empty()),
                modified_gmt: p[4].clone(),
                date_gmt: p[5].clone(),
                comment_count: p[6].parse().unwrap(),
            })
            .collect())
    }

    fn authors(&self, _: &[String]) -> Result<Vec<AuthorRow>, Error> {
        Ok(self
            .kind("author")
            .iter()
            .map(|a| AuthorRow {
                last_post: a[2].clone(),
                url: a[3].clone(),
            })
            .collect())
    }

    fn terms(
        &self,
        taxonomy: &str,
        offset: u64,
        limit: Option<u64>,
    ) -> Result<Vec<TermRow>, Error> {
        let all = self.terms_of(taxonomy);
        let limit = limit.map_or(all.len(), |l| l as usize);
        Ok(all
            .iter()
            .skip(offset as usize)
            .take(limit)
            .map(|t| TermRow {
                id: t[1].parse().unwrap(),
                taxonomy: taxonomy.to_string(),
            })
            .collect())
    }

    fn term_link(&self, id: u64, taxonomy: &str) -> Result<Option<String>, Error> {
        let found = self
            .terms_of(taxonomy)
            .into_iter()
            .find(|t| t[1] == id.to_string());
        Ok(found.map(|t| t[2].clone()).filter(|l| !l.is_empty()))
    }

    fn term_newest(&self, id: u64) -> Result<String, Error> {
        let found = self.kind("term").iter().find(|t| t[1] == id.to_string());
        Ok(found.map(|t| t[3].clone()).unwrap_or_default())
    }

    fn archives(&self) -> Result<Vec<Archive>, Error> {
        Ok(self
            .kind("arch")
            .iter()
            .map(|a| Archive {
                year: a[0].clone(),
                month: a[1].clone(),
                last_mod: a[2].clone(),
                link: a[3].clone(),
            })
            .collect())
    }

    fn custom_archives(&self) -> Result<Vec<(String, String)>, Error> {
        Ok(self
            .kind("archcpt")
            .iter()
            .map(|a| (a[1].clone(), a[2].clone()))
            .collect())
    }

    fn taxonomy_exists(&self, name: &str) -> bool {
        matches!(name, "category" | "post_tag" | "post_format")
    }
}

/// The file's `index.php?xml_sitemap=` value the rewrite rules give a path.
fn queried(path: &str) -> String {
    let html = path.contains(".html");
    let zip = path.ends_with(".gz");
    format!(
        "params={}{}",
        if html { ";html=true" } else { "" },
        if zip { ";zip=true" } else { "" }
    )
}

/// Builds each recorded request of a state that PHP answered with a sitemap.
fn check(state: &str, goldens: &str) -> usize {
    let golden = Golden {
        rows: rows_of(state),
    };
    let stored = golden.kind("opt")[0][0].clone();
    let stored = if stored == "-" { None } else { parse(&stored) };
    let settings = Settings::load(stored.as_ref()).unwrap();
    let site = golden.site().clone();
    let home = site[0].clone();
    let per_page: u64 = site[7].parse().unwrap();
    let style = format!("{home}/wp-content/plugins/google-sitemap-generator/sitemap.xsl");
    let front_id: u64 = site[4].parse().unwrap();
    let mut checked = 0;
    for line in goldens.lines() {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        let (path, status, body) = (&f[1], &f[2], &f[6]);
        if f[0] != state || status != "200" || !body.starts_with("<?xml") {
            continue;
        }
        let (asked, var) = match path.strip_prefix("/?xml_sitemap=") {
            Some(var) => (None, var.to_string()),
            None => (
                required(path, &settings.name, |t| golden.taxonomy_exists(t)),
                queried(path),
            ),
        };
        let options = parse_options(asked.as_deref().unwrap_or(&var));
        let context = Context {
            settings: &settings,
            source: &golden,
            home: &home,
            pretty: site[1] == "1",
            per_page,
            now: NOW,
            generated: "%now%",
            default_style: &style,
            front_id,
            options: &options,
        };
        assert_eq!(context.render().unwrap(), *body, "{state} {path}");
        assert_eq!(f[4] == "index, follow", options.html_true, "{path}");
        checked += 1;
    }
    checked
}

#[test]
fn the_default_install_with_plain_permalinks() {
    assert_eq!(check("plain", SITEMAPS[0]), 11);
}

#[test]
fn content_with_pretty_permalinks() {
    assert_eq!(check("pretty", SITEMAPS[0]), 15);
}

#[test]
fn every_sitemap_on() {
    assert_eq!(check("all", SITEMAPS[0]), 9);
}

#[test]
fn a_site_of_its_own_settings() {
    assert_eq!(check("custom", SITEMAPS[0]), 4);
}

#[test]
fn two_entries_to_a_page() {
    assert_eq!(check("paged", SITEMAPS[0]), 7);
}

#[test]
fn the_theme_test_data() {
    assert_eq!(check("ttd", SITEMAPS[1]), 8);
}

#[test]
fn the_stylesheet_address_follows_the_host() {
    let dir = "http://example.org/wp-content/plugins/google-sitemap-generator/";
    assert_eq!(xsl_url(dir, "http://example.org", "example.org"), dir);
    let www = "http://www.example.org/wp-content/plugins/google-sitemap-generator/";
    assert_eq!(xsl_url(dir, "http://example.org", "www.example.org"), www);
    assert_eq!(xsl_url(www, "http://example.org", "www.example.org"), www);
    assert_eq!(xsl_url(www, "http://www.example.org", "example.org"), dir);
    let secure = "https://example.org/x/";
    assert_eq!(
        xsl_url(secure, "https://example.org", "www.example.org"),
        "https://www.example.org/x/"
    );
}

/// A small site that can fail at its nth read.
#[derive(Default)]
struct Plain {
    left: Cell<Option<u32>>,
    posts: Vec<PostRow>,
    terms: Vec<TermRow>,
    unlinked: bool,
    front: Option<Front>,
    archives: Vec<Archive>,
    custom: Vec<(String, String)>,
    comments: u64,
    summary: Option<u64>,
}

impl Plain {
    fn tick(&self) -> Result<(), Error> {
        match self.left.get() {
            Some(0) => Err(Error::Unported("read".into())),
            Some(n) => {
                self.left.set(Some(n - 1));
                Ok(())
            }
            None => Ok(()),
        }
    }
}

impl Source for Plain {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        self.tick().map(|()| url.to_string())
    }

    fn esc_url_raw(&self, url: &str) -> Result<String, Error> {
        self.tick().map(|()| url.to_string())
    }

    fn blog_lastmod(&self) -> Result<i64, Error> {
        self.tick().map(|()| NOW)
    }

    fn front(&self, _: u64) -> Result<Option<Front>, Error> {
        self.tick().map(|()| self.front.clone())
    }

    fn comment_total(&self) -> Result<u64, Error> {
        self.tick().map(|()| self.comments)
    }

    fn type_summary(&self, _: &str, _: bool) -> Result<(u64, String), Error> {
        self.tick().map(|()| {
            let count = self.summary.unwrap_or(self.posts.len() as u64);
            (count, "2023-11-14 22:13:20".into())
        })
    }

    fn posts(&self, _: &str, _: u64, _: u64) -> Result<Vec<PostRow>, Error> {
        self.tick().map(|()| self.posts.clone())
    }

    fn authors(&self, _: &[String]) -> Result<Vec<AuthorRow>, Error> {
        self.tick().map(|()| {
            vec![AuthorRow {
                last_post: "2023-11-14 22:13:20".into(),
                url: "http://h/author/a/".into(),
            }]
        })
    }

    fn terms(&self, _: &str, offset: u64, limit: Option<u64>) -> Result<Vec<TermRow>, Error> {
        self.tick().map(|()| {
            let all = self.terms.iter().skip(offset as usize);
            all.take(limit.map_or(usize::MAX, |l| l as usize))
                .cloned()
                .collect()
        })
    }

    fn term_link(&self, id: u64, _: &str) -> Result<Option<String>, Error> {
        self.tick()
            .map(|()| (!self.unlinked).then(|| format!("http://h/term/{id}/")))
    }

    fn term_newest(&self, _: u64) -> Result<String, Error> {
        self.tick().map(|()| "2023-11-14 22:13:20".into())
    }

    fn archives(&self) -> Result<Vec<Archive>, Error> {
        self.tick().map(|()| self.archives.clone())
    }

    fn custom_archives(&self) -> Result<Vec<(String, String)>, Error> {
        self.tick().map(|()| self.custom.clone())
    }

    fn taxonomy_exists(&self, _: &str) -> bool {
        true
    }
}

fn row(id: u64, link: Option<&str>, comments: u64) -> PostRow {
    PostRow {
        id,
        permalink: link.map(String::from),
        modified_gmt: "2023-11-14 22:13:20".into(),
        date_gmt: "2023-11-14 22:13:20".into(),
        comment_count: comments,
    }
}

fn term(id: u64, taxonomy: &str) -> TermRow {
    TermRow {
        id,
        taxonomy: taxonomy.into(),
    }
}

/// What a request for `var` builds over `source` with the settings in `json`.
fn build(
    source: &Plain,
    json: &str,
    var: &str,
    per_page: u64,
    front_id: u64,
) -> Result<String, Error> {
    let settings = Settings::load(parse(json).as_ref()).unwrap();
    let options = parse_options(var);
    Context {
        settings: &settings,
        source,
        home: "http://h",
        pretty: true,
        per_page,
        now: NOW,
        generated: "g",
        default_style: "http://h/s.xsl",
        front_id,
        options: &options,
    }
    .render()
}

fn site() -> Plain {
    Plain {
        posts: vec![
            row(1, Some("http://h/a/"), 2),
            row(2, Some("http://h/b/"), 0),
        ],
        terms: vec![
            term(1, "category"),
            term(2, "category"),
            term(3, "category"),
        ],
        front: Some(Front {
            modified_gmt: "2023-11-14 22:13:20".into(),
            date_gmt: String::new(),
        }),
        archives: vec![Archive {
            year: "2023".into(),
            month: "11".into(),
            last_mod: "2023-11-14 22:13:20".into(),
            link: "http://h/?m=202311".into(),
        }],
        custom: vec![("http://h/books/".into(), "2023-11-14 22:13:20".into())],
        comments: 4,
        ..Plain::default()
    }
}

const EVERY: &str = r#"{"sm_in_cats":true,"sm_in_auth":true,"sm_in_arch":true,"sm_in_customtypes":["book"],"sm_b_style_default":false,"sm_b_style":"s.xsl"}"#;

#[test]
fn a_read_that_fails_stops_the_sitemap() {
    for var in [
        "params=",
        "params=misc",
        "params=pt-post-p1-2023-11",
        "params=tax-category-1",
        "params=authors",
        "params=archives",
    ] {
        let mut reads = 0;
        while reads < 100 {
            let source = site();
            source.left.set(Some(reads));
            if build(&source, EVERY, var, 1, 7).is_ok() {
                break;
            }
            reads += 1;
        }
        assert!(reads > 0 && reads < 100, "{var}");
    }
}

#[test]
fn a_sitemap_the_port_does_not_build_is_refused() {
    for var in [
        "params=pt-externals-p1",
        "params=producttags-1",
        "params=productcat-1",
    ] {
        assert!(
            matches!(build(&site(), EVERY, var, 10, 0), Err(Error::Unported(_))),
            "{var}"
        );
    }
}

#[test]
fn the_index_skips_the_product_taxonomies_and_pages_the_terms() {
    let skipped = build(
        &site(),
        r#"{"sm_in_tax":["product_tag","product_cat"]}"#,
        "params=",
        10,
        0,
    )
    .unwrap();
    assert!(!skipped.contains("product"));
    let paged = build(&site(), EVERY, "params=", 1, 0).unwrap();
    assert!(paged.contains("category-sitemap2.xml") && paged.contains("category-sitemap3.xml"));
}

#[test]
fn the_home_page_follows_the_front_page() {
    let none = Plain {
        front: None,
        ..site()
    };
    assert_eq!(
        build(&none, EVERY, "params=misc", 10, 7)
            .unwrap()
            .matches("<url>")
            .count(),
        0
    );
    assert_eq!(
        build(&site(), EVERY, "params=misc", 10, 7)
            .unwrap()
            .matches("<url>")
            .count(),
        1
    );
    let off = build(&site(), r#"{"sm_in_home":false}"#, "params=misc", 10, 0).unwrap();
    assert_eq!(off.matches("<url>").count(), 0);
}

#[test]
fn a_posts_request_that_names_nothing_builds_nothing() {
    for var in [
        "params=pt-post",
        "params=pt-post-p1",
        "params=pt-post-p1-abcd-ef",
        "params=pt-nothing-p1-2023-11",
        "params=pt--p1-2023-11",
    ] {
        let built = build(&site(), EVERY, var, 10, 0).unwrap();
        assert_eq!(built.matches("<url>").count(), 0, "{var}");
    }
    let custom = r#"{"sm_in_customtypes":["my-type"]}"#;
    let typed = build(&site(), custom, "params=pt-my-type-p1-2023-11", 10, 0).unwrap();
    assert_eq!(typed.matches("<url>").count(), 2);
}

#[test]
fn posts_without_an_address_or_off_the_site_are_left_out() {
    let source = Plain {
        posts: vec![
            row(1, None, 0),
            row(2, Some(""), 0),
            row(3, Some("http://h"), 0),
            row(4, Some("http://other/x/"), 0),
            row(5, Some("http://h/ok/"), 0),
        ],
        ..site()
    };
    let built = build(&source, EVERY, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert_eq!(built.matches("<url>").count(), 1);
    let none = Plain {
        posts: Vec::new(),
        ..site()
    };
    assert_eq!(
        build(&none, EVERY, "params=pt-post-p1-2023-11", 10, 0)
            .unwrap()
            .matches("<url>")
            .count(),
        0
    );
}

#[test]
fn priorities_follow_the_provider() {
    let quiet = Plain {
        comments: 0,
        ..site()
    };
    let count = build(&quiet, EVERY, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(count.contains("<priority>0.2</priority>"));
    let average = r#"{"sm_b_prio_provider":"GoogleSitemapGeneratorPrioByAverageProvider"}"#;
    let busy = Plain {
        posts: vec![row(1, Some("http://h/a/"), 3)],
        comments: 0,
        ..site()
    };
    let built = build(&busy, average, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(built.contains("<priority>1.0</priority>"));
    let spread = build(&site(), average, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert_eq!(spread.matches("<url>").count(), 2);
}

#[test]
fn the_archives_know_the_current_month() {
    let source = Plain {
        archives: vec![Archive {
            year: "2026".into(),
            month: "12".into(),
            last_mod: "2026-12-04 00:00:00".into(),
            link: "http://h/?m=202612".into(),
        }],
        custom: vec![("http://h/books/".into(), "2026-12-04 00:00:00".into())],
        ..site()
    };
    let built = build(&source, EVERY, "params=archives", 10, 0).unwrap();
    assert_eq!(built.matches("<changefreq>daily</changefreq>").count(), 2);
}

#[test]
fn the_authors_default_to_posts() {
    let json = r#"{"sm_in_posts":false,"sm_in_pages":false,"sm_in_auth":true}"#;
    let built = build(&site(), json, "params=authors", 10, 0).unwrap();
    assert_eq!(built.matches("<url>").count(), 1);
}

#[test]
fn a_taxonomy_request_reads_its_page() {
    let plain = build(&site(), EVERY, "params=tax-category", 10, 0).unwrap();
    assert_eq!(plain.matches("<url>").count(), 3);
    let weird = build(&site(), EVERY, "params=tax-category-x", 10, 0).unwrap();
    assert_eq!(weird.matches("<url>").count(), 0);
    let genre = r#"{"sm_in_tax":["genre"]}"#;
    let source = Plain {
        terms: vec![term(1, "genre")],
        ..site()
    };
    let built = build(&source, genre, "params=tax-genre-1", 10, 0).unwrap();
    assert!(built.contains("<priority>0.3</priority>"));
    let unlinked = Plain {
        unlinked: true,
        ..site()
    };
    let none = build(&unlinked, EVERY, "params=tax-category-1", 10, 0).unwrap();
    assert_eq!(none.matches("<url>").count(), 0);
}

#[test]
fn dates_fall_back_to_the_creation_time() {
    assert_eq!(dated("", "2023-11-14 22:13:20"), 1_700_000_000);
    assert_eq!(dated("0000-00-00 00:00:00", ""), 0);
    assert_eq!(
        xml_url("http://h", true, "", &Options::default(), "misc", None),
        "http://h/sitemap-misc.xml"
    );
}

#[test]
fn the_archives_sitemap_needs_posts_in_the_index() {
    let json = r#"{"sm_in_posts":false,"sm_in_arch":true}"#;
    let index = build(&site(), json, "params=", 10, 0).unwrap();
    assert!(!index.contains("archives-sitemap"));
    let with_posts = build(&site(), r#"{"sm_in_arch":true}"#, "params=", 10, 0).unwrap();
    assert!(with_posts.contains("archives-sitemap"));
}

#[test]
fn a_type_named_by_its_only_piece_is_read() {
    let built = build(&site(), EVERY, "params=pt-post-2023-11", 10, 0).unwrap();
    assert_eq!(built.matches("<url>").count(), 2);
    let none = build(&site(), EVERY, "params=pt--x", 10, 0).unwrap();
    assert_eq!(none.matches("<url>").count(), 0);
}

#[test]
fn the_count_provider_needs_comments_to_share() {
    let quiet = Plain {
        posts: vec![row(1, Some("http://h/a/"), 3)],
        comments: 0,
        ..site()
    };
    let built = build(&quiet, EVERY, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(built.contains("<priority>0.2</priority>") && !built.contains("NaN"));
}

#[test]
fn the_average_provider_needs_posts_to_average() {
    let average = r#"{"sm_b_prio_provider":"GoogleSitemapGeneratorPrioByAverageProvider","sm_pr_posts_min":0}"#;
    let still = Plain {
        posts: vec![row(1, Some("http://h/a/"), 0)],
        comments: 0,
        ..site()
    };
    let built = build(&still, average, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(built.contains("<priority>0.0</priority>"));
    let empty = Plain {
        posts: vec![row(1, Some("http://h/a/"), 2)],
        summary: Some(0),
        ..site()
    };
    let built = build(&empty, average, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(built.contains("<priority>1.0</priority>"));
}

#[test]
fn the_minimum_priority_only_lifts_when_set() {
    let json = r#"{"sm_b_prio_provider":"","sm_pr_posts":-1,"sm_pr_posts_min":0}"#;
    let built = build(&site(), json, "params=pt-post-p1-2023-11", 10, 0).unwrap();
    assert!(!built.contains("<priority>0.0</priority>"));
}

#[test]
fn an_old_custom_archive_is_not_current() {
    let built = build(&site(), EVERY, "params=archives", 10, 0).unwrap();
    assert!(built.contains("<changefreq>yearly</changefreq>"));
    assert!(!built.contains("<changefreq>daily</changefreq>"));
}

#[test]
fn only_this_month_is_current_for_a_custom_archive() {
    for modified in ["2026-11-04 00:00:00", "2025-12-04 00:00:00"] {
        let source = Plain {
            custom: vec![("http://h/books/".into(), modified.into())],
            archives: Vec::new(),
            ..site()
        };
        let built = build(&source, EVERY, "params=archives", 10, 0).unwrap();
        assert!(
            built.contains("<changefreq>yearly</changefreq>"),
            "{modified}"
        );
    }
}
