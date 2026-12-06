// SPDX-License-Identifier: AGPL-3.0-or-later

//! The rows of Yoast's sitemaps on a site, read as its providers read
//! them: posts, term dates and authors through `[database]`, links, terms
//! and post meta through the SDK. What the host does not serve yet is
//! refused: attachments, the uploads folder and other users' meta writes.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::num::NonZeroU64;

use hyscribe_sdk::db::{self, Db, prepare};
use hyscribe_sdk::{ObjectKind, Value, auth, context, format as wp, meta, query, reads};

use super::{AuthorRow, Error, PostRow, Rows, Site, Taxonomy, TermRow, Type};
use crate::images::{Gallery, Media, Parser, php_int};
use crate::json::{Parsed, parse};
use crate::live::{field, own_settings};

/// `wpseo_sitemap_entries_per_page`, unfiltered.
const MAX: u64 = 1000;

/// The post types Yoast lists with its default settings, attachments off.
const TYPES: [&str; 2] = ["post", "page"];

/// The post types WordPress registers whose posts no sitemap lists.
const OTHER_TYPES: [&str; 14] = [
    "attachment",
    "revision",
    "nav_menu_item",
    "custom_css",
    "customize_changeset",
    "oembed_cache",
    "user_request",
    "wp_block",
    "wp_template",
    "wp_template_part",
    "wp_global_styles",
    "wp_navigation",
    "wp_font_family",
    "wp_font_face",
];

/// The taxonomies Yoast lists with its default settings.
const TAXONOMIES: [&str; 2] = ["category", "post_tag"];

/// The taxonomies WordPress registers that no sitemap lists, post formats
/// being noindex in Yoast's defaults.
const OTHER_TAXONOMIES: [&str; 6] = [
    "post_format",
    "nav_menu",
    "link_category",
    "wp_theme",
    "wp_template_part_area",
    "wp_pattern_category",
];

fn unported(why: impl Into<String>) -> Error {
    Error::Unported(why.into())
}

fn sdk(error: hyscribe_sdk::SdkError) -> Error {
    unported(crate::live::why(error))
}

fn table(name: &str) -> Result<Value, Error> {
    db::table(name).map(Value::Text).map_err(sdk)
}

/// The prefixed names of the tables the sitemaps read, as `%i` arguments.
struct Tables {
    posts: Value,
    term_relationships: Value,
    term_taxonomy: Value,
    users: Value,
    usermeta: Value,
}

impl Tables {
    fn read() -> Result<Self, Error> {
        let names = [
            "posts",
            "term_relationships",
            "term_taxonomy",
            "users",
            "usermeta",
        ];
        let found = names
            .map(table)
            .into_iter()
            .collect::<Result<Vec<_>, _>>()?;
        let mut found = found.into_iter();
        let mut next = || found.next().unwrap_or(Value::Null);
        Ok(Self {
            posts: next(),
            term_relationships: next(),
            term_taxonomy: next(),
            users: next(),
            usermeta: next(),
        })
    }
}

fn int(n: u64) -> Value {
    Value::Int(i64::try_from(n).unwrap_or(i64::MAX))
}

fn text(field: &Option<Vec<u8>>) -> String {
    field
        .as_ref()
        .map(|bytes| String::from_utf8_lossy(bytes).into_owned())
        .unwrap_or_default()
}

/// The first field of each row `sql` selects, as text.
fn column(sql: &str, args: &[Value]) -> Result<Vec<String>, Error> {
    let mut db = Db::default();
    let found = db.get_col(prepare(sql, args), 0);
    if !db.last_error.is_empty() {
        return Err(unported(db.last_error));
    }
    Ok(found.iter().map(text).collect())
}

/// The first field `sql` selects, empty for none.
fn first(sql: &str, args: &[Value]) -> Result<String, Error> {
    Ok(column(sql, args)?.into_iter().next().unwrap_or_default())
}

/// The first field of each row `sql` selects, as whole numbers.
fn ids(sql: &str, args: &[Value]) -> Result<Vec<u64>, Error> {
    column(sql, args)?.iter().map(|id| number(id)).collect()
}

