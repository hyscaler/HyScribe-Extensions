// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemaps against PHP's, given what WordPress answered for the same
//! run (`reference/sitemaps.sh`).

use std::collections::BTreeMap;

use super::*;
use crate::tests::unescape;

const ROWS: [&str; 2] = [
    include_str!("../../tests/golden/sitemap-rows.tsv"),
    include_str!("../../tests/golden/sitemap-rows-ttd.tsv"),
];
const SITEMAPS: [&str; 2] = [
    include_str!("../../tests/golden/sitemaps.tsv"),
    include_str!("../../tests/golden/sitemaps-ttd.tsv"),
];
const URLS: &str = include_str!("../../tests/golden/sitemap-urls.tsv");

/// `esc_url()`'s answers, by what it was asked.
struct Answers(BTreeMap<String, String>);

impl Host for Answers {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(self.0[url].clone())
    }
}

/// A state's rows, by kind, with their fields unescaped.
struct State {
    rows: BTreeMap<String, Vec<Vec<String>>>,
    esc: Answers,
}

impl State {
    fn new(state: &str) -> State {
        let mut rows: BTreeMap<String, Vec<Vec<String>>> = BTreeMap::new();
        let mut esc = BTreeMap::new();
        for line in ROWS.iter().flat_map(|rows| rows.lines()) {
            let fields: Vec<String> = line.split('\t').map(unescape).collect();
            if fields[1] != state {
                continue;
            }
            if fields[0] == "esc" {
                esc.insert(fields[2].clone(), fields[3].clone());
            }
            rows.entry(fields[0].clone())
                .or_default()
                .push(fields[2..].to_vec());
        }
        for line in URLS.lines() {
            let fields: Vec<String> = line.split('\t').map(unescape).collect();
            esc.insert(fields[1].clone(), fields[2].clone());
        }
        State {
            rows,
            esc: Answers(esc),
        }
    }

    fn rows(&self, kind: &str) -> &[Vec<String>] {
        self.rows.get(kind).map_or(&[], Vec::as_slice)
    }

    fn option(&self, name: &str) -> String {
        self.rows("option")
            .iter()
            .find(|row| row[0] == name)
            .unwrap()[1]
            .clone()
    }
}

fn images(field: &str) -> Vec<String> {
    field
        .split('\x1f')
        .filter(|s| !s.is_empty())
        .map(String::from)
        .collect()
}

fn post(fields: &[String]) -> PostRow {
    PostRow {
        id: fields[0].parse().unwrap(),
        loc: fields[1].clone(),
        modified_gmt: fields[2].clone(),
        date_gmt: fields[3].clone(),
        noindex: fields[4] == "1",
        canonical: fields[5].clone(),
        images: images(&fields[6]),
    }
}

/// What the host gives for one state, and what it builds from it.
struct Built {
    state: State,
    max: NonZeroU64,
    posts: BTreeMap<String, Vec<PostRow>>,
    terms: BTreeMap<String, Vec<TermRow>>,
    authors: Vec<AuthorRow>,
    front: Option<PostRow>,
}

impl Built {
    fn new(name: &str) -> Built {
        let state = State::new(name);
        let mut posts: BTreeMap<String, Vec<PostRow>> = BTreeMap::new();
        for row in state.rows("post") {
            posts
                .entry(row[0].clone())
                .or_default()
                .push(post(&row[1..]));
        }
        let mut terms: BTreeMap<String, Vec<TermRow>> = BTreeMap::new();
        for row in state.rows("term") {
            terms.entry(row[0].clone()).or_default().push(TermRow {
                loc: row[2].clone(),
                modified: row[3].clone(),
                noindex: row[4] == "noindex",
                canonical: row[5].clone(),
                images: images(&row[6]),
            });
        }
        let authors = state
            .rows("user")
            .iter()
            .map(|row| AuthorRow {
                loc: row[1].clone(),
                updated: row[2].parse().unwrap(),
            })
            .collect();
        let front = state.rows("front").first().map(|row| post(row));
        let max = state.rows("max")[0][0].parse().unwrap();
        Built {
            state,
            max: NonZeroU64::new(max).unwrap(),
            posts,
            terms,
            authors,
            front,
        }
    }

