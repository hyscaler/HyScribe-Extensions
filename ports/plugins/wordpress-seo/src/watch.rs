// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's indexable watchers (`src/integrations/watchers`): a saved or
//! deleted post, term or user, or a changed setting, rebuilds or removes
//! its row of `yoast_indexable`, and a saved post its primary category
//! (`Primary_Term_Watcher`). Only save hooks write, never a page view. An
//! object the port refuses loses its row, so Yoast's indexing builds it
//! again after a switch back. Off ([`WATCHING`]) until the host fires them.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db, Prepared, prepare};
use hyscribe_sdk::{ObjectKind, Value, clock, context, cron, format as wp, meta, query, reads};

use crate::Callback;
use crate::activation::CLEANUP;
use crate::indexable::{self, Indexable, Options};
use crate::json::Parsed;
use crate::live::{field, own_settings, stored, why};

/// Whether the watchers are added: not until the host fires save hooks.
pub(crate) const WATCHING: bool = false;

/// Each watcher's hook, callback, priority and accepted arguments.
pub(crate) const WATCHERS: [(&str, Callback, i32, u32); 13] = [
    // `PHP_INT_MAX` in Yoast.
    ("wp_insert_post", Callback::SavedPost, i32::MAX, 1),
    ("delete_post", Callback::DeletedPost, 10, 1),
    ("save_post", Callback::SavedPrimaryTerms, i32::MAX, 1),
    ("delete_post", Callback::DeletedPrimaryTerms, 10, 1),
    ("created_term", Callback::SavedTerm, i32::MAX, 1),
    ("edited_term", Callback::SavedTerm, i32::MAX, 1),
    ("delete_term", Callback::DeletedTerm, i32::MAX, 1),
    ("user_register", Callback::SavedUser, i32::MAX, 1),
    ("profile_update", Callback::SavedUser, i32::MAX, 1),
    ("deleted_user", Callback::DeletedUser, 10, 2),
    ("update_option_wpseo_titles", Callback::General, 10, 0),
    ("update_option_blog_public", Callback::General, 10, 0),
    ("update_option_blogdescription", Callback::General, 10, 0),
];

/// What the builders read of a site, from the host.
pub(crate) trait Source: Options {
    fn site(&self) -> Result<indexable::Site, String>;
    /// The public posts' dates, for the home page.
    fn dates(&self) -> Result<indexable::Dates, String>;
    /// A post and its parents, nearest first.
    fn post(&self, id: u64) -> Result<(indexable::Post, Vec<u64>), String>;
    /// A term and its parents, nearest first.
    fn term(&self, id: u64) -> Result<(indexable::Term, Vec<u64>), String>;
    /// A user, but for what the table answers.
    fn user(&self, id: u64) -> Result<indexable::User, String>;
    /// `get_post_type()`: none for no post.
    fn post_type(&self, id: u64) -> Result<Option<String>, String>;
    /// `WPSEO_Meta::get_value( 'primary_' . $taxonomy, $id )`.
    fn primary_term(&self, id: u64, taxonomy: &str) -> Result<String, String>;
}