/// A whole number the database answered.
fn number(text: &str) -> Result<u64, Error> {
    text.parse()
        .map_err(|_| unported(format!("the number {text} is not ported")))
}

/// What the parser and the renderer ask the host: attachments and the
/// uploads folder are not served to an extension yet.
pub(crate) struct Host;

impl super::Host for Host {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        wp::esc_url(url, None).map_err(sdk)
    }
}

fn unserved(what: &str) -> Error {
    unported(format!("{what} is not served to an extension yet"))
}

impl Media for Host {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        // The display context's entity fixes, which the attribute one skips, need `;`.
        if url.contains(';') && url.contains(['&', '\'']) {
            return Err(unported("esc_url in the attribute context is not served"));
        }
        let shown = wp::esc_url(url, None).map_err(sdk)?;
        Ok(shown.replace("&#038;", "&").replace("&#039;", "'"))
    }

    fn has_status(&self, _: u64) -> Result<bool, Error> {
        Err(unserved("get_post_status() of an attachment"))
    }

    fn image_url(&self, _: u64) -> Result<String, Error> {
        Err(unserved("wp_upload_dir()"))
    }

    fn attachments(&self, _: &Gallery) -> Result<Vec<u64>, Error> {
        Err(unserved("a gallery's attachments"))
    }
}

/// `update_user_meta()` of another user, which SDK 0.8 brings.
fn update_user_meta(_user: u64, _key: &str, _value: u64) -> Result<(), Error> {
    Err(unserved("update_user_meta() of another user"))
}

/// `get_option( $name )` as text.
fn option(name: &str) -> Result<String, Error> {
    let sql = "SELECT option_value FROM %i WHERE option_name = %s";
    first(sql, &[table("options")?, Value::Text(name.into())])
}

/// The site, as the router and the URL helper give it.
pub(crate) fn site() -> Result<Site, Error> {
    if auth::current_user() != 0 {
        return Err(unported("a sitemap for a signed in user is not ported"));
    }
    let structure = option("permalink_structure")?;
    if structure.contains("index.php") {
        return Err(unported("index permalinks are not ported"));
    }
    let home = context::home_url("").map_err(sdk)?;
    let path = crate::url::wp_parse_url(&home).and_then(|parts| parts.path);
    let bare = home.trim_end_matches(['/', '\\']);
    let front_home = match (path.as_deref(), structure.ends_with('/')) {
        (Some("/"), _) => home.clone(),
        (None, _) | (Some(_), true) => format!("{bare}/"),
        (Some(_), false) => bare.to_string(),
    };
    let id =
        |name: &str| -> Result<u64, Error> { Ok(php_int(&option(name)?)?.max(0).unsigned_abs()) };
    Ok(Site {
        base: context::home_url("/").map_err(sdk)?,
        show_on_front: option("show_on_front")?,
        page_on_front: id("page_on_front")?,
        page_for_posts: id("page_for_posts")?,
        home,
        front_home,
        max: NonZeroU64::MIN.saturating_add(MAX - 1),
    })
}

/// Refuses a site with public post types or taxonomies the port does not
/// know of, which another extension may have registered.
fn known(sql: &str, table: &Value, known: &[&str]) -> Result<(), Error> {
    for found in column(sql, core::slice::from_ref(table))? {
        if !known.contains(&found.as_str()) {
            return Err(unported(format!("{found} is not ported")));
        }
    }
    Ok(())
}

/// The first value of a post's meta `key` as text.
fn post_meta(id: u64, key: &str) -> Result<String, Error> {
    let values = meta::get(ObjectKind::Post, id, key).map_err(sdk)?;
    Ok(match values.first() {
        Some(Value::Text(value)) => value.clone(),
        _ => String::new(),
    })
}

/// The first value of each of a post's meta `keys` as text.
fn post_metas(id: u64, keys: &[&str]) -> Result<Vec<String>, Error> {
    keys.iter().map(|key| post_meta(id, key)).collect()
}

