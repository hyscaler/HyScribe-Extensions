// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site (SDK 0.7): its rewrite rules and query var, the
//! sitemaps answered on `template_redirect`, core's sitemaps off, the
//! robots.txt lines on `robots_txt`, and the IndexNow ping on a published post.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::cell::RefCell;

use hyscribe_sdk::db::{self, Db, Field, Output, Results, prepare};
use hyscribe_sdk::{
    SdkError, Value, clock, context, format as wp, hooks, http, options, query, reads, rewrite,
    transients,
};

use crate::Callback;
use crate::json::{Json, parse};
use crate::php::gmdate;
use crate::ping;
use crate::robots;
use crate::route::{parse_options, required};
use crate::settings::Settings;
use crate::sitemap::{
    Archive, AuthorRow, Context, Error, Front, PostRow, Source, TermRow, xsl_url,
};

const PLUGIN_FOLDER: &str = "/wp-content/plugins/google-sitemap-generator/";
const XML: (&str, &str) = ("Content-Type", "text/xml; charset=utf-8");
const HTML: (&str, &str) = ("Content-Type", "text/html; charset=UTF-8");

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

fn unported(text: impl Into<String>) -> Error {
    Error::Unported(text.into())
}

fn sdk(error: SdkError) -> Error {
    unported(why(error))
}

/// The options `names` hold, in order, read in one go.
fn read(names: &[&str]) -> Result<Vec<Option<Value>>, SdkError> {
    names.iter().map(|name| options::get(name)).collect()
}

/// A read option as text, empty for none.
fn text(found: &[Option<Value>], at: usize) -> String {
    match found.get(at) {
        Some(Some(Value::Text(text))) => text.clone(),
        Some(Some(Value::Int(n))) => n.to_string(),
        _ => String::new(),
    }
}

/// The settings the stored `sm_options` holds.
fn settings_of(found: &[Option<Value>]) -> Result<Settings, String> {
    let stored = match found.first() {
        Some(Some(Value::Json(json))) => parse(json),
        _ => None,
    };
    Settings::load(stored.as_ref())
}

fn settings() -> Result<Settings, String> {
    settings_of(&read(&["sm_options"]).map_err(why)?)
}

/// The rewrite rules of `add_rewrite_rules()`, each with its query.
fn rules(name: &str) -> Vec<(String, String)> {
    let stems = [
        ".*-misc".to_string(),
        ".*-sitemap(?:\\d{1,4}|-misc)?".to_string(),
        format!("{name}(?:\\d{{1,4}}|-misc)?"),
    ];
    let mut found = Vec::new();
    for stem in &stems {
        for (extension, html) in [("\\.xml", ""), ("\\.html", ";html=true")] {
            for (gz, zip) in [("", ""), ("\\.gz", ";zip=true")] {
                let query = format!("index.php?xml_sitemap=params={html}{zip}");
                found.push((format!("{stem}{extension}{gz}$"), query));
            }
        }
    }
    found
}

pub(crate) fn init() -> Result<(), String> {
    // Options cannot be read in `init`, so the rules are those of the default name.
    for (regex, query) in rules("sitemap") {
        rewrite::add_rule(&regex, &query, true).map_err(why)?;
    }
    rewrite::add_query_var("xml_sitemap").map_err(why)?;
    let added = [
        ("template_redirect", Callback::Route, 1, true, 0),
        ("wp_sitemaps_enabled", Callback::CoreSitemaps, 10, false, 1),
        (
            "transition_post_status",
            Callback::Transition,
            9999,
            true,
            3,
        ),
        ("sm_ping", Callback::Ping, 10, true, 0),
        ("robots_txt", Callback::Robots, 99, false, 2),
    ];
    for (hook, callback, priority, action, args) in added {
        let done = if action {
            hooks::on_action(hook, callback, priority, args)
        } else {
            hooks::on_filter(hook, callback, priority, args)
        };
        done.map_err(why)?;
    }
    Ok(())
}

/// `wp_sitemaps_enabled`: core's sitemaps off, as the plugin takes their server away.
pub(crate) fn core_sitemaps(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Bool(false))
}