/// The writes and reads of Yoast's tables, and its cleanup's event.
pub(crate) trait Table {
    /// The row of an object, by type, subtype and id.
    fn find(
        &mut self,
        kind: &str,
        sub: Option<&str>,
        id: Option<u64>,
    ) -> Result<Option<u64>, String>;
    /// Writes `row` over `existing` or as a new one: its id.
    fn save(&mut self, row: &Indexable, existing: Option<u64>) -> Result<u64, String>;
    /// Replaces the ancestors of `id`: each ancestor's row and depth.
    fn ancestors(&mut self, id: u64, ancestors: &[(u64, usize)]) -> Result<(), String>;
    /// Removes a row; a post's with its ancestors and links, and the
    /// incoming link counts of the rows it linked to.
    fn remove(&mut self, id: u64, post: bool) -> Result<(), String>;
    /// `maybe_reassign_user_indexables()`.
    fn reassign(&mut self, from: u64, to: u64) -> Result<(), String>;
    /// `Author_Archive_Helper::author_has_public_posts()`.
    fn public_posts(&mut self, author: u64) -> Result<Option<bool>, String>;
    /// Sets the `has_public_posts` of row `id`.
    fn set_public_posts(&mut self, id: u64, public: Option<bool>) -> Result<(), String>;
    /// The `yoast_primary_term` row of a post and taxonomy.
    fn primary(&mut self, post: u64, taxonomy: &str) -> Result<Option<u64>, String>;
    /// Writes the primary term over `existing` or as a new row.
    fn save_primary(
        &mut self,
        existing: Option<u64>,
        post: u64,
        term: &str,
        taxonomy: &str,
    ) -> Result<(), String>;
    /// Removes a `yoast_primary_term` row.
    fn remove_primary(&mut self, id: u64) -> Result<(), String>;
    /// Schedules the indexables cleanup in five minutes, unless one is due.
    fn clean_up_later(&mut self) -> Result<(), String>;
}

/// Saves a built row, or removes the object's row when there is none or
/// the port refused it; then the ancestors of a post or term, by `parents`.
fn keep(
    table: &mut dyn Table,
    key: (&str, u64),
    built: Result<Option<Indexable>, String>,
    parents: Option<&[u64]>,
) -> Result<(), String> {
    let (kind, object) = key;
    let existing = table.find(kind, None, Some(object))?;
    let Ok(Some(row)) = built else {
        return match existing {
            Some(id) => table.remove(id, kind == "post"),
            None => Ok(()),
        };
    };
    let id = table.save(&row, existing)?;
    let Some(parents) = parents else {
        return Ok(());
    };
    let mut ancestors = Vec::new();
    for (ancestor, depth) in indexable::ancestors(parents) {
        let found = match ancestor {
            0 => Some(0),
            ancestor => table.find(kind, None, Some(ancestor))?,
        };
        // Yoast leaves out an ancestor without a row.
        if let Some(found) = found {
            ancestors.push((found, depth));
        }
    }
    table.ancestors(id, &ancestors)
}

/// `update_has_public_posts()` of a post's author, whose row is built
/// when it has none, and `reschedule_cleanup_if_author_has_no_posts()`.
fn author(site: &dyn Source, table: &mut dyn Table, author: Option<u64>) -> Result<(), String> {
    let Some(author) = author else {
        return Ok(());
    };
    match table.find("user", None, Some(author))? {
        Some(row) => {
            let public = table.public_posts(author)?;
            table.set_public_posts(row, public)?;
            match public {
                Some(false) => table.clean_up_later(),
                _ => Ok(()),
            }
        }
        None => saved_user(site, table, author),
    }
}

/// `Indexable_Post_Watcher::build_indexable()`.
pub(crate) fn saved_post(site: &dyn Source, table: &mut dyn Table, id: u64) -> Result<(), String> {
    let read = site.post(id);
    let parents = read
        .as_ref()
        .map(|(_, parents)| parents.clone())
        .unwrap_or_default();
    let writer = read.as_ref().ok().map(|(post, _)| post.author);
    let built = read.and_then(|(post, _)| indexable::post(&post, &site.site()?));
    keep(table, ("post", id), built, Some(&parents))?;
    author(site, table, writer)
}

/// `Indexable_Post_Watcher::delete_indexable()`, on `delete_post`, while
/// the post and its row are still there: its author first, as Yoast counts
/// the row among the author's public posts.
pub(crate) fn deleted_post(
    site: &dyn Source,
    table: &mut dyn Table,
    id: u64,
) -> Result<(), String> {
    let writer = site.post(id).ok().map(|(post, _)| post.author);
    author(site, table, writer)?;
    deleted(table, "post", id)
}

/// `get_primary_term_taxonomies()`: the hierarchical taxonomies of a post
/// type, of core's types and taxonomies.
fn primary_taxonomies(site: &dyn Source, id: u64) -> Result<&'static [&'static str], String> {
    Ok(match site.post_type(id)?.as_deref() {
        Some("post") => &["category"],
        _ => &[],
    })
}