    fn site(&self) -> Site {
        let home = &self.state.rows("home")[0];
        Site {
            base: self.state.rows("base")[0][0].clone(),
            home: home[0].clone(),
            front_home: home[1].clone(),
            show_on_front: self.state.option("show_on_front"),
            page_on_front: self.state.option("page_on_front").parse().unwrap(),
            page_for_posts: self.state.option("page_for_posts").parse().unwrap(),
            max: self.max,
        }
    }

    /// The archive link Yoast's port decides on for each post type row.
    fn archive(&self, row: &[String]) -> Option<String> {
        let found = archive_link(
            &self.site(),
            &row[0],
            row[6] == "1",
            row[4] == "1",
            Some(row[3].as_str()).filter(|link| !link.is_empty()),
        );
        assert_eq!(
            found.as_deref().unwrap_or(""),
            row[2],
            "the archive of {}",
            row[0]
        );
        found
    }

    /// The rows the host would give for a name and a page.
    fn rows(&self, name: &str, page: u64) -> Result<Rows, Error> {
        let mut rows = Rows {
            front: self.front.clone(),
            ..Rows::default()
        };
        let index = name == "1";
        for row in self.state.rows("type") {
            if !index && row[0] != name {
                continue;
            }
            let all = &self.posts[&row[0]];
            rows.types.push(Type {
                name: row[0].clone(),
                count: all.len() as u64,
                rows: match index {
                    true => Vec::new(),
                    false => window(all, page, self.max)?.to_vec(),
                },
                modified: match index {
                    true => row[5].split('\x1f').map(String::from).collect(),
                    false => Vec::new(),
                },
                last_modified: row[1].clone(),
                archive: self.archive(row),
            });
        }
        for row in self.state.rows("taxonomy") {
            if !index && row[0] != name {
                continue;
            }
            let all = self.terms.get(&row[0]).map_or(&[][..], Vec::as_slice);
            rows.taxonomies.push(Taxonomy {
                name: row[0].clone(),
                count: row[1].parse().unwrap(),
                dates: row[2].split('\x1f').map(String::from).collect(),
                terms: match index {
                    true => Vec::new(),
                    false => window(all, page, self.max)?.to_vec(),
                },
            });
        }
        rows.authors = match (index, name) {
            (true, _) => self.authors.clone(),
            (false, "author") => window(&self.authors, page, self.max)?.to_vec(),
            _ => Vec::new(),
        };
        Ok(rows)
    }

    /// The sitemap PHP serves for a name and a page, if there is one.
    fn sitemap(&self, name: &str, page: u64) -> Result<String, Error> {
        build(
            &self.site(),
            &self.rows(name, page)?,
            name,
            page,
            &self.state.esc,
        )
    }
}

/// The rows of page `page` of `rows`, as the host's queries page them.
fn window<T>(rows: &[T], page: u64, max: NonZeroU64) -> Result<&[T], Error> {
    let start = usize::try_from(page.saturating_sub(1) * max.get()).unwrap();
    let end = start + usize::try_from(max.get()).unwrap();
    if rows.len() < start {
        return Err(Error::NotFound);
    }
    Ok(&rows[start..end.min(rows.len())])
}

/// The name and page of a request, as Yoast's rewrite rules give them.
fn request(path: &str) -> Option<(String, u64)> {
    if path == "/sitemap_index.xml" || path == "/?sitemap=1" {
        return Some((String::from("1"), 1));
    }
    if let Some(query) = path.strip_prefix("/?sitemap=") {
        let (name, page) = query.split_once("&sitemap_n=").unwrap_or((query, "1"));
        return Some((name.to_string(), page.parse().unwrap()));
    }
    let file = path.strip_prefix('/')?.strip_suffix(".xml")?;
    let (name, page) = file.split_once("-sitemap")?;
    Some((name.to_string(), page.parse().unwrap_or(1)))
}