/// `using_mod_rewrite_permalinks()` of the stored structure.
fn pretty(structure: &str) -> bool {
    !structure.is_empty() && !structure.trim_start_matches('/').starts_with("index.php")
}

/// The path a request asks for, as `change_url_to_required()` reads it.
fn path(uri: &str, home: &str) -> String {
    let uri = uri.split(['?', '#']).next().unwrap_or_default();
    let prefix = home.split_once("://").map_or("", |(_, rest)| {
        rest.find('/')
            .map_or("", |at| rest.get(at..).unwrap_or_default())
    });
    let prefix = prefix.trim_end_matches('/');
    let relative = uri.strip_prefix(prefix).unwrap_or(uri);
    format!("{prefix}/{}", relative.trim_matches('/'))
}

fn respond(status: u16, headers: &[(&str, &str)], body: &[u8]) -> Result<Value, String> {
    rewrite::respond(status, headers, body).map_err(why)?;
    Ok(Value::Null)
}

/// `template_redirect` at 1: `do_template_redirect()`.
pub(crate) fn template_redirect(_: Vec<Value>) -> Result<Value, String> {
    let Some(var) = rewrite::query_var("xml_sitemap").filter(|v| !v.is_empty() && v != "0") else {
        return Ok(Value::Null);
    };
    let built = settings()
        .and_then(|settings| build(&settings, &var).map_err(|Error::Unported(reason)| reason));
    match built {
        Ok((xml, robots)) => {
            let mut headers = alloc::vec![XML];
            if robots {
                headers.push(("X-Robots-Tag", "index, follow"));
            }
            respond(200, &headers, xml.as_bytes())
        }
        // The visitor gets a 501 with no body, and the log the reason.
        Err(reason) => {
            respond(501, &[HTML], b"")?;
            Err(reason)
        }
    }
}

/// The sitemap a request asks for, and whether it asked for the HTML page.
fn build(settings: &Settings, var: &str) -> Result<(String, bool), Error> {
    let home = context::home_url("").map_err(sdk)?;
    let home = home.trim_end_matches('/');
    let uri = context::request_uri().map_err(sdk)?;
    let site = Site::new(settings);
    let asked = required(&path(&uri, home), &settings.name, |t| {
        site.taxonomy_exists(t)
    });
    let options = parse_options(asked.as_deref().unwrap_or(var));
    let found = read(&[
        "permalink_structure",
        "date_format",
        "time_format",
        "show_on_front",
        "page_on_front",
        "sm_cpages",
    ])
    .map_err(sdk)?;
    let structure = text(&found, 0);
    let now = clock::time().map_err(sdk)?;
    let date = format!("{} {}", text(&found, 1), text(&found, 2));
    let generated = gmdate(&date, now).map_err(Error::Unported)?;
    let front_id = match (text(&found, 3).as_str(), text(&found, 4)) {
        ("page", id) => id.parse().unwrap_or(0),
        _ => 0,
    };
    let host = home.split_once("://").map_or(home, |(_, rest)| rest);
    let host = host.split('/').next().unwrap_or_default();
    let plugin = xsl_url(&format!("{home}{PLUGIN_FOLDER}"), home, host);
    let style = format!("{plugin}sitemap.xsl");
    let context = Context {
        settings,
        source: &site,
        home,
        pretty: pretty(&structure),
        per_page: settings.links_page,
        now,
        generated: &generated,
        default_style: &style,
        front_id,
        options: &options,
    };
    let external = found.get(5).cloned().flatten();
    if external.is_some_and(|v| v != Value::Text(String::new()) && v != Value::Bool(false)) {
        return Err(unported("external pages are not ported"));
    }
    Ok((context.render()?, options.html_true))
}

/// The posts with a password one query reads: it answers whole posts.
const PART: u64 = 50;

/// The most posts with a password a sitemap leaves out.
const MOST: usize = 1000;

/// The site as `Source`: SQL through `[database]` and the SDK's reads.
struct Site<'a> {
    settings: &'a Settings,
    /// The posts with a password, by the post types they were read for.
    locked: RefCell<BTreeMap<String, Vec<u64>>>,
}

/// The prefixed names of the tables `names`.
fn tables(names: &[&str]) -> Result<Vec<Value>, Error> {
    names
        .iter()
        .map(|name| db::table(name).map(Value::Text).map_err(sdk))
        .collect()
}