/// `Primary_Term_Watcher::save_primary_terms()` on `save_post`, through
/// `Primary_Term_Builder::build()`: each primary term the post's meta holds.
pub(crate) fn saved_primary_terms(
    site: &dyn Source,
    table: &mut dyn Table,
    id: u64,
) -> Result<(), String> {
    for taxonomy in primary_taxonomies(site, id)? {
        let term = site.primary_term(id, taxonomy)?;
        let existing = table.primary(id, taxonomy)?;
        match (Parsed::Str(term.clone()).is_empty(), existing) {
            (true, Some(row)) => table.remove_primary(row)?,
            (true, None) => {}
            (false, existing) => table.save_primary(existing, id, &term, taxonomy)?,
        }
    }
    Ok(())
}

/// `Primary_Term_Watcher::delete_primary_terms()` on `delete_post`.
pub(crate) fn deleted_primary_terms(
    site: &dyn Source,
    table: &mut dyn Table,
    id: u64,
) -> Result<(), String> {
    for taxonomy in primary_taxonomies(site, id)? {
        if let Some(row) = table.primary(id, taxonomy)? {
            table.remove_primary(row)?;
        }
    }
    Ok(())
}

/// `Indexable_Term_Watcher::build_indexable()`, its last change at least
/// now, in the site's time as Yoast takes it.
pub(crate) fn saved_term(
    site: &dyn Source,
    table: &mut dyn Table,
    id: u64,
    now: &str,
) -> Result<(), String> {
    let read = site.term(id);
    let parents = read
        .as_ref()
        .map(|(_, parents)| parents.clone())
        .unwrap_or_default();
    let built = read.and_then(|(mut term, _)| {
        let modified = term.dates.last_modified.take().unwrap_or_default();
        term.dates.last_modified = Some(modified.max(now.to_string()));
        indexable::term(&term, &site.site()?).map(Some)
    });
    keep(table, ("term", id), built, Some(&parents))
}

/// `Indexable_Author_Watcher::build_indexable()`.
pub(crate) fn saved_user(site: &dyn Source, table: &mut dyn Table, id: u64) -> Result<(), String> {
    let public = table.public_posts(id)?;
    let built = site.user(id).and_then(|user| {
        let user = indexable::User {
            public_posts: public,
            ..user
        };
        indexable::user(site, &user, &site.site()?)
    });
    keep(table, ("user", id), built, None)
}

/// The watchers' removal of an object's row.
pub(crate) fn deleted(table: &mut dyn Table, kind: &str, id: u64) -> Result<(), String> {
    keep(table, (kind, id), Ok(None), None)
}

/// `Indexable_Author_Watcher::handle_user_delete()`.
pub(crate) fn deleted_user(table: &mut dyn Table, id: u64, to: Option<u64>) -> Result<(), String> {
    if let Some(to) = to {
        table.reassign(id, to)?;
    }
    deleted(table, "user", id)
}

/// The home page, system page and date archive watchers: each general
/// row rebuilt, or removed when refused.
pub(crate) fn general(site: &dyn Source, table: &mut dyn Table) -> Result<(), String> {
    let home = site
        .site()
        .and_then(|s| indexable::home_page(site, &s, &site.dates()?));
    let rows = [
        ("home-page", None, home),
        (
            "system-page",
            Some("search-result"),
            indexable::system_page(site, "search-result"),
        ),
        (
            "system-page",
            Some("404"),
            indexable::system_page(site, "404"),
        ),
        ("date-archive", None, indexable::date_archive(site)),
    ];
    for (kind, sub, built) in rows {
        let existing = table.find(kind, sub, None)?;
        match (built, existing) {
            (Ok(row), existing) => {
                table.save(&row, existing)?;
            }
            (Err(_), Some(id)) => table.remove(id, false)?,
            (Err(_), None) => {}
        }
    }
    Ok(())
}