#[test]
fn the_sitemaps_are_the_ones_php_serves() {
    let mut served = 0;
    let mut missing = 0;
    for line in SITEMAPS.iter().flat_map(|sitemaps| sitemaps.lines()) {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        let Some((name, page)) = request(&f[1]) else {
            continue;
        };
        if f[2] == "301" {
            assert!(f[5].ends_with("-sitemap.xml"));
            continue;
        }
        let built = Built::new(&f[0]);
        match built.sitemap(&name, page) {
            Ok(xml) => {
                assert_eq!(
                    (f[2].as_str(), f[3].as_str(), f[4].as_str()),
                    ("200", "text/xml; charset=UTF-8", "noindex, follow")
                );
                assert_eq!(xml, f[10], "{} {}", f[0], f[1]);
                served += 1;
            }
            Err(error) => {
                assert_eq!(error, Error::NotFound, "{} {}", f[0], f[1]);
                assert_eq!(f[2], "404", "{} {}", f[0], f[1]);
                missing += 1;
            }
        }
    }
    assert_eq!((served, missing), (35, 12));
}

#[test]
fn the_stylesheets_are_served_as_php_serves_them() {
    let mut css = 0;
    for line in SITEMAPS[0].lines() {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        if f[1].contains("xsl") {
            assert_eq!((f[2].as_str(), f[10].as_str()), ("404", ""));
        } else if f[1].contains("css") {
            assert_eq!((f[2].as_str(), f[10].as_str()), ("200", CSS));
            let headers = css_headers(f[9].parse().unwrap());
            let expected = [&f[4], &f[3], &f[6], &f[7], &f[8]];
            let names = [
                "X-Robots-Tag",
                "Content-Type",
                "Pragma",
                "Cache-Control",
                "Expires",
            ];
            assert_eq!(headers.each_ref().map(|(name, _)| *name), names);
            assert_eq!(
                headers.map(|(_, value)| value),
                expected.map(|value| value.as_str())
            );
            css += 1;
        }
    }
    assert_eq!(css, 2);
    assert_eq!(HEADERS[0], ("X-Robots-Tag", "noindex, follow"));
}

#[test]
fn dates_are_written_as_php_writes_them() {
    assert_eq!(w3c_timestamp(0), "1970-01-01T00:00:00+00:00");
    assert_eq!(w3c_timestamp(1_700_000_000), "2023-11-14T22:13:20+00:00");
    assert_eq!(w3c_timestamp(951_782_400), "2000-02-29T00:00:00+00:00");
    assert_eq!(w3c_timestamp(4_102_444_799), "2099-12-31T23:59:59+00:00");
    assert_eq!(w3c_timestamp(4_107_456_000), "2100-02-28T00:00:00+00:00");
    assert_eq!(w3c_timestamp(4_107_542_400), "2100-03-01T00:00:00+00:00");
    assert_eq!(w3c_timestamp(13_574_563_200), "2400-02-29T00:00:00+00:00");
    assert_eq!(w3c_timestamp(13_574_649_600), "2400-03-01T00:00:00+00:00");
    assert_eq!(w3c_timestamp(16_756_675_200), "2500-12-31T00:00:00+00:00");
    assert_eq!(http_date(0), "Thu, 01 Jan 1970 00:00:00 GMT");
    assert_eq!(http_date(951_782_400), "Tue, 29 Feb 2000 00:00:00 GMT");
    assert_eq!(http_date(1_709_164_800), "Thu, 29 Feb 2024 00:00:00 GMT");
    assert_eq!(http_date(951_868_800), "Wed, 01 Mar 2000 00:00:00 GMT");
    assert_eq!(http_date(4_102_444_799), "Thu, 31 Dec 2099 23:59:59 GMT");
    assert_eq!(http_date(4_107_456_000), "Sun, 28 Feb 2100 00:00:00 GMT");
    assert_eq!(http_date(13_574_649_600), "Wed, 01 Mar 2400 00:00:00 GMT");
    assert_eq!(http_date(16_756_675_200), "Fri, 31 Dec 2500 00:00:00 GMT");
}