fn int(n: u64) -> Value {
    Value::Int(i64::try_from(n).unwrap_or(i64::MAX))
}

/// The rows a statement selects as text, an error as `last_error` says it.
fn rows(sql: &str, args: &[Value]) -> Result<Vec<Vec<String>>, Error> {
    let mut db = Db::default();
    let found = db.get_results(prepare(sql, args), Output::ArrayN);
    if !db.last_error.is_empty() {
        return Err(unported(db.last_error));
    }
    Ok(numbered(found)
        .iter()
        .map(|row| {
            row.iter()
                .map(|f| {
                    f.as_ref()
                        .map(|b| String::from_utf8_lossy(b).into_owned())
                        .unwrap_or_default()
                })
                .collect()
        })
        .collect())
}

/// The rows of an `ARRAY_N` answer, none for any other shape.
fn numbered(found: Results) -> Vec<Vec<Field>> {
    match found {
        Results::Numbered(rows) => rows,
        _ => Vec::new(),
    }
}

fn number(text: &str) -> Result<u64, Error> {
    text.parse()
        .map_err(|_| unported(format!("{text:?} is not a number")))
}

/// A JSON list of strings.
fn strings(list: &[&str]) -> String {
    let quoted: Vec<String> = list
        .iter()
        .map(|text| hyscribe_sdk::json::string(text))
        .collect();
    format!("[{}]", quoted.join(","))
}

fn marks(n: usize) -> String {
    alloc::vec!["%d"; n].join(",")
}