/// An id among a hook's arguments, as WordPress passes it.
pub(crate) fn id(args: &[Value], at: usize) -> Result<u64, String> {
    match args.get(at) {
        Some(Value::Int(id)) if *id > 0 => Ok(*id as u64),
        other => Err(format!("argument {at} is not an id: {other:?}")),
    }
}

/// Yoast's tables through `$wpdb`.
pub(crate) struct Tables {
    db: Db,
    indexable: String,
    hierarchy: String,
    links: String,
    primary: String,
}

impl Tables {
    pub(crate) fn new() -> Result<Tables, String> {
        let prefix = db::prefix().map_err(why)?;
        Ok(Tables {
            db: Db::default(),
            indexable: format!("{prefix}yoast_indexable"),
            hierarchy: format!("{prefix}yoast_indexable_hierarchy"),
            links: format!("{prefix}yoast_seo_links"),
            primary: format!("{prefix}yoast_primary_term"),
        })
    }

    fn run(&mut self, query: Prepared) -> Result<(), String> {
        self.db.query(query);
        match self.db.last_error.is_empty() {
            true => Ok(()),
            false => Err(self.db.last_error.clone()),
        }
    }

    /// The first field of a query's first row, as a number.
    fn number(&mut self, query: Prepared) -> Result<Option<u64>, String> {
        Ok(self.numbers(query)?.into_iter().next())
    }

    /// The first field of each row of a query, as numbers; none for `NULL`.
    fn numbers(&mut self, query: Prepared) -> Result<Vec<u64>, String> {
        let fields = self.db.get_col(query, 0);
        if !self.db.last_error.is_empty() {
            return Err(self.db.last_error.clone());
        }
        let text = |bytes: Vec<u8>| String::from_utf8_lossy(&bytes).parse().ok();
        Ok(fields.into_iter().flatten().filter_map(text).collect())
    }
}

/// `current_time( 'mysql', $gmt )`.
fn now(gmt: bool) -> Result<String, String> {
    let now = clock::current_time("mysql", gmt).map_err(why)?;
    Ok(now.text().unwrap_or_default().to_string())
}

/// A column's value: text, or `NULL` written into the statement.
fn placeholder(value: &Option<String>, values: &mut Vec<Value>) -> &'static str {
    match value {
        Some(text) => {
            values.push(Value::Text(text.clone()));
            "%s"
        }
        None => "NULL",
    }
}

impl Table for Tables {
    fn find(
        &mut self,
        kind: &str,
        sub: Option<&str>,
        id: Option<u64>,
    ) -> Result<Option<u64>, String> {
        let mut sql = String::from("SELECT id FROM %i WHERE object_type = %s");
        let mut args = Vec::from([Value::Text(self.indexable.clone()), kind.into()]);
        if let Some(sub) = sub {
            sql.push_str(" AND object_sub_type = %s");
            args.push(sub.into());
        }
        if let Some(id) = id {
            sql.push_str(" AND object_id = %d");
            args.push(Value::Int(id as i64));
        }
        sql.push_str(" ORDER BY id LIMIT 1");
        self.number(prepare(&sql, &args))
    }

    fn save(&mut self, row: &Indexable, existing: Option<u64>) -> Result<u64, String> {
        let now = Some(now(true)?);
        let mut columns = row.row();
        if existing.is_none() {
            columns.push(("created_at", now.clone()));
        }
        columns.push(("updated_at", now));
        let mut values = Vec::from([Value::Text(self.indexable.clone())]);
        let id = match existing {
            Some(id) => {
                let set: Vec<String> = columns
                    .iter()
                    .map(|(column, value)| {
                        format!("`{column}` = {}", placeholder(value, &mut values))
                    })
                    .collect();
                values.push(Value::Int(id as i64));
                self.run(prepare(
                    &format!("UPDATE %i SET {} WHERE id = %d", set.join(", ")),
                    &values,
                ))?;
                id
            }
            None => {
                let names: Vec<&str> = columns.iter().map(|(column, _)| *column).collect();
                let marks: Vec<&str> = columns
                    .iter()
                    .map(|(_, value)| placeholder(value, &mut values))
                    .collect();
                let sql = format!(
                    "INSERT INTO %i (`{}`) VALUES ({})",
                    names.join("`, `"),
                    marks.join(", ")
                );
                self.run(prepare(&sql, &values))?;
                self.db.insert_id
            }
        };
        let hash = "UPDATE %i SET permalink_hash = CONCAT(LENGTH(permalink), ':', MD5(permalink)) WHERE id = %d";
        self.run(prepare(
            hash,
            &[Value::Text(self.indexable.clone()), Value::Int(id as i64)],
        ))?;
        Ok(id)
    }