/// `WPSEO_Meta::get_value()` of a Yoast setting of a post.
fn yoast_meta(id: u64, key: &str) -> Result<String, Error> {
    post_meta(id, &format!("_yoast_wpseo_{key}"))
}

/// A post of a sitemap, as `get_post()` gives it.
fn post_row(parser: &Parser<'_>, id: u64) -> Result<Option<PostRow>, Error> {
    let Some(post) = query::get_post(id).map_err(sdk)? else {
        return Ok(None);
    };
    let keys = [
        "_thumbnail_id",
        "_yoast_wpseo_meta-robots-noindex",
        "_yoast_wpseo_canonical",
    ];
    let mut metas = post_metas(id, &keys)?;
    let canonical = metas.pop().unwrap_or_default();
    let noindex = metas.pop().unwrap_or_default();
    let thumbnail = php_int(&metas.pop().unwrap_or_default())?
        .max(0)
        .unsigned_abs();
    Ok(Some(PostRow {
        id,
        loc: reads::get_permalink(id)
            .map_err(sdk)?
            .ok_or_else(|| unported(format!("post {id} has no permalink")))?,
        noindex: noindex == "1",
        canonical,
        images: parser.post_images(id, thumbnail, &post.content, &Host)?,
        modified_gmt: post.modified_gmt,
        date_gmt: post.date_gmt,
    }))
}

/// The `WHERE` of `get_sql_where_clause()` for a post type, after `%i`.
const WHERE: &str = "WHERE post_status IN ('publish') AND post_type = %s AND post_password = '' AND post_date != '0000-00-00 00:00:00'";

/// A post type's rows for the index (`page` 0) or a page of its sitemap.
fn post_type(site: &Site, tables: &Tables, name: &str, page: u64) -> Result<Type, Error> {
    let posts = tables.posts.clone();
    let ty = Value::Text(name.into());
    let both = [posts.clone(), ty.clone()];
    let count = number(&first(&format!("SELECT COUNT(ID) FROM %i {WHERE}"), &both)?)?;
    let last = "SELECT MAX(post_modified_gmt) FROM %i WHERE post_status IN ('publish', 'inherit') AND post_type = %s";
    let max = site.max.get();
    let mut found = Type {
        name: name.to_string(),
        count,
        last_modified: first(last, &both)?,
        ..Type::default()
    };
    if page == 0 && count > max {
        let sql =
            "SELECT post_modified_gmt FROM %i WHERE post_status IN ('publish') AND post_type = %s";
        found.modified = column(sql, &both)?;
    }
    if page > 0 {
        let parser = Parser::new(&site.home);
        let steps = max.min(100);
        let mut offset = (page - 1).saturating_mul(max);
        let total = offset.saturating_add(max).min(count);
        let sql =
            format!("SELECT ID FROM %i {WHERE} ORDER BY post_modified ASC LIMIT %d OFFSET %d");
        while total > offset {
            let args = [posts.clone(), ty.clone(), int(steps), int(offset)];
            for id in ids(&sql, &args)? {
                found.rows.extend(post_row(&parser, id)?);
            }
            offset += steps;
        }
    }
    if name == "post" {
        found.archive = match site.show_on_front.as_str() {
            "posts" => Some(site.front_home.clone()),
            _ if site.page_for_posts == 0 => None,
            _ if yoast_meta(site.page_for_posts, "meta-robots-noindex")? == "1" => None,
            _ => reads::get_permalink(site.page_for_posts).map_err(sdk)?,
        };
    }
    Ok(found)
}

/// `get_terms()` of a taxonomy's terms with posts, `number` from `offset`.
fn terms(taxonomy: &str, fields: &str, offset: u64, number: u64) -> Result<Vec<Parsed>, Error> {
    let args = format!(
        "{{\"taxonomy\":\"{taxonomy}\",\"hide_empty\":true,\"fields\":\"{fields}\",\"offset\":{offset},\"number\":{number}}}"
    );
    let found = match reads::get_terms(&args).map_err(sdk)? {
        Value::Json(json) => parse(&json),
        _ => None,
    };
    match found {
        Some(Parsed::List(terms)) => Ok(terms),
        Some(Parsed::Map(terms)) => Ok(terms.into_iter().map(|(_, term)| term).collect()),
        _ => Err(unported(format!("the terms of {taxonomy} are not a list"))),
    }
}

