// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemaps built from the rows PHP read (`reference/rows.php`) and
//! compared with the sitemaps PHP served (`reference/golden.sh`).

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
        let row = row.ok_or_else(|| Error::Unported(format!("no rows of {post_type}")))?;
        Ok((row[1].parse().unwrap(), row[2].clone()))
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
    assert_eq!(check("pretty", SITEMAPS[0]), 16);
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
    assert_eq!(check("paged", SITEMAPS[0]), 6);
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