    fn ancestors(&mut self, id: u64, ancestors: &[(u64, usize)]) -> Result<(), String> {
        let table = Value::Text(self.hierarchy.clone());
        let clear = "DELETE FROM %i WHERE indexable_id = %d";
        self.run(prepare(clear, &[table.clone(), Value::Int(id as i64)]))?;
        let add =
            "INSERT INTO %i (indexable_id, ancestor_id, depth, blog_id) VALUES (%d, %d, %d, 1)";
        for (ancestor, depth) in ancestors {
            let args = [
                table.clone(),
                Value::Int(id as i64),
                Value::Int(*ancestor as i64),
                Value::Int(*depth as i64),
            ];
            self.run(prepare(add, &args))?;
        }
        Ok(())
    }

    fn remove(&mut self, id: u64, post: bool) -> Result<(), String> {
        let id = Value::Int(id as i64);
        let links = Value::Text(self.links.clone());
        let mut targets = Vec::new();
        if post {
            let sql = "SELECT target_indexable_id FROM %i WHERE indexable_id = %d";
            targets = self.numbers(prepare(sql, &[links.clone(), id.clone()]))?;
            for table in [self.hierarchy.clone(), self.links.clone()] {
                let sql = "DELETE FROM %i WHERE indexable_id = %d";
                self.run(prepare(sql, &[Value::Text(table), id.clone()]))?;
            }
        }
        let sql = "DELETE FROM %i WHERE id = %d";
        self.run(prepare(sql, &[Value::Text(self.indexable.clone()), id]))?;
        // `update_incoming_links_for_related_indexables()`.
        for target in targets {
            let count = "SELECT COUNT(id) FROM %i WHERE target_indexable_id = %d";
            let target = Value::Int(target as i64);
            let count = self.number(prepare(count, &[links.clone(), target.clone()]))?;
            let set = "UPDATE %i SET incoming_link_count = %d WHERE id = %d";
            let args = [
                Value::Text(self.indexable.clone()),
                Value::Int(count.unwrap_or(0) as i64),
                target,
            ];
            self.run(prepare(set, &args))?;
        }
        Ok(())
    }

    fn reassign(&mut self, from: u64, to: u64) -> Result<(), String> {
        let sql = "UPDATE %i SET author_id = %d WHERE author_id = %d";
        let args = [
            Value::Text(self.indexable.clone()),
            Value::Int(to as i64),
            Value::Int(from as i64),
        ];
        self.run(prepare(sql, &args))
    }

    fn public_posts(&mut self, author: u64) -> Result<Option<bool>, String> {
        let mut found = |public: &str| {
            let sql = format!(
                "SELECT id FROM %i WHERE object_type = 'post' AND object_sub_type IN ('post') AND author_id = %d AND is_public {public} LIMIT 1"
            );
            let args = [
                Value::Text(self.indexable.clone()),
                Value::Int(author as i64),
            ];
            self.number(prepare(&sql, &args)).map(|id| id.is_some())
        };
        Ok(match (found("= 1")?, found("IS NULL")?) {
            (true, _) => Some(true),
            (false, true) => None,
            (false, false) => Some(false),
        })
    }