/// `esc_url()` for URLs that need nothing but its display escaping.
struct Same;

impl Host for Same {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.replace('&', "&#038;").replace('\'', "&#039;"))
    }
}

/// A host whose `esc_url()` fails.
struct Down;

impl Host for Down {
    fn esc_url(&self, _: &str) -> Result<String, Error> {
        Err(Error::NotFound)
    }
}

#[test]
fn a_host_that_cannot_escape_a_url_fails_the_sitemap() {
    let found = urlset(&[url("http://h.test/", "", &[])], &Down);
    assert!(matches!(found, Err(Error::NotFound)));
}

fn entry(loc: &str, lastmod: &str) -> Entry {
    Entry {
        loc: loc.into(),
        lastmod: lastmod.into(),
    }
}

fn url(loc: &str, modified: &str, images: &[&str]) -> Url {
    Url {
        loc: loc.into(),
        modified: modified.into(),
        images: images.iter().map(|i| i.to_string()).collect(),
    }
}

fn row(id: u64, slug: &str) -> PostRow {
    PostRow {
        id,
        loc: format!("http://h.test/{slug}/"),
        modified_gmt: format!("2024-01-{id:02} 00:00:00"),
        date_gmt: String::from("2023-01-01 00:00:00"),
        noindex: false,
        canonical: String::new(),
        images: Vec::new(),
    }
}

fn ctx(max: u64) -> Site {
    Site {
        base: "http://h.test/".into(),
        home: "http://h.test".into(),
        front_home: "http://h.test/".into(),
        show_on_front: "page".into(),
        page_on_front: 0,
        page_for_posts: 0,
        max: NonZeroU64::new(max).unwrap(),
    }
}

fn ty(
    name: &str,
    rows: &[PostRow],
    modified: &[String],
    last: &str,
    archive: Option<&str>,
) -> Type {
    Type {
        name: name.into(),
        count: rows.len() as u64,
        rows: rows.to_vec(),
        modified: modified.to_vec(),
        last_modified: last.into(),
        archive: archive.map(String::from),
    }
}

fn paged(site: &Site, front: Option<&PostRow>, ty: &Type, page: u64) -> Result<Vec<Url>, Error> {
    let rows = window(&ty.rows, page, site.max)
        .unwrap_or_default()
        .to_vec();
    post_links(site, front, &Type { rows, ..ty.clone() }, page)
}

fn locs(links: Result<Vec<Url>, Error>) -> Vec<String> {
    links.unwrap().into_iter().map(|url| url.loc).collect()
}

#[test]
fn an_index_is_written_or_refused() {
    assert_eq!(index(&[]), Err(Error::NotFound));
    let xml = index(&[
        entry("http://h.test/a&b\"<>.xml", ""),
        entry("http://h.test/b.xml", "0"),
        entry("http://h.test/c.xml", "2024-01-02T03:04:05+00:00"),
    ])
    .unwrap();
    assert!(xml.contains("<loc>http://h.test/a&amp;b&quot;&lt;&gt;.xml</loc>\n\t</sitemap>"));
    assert!(xml.contains("<loc>http://h.test/b.xml</loc>\n\t</sitemap>"));
    assert!(xml.contains("<lastmod>2024-01-02T03:04:05+00:00</lastmod>"));
    assert!(xml.ends_with("</sitemapindex>\n<!-- XML Sitemap generated by Yoast SEO -->"));
    for loc in ["a&amp;b", "a&#38;b", "a&#x26;b", "a&b;"] {
        assert!(
            matches!(index(&[entry(loc, "")]), Err(Error::Unported(why)) if why.contains("entity")),
            "{loc}"
        );
    }
    assert!(index(&[entry("a&;b& c&", "")]).is_ok());
    assert!(matches!(
        index(&[entry("http://h.test/a.xml", "a&amp;b")]),
        Err(Error::Unported(_))
    ));
    let year_zero = index(&[entry("http://h.test/a.xml", "0000-00-00 00:00:00")]);
    assert!(matches!(year_zero, Err(Error::Unported(why)) if why.contains("year 0")));
    assert!(
        index(&[entry("http://h.test/a.xml", "2024-01-02 03:04:05")])
            .unwrap()
            .contains("<lastmod>2024-01-02T03:04:05+00:00<")
    );
}