/// The ID a JSON list of `get_terms()` gives.
fn term_id(term: &Parsed) -> Result<u64, Error> {
    match term {
        Parsed::Number(id) => number(id),
        object => number(&field(object, "term_id")),
    }
}

/// A taxonomy's rows for the index (`page` 0) or a page of its sitemap.
fn taxonomy(site: &Site, tables: &Tables, name: &str, page: u64) -> Result<Taxonomy, Error> {
    let max = site.max.get();
    let mut found = Taxonomy {
        name: name.to_string(),
        ..Taxonomy::default()
    };
    let tables = [
        tables.posts.clone(),
        tables.term_relationships.clone(),
        tables.term_taxonomy.clone(),
    ];
    if page == 0 {
        let mut ids = Vec::new();
        loop {
            let listed = terms(name, "ids", ids.len() as u64, MAX)?;
            for id in &listed {
                ids.push(term_id(id)?);
            }
            if (listed.len() as u64) < MAX {
                break;
            }
        }
        // `WP_Query` adds a category's children, which a later page may hold.
        if ids.len() as u64 > max {
            return Err(unported(
                "a taxonomy of more than one sitemap is not ported",
            ));
        }
        found.count = ids.len() as u64;
        if !ids.is_empty() {
            let marks = ids.iter().map(|_| "%d").collect::<Vec<_>>().join(", ");
            let sql = format!(
                "SELECT p.post_modified_gmt FROM %i AS p INNER JOIN %i AS tr ON tr.object_id = p.ID INNER JOIN %i AS tt ON tt.term_taxonomy_id = tr.term_taxonomy_id WHERE tt.taxonomy = %s AND tt.term_id IN ({marks}) AND p.post_type = 'post' AND p.post_status = 'publish' GROUP BY p.ID ORDER BY p.post_modified DESC LIMIT 1"
            );
            let mut args = tables.to_vec();
            args.push(Value::Text(name.into()));
            args.extend(ids.iter().map(|id| int(*id)));
            let mut date = first(&sql, &args)?;
            if date.is_empty() {
                let last = "SELECT MAX(post_modified_gmt) FROM %i WHERE post_status IN ('publish', 'inherit') AND post_type = 'post'";
                date = first(last, &tables[..1])?;
            }
            found.dates.push(date);
        }
        return Ok(found);
    }
    let parser = Parser::new(&site.home);
    let sql = "SELECT MAX(p.post_modified_gmt) FROM %i AS p INNER JOIN %i AS term_rel ON term_rel.object_id = p.ID INNER JOIN %i AS term_tax ON term_tax.term_taxonomy_id = term_rel.term_taxonomy_id AND term_tax.taxonomy = %s AND term_tax.term_id = %d WHERE p.post_status IN ('publish', 'inherit') AND p.post_password = ''";
    for term in terms(name, "all", (page - 1).saturating_mul(max), max)? {
        let id = term_id(&term)?;
        if own_settings(name, id) {
            return Err(unported("a term with settings of its own is not ported"));
        }
        let mut args = tables.to_vec();
        args.extend([Value::Text(name.into()), int(id)]);
        found.terms.push(TermRow {
            loc: reads::get_term_link(id, name)
                .map_err(sdk)?
                .ok_or_else(|| unported(format!("term {id} has no link")))?,
            modified: first(sql, &args)?,
            noindex: false,
            canonical: String::new(),
            images: parser.term_images(&field(&term, "description"), &Host)?,
        });
    }
    Ok(found)
}

/// The users with published posts that Yoast lists, as `get_users()`
/// joins them for its meta query.
const AUTHORS: &str = "SELECT u.ID FROM %i AS u INNER JOIN %i AS m ON u.ID = m.user_id AND m.meta_key = '_yoast_wpseo_profile_updated' LEFT JOIN %i AS n ON u.ID = n.user_id AND n.meta_key = 'wpseo_noindex_author' WHERE u.ID IN (SELECT post_author FROM %i WHERE post_status = 'publish' AND post_type IN ('post')) AND (n.user_id IS NULL OR n.meta_value != 'on') ORDER BY m.meta_value + 0 DESC";