    fn set_public_posts(&mut self, id: u64, public: Option<bool>) -> Result<(), String> {
        let now = Value::Text(now(true)?);
        let public = public.map(|on| String::from(if on { "1" } else { "0" }));
        let mut values = Vec::from([Value::Text(self.indexable.clone())]);
        let mark = placeholder(&public, &mut values);
        values.extend([now, Value::Int(id as i64)]);
        let sql = format!("UPDATE %i SET has_public_posts = {mark}, updated_at = %s WHERE id = %d");
        self.run(prepare(&sql, &values))
    }

    fn primary(&mut self, post: u64, taxonomy: &str) -> Result<Option<u64>, String> {
        let sql = "SELECT id FROM %i WHERE post_id = %d AND taxonomy = %s LIMIT 1";
        let args = [
            Value::Text(self.primary.clone()),
            Value::Int(post as i64),
            taxonomy.into(),
        ];
        self.number(prepare(sql, &args))
    }

    fn save_primary(
        &mut self,
        existing: Option<u64>,
        post: u64,
        term: &str,
        taxonomy: &str,
    ) -> Result<(), String> {
        let now = Value::Text(now(true)?);
        let mut args = Vec::from([
            Value::Text(self.primary.clone()),
            term.into(),
            Value::Int(post as i64),
            taxonomy.into(),
            now.clone(),
        ]);
        let sql = match existing {
            Some(id) => {
                args.push(Value::Int(id as i64));
                "UPDATE %i SET term_id = %s, post_id = %d, taxonomy = %s, blog_id = 1, updated_at = %s WHERE id = %d"
            }
            None => {
                args.push(now);
                "INSERT INTO %i (term_id, post_id, taxonomy, blog_id, updated_at, created_at) VALUES (%s, %d, %s, 1, %s, %s)"
            }
        };
        self.run(prepare(sql, &args))
    }

    fn remove_primary(&mut self, id: u64) -> Result<(), String> {
        let args = [Value::Text(self.primary.clone()), Value::Int(id as i64)];
        self.run(prepare("DELETE FROM %i WHERE id = %d", &args))
    }

    fn clean_up_later(&mut self) -> Result<(), String> {
        if cron::next(CLEANUP, &[]).is_some() {
            return Ok(());
        }
        let now = clock::time().map_err(why)?;
        cron::schedule(now + 300, None, CLEANUP, &[]).map_err(why)
    }
}

/// What the host answers the builders.
pub(crate) struct Host;

impl Options for Host {
    fn get(&self, key: &str) -> Option<String> {
        let found = ["wpseo_titles", "wpseo_social"]
            .into_iter()
            .find_map(|name| {
                let held = stored(name).ok()??;
                held.get(key).cloned()
            });
        match found? {
            Parsed::Str(text) | Parsed::Number(text) => Some(text),
            Parsed::Bool(on) => Some(String::from(if on { "1" } else { "0" })),
            _ => None,
        }
    }
}

/// A core option as text, empty when it is not stored.
fn text(name: &str) -> Result<String, String> {
    match hyscribe_sdk::options::get(name).map_err(why)? {
        Some(Value::Text(text)) => Ok(text),
        Some(Value::Int(n)) => Ok(format!("{n}")),
        None => Ok(String::new()),
        Some(other) => Err(format!("{name} is {other:?}")),
    }
}

/// The published posts with a password, which a visitor's `WP_Query` lists:
/// the dates leave them out without reading `post_password`.
fn protected() -> Result<Vec<u64>, String> {
    let query = query::Query::new()
        .var("post_type", "\"any\"")
        .var("post_status", "\"publish\"")
        .var("has_password", "true")
        .var("nopaging", "true")
        .var("no_found_rows", "true");
    let found = query.posts().map_err(why)?;
    Ok(found.posts.iter().map(|post| post.id).collect())
}