#[test]
fn a_sitemap_is_written_or_refused() {
    let xml = urlset(
        &[
            url("//cdn.test/a b", "", &["", "/x.png"]),
            url("http://h.test/it's", "2024-01-02 03:04:05", &[]),
        ],
        &Same,
    )
    .unwrap();
    assert!(xml.contains("<loc>http://cdn.test/a%20b</loc>"));
    assert!(xml.contains("<loc>http://h.test/it&apos;s</loc>\n\t\t<lastmod>2024-01-02T03:04:05+00:00</lastmod>\n\t</url>"));
    assert_eq!(xml.matches("<image:image>").count(), 1);
    assert!(xml.contains("<image:loc>/x.png</image:loc>"));
    assert!(matches!(
        urlset(&[url("http://h.test/?a[]=1 2", "", &[])], &Same),
        Err(Error::Unported(_))
    ));
    assert!(matches!(
        urlset(&[url("http://h.test/", "", &["/?a[]=1 2"])], &Same),
        Err(Error::Unported(_))
    ));
    assert!(urlset(&[url("http://h.test/", "0000-00-00 00:00:00", &[])], &Same).is_err());
}

#[test]
fn the_index_pages_a_post_type() {
    let rows: Vec<PostRow> = (1..=7).map(|n| row(n, "p")).collect();
    let modified: Vec<String> = [5, 1, 7, 3, 2, 6, 4]
        .iter()
        .map(|n| format!("2024-01-0{n} 00:00:00"))
        .collect();
    let ty = ty("post", &rows, &modified, "last", None);
    let one = post_type_index(&ctx(7), &ty);
    assert_eq!(one, [entry("http://h.test/post-sitemap.xml", "last")]);
    let three: Vec<(String, String)> = post_type_index(&ctx(3), &ty)
        .into_iter()
        .map(|e| (e.loc, e.lastmod))
        .collect();
    let expected = [
        ("post-sitemap.xml", "last"),
        ("post-sitemap2.xml", "2024-01-06 00:00:00"),
        ("post-sitemap3.xml", "last"),
    ];
    assert_eq!(
        three,
        expected.map(|(loc, date)| (format!("http://h.test/{loc}"), date.to_string()))
    );
    let none = Type {
        count: 0,
        ..ty.clone()
    };
    assert_eq!(post_type_index(&ctx(3), &none), []);
    let short = Type {
        modified: modified[..2].to_vec(),
        last_modified: String::new(),
        ..ty
    };
    assert_eq!(post_type_index(&ctx(2), &short)[1].lastmod, "");
    assert_eq!(post_type_index(&ctx(1), &short).len(), 7);
}