impl<'a> Site<'a> {
    fn new(settings: &'a Settings) -> Site<'a> {
        Site {
            settings,
            locked: RefCell::default(),
        }
    }

    /// The published posts of `types` with a password. SQL may name
    /// `post_password` only with the grant that also opens the commenters'
    /// addresses, so `WP_Query` finds them.
    fn locked(&self, types: &[&str]) -> Result<Vec<u64>, Error> {
        let types = strings(types);
        if let Some(ids) = self.locked.borrow().get(&types) {
            return Ok(ids.clone());
        }
        let mut ids = Vec::new();
        loop {
            let found = query::Query::new()
                .var("post_type", &types)
                .var("post_status", "\"publish\"")
                .var("has_password", "true")
                .var("orderby", "\"ID\"")
                .var("posts_per_page", &PART.to_string())
                .var("offset", &ids.len().to_string())
                .var("ignore_sticky_posts", "true")
                .var("no_found_rows", "true")
                .posts()
                .map_err(sdk)?;
            ids.extend(found.posts.iter().map(|post| post.id));
            if ids.len() > MOST {
                return Err(unported(format!("more than {MOST} posts have a password")));
            }
            if (found.posts.len() as u64) < PART {
                break;
            }
        }
        self.locked.borrow_mut().insert(types, ids.clone());
        Ok(ids)
    }

    /// `p.post_password = ''` of posts of `types`, as an `AND` clause.
    fn open(&self, types: &[&str]) -> Result<(String, Vec<Value>), Error> {
        let ids = self.locked(types)?;
        if ids.is_empty() {
            return Ok((String::new(), Vec::new()));
        }
        let sql = format!(" AND p.ID NOT IN ({})", marks(ids.len()));
        Ok((sql, ids.into_iter().map(int).collect()))
    }

    /// The `AND` clauses of the settings' excluded posts and terms.
    fn excluded(&self, by_taxonomy: bool) -> Result<(String, Vec<Value>), Error> {
        let s = self.settings;
        let (mut sql, mut args) = (String::new(), Vec::new());
        if !s.exclude.is_empty() {
            sql.push_str(&format!(" AND p.ID NOT IN ({})", marks(s.exclude.len())));
            args.extend(s.exclude.iter().map(|id| int(*id)));
        }
        if !s.exclude_cats.is_empty() {
            let list = marks(s.exclude_cats.len());
            let inner = if by_taxonomy {
                list
            } else {
                format!("SELECT term_taxonomy_id FROM %i WHERE term_id IN ({list})")
            };
            sql.push_str(&format!(
                " AND ( p.ID NOT IN ( SELECT object_id FROM %i WHERE term_taxonomy_id IN ({inner})))"
            ));
            let names: &[&str] = if by_taxonomy {
                &["term_relationships"]
            } else {
                &["term_relationships", "term_taxonomy"]
            };
            args.extend(tables(names)?);
            args.extend(s.exclude_cats.iter().map(|id| int(*id)));
        }
        Ok((sql, args))
    }

    /// The `WHERE` of a type's published posts, its arguments after `%i`.
    fn published(&self, post_type: &str, by_taxonomy: bool) -> Result<(String, Vec<Value>), Error> {
        let (open, locked) = self.open(&[post_type])?;
        let (clauses, extra) = self.excluded(by_taxonomy)?;
        let sql = format!("WHERE p.post_type = %s AND p.post_status = 'publish'{open}{clauses}");
        let mut args = tables(&["posts"])?;
        args.push(Value::Text(post_type.into()));
        args.extend(locked);
        args.extend(extra);
        Ok((sql, args))
    }
}

impl Source for Site<'_> {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        wp::esc_url(url, None).map_err(sdk)
    }

    fn esc_url_raw(&self, url: &str) -> Result<String, Error> {
        if url.contains(';') && url.contains(['&', '\'']) {
            return Err(unported("esc_url_raw() of this address is not served"));
        }
        let shown = wp::esc_url(url, None).map_err(sdk)?;
        Ok(shown.replace("&#038;", "&").replace("&#039;", "'"))
    }

    fn blog_lastmod(&self) -> Result<i64, Error> {
        let mut types: Vec<String> = alloc::vec!["post".into(), "page".into()];
        types.extend(self.settings.custom_types.iter().cloned());
        let sql = format!(
            "SELECT MAX(post_modified_gmt) FROM %i WHERE post_status = 'publish' AND post_type IN ({})",
            alloc::vec!["%s"; types.len()].join(",")
        );
        let mut args = tables(&["posts"])?;
        args.extend(types.into_iter().map(Value::Text));
        let found = rows(&sql, &args)?;
        let last = found
            .first()
            .and_then(|r| r.first())
            .cloned()
            .unwrap_or_default();
        let time = crate::php::mysql_timestamp(&last);
        if time > clock::time().map_err(sdk)? + 300 {
            return Err(unported("a post modified in the future is not ported"));
        }
        Ok(time)
    }

    fn front(&self, id: u64) -> Result<Option<Front>, Error> {
        let post = query::get_post(id).map_err(sdk)?;
        Ok(post.map(|p| Front {
            modified_gmt: p.modified_gmt,
            date_gmt: p.date_gmt,
        }))
    }

    fn comment_total(&self) -> Result<u64, Error> {
        let found = rows(
            "SELECT COUNT(*) FROM %i WHERE comment_approved = '1'",
            &tables(&["comments"])?,
        )?;
        number(
            found
                .first()
                .and_then(|r| r.first())
                .map_or("0", String::as_str),
        )
    }

    fn type_summary(&self, post_type: &str, by_taxonomy: bool) -> Result<(u64, String), Error> {
        let (clause, args) = self.published(post_type, by_taxonomy)?;
        let sql = format!("SELECT COUNT(p.ID), MAX(p.post_modified_gmt) FROM %i p {clause}");
        let found = rows(&sql, &args)?;
        let row = found.first().cloned().unwrap_or_default();
        let count = number(row.first().map_or("0", String::as_str))?;
        Ok((count, row.get(1).cloned().unwrap_or_default()))
    }

    fn posts(&self, post_type: &str, offset: u64, limit: u64) -> Result<Vec<PostRow>, Error> {
        let (clause, mut args) = self.published(post_type, false)?;
        args.extend([int(offset), int(limit)]);
        let sql = format!(
            "SELECT p.ID, p.post_modified_gmt, p.post_date_gmt, p.comment_count FROM %i p {clause} ORDER BY p.post_date_gmt ASC LIMIT %d, %d"
        );
        let mut found = Vec::new();
        for row in rows(&sql, &args)? {
            let [id, modified_gmt, date_gmt, count] = row.as_slice() else {
                return Err(unported("a post row is short"));
            };
            let id = number(id)?;
            found.push(PostRow {
                id,
                permalink: reads::get_permalink(id).map_err(sdk)?,
                modified_gmt: modified_gmt.clone(),
                date_gmt: date_gmt.clone(),
                comment_count: number(count)?,
            });
        }
        Ok(found)
    }

    fn authors(&self, types: &[String]) -> Result<Vec<AuthorRow>, Error> {
        let named: Vec<&str> = types.iter().map(String::as_str).collect();
        let (open, locked) = self.open(&named)?;
        let sql = format!(
            "SELECT u.ID, MAX(p.post_modified_gmt) FROM %i u, %i p WHERE p.post_author = u.ID AND p.post_status = 'publish' AND p.post_type IN ({}){open} GROUP BY u.ID, u.user_nicename",
            alloc::vec!["%s"; types.len()].join(",")
        );
        let mut args = tables(&["users", "posts"])?;
        args.extend(types.iter().cloned().map(Value::Text));
        args.extend(locked);
        let mut found = Vec::new();
        for row in rows(&sql, &args)? {
            let id = number(row.first().map_or("", String::as_str))?;
            found.push(AuthorRow {
                last_post: row.get(1).cloned().unwrap_or_default(),
                url: reads::get_author_posts_url(id).map_err(sdk)?,
            });
        }
        Ok(found)
    }

    fn terms(
        &self,
        taxonomy: &str,
        offset: u64,
        limit: Option<u64>,
    ) -> Result<Vec<TermRow>, Error> {
        let excluded = if self.settings.exclude_cats.is_empty() {
            String::new()
        } else {
            let ids: Vec<String> = self
                .settings
                .exclude_cats
                .iter()
                .map(u64::to_string)
                .collect();
            format!(",{},", ids.join(","))
        };
        let sql = "SELECT t.term_id, tt.taxonomy FROM %i AS t INNER JOIN %i AS tt WHERE tt.taxonomy = %s AND tt.term_id = t.term_id AND tt.count != 0 AND %s NOT LIKE CONCAT( %s, tt.term_id, %s ) ORDER BY t.name ASC LIMIT %d OFFSET %d";
        let mut args = tables(&["terms", "term_taxonomy"])?;
        args.extend([
            Value::Text(taxonomy.into()),
            Value::Text(excluded),
            Value::from("%,"),
            Value::from(",%"),
            Value::Int(limit.map_or(i64::MAX, |l| i64::try_from(l).unwrap_or(i64::MAX))),
            int(offset),
        ]);
        rows(sql, &args)?
            .iter()
            .map(|row| {
                Ok(TermRow {
                    id: number(row.first().map_or("", String::as_str))?,
                    taxonomy: row.get(1).cloned().unwrap_or_default(),
                })
            })
            .collect()
    }

    fn term_link(&self, id: u64, taxonomy: &str) -> Result<Option<String>, Error> {
        reads::get_term_link(id, taxonomy).map_err(sdk)
    }

    fn term_newest(&self, id: u64) -> Result<String, Error> {
        let sql = "SELECT MAX(p.post_date_gmt) FROM %i p INNER JOIN %i tr ON p.ID = tr.object_id INNER JOIN %i tt ON tr.term_taxonomy_id = tt.term_taxonomy_id WHERE tt.term_id = %d AND p.post_status = 'publish' AND p.post_date_gmt > '0000-00-00 00:00:00'";
        let mut args = tables(&["posts", "term_relationships", "term_taxonomy"])?;
        args.push(int(id));
        Ok(rows(sql, &args)?
            .first()
            .and_then(|r| r.first())
            .cloned()
            .unwrap_or_default())
    }

    fn archives(&self) -> Result<Vec<Archive>, Error> {
        Err(unported("get_month_link() is not served to an extension"))
    }

    fn custom_archives(&self) -> Result<Vec<(String, String)>, Error> {
        Err(unported(
            "get_post_type_archive_link() is not served to an extension",
        ))
    }

    fn taxonomy_exists(&self, name: &str) -> bool {
        matches!(name, "category" | "post_tag" | "post_format")
            || self.settings.in_tax.iter().any(|t| t == name)
    }
}