/// The newest change and first publication of the public posts, joined
/// with `join` and chosen by `filter`, by `get_object_timestamps()`.
fn dates(join: &str, filter: &str, args: &[Value]) -> Result<indexable::Dates, String> {
    let mut values = alloc::vec![table("posts")?];
    values.extend_from_slice(args);
    let protected = protected()?;
    let mut unprotected = String::new();
    if !protected.is_empty() {
        let marks = alloc::vec!["%d"; protected.len()].join(", ");
        unprotected = format!(" AND p.ID NOT IN ({marks})");
        values.extend(protected.into_iter().map(|id| Value::Int(id as i64)));
    }
    let sql = format!(
        "SELECT MAX(p.post_modified_gmt), MIN(p.post_date_gmt) FROM %i AS p {join}WHERE p.post_status IN ('publish'){filter}{unprotected}"
    );
    let mut db = Db::default();
    let row = db.get_row(prepare(&sql, &values), 0);
    if !db.last_error.is_empty() {
        return Err(db.last_error);
    }
    let field = |at: usize| {
        let values = row.as_ref().map(|row| row.values()).unwrap_or_default();
        let field = values.get(at).cloned().flatten();
        field.map(|bytes| String::from_utf8_lossy(&bytes).into_owned())
    };
    Ok(indexable::Dates {
        last_modified: field(0),
        published_at: field(1),
    })
}

fn table(name: &str) -> Result<Value, String> {
    db::table(name).map(Value::Text).map_err(why)
}

/// The taxonomy of a term, as `get_term()` without one finds it, from
/// `term_taxonomy` (the table).
fn taxonomy_of(id: u64, term_taxonomy: Value) -> Result<String, String> {
    let sql = "SELECT taxonomy FROM %i WHERE term_id = %d";
    let mut db = Db::default();
    let found = db.get_col(prepare(sql, &[term_taxonomy, Value::Int(id as i64)]), 0);
    if !db.last_error.is_empty() {
        return Err(db.last_error);
    }
    match found.as_slice() {
        [Some(taxonomy)] => Ok(String::from_utf8_lossy(taxonomy).into_owned()),
        [] => Err(format!("term {id} does not exist")),
        _ => Err(format!("term {id} of several taxonomies is not ported")),
    }
}

fn get_term(id: u64, taxonomy: &str) -> Result<Parsed, String> {
    match reads::get_term(id, taxonomy).map_err(why)? {
        Value::Json(json) => {
            crate::json::parse(&json).ok_or_else(|| format!("term {id} is not read"))
        }
        _ => Err(format!("term {id} does not exist")),
    }
}

fn parent(term: &Parsed) -> u64 {
    field(term, "parent").parse().unwrap_or(0)
}

impl Source for Host {
    fn site(&self) -> Result<indexable::Site, String> {
        Ok(indexable::Site {
            home: context::home_url("").map_err(why)?,
            description: text("blogdescription")?,
            blog_public: text("blog_public")?,
            permalink_structure: text("permalink_structure")?,
        })
    }

    fn dates(&self) -> Result<indexable::Dates, String> {
        dates("", " AND p.post_type = %s", &["post".into()])
    }

    fn post(&self, _id: u64) -> Result<(indexable::Post, Vec<u64>), String> {
        Err(String::from(
            "get_the_title() and the_content for a post are not served",
        ))
    }

    fn term(&self, id: u64) -> Result<(indexable::Term, Vec<u64>), String> {
        let prefix = db::prefix().map_err(why)?;
        let table = |name: &str| Value::Text(format!("{prefix}{name}"));
        let taxonomy = taxonomy_of(id, table("term_taxonomy"))?;
        let term = get_term(id, &taxonomy)?;
        // `get_ancestors()`, which stops at a parent it has seen or cannot read.
        let mut parents = Vec::new();
        let mut next = parent(&term);
        while next != 0 && !parents.contains(&next) {
            parents.push(next);
            next = get_term(next, &taxonomy).map_or(0, |term| parent(&term));
        }
        let link = reads::get_term_link(id, &taxonomy).map_err(why)?;
        let joined = "INNER JOIN %i AS term_rel ON term_rel.object_id = p.ID INNER JOIN %i AS term_tax ON term_tax.term_taxonomy_id = term_rel.term_taxonomy_id AND term_tax.taxonomy = %s AND term_tax.term_id = %d ";
        let args = [
            table("term_relationships"),
            table("term_taxonomy"),
            Value::Text(taxonomy.clone()),
            Value::Int(id as i64),
        ];
        let term = indexable::Term {
            id,
            name: field(&term, "name"),
            description: field(&term, "description"),
            link: link.ok_or_else(|| format!("term {id} has no link"))?,
            settings: own_settings(&taxonomy, id),
            dates: dates(joined, "", &args)?,
            taxonomy,
        };
        Ok((term, parents))
    }