#[test]
fn the_index_pages_a_taxonomy_and_the_authors() {
    let dates = [String::from("a"), String::from("b")];
    let taxonomy = |count| Taxonomy {
        name: "category".into(),
        count,
        dates: dates.to_vec(),
        terms: Vec::new(),
    };
    let tax = taxonomy_index(&ctx(2), &taxonomy(5));
    assert_eq!(
        tax,
        [
            entry("http://h.test/category-sitemap.xml", "a"),
            entry("http://h.test/category-sitemap2.xml", "b"),
            entry("http://h.test/category-sitemap3.xml", "")
        ]
    );
    assert_eq!(taxonomy_index(&ctx(5), &taxonomy(5)).len(), 1);
    assert_eq!(taxonomy_index(&ctx(5), &taxonomy(6)).len(), 2);
    assert_eq!(taxonomy_index(&ctx(5), &taxonomy(0)), []);
    let authors = author_index(&ctx(2), &[1_700_000_000, 5, 0]);
    assert_eq!(
        authors,
        [
            entry(
                "http://h.test/author-sitemap.xml",
                "2023-11-14T22:13:20+00:00"
            ),
            entry("http://h.test/author-sitemap2.xml", "")
        ]
    );
    assert_eq!(author_index(&ctx(2), &[]), []);
}

#[test]
fn archives_are_listed_as_yoast_lists_them() {
    let mut site = ctx(5);
    let link = Some("http://h.test/blog/");
    site.show_on_front = "posts".into();
    assert_eq!(
        archive_link(&site, "post", true, true, None).as_deref(),
        Some("http://h.test/")
    );
    site.show_on_front = "page".into();
    assert_eq!(archive_link(&site, "post", false, false, link), None);
    site.page_for_posts = 3;
    assert_eq!(
        archive_link(&site, "post", false, false, link).as_deref(),
        link
    );
    assert_eq!(archive_link(&site, "post", true, false, link), None);
    assert_eq!(archive_link(&site, "post", false, true, link), None);
    assert_eq!(
        archive_link(&site, "book", false, true, link).as_deref(),
        link
    );
    assert_eq!(archive_link(&site, "book", true, false, link), None);
    assert_eq!(archive_link(&site, "book", false, false, None), None);
}

#[test]
fn a_post_sitemap_lists_what_yoast_lists() {
    let mut rows: Vec<PostRow> = (1..=6).map(|n| row(n, &format!("p{n}"))).collect();
    rows[1].noindex = true;
    rows[2].loc = String::from("http://other.test/p3/");
    rows[3].canonical = String::from("http://h.test/else/");
    rows[4].canonical = rows[4].loc.clone();
    rows[5].modified_gmt = String::from("0000-00-00 00:00:00");
    rows[5].date_gmt = String::from("0000-00-00 00:00:00");
    let ty = ty("post", &rows, &[], "last", Some("http://h.test/blog/"));
    let site = ctx(100);
    let links = paged(&site, None, &ty, 1).unwrap();
    let expected = [
        "http://h.test/blog/",
        "http://h.test/p1/",
        "http://h.test/p5/",
        "http://h.test/p6/",
    ];
    assert_eq!(
        links.iter().map(|l| l.loc.as_str()).collect::<Vec<_>>(),
        expected
    );
    assert_eq!(links[0].modified, "last");
    assert_eq!(links[1].modified, "2024-01-01 00:00:00");
    assert_eq!(links[3].modified, "");
    assert_eq!(paged(&site, None, &ty, 2), Err(Error::NotFound));
    assert_eq!(
        locs(paged(&ctx(2), None, &ty, 3)),
        ["http://h.test/p5/", "http://h.test/p6/"]
    );
    assert_eq!(locs(paged(&ctx(2), None, &ty, 2)), Vec::<String>::new());
    assert_eq!(locs(paged(&ctx(2), None, &ty, 4)), Vec::<String>::new());
    assert_eq!(paged(&ctx(2), None, &ty, 5), Err(Error::NotFound));
    assert_eq!(locs(paged(&ctx(2), None, &ty, 0)).len(), 1);
}

