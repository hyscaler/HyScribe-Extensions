// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemap index and the sitemaps as `GoogleSitemapGenerator` and its
//! standard builder write them, over what a [`Source`] reads.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::entry;
use crate::php::{mysql_timestamp, round1, strrpos};
use crate::route::Options;
use crate::settings::{Provider, Settings};

/// What a sitemap needs that the port cannot give.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Error {
    /// A part the port does not serve, and why.
    Unported(String),
}

/// A published post of a sitemap page.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PostRow {
    /// `ID`.
    pub id: u64,
    /// `get_permalink()`, none for `false`.
    pub permalink: Option<String>,
    /// `post_modified_gmt`.
    pub modified_gmt: String,
    /// `post_date_gmt`.
    pub date_gmt: String,
    /// `comment_count`.
    pub comment_count: u64,
}

/// An author with published posts.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct AuthorRow {
    /// The newest `post_modified_gmt` of their posts.
    pub last_post: String,
    /// `get_author_posts_url()`.
    pub url: String,
}

/// A term of a taxonomy's sitemap.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct TermRow {
    /// `term_id`.
    pub id: u64,
    /// `taxonomy`.
    pub taxonomy: String,
}

/// A month of posts.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Archive {
    /// `YEAR( post_date_gmt )`.
    pub year: String,
    /// `MONTH( post_date_gmt )`.
    pub month: String,
    /// The newest `post_date_gmt` of the month.
    pub last_mod: String,
    /// `get_month_link()`.
    pub link: String,
}

/// The static front page's dates.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Front {
    /// `post_modified_gmt`.
    pub modified_gmt: String,
    /// `post_date_gmt`.
    pub date_gmt: String,
}

/// What the sitemaps read from the site.
pub trait Source {
    /// `esc_url()`.
    fn esc_url(&self, url: &str) -> Result<String, Error>;
    /// `esc_url_raw()`.
    fn esc_url_raw(&self, url: &str) -> Result<String, Error>;
    /// `resolve_blog_lastmod()`: the time of the newest modified post.
    fn blog_lastmod(&self) -> Result<i64, Error>;
    /// `get_post()` of the static front page.
    fn front(&self, id: u64) -> Result<Option<Front>, Error>;
    /// The approved comments of the site.
    fn comment_total(&self) -> Result<u64, Error>;
    /// The count and newest `post_modified_gmt` of a type's published posts:
    /// the index's query takes excluded terms as taxonomy IDs, the others' as term IDs.
    fn type_summary(&self, post_type: &str, by_taxonomy: bool) -> Result<(u64, String), Error>;
    /// A page of a type's published posts, oldest first.
    fn posts(&self, post_type: &str, offset: u64, limit: u64) -> Result<Vec<PostRow>, Error>;
    /// The authors of published posts of `types`.
    fn authors(&self, types: &[String]) -> Result<Vec<AuthorRow>, Error>;
    /// A taxonomy's terms with posts by name, `limit` of them from `offset`.
    fn terms(&self, taxonomy: &str, offset: u64, limit: Option<u64>)
    -> Result<Vec<TermRow>, Error>;
    /// `get_term_link()`, none for an error.
    fn term_link(&self, id: u64, taxonomy: &str) -> Result<Option<String>, Error>;
    /// The newest `post_date_gmt` of a term's published posts.
    fn term_newest(&self, id: u64) -> Result<String, Error>;
    /// The months with posts, newest first.
    fn archives(&self) -> Result<Vec<Archive>, Error>;
    /// The archive link and newest `post_modified_gmt` of each public custom type with posts.
    fn custom_archives(&self) -> Result<Vec<(String, String)>, Error>;
    /// `taxonomy_exists()`.
    fn taxonomy_exists(&self, name: &str) -> bool;
}