/// `robots_txt` at 99: the fence and the sitemap lines.
pub(crate) fn robots_txt(args: Vec<Value>) -> Result<Value, String> {
    let output = args
        .first()
        .and_then(Value::text)
        .unwrap_or_default()
        .to_string();
    let public = args.get(1).cloned().unwrap_or(Value::Null);
    // An error the host logs leaves robots.txt as it was.
    let settings = settings()?;
    if !settings.robots {
        return Ok(Value::Text(output));
    }
    let home = context::home_url("").map_err(why)?;
    let esc = |url: &str| wp::esc_url(url, None).unwrap_or_default();
    Ok(Value::Text(robots::filter(
        &output, &public, &settings, &home, esc,
    )))
}

/// `transition_post_status` at 9999: a published post is pinged soon.
pub(crate) fn transition(args: Vec<Value>) -> Result<Value, String> {
    if args.first().and_then(Value::text) != Some("publish") {
        return Ok(Value::Null);
    }
    let id = match args.get(2) {
        Some(Value::Json(json)) => parse(json).and_then(|p| match p.get("ID") {
            Some(Json::Number(n)) => n.parse::<i64>().ok(),
            _ => None,
        }),
        _ => None,
    };
    let Some(id) = id else {
        return Ok(Value::Null);
    };
    transients::set("sm_ping_post_id", &Value::Int(id), 120).map_err(why)?;
    let at = clock::time().map_err(why)? + 5;
    hyscribe_sdk::cron::schedule(at, None, "sm_ping", &[]).map_err(why)?;
    Ok(Value::Null)
}