#[test]
fn the_page_sitemap_lists_the_front_page_first_and_skips_the_posts_page() {
    let rows: Vec<PostRow> = (1..=4).map(|n| row(n, &format!("p{n}"))).collect();
    let ty = ty("page", &rows, &[], "last", None);
    let mut site = ctx(100);
    assert_eq!(
        locs(paged(&site, None, &ty, 1)),
        [
            "http://h.test/",
            "http://h.test/p1/",
            "http://h.test/p2/",
            "http://h.test/p3/",
            "http://h.test/p4/"
        ]
    );
    site.page_on_front = 2;
    site.page_for_posts = 3;
    assert_eq!(
        locs(paged(&site, None, &ty, 1)),
        ["http://h.test/", "http://h.test/p1/", "http://h.test/p4/"]
    );
    let mut front = row(2, "front");
    front.images = vec![String::from("http://h.test/x.png")];
    let links = paged(&site, Some(&front), &ty, 1).unwrap();
    assert_eq!(
        links[0],
        url(
            "http://h.test/front/",
            "2024-01-02 00:00:00",
            &["http://h.test/x.png"]
        )
    );
    let mut moved = front.clone();
    moved.canonical = String::from("http://h.test/else/");
    assert_eq!(
        paged(&site, Some(&moved), &ty, 1).unwrap()[0],
        url("http://h.test/", "", &[])
    );
    let post_type = Type {
        name: "post".into(),
        ..ty
    };
    assert_eq!(locs(paged(&site, Some(&front), &post_type, 1)).len(), 4);
}

#[test]
fn a_term_sitemap_lists_what_yoast_lists() {
    let term = |slug: &str| TermRow {
        loc: format!("http://h.test/{slug}/"),
        modified: String::from("2024-01-01 00:00:00"),
        noindex: false,
        canonical: String::new(),
        images: vec![String::from("http://h.test/i.png")],
    };
    let mut terms = vec![term("a"), term("b"), term("c"), term("d")];
    terms[1].noindex = true;
    terms[2].canonical = String::from("http://h.test/else/");
    terms[3].canonical = terms[3].loc.clone();
    assert_eq!(
        locs(term_links(&terms)),
        ["http://h.test/a/", "http://h.test/d/"]
    );
    assert_eq!(
        term_links(&terms).unwrap()[0],
        url(
            "http://h.test/a/",
            "2024-01-01 00:00:00",
            &["http://h.test/i.png"]
        )
    );
    assert_eq!(locs(term_links(&terms[2..])), ["http://h.test/d/"]);
    assert_eq!(term_links(&[]), Err(Error::NotFound));
}

#[test]
fn an_author_sitemap_lists_what_yoast_lists() {
    let authors = [
        AuthorRow {
            loc: String::from("http://h.test/a/"),
            updated: 1_700_000_000,
        },
        AuthorRow {
            loc: String::new(),
            updated: 5,
        },
        AuthorRow {
            loc: String::from("http://h.test/c/"),
            updated: 0,
        },
    ];
    let links = author_links(&authors[..2]).unwrap();
    assert_eq!(
        links,
        [url("http://h.test/a/", "2023-11-14T22:13:20+00:00", &[])]
    );
    assert_eq!(locs(author_links(&authors[2..])), ["http://h.test/c/"]);
    assert_eq!(author_links(&[]), Err(Error::NotFound));
}

#[test]
fn core_s_sitemap_paths_go_to_yoast_s() {
    let cases = [
        ("/wp-sitemap.xml", Some("/sitemap_index.xml")),
        (
            "/wp-sitemap-taxonomies-post_tag-12.xml",
            Some("/post_tag-sitemap11.xml"),
        ),
        ("/wp-sitemap-users-01.xml", Some("/author-sitemap.xml")),
        ("/wp-sitemap-users-x.xml", None),
        ("/wp-sitemap-users-.xml", None),
        ("/wp-sitemap-posts--1.xml", None),
        ("/wp-sitemap-posts-post.xml", None),
        ("/wp-sitemap-posts-é-1.xml", None),
        ("/wp-sitemap-posts-post-1.xm", None),
        ("/wp-sitemap%2Exml", None),
        ("/x/wp-sitemap.xml", None),
    ];
    for (path, to) in cases {
        assert_eq!(core_redirect(path).as_deref(), to, "{path}");
    }
}