/// What a sitemap is built with.
pub struct Context<'a> {
    /// The settings.
    pub settings: &'a Settings,
    /// What the site gives.
    pub source: &'a dyn Source,
    /// `get_bloginfo( 'url' )`.
    pub home: &'a str,
    /// Whether permalinks rewrite (`using_mod_rewrite_permalinks()`).
    pub pretty: bool,
    /// The entries to a page: `get_entries_per_page()`.
    pub per_page: u64,
    /// `time()`.
    pub now: i64,
    /// The `generated-on` text.
    pub generated: &'a str,
    /// `get_default_style()`: empty for none.
    pub default_style: &'a str,
    /// `page_on_front` when `show_on_front` is `page`, else 0.
    pub front_id: u64,
    /// The request's options.
    pub options: &'a Options,
}

/// `get_xml_url( $type, $params )` of a sitemap under the request's options.
pub fn xml_url(
    home: &str,
    pretty: bool,
    name: &str,
    request: &Options,
    kind: &str,
    params: Option<&str>,
) -> String {
    let mut options = String::new();
    if !kind.is_empty() {
        if kind != "pt" {
            options.push_str(kind);
        }
        options.push_str(params.unwrap_or_default());
    }
    let extension = if request.html { ".html" } else { ".xml" };
    let zip = if request.zip { ".gz" } else { "" };
    let base = trailing(home);
    if !pretty {
        let html = if request.html { ";html=true" } else { "" };
        let zip = if request.zip { ";zip=true" } else { "" };
        return format!("{base}index.php?xml_sitemap=params={options}{html}{zip}");
    }
    if kind == "misc" {
        let name = if name.is_empty() { "sitemap" } else { name };
        let dash = if options.is_empty() {
            String::new()
        } else {
            format!("-{options}")
        };
        return format!("{base}{name}{dash}{extension}{zip}");
    }
    format!("{base}{options}{extension}{zip}")
}

fn trailing(url: &str) -> String {
    format!("{}/", url.trim_end_matches(['/', '\\']))
}

/// The newest of `modified`, else `date`, as a time.
fn dated(modified: &str, date: &str) -> i64 {
    let valid = |d: &str| !d.is_empty() && d != "0000-00-00 00:00:00";
    match (valid(modified), valid(date)) {
        (true, _) => mysql_timestamp(modified),
        (false, true) => mysql_timestamp(date),
        _ => 0,
    }
}