/// `sm_ping`: `send_ping()` to IndexNow, for the sitemap and the post's.
pub(crate) fn ping(_: Vec<Value>) -> Result<Value, String> {
    let found = read(&[
        "sm_options",
        "gsg_indexnow-admin_api_key",
        "permalink_structure",
    ])
    .map_err(why)?;
    let settings = settings_of(&found)?;
    if !settings.ping {
        return Ok(Value::Null);
    }
    let Some(Some(Value::Text(stored))) = found.get(1) else {
        return Ok(Value::Null);
    };
    let Some(key) = decode(stored) else {
        return Ok(Value::Null);
    };
    let home = context::home_url("").map_err(why)?;
    let home = home.trim_end_matches('/');
    let pretty = pretty(&text(&found, 2));
    let mut urls = alloc::vec![ping::sitemap_url(home, pretty, &settings.name)];
    if let Some(Value::Int(id)) = transients::get("sm_ping_post_id").map_err(why)? {
        let post = u64::try_from(id)
            .ok()
            .map(query::get_post)
            .transpose()
            .map_err(why)?
            .flatten();
        if let Some(post) = post {
            let name = &settings.name;
            urls.extend(ping::post_url(
                home,
                pretty,
                name,
                &post.post_type,
                &post.modified_gmt,
                &post.date_gmt,
            ));
        }
        transients::delete("sm_ping_post_id").map_err(why)?;
    }
    let headers = [
        ("Content-Type", "application/json"),
        ("X-Source-Info", ping::SOURCE_INFO),
    ];
    for url in urls {
        let body = ping::body(home, &key, &url);
        http::send("POST", ping::ENDPOINT, &headers, body.as_bytes(), 5).map_err(why)?;
    }
    Ok(Value::Null)
}

/// `base64_decode()` of the stored key, none when it is not base64 text.
fn decode(stored: &str) -> Option<String> {
    let mut bits = 0u32;
    let mut count = 0;
    let mut out = Vec::new();
    for c in stored.trim_end_matches('=').bytes() {
        let value = match c {
            b'A'..=b'Z' => c - b'A',
            b'a'..=b'z' => c - b'a' + 26,
            b'0'..=b'9' => c - b'0' + 52,
            b'+' => 62,
            b'/' => 63,
            _ => return None,
        };
        bits = (bits << 6) + u32::from(value);
        count += 6;
        if count >= 8 {
            count -= 8;
            out.push((bits >> count).to_le_bytes()[0]);
        }
    }
    String::from_utf8(out).ok().filter(|k| !k.is_empty())
}

#[cfg(test)]
mod tests;