    fn post_type(&self, id: u64) -> Result<Option<String>, String> {
        let post = query::get_post(id).map_err(why)?;
        Ok(post.map(|post| post.post_type))
    }

    fn primary_term(&self, id: u64, taxonomy: &str) -> Result<String, String> {
        let key = format!("_yoast_wpseo_primary_{taxonomy}");
        let values = meta::get(ObjectKind::Post, id, &key).map_err(why)?;
        Ok(match values.into_iter().next() {
            Some(Value::Text(text)) => text,
            Some(Value::Int(n)) => format!("{n}"),
            _ => String::new(),
        })
    }

    fn user(&self, id: u64) -> Result<indexable::User, String> {
        let meta = |key: &str| reads::get_the_author_meta(key, id).map_err(why);
        let avatar = wp::get_avatar_url(&Value::Int(id as i64), Some(500)).map_err(why)?;
        if !avatar.is_empty() && !avatar.starts_with("https://") {
            return Err(String::from("an avatar over http is not ported"));
        }
        let posts = table("posts")?;
        let sql = "SELECT ID FROM %i WHERE post_type IN ('post') AND post_status IN ('publish') AND post_author = %d LIMIT 1";
        let mut db = Db::default();
        let found = db.get_var(prepare(sql, &[posts, Value::Int(id as i64)]), 0, 0);
        if !db.last_error.is_empty() {
            return Err(db.last_error);
        }
        Ok(indexable::User {
            id,
            link: reads::get_author_posts_url(id).map_err(why)?,
            title: meta("wpseo_title")?,
            description: meta("wpseo_metadesc")?,
            noindex: meta("wpseo_noindex_author")?,
            avatar,
            public_posts_wp: found.is_some(),
            public_posts: None,
            dates: dates("", " AND p.post_author = %d", &[Value::Int(id as i64)])?,
        })
    }
}

/// Runs a watcher on the host's tables for the object a hook names first.
fn hook(
    args: &[Value],
    run: impl FnOnce(&mut Tables, u64) -> Result<(), String>,
) -> Result<Value, String> {
    let object = id(args, 0)?;
    run(&mut Tables::new()?, object).map(|()| Value::Null)
}

pub(crate) fn saved_post_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| saved_post(&Host, tables, id))
}

pub(crate) fn deleted_post_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| deleted_post(&Host, tables, id))
}

pub(crate) fn saved_primary_terms_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| saved_primary_terms(&Host, tables, id))
}

pub(crate) fn deleted_primary_terms_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| deleted_primary_terms(&Host, tables, id))
}

pub(crate) fn saved_term_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| {
        saved_term(&Host, tables, id, &now(false)?)
    })
}

pub(crate) fn deleted_term_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| deleted(tables, "term", id))
}

pub(crate) fn saved_user_hook(args: Vec<Value>) -> Result<Value, String> {
    hook(&args, |tables, id| saved_user(&Host, tables, id))
}

pub(crate) fn deleted_user_hook(args: Vec<Value>) -> Result<Value, String> {
    let to = id(&args, 1).ok();
    hook(&args, |tables, id| deleted_user(tables, id, to))
}

/// On a setting's change, which names no object.
pub(crate) fn general_hook(_args: Vec<Value>) -> Result<Value, String> {
    hook(&[Value::Int(1)], |tables, _| general(&Host, tables))
}

#[cfg(test)]
mod tests;