impl Context<'_> {
    fn xml_url(&self, kind: &str, params: Option<&str>) -> String {
        let (home, pretty) = (self.home, self.pretty);
        xml_url(
            home,
            pretty,
            &self.settings.name,
            self.options,
            kind,
            params,
        )
    }

    fn url(
        &self,
        loc: &str,
        last_mod: i64,
        frequency: &str,
        priority: f64,
    ) -> Result<String, Error> {
        let raw = self.source.esc_url_raw(loc)?;
        let last_mod = if self.settings.lastmod { last_mod } else { 0 };
        Ok(entry::url(
            loc, &raw, last_mod, frequency, priority, self.now,
        ))
    }

    fn sitemap(&self, kind: &str, params: Option<&str>, last_mod: i64) -> Result<String, Error> {
        let loc = self.xml_url(kind, params);
        let raw = self.source.esc_url_raw(&loc)?;
        Ok(entry::sitemap(&loc, &raw, last_mod, self.now))
    }

    fn header(&self, root: &str) -> Result<String, Error> {
        let mut out = String::from("<?xml version='1.0' encoding='UTF-8'?>");
        let style = if !self.default_style.is_empty() && self.settings.style_default {
            self.default_style
        } else {
            &self.settings.style
        };
        if !style.is_empty() {
            let shown = self.source.esc_url(style)?;
            out.push_str(&format!(
                "<?xml-stylesheet type='text/xsl' href='{shown}'?>"
            ));
        }
        out.push_str("<!-- sitemap-generator-url='http://www.arnebrachhold.de' sitemap-generator-version='4.1.26' -->\n");
        out.push_str(&format!("<!-- generated-on='{}' -->\n", self.generated));
        let xmlns = "xmlns:xsi='http://www.w3.org/2001/XMLSchema-instance' xsi:schemaLocation='http://www.sitemaps.org/schemas/sitemap/0.9 http://www.sitemaps.org/schemas/sitemap/0.9/";
        let schema = if root == "urlset" {
            "sitemap.xsd"
        } else {
            "siteindex.xsd"
        };
        out.push_str(&format!(
            "<{root} {xmlns}{schema}' xmlns='http://www.sitemaps.org/schemas/sitemap/0.9'>"
        ));
        Ok(out)
    }

    /// The whole answer for the request's options.
    pub fn render(&self) -> Result<String, Error> {
        let params = self.options.params.as_str();
        if params.is_empty() || params == "0" || params == "index" {
            let mut out = self.header("sitemapindex")?;
            out.push_str(&self.index()?);
            out.push_str("</sitemapindex>");
            return Ok(out);
        }
        let (kind, rest) = match params.split_once('-') {
            Some(("pt", rest)) if rest.split('-').next() == Some("externals") => {
                ("externals", Some(rest))
            }
            Some((kind, rest)) => (kind, Some(rest)),
            None => (params, None),
        };
        let rest = rest.unwrap_or_default();
        let rest = rest.rsplit('/').next().unwrap_or_default();
        let mut out = self.header("urlset")?;
        out.push_str(&match kind {
            "pt" => self.posts(rest)?,
            "archives" => self.archives()?,
            "authors" => self.authors()?,
            "tax" => self.taxonomy(rest)?,
            "producttags" | "productcat" | "externals" => {
                return Err(Error::Unported(format!("the {kind} sitemap is not ported")));
            }
            _ => self.misc()?,
        });
        out.push_str("</urlset>");
        Ok(out)
    }

    fn index(&self) -> Result<String, Error> {
        let s = self.settings;
        let blog = self.source.blog_lastmod()?;
        let per = self.per_page;
        let mut out = self.sitemap("misc", None, blog)?;
        for taxonomy in s.taxonomies() {
            if matches!(taxonomy.as_str(), "product_tag" | "product_cat") {
                continue;
            }
            let terms = self.source.terms(&taxonomy, 0, None)?;
            let mut step = 1u64;
            for (i, term) in terms.iter().enumerate() {
                if (i as u64).is_multiple_of(per)
                    && !term.taxonomy.is_empty()
                    && self.source.taxonomy_exists(&term.taxonomy)
                {
                    let n = if step == 1 {
                        String::new()
                    } else {
                        step.to_string()
                    };
                    out.push_str(&self.sitemap(
                        &term.taxonomy,
                        Some(&format!("-sitemap{n}")),
                        blog,
                    )?);
                    step += 1;
                }
            }
        }
        let types = s.post_types();
        let mut has_posts = false;
        for post_type in &types {
            let (count, last) = self.source.type_summary(post_type, true)?;
            has_posts |= post_type == "post";
            let last = mysql_timestamp(&last);
            for (step, _) in (0..count)
                .step_by(usize::try_from(per).unwrap_or(1000))
                .enumerate()
            {
                let n = if step == 0 {
                    String::new()
                } else {
                    (step + 1).to_string()
                };
                out.push_str(&self.sitemap(
                    "pt",
                    Some(&format!("{post_type}-sitemap{n}")),
                    last,
                )?);
            }
        }
        if s.in_auth && !types.is_empty() {
            out.push_str(&self.sitemap("authors-sitemap", None, blog)?);
        }
        if s.in_arch && has_posts {
            out.push_str(&self.sitemap("archives-sitemap", None, blog)?);
        }
        Ok(out)
    }

    fn misc(&self) -> Result<String, Error> {
        let s = self.settings;
        let blog = self.source.blog_lastmod()?;
        let home = trailing(self.home);
        let (frequency, priority) = (s.frequency("home"), s.priority("home"));
        if !s.in_home {
            return Ok(String::new());
        }
        if self.front_id == 0 {
            return self.url(&home, blog, frequency, priority);
        }
        match self.source.front(self.front_id)? {
            Some(front) => {
                let time = dated(&front.modified_gmt, &front.date_gmt);
                self.url(&home, time, frequency, priority)
            }
            None => Ok(String::new()),
        }
    }

    /// `build_posts()`: the type and page the parameters name.
    fn posts(&self, params: &str) -> Result<String, Error> {
        let Some(last) = params.rfind('-').filter(|at| *at > 0) else {
            return Ok(String::new());
        };
        let len = i64::try_from(params.len()).unwrap_or(0);
        let last = i64::try_from(last).unwrap_or(0);
        let Some(second) = strrpos(params, '-', last - len - 1) else {
            return Ok(String::new());
        };
        let prefix = params.get(..second).unwrap_or_default();
        let pieces: Vec<&str> = prefix.split('-').collect();
        let post_type = if params.split('-').count() > 4 {
            pieces.get(..pieces.len() - 1).unwrap_or_default().join("-")
        } else {
            pieces.first().copied().unwrap_or_default().to_string()
        };
        let page = u64::try_from(php_int(
            pieces.last().and_then(|p| p.get(1..)).unwrap_or_default(),
        ))
        .unwrap_or(0);
        if post_type.is_empty() || !self.settings.post_types().contains(&post_type) {
            return Ok(String::new());
        }
        let tail = params.get(second + 1..).unwrap_or_default();
        if !is_year_month(tail) {
            return Ok(String::new());
        }
        let per = self.per_page;
        let offset = (page * per).saturating_sub(per);
        let rows = self.source.posts(&post_type, offset, per)?;
        if rows.is_empty() {
            return Ok(String::new());
        }
        let s = self.settings;
        let priorities = self.priorities(&post_type, &rows)?;
        let home = self.home;
        let (frequency, fixed) = if post_type == "page" {
            (s.frequency("pages"), s.priority("pages"))
        } else {
            (s.frequency("posts"), s.priority("posts"))
        };
        let mut out = String::new();
        for (row, computed) in rows.iter().zip(priorities) {
            let Some(link) = row.permalink.as_deref().filter(|l| !l.is_empty()) else {
                continue;
            };
            if link == home || !link.contains(home) {
                continue;
            }
            let mut priority = computed.unwrap_or(fixed);
            if post_type == "post" && s.posts_min > 0.0 && priority < s.posts_min {
                priority = s.posts_min;
            }
            let time = dated(&row.modified_gmt, &row.date_gmt);
            out.push_str(&self.url(link, time, frequency, priority)?);
        }
        Ok(out)
    }

    /// Each post's priority from the provider, none where the fixed one stands.
    fn priorities(&self, post_type: &str, rows: &[PostRow]) -> Result<Vec<Option<f64>>, Error> {
        if post_type != "post" || self.settings.provider == Provider::Fixed {
            return Ok(rows.iter().map(|_| None).collect());
        }
        let comments = self.source.comment_total()? as f64;
        let posts = self.source.type_summary(post_type, false)?.0 as f64;
        let average = if comments > 0.0 && posts > 0.0 {
            comments / posts
        } else {
            0.0
        };
        Ok(rows
            .iter()
            .map(|row| {
                let count = row.comment_count as f64;
                Some(match self.settings.provider {
                    Provider::Count if comments > 0.0 && count > 0.0 => {
                        round1(count * 100.0 / comments / 100.0)
                    }
                    Provider::Count => 0.0,
                    _ if average == 0.0 => f64::from(u8::from(count > 0.0)),
                    _ => round1((count / average).clamp(0.0, 1.0)),
                })
            })
            .collect())
    }

    fn archives(&self) -> Result<String, Error> {
        let s = self.settings;
        let mut out = String::new();
        let (year, month) = crate::php::gmdate("Y n", self.now)
            .map_err(Error::Unported)?
            .split_once(' ')
            .map(|(y, m)| (y.to_string(), m.to_string()))
            .unwrap_or_default();
        for archive in self.source.archives()? {
            let current = archive.year == year && archive.month == month;
            let frequency = s.frequency(if current { "arch_curr" } else { "arch_old" });
            let time = mysql_timestamp(&archive.last_mod);
            out.push_str(&self.url(&archive.link, time, frequency, s.priority("arch"))?);
        }
        for (link, modified) in self.source.custom_archives()? {
            let time = mysql_timestamp(&modified);
            let (y, m) = crate::php::gmdate("Y n", time)
                .map_err(Error::Unported)?
                .split_once(' ')
                .map(|(y, m)| (y.to_string(), m.to_string()))
                .unwrap_or_default();
            let current = time != 0 && y == year && m == month;
            let frequency = s.frequency(if current { "arch_curr" } else { "arch_old" });
            out.push_str(&self.url(&link, time, frequency, s.priority("arch"))?);
        }
        Ok(out)
    }

    fn authors(&self) -> Result<String, Error> {
        let s = self.settings;
        let mut types = s.post_types();
        if types.is_empty() {
            types.push("post".into());
        }
        let mut out = String::new();
        for author in self.source.authors(&types)? {
            let time = mysql_timestamp(&author.last_post);
            out.push_str(&self.url(&author.url, time, s.frequency("auth"), s.priority("auth"))?);
        }
        Ok(out)
    }

    /// `build_taxonomies()`: `params` is the taxonomy and its page.
    fn taxonomy(&self, params: &str) -> Result<String, Error> {
        let s = self.settings;
        let (mut taxonomy, page) = match params.rsplit_once('-') {
            Some((_, last)) => (params.replace(&format!("-{last}"), ""), last),
            None => (params.to_string(), "1"),
        };
        let mut per = self.per_page;
        let number = php_int(page);
        let offset = if number == 0 {
            taxonomy = format!("{taxonomy}-{page}");
            per = 1000;
            0
        } else {
            u64::try_from(number - 1).unwrap_or(0).saturating_mul(per)
        };
        if !s.taxonomies().contains(&taxonomy) {
            return Ok(String::new());
        }
        let terms = self.source.terms(&taxonomy, offset, Some(per))?;
        let mut out = String::new();
        for term in terms.iter().filter(|t| t.taxonomy == taxonomy) {
            let newest = mysql_timestamp(&self.source.term_newest(term.id)?);
            let key = match taxonomy.as_str() {
                "category" => "cats",
                "post_tag" => "tags",
                other => other,
            };
            let Some(link) = self.source.term_link(term.id, &term.taxonomy)? else {
                continue;
            };
            out.push_str(&self.url(&link, newest, s.frequency(key), s.priority(key))?);
        }
        Ok(out)
    }
}

/// `intval()` of text: the leading digits, 0 for none.
fn php_int(text: &str) -> i64 {
    let digits: String = text.chars().take_while(char::is_ascii_digit).collect();
    digits.parse().unwrap_or(0)
}

/// `/^[0-9]{4}-[0-9]{2}$/`.
fn is_year_month(text: &str) -> bool {
    let bytes = text.as_bytes();
    bytes.len() == 7
        && bytes.iter().enumerate().all(|(i, b)| {
            if i == 4 {
                *b == b'-'
            } else {
                b.is_ascii_digit()
            }
        })
}

/// `get_xsl_url()` over the plugin's folder URL and the request's host.
pub fn xsl_url(plugin_url: &str, home: &str, host: &str) -> String {
    let secure = home.starts_with("https");
    let (scheme, other) = if secure {
        ("https://", "https://www.")
    } else {
        ("http://", "http://www.")
    };
    if host.starts_with("www.") {
        if !plugin_url.contains("www.") {
            return plugin_url.replace(scheme, other);
        }
    } else if plugin_url.contains("www.") {
        return plugin_url.replace("://www.", "://");
    }
    plugin_url.to_string()
}

#[cfg(test)]
mod tests;