/// The authors for the index (`page` 0, all of them) or a page of their
/// sitemap, the latest updated first, after `update_user_meta()` gives
/// those without one the time.
fn authors(site: &Site, tables: &Tables, page: u64) -> Result<Vec<AuthorRow>, Error> {
    let Tables {
        posts,
        users,
        usermeta,
        ..
    } = tables;
    if page == 0 {
        let sql = "SELECT u.ID FROM %i AS u LEFT JOIN %i AS m ON u.ID = m.user_id AND m.meta_key = '_yoast_wpseo_profile_updated' WHERE m.user_id IS NULL AND u.ID IN (SELECT post_author FROM %i WHERE post_status = 'publish' AND post_type IN ('post'))";
        let now = hyscribe_sdk::clock::time().map_err(sdk)?;
        for id in ids(sql, &[users.clone(), usermeta.clone(), posts.clone()])? {
            update_user_meta(id, "_yoast_wpseo_profile_updated", now.unsigned_abs())?;
        }
    }
    let mut args = alloc::vec![
        users.clone(),
        usermeta.clone(),
        usermeta.clone(),
        posts.clone()
    ];
    let limit = match page {
        0 => "",
        _ => {
            let max = site.max.get();
            args.extend([int(max), int((page - 1).saturating_mul(max))]);
            " LIMIT %d OFFSET %d"
        }
    };
    let mut found: Vec<AuthorRow> = Vec::new();
    let mut seen = Vec::new();
    for id in ids(&format!("{AUTHORS}{limit}"), &args)? {
        if seen.contains(&id) {
            return Err(unported(format!(
                "user {id} with two update times is not ported"
            )));
        }
        seen.push(id);
        let updated = match reads::get_user_meta(id, "_yoast_wpseo_profile_updated").map_err(sdk)? {
            Value::Text(time) => number(&time)?,
            other => return Err(unported(format!("the update time {other:?} is not ported"))),
        };
        found.push(AuthorRow {
            loc: match page {
                0 => String::new(),
                _ => reads::get_author_posts_url(id).map_err(sdk)?,
            },
            updated,
        });
    }
    Ok(found)
}

/// The rows the sitemap `name` needs: every type's, taxonomy's and the
/// authors' counts and dates for the index (`1`), else the page's rows.
pub(crate) fn rows(site: &Site, name: &str, page: u64) -> Result<Rows, Error> {
    let types = "SELECT DISTINCT post_type FROM %i WHERE post_status IN ('publish', 'inherit')";
    let known_types: Vec<&str> = TYPES.iter().chain(&OTHER_TYPES).copied().collect();
    let tables = Tables::read()?;
    known(types, &tables.posts, &known_types)?;
    let taxonomies = "SELECT DISTINCT taxonomy FROM %i";
    let known_taxonomies: Vec<&str> = TAXONOMIES
        .iter()
        .chain(&OTHER_TAXONOMIES)
        .copied()
        .collect();
    known(taxonomies, &tables.term_taxonomy, &known_taxonomies)?;
    let index = name == "1";
    let page = if index { 0 } else { page };
    let mut rows = Rows::default();
    for ty in TYPES.iter().filter(|ty| index || **ty == name) {
        rows.types.push(post_type(site, &tables, ty, page)?);
    }
    for tax in TAXONOMIES.iter().filter(|tax| index || **tax == name) {
        rows.taxonomies.push(taxonomy(site, &tables, tax, page)?);
    }
    if index || name == "author" {
        rows.authors = authors(site, &tables, page)?;
    }
    if site.page_on_front > 0 && name == "page" {
        rows.front = post_row(&Parser::new(&site.home), site.page_on_front)?;
    }
    Ok(rows)
}

#[cfg(test)]
mod tests;
