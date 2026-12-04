// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WP_Import::import()` after the file is read, each WordPress function
//! it calls a [`Site`] method with the importer's own arguments.
//!
//! Left out: the importer's own hooks (`wp_import_*`, `import_*`), URL
//! rewriting and its messages. A menu item's meta is read for its
//! `_menu_item_*` keys only, not PHP's `${$meta['key']}` over any key.

use alloc::collections::BTreeMap;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::php::{self, addslashes, truthy};
use crate::value::Value;
use crate::wxr::{Meta, Post, Wxr};

/// The meta keys `is_valid_meta_key()` drops.
const SKIPPED_META: [&str; 5] = [
    "_wp_attached_file",
    "_wp_attachment_metadata",
    "_wp_attachment_edit_root_id",
    "_wp_font_face_file",
    "_edit_lock",
];

/// What the person chose on the import form, and what the filters allow.
#[derive(Clone, Debug, PartialEq)]
pub struct Options {
    /// "Download and import file attachments", with
    /// `import_allow_fetch_attachments`.
    pub fetch_attachments: bool,
    /// "Change all imported URLs", not ported: refused when the file has
    /// a site URL.
    pub rewrite_urls: bool,
    /// `import_allow_create_users`, true by default.
    pub create_users: bool,
}

/// One row of the Assign Authors form, as posted.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct AuthorForm {
    /// `imported_authors[i]`, the author's login in the file.
    pub login: String,
    /// `user_map[i]`, an existing user's ID or `0`.
    pub user_map: String,
    /// `user_new[i]`, a login for a new user.
    pub user_new: String,
}

/// An author as the importer lists them: from the file's `wp:author`
/// entries, or for a file without them, from its items' creators.
#[derive(Clone, Debug, PartialEq)]
pub struct ImportAuthor {
    /// The login, the form's key.
    pub login: String,
    /// `author_id`, absent for an author taken from an item.
    pub id: Option<i64>,
    /// `author_email`.
    pub email: Option<String>,
    /// `author_display_name`, the item's creator for one taken from an item.
    pub display_name: String,
    /// `author_first_name`.
    pub first_name: Option<String>,
    /// `author_last_name`.
    pub last_name: Option<String>,
}

/// Why an import is refused before anything is written.
#[derive(Clone, Debug, PartialEq)]
pub enum Refused {
    /// URL rewriting was asked for: not ported.
    RewriteUrls,
    /// A meta value the port does not read, by its key.
    Meta(String),
    /// A menu item's CSS classes PHP turns into an error or a float's text.
    MenuClasses(String),
}

/// `wp_insert_user()`'s data for an author created from the file.
#[derive(Clone, Debug, PartialEq)]
pub struct NewUser {
    /// `user_login`.
    pub login: String,
    /// `user_email`.
    pub email: String,
    /// `display_name`; `None` (PHP's `null`) for a login the file lacks.
    pub display_name: Option<String>,
    /// `first_name`.
    pub first_name: String,
    /// `last_name`.
    pub last_name: String,
}

/// `wp_insert_category()`'s data; names are slashed as the importer
/// passes them.
#[derive(Clone, Debug, PartialEq)]
pub struct NewCategory {
    /// `category_nicename`.
    pub nicename: String,
    /// `category_parent`: 0, the parent's ID, or `None` (PHP's `null`)
    /// when no category has the parent's name.
    pub parent: Option<u64>,
    /// `cat_name`, slashed.
    pub name: String,
    /// `category_description`, slashed.
    pub description: String,
}

/// `wp_insert_term()`'s arguments, in the importer's order.
#[derive(Clone, Debug, PartialEq)]
pub struct TermArgs {
    /// `slug`.
    pub slug: String,
    /// `description`, slashed; absent for a post's term.
    pub description: Option<String>,
    /// `parent`; only for a `wp:term`.
    pub parent: Option<u64>,
}

/// `wp_insert_post()`'s data, slashed as the importer passes it.
#[derive(Clone, Debug, PartialEq)]
pub struct PostData {
    /// `import_id`, the ID in the file.
    pub import_id: i64,
    /// `post_author`.
    pub author: u64,
    /// `post_date`.
    pub date: String,
    /// `post_date_gmt`.
    pub date_gmt: String,
    /// `post_content`.
    pub content: String,
    /// `post_excerpt`.
    pub excerpt: String,
    /// `post_title`.
    pub title: String,
    /// `post_status`.
    pub status: String,
    /// `post_name`.
    pub name: String,
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `guid`.
    pub guid: String,
    /// `post_parent`, mapped, or 0 until the second pass.
    pub parent: u64,
    /// `menu_order`.
    pub menu_order: i64,
    /// `post_type`.
    pub post_type: String,
    /// `post_password`.
    pub password: String,
}

/// An attachment the host fetched and inserted.
#[derive(Clone, Debug, PartialEq)]
pub struct Sideloaded {
    /// The attachment's ID.
    pub id: u64,
    /// Its new URL.
    pub url: String,
    /// `wp_check_filetype()`'s type.
    pub mime: String,
}

/// `wp_insert_comment()`'s data before `wp_filter_comment()`, slashed.
#[derive(Clone, Debug, PartialEq)]
pub struct CommentData {
    /// `comment_post_ID`.
    pub post_id: u64,
    /// `comment_author`.
    pub author: String,
    /// `comment_author_email`.
    pub author_email: String,
    /// `comment_author_IP`.
    pub author_ip: String,
    /// `comment_author_url`.
    pub author_url: String,
    /// `comment_date`.
    pub date: String,
    /// `comment_date_gmt`.
    pub date_gmt: String,
    /// `comment_content`.
    pub content: String,
    /// `comment_approved`.
    pub approved: String,
    /// `comment_type`.
    pub comment_type: String,
    /// `comment_parent`: the new parent's ID, else the file's text.
    pub parent: String,
    /// `user_id`, for an author the import mapped.
    pub user_id: Option<u64>,
}

/// `wp_update_nav_menu_item()`'s arguments; `None` is PHP's `null` for a
/// meta the item lacks.
#[derive(Clone, Debug, PartialEq)]
pub struct MenuItem {
    /// `menu-item-object-id`.
    pub object_id: Option<String>,
    /// `menu-item-object`.
    pub object: Option<String>,
    /// `menu-item-parent-id`.
    pub parent_id: Option<String>,
    /// `menu-item-position`.
    pub position: i64,
    /// `menu-item-type`.
    pub item_type: Option<String>,
    /// `menu-item-title`.
    pub title: String,
    /// `menu-item-url`.
    pub url: Option<String>,
    /// `menu-item-description`.
    pub description: String,
    /// `menu-item-attr-title`.
    pub attr_title: String,
    /// `menu-item-target`.
    pub target: Option<String>,
    /// `menu-item-classes`.
    pub classes: Option<String>,
    /// `menu-item-xfn`.
    pub xfn: Option<String>,
    /// `menu-item-status`.
    pub status: String,
}

/// The WordPress functions the importer calls. An ID of 0 or a
/// `WP_Error` is `None`.
pub trait Site {
    /// `sanitize_user( $username, true )`.
    fn sanitize_user(&mut self, username: &str) -> String;
    /// `get_userdata( $id )`'s `ID`.
    fn get_userdata(&mut self, id: i64) -> Option<u64>;
    /// `wp_create_user( $login, wp_generate_password() )`.
    fn wp_create_user(&mut self, login: &str) -> Option<u64>;
    /// `wp_insert_user()` with a generated password.
    fn wp_insert_user(&mut self, user: &NewUser) -> Option<u64>;
    /// `get_current_user_id()`.
    fn get_current_user_id(&mut self) -> u64;
    /// `term_exists( $term, $taxonomy )`'s term ID.
    fn term_exists(&mut self, term: &str, taxonomy: &str) -> Option<u64>;
    /// `category_exists( $name )`.
    fn category_exists(&mut self, name: &str) -> Option<u64>;
    /// `wp_insert_category( $data, true )`.
    fn wp_insert_category(&mut self, category: &NewCategory) -> Option<u64>;
    /// `wp_insert_term( $name, $taxonomy, $args )`'s term ID.
    fn wp_insert_term(&mut self, name: &str, taxonomy: &str, args: &TermArgs) -> Option<u64>;
    /// `add_term_meta()`.
    fn add_term_meta(&mut self, term: u64, key: &str, value: &Value);
    /// `post_type_exists()`.
    fn post_type_exists(&mut self, post_type: &str) -> bool;
    /// `post_exists( $title, '', $date, $type )`, 0 for none.
    fn post_exists(&mut self, title: &str, date: &str, post_type: &str) -> u64;
    /// `get_post_type()`.
    fn get_post_type(&mut self, post: u64) -> Option<String>;
    /// `wp_insert_post( $data, true )`.
    fn wp_insert_post(&mut self, post: &PostData) -> Option<u64>;
    /// `esc_url()` of the file's site URL, for attachments at a path.
    fn esc_url(&mut self, url: &str) -> String;
    /// `fetch_remote_file()`, `wp_check_filetype()`, `wp_insert_attachment()`
    /// and its metadata, for the file at `url` filed under `upload_date`.
    fn sideload(&mut self, post: &PostData, upload_date: &str, url: &str) -> Option<Sideloaded>;
    /// `stick_post()`.
    fn stick_post(&mut self, post: u64);
    /// `wp_set_post_terms()`.
    fn wp_set_post_terms(&mut self, post: u64, terms: &[u64], taxonomy: &str);
    /// `comment_exists( $author, $date )`.
    fn comment_exists(&mut self, author: &str, date: &str) -> bool;
    /// `wp_insert_comment( wp_filter_comment( $data ) )`.
    fn wp_insert_comment(&mut self, comment: &CommentData) -> Option<u64>;
    /// `add_comment_meta()`.
    fn add_comment_meta(&mut self, comment: u64, key: &str, value: &Value);
    /// `add_post_meta()`.
    fn add_post_meta(&mut self, post: u64, key: &str, value: &Value);
    /// `update_post_meta()`.
    fn update_post_meta(&mut self, post: u64, key: &str, value: &Value);
    /// `wp_update_nav_menu_item( $menu, 0, $args )`.
    fn wp_update_nav_menu_item(&mut self, menu: u64, item: &MenuItem) -> Option<u64>;
    /// The second pass's `UPDATE` of a post's `post_parent`.
    fn set_post_parent(&mut self, post: u64, parent: u64);
    /// The `REPLACE()` of an old attachment URL in post content and
    /// `enclosure` meta.
    fn replace_url(&mut self, from: &str, to: &str);
}

/// `get_authors_from_import()`.
pub fn authors<S: Site>(site: &mut S, wxr: &Wxr) -> Vec<ImportAuthor> {
    if !wxr.authors.is_empty() {
        return wxr
            .authors
            .iter()
            .map(|a| ImportAuthor {
                login: a.login.clone(),
                id: Some(a.id),
                email: Some(a.email.clone()),
                display_name: a.display_name.clone(),
                first_name: Some(a.first_name.clone()),
                last_name: Some(a.last_name.clone()),
            })
            .collect();
    }
    let mut authors: Vec<ImportAuthor> = Vec::new();
    for post in &wxr.posts {
        let login = site.sanitize_user(&post.author);
        if truthy(&login) && !authors.iter().any(|a| a.login == login) {
            authors.push(ImportAuthor {
                login,
                id: None,
                email: None,
                display_name: post.author.clone(),
                first_name: None,
                last_name: None,
            });
        }
    }
    authors
}

/// Runs the import of a read file over `site`.
pub fn import<S: Site>(
    site: &mut S,
    wxr: &Wxr,
    options: &Options,
    form: &[AuthorForm],
) -> Result<(), Refused> {
    if options.rewrite_urls && !wxr.base_url.is_empty() {
        return Err(Refused::RewriteUrls);
    }
    check(wxr)?;
    let authors = authors(site, wxr);
    let mut run = Run {
        site,
        wxr,
        options,
        state: State::default(),
    };
    run.author_mapping(&authors, form);
    run.categories();
    run.tags();
    run.terms();
    for post in &wxr.posts {
        run.post(post);
    }
    run.backfill_parents();
    run.backfill_attachment_urls();
    run.remap_featured_images();
    Ok(())
}

/// The refusals found before anything is written.
fn check(wxr: &Wxr) -> Result<(), Refused> {
    let term_meta = wxr
        .categories
        .iter()
        .flat_map(|c| &c.meta)
        .chain(wxr.tags.iter().flat_map(|t| &t.meta))
        .chain(wxr.terms.iter().flat_map(|t| &t.meta));
    let post_meta = wxr
        .posts
        .iter()
        .flat_map(|p| p.meta.iter().chain(p.comments.iter().flat_map(|c| &c.meta)));
    if let Some(meta) = term_meta.chain(post_meta).find(|m| m.php.is_none()) {
        return Err(Refused::Meta(meta.key.clone()));
    }
    let classes = wxr
        .posts
        .iter()
        .filter(|p| p.post_type == "nav_menu_item")
        .filter_map(|p| p.meta.iter().rev().find(|m| m.key == "_menu_item_classes"));
    match classes
        .into_iter()
        .find(|m| menu_classes(Some(m)).is_none())
    {
        Some(meta) => Err(Refused::MenuClasses(meta.value.clone())),
        None => Ok(()),
    }
}

/// A menu item's classes as `wp_update_nav_menu_item()` gets them;
/// `None` for what PHP cannot turn into text without an error or a float.
fn menu_classes(meta: Option<&Meta>) -> Option<Option<String>> {
    let Some(value) = meta.map(|m| m.php.clone().unwrap_or_default()) else {
        return Some(None);
    };
    let text = |v: &Value| match v {
        Value::Null => Some(String::new()),
        Value::Bool(b) => Some(if *b { "1" } else { "" }.to_string()),
        Value::Int(i) => Some(i.to_string()),
        Value::Str(s) => Some(s.clone()),
        Value::Array(_) => Some("Array".to_string()),
        Value::Float(_) | Value::Object(_) => None,
    };
    match &value {
        Value::Null => Some(None),
        Value::Array(items) => {
            let parts: Option<Vec<String>> = items.iter().map(|(_, v)| text(v)).collect();
            parts.map(|parts| Some(parts.join(" ")))
        }
        other => text(other).map(Some),
    }
}

/// `is_valid_meta_key()`.
fn is_valid_meta_key(key: &str) -> bool {
    !SKIPPED_META.contains(&key)
}

/// Sets a key of an ordered map, keeping its first place.
fn put<K: PartialEq, V>(map: &mut Vec<(K, V)>, key: K, value: V) {
    match map.iter_mut().find(|(k, _)| *k == key) {
        Some(slot) => slot.1 = value,
        None => map.push((key, value)),
    }
}

/// `pathinfo()`'s dirname and filename joined, as the URL remap keys them.
fn url_stub(url: &str) -> String {
    let base = php::basename(url, "");
    let extension = base
        .rfind('.')
        .and_then(|dot| base.get(dot + 1..))
        .unwrap_or_default();
    let name = php::basename(base, &alloc::format!(".{extension}"));
    alloc::format!("{}/{name}", php::dirname(url))
}

#[derive(Default)]
struct State<'a> {
    author_mapping: Vec<(String, Option<u64>)>,
    processed_authors: BTreeMap<i64, Option<u64>>,
    processed_terms: BTreeMap<i64, u64>,
    processed_posts: BTreeMap<i64, u64>,
    post_orphans: Vec<(i64, i64)>,
    processed_menu_items: BTreeMap<i64, u64>,
    menu_item_orphans: Vec<(i64, i64)>,
    missing_menu_items: Vec<&'a Post>,
    url_remap: Vec<(String, String)>,
    featured_images: Vec<(u64, i64)>,
    base_url: Option<String>,
}

/// A post the first pass created or found, and whether `post_exists()`
/// found one by its title and date.
struct Done {
    post_id: u64,
    exists: bool,
}

struct Run<'a, S: Site> {
    site: &'a mut S,
    wxr: &'a Wxr,
    options: &'a Options,
    state: State<'a>,
}

impl<'a, S: Site> Run<'a, S> {
    /// `get_author_mapping()`.
    fn author_mapping(&mut self, authors: &[ImportAuthor], form: &[AuthorForm]) {
        // PHP keeps `$user_id` from one row to the next: `Err` a `WP_Error`.
        let mut user_id: Result<Option<u64>, ()> = Ok(None);
        for row in form {
            let sanitized = self.site.sanitize_user(&row.login);
            let author = authors.iter().find(|a| a.login == row.login);
            let old_id = author.and_then(|a| a.id).filter(|id| *id != 0);
            if truthy(&row.user_map) {
                if let Some(id) = self.site.get_userdata(php::int(&row.user_map)) {
                    if let Some(old) = old_id {
                        self.state.processed_authors.insert(old, Some(id));
                    }
                    put(&mut self.state.author_mapping, sanitized.clone(), Some(id));
                }
            } else if self.options.create_users {
                if truthy(&row.user_new) {
                    user_id = self.site.wp_create_user(&row.user_new).map(Some).ok_or(());
                } else if self.wxr.version.parse::<f64>() != Ok(1.0) {
                    let user = NewUser {
                        login: row.login.clone(),
                        email: author.and_then(|a| a.email.clone()).unwrap_or_default(),
                        display_name: author.map(|a| a.display_name.clone()),
                        first_name: author
                            .and_then(|a| a.first_name.clone())
                            .unwrap_or_default(),
                        last_name: author.and_then(|a| a.last_name.clone()).unwrap_or_default(),
                    };
                    user_id = self.site.wp_insert_user(&user).map(Some).ok_or(());
                }
                if let Ok(created) = user_id {
                    if let Some(old) = old_id {
                        self.state.processed_authors.insert(old, created);
                    }
                    put(&mut self.state.author_mapping, sanitized.clone(), created);
                }
            }
            let mapped = self
                .state
                .author_mapping
                .iter()
                .any(|(k, v)| *k == sanitized && v.is_some());
            if !mapped {
                if let Some(old) = old_id {
                    let current = self.site.get_current_user_id();
                    self.state.processed_authors.insert(old, Some(current));
                }
                let current = self.site.get_current_user_id();
                put(&mut self.state.author_mapping, sanitized, Some(current));
            }
        }
    }

    fn mapped_author(&self, login: &str) -> Option<u64> {
        self.state
            .author_mapping
            .iter()
            .find(|(k, _)| k == login)
            .and_then(|(_, v)| *v)
    }

    fn mapped_user(&self, old: i64) -> Option<u64> {
        self.state.processed_authors.get(&old).copied().flatten()
    }

    /// `process_categories()`.
    fn categories(&mut self) {
        for category in &self.wxr.categories {
            let found = self.site.term_exists(&category.nicename, "category");
            let (term_id, created) = match found {
                Some(id) => (id, false),
                None => {
                    let parent = if truthy(&category.parent) {
                        self.site.category_exists(&category.parent)
                    } else {
                        Some(0)
                    };
                    let data = NewCategory {
                        nicename: category.nicename.clone(),
                        parent,
                        name: addslashes(&category.name),
                        description: addslashes(&category.description),
                    };
                    match self.site.wp_insert_category(&data) {
                        Some(id) => (id, true),
                        None => continue,
                    }
                }
            };
            self.state.processed_terms.insert(category.term_id, term_id);
            if created {
                self.term_meta(&category.meta, term_id);
            }
        }
    }

    /// `process_tags()`.
    fn tags(&mut self) {
        for tag in &self.wxr.tags {
            let (term_id, created) = match self.site.term_exists(&tag.slug, "post_tag") {
                Some(id) => (id, false),
                None => {
                    let args = TermArgs {
                        slug: tag.slug.clone(),
                        description: Some(addslashes(&tag.description)),
                        parent: None,
                    };
                    match self
                        .site
                        .wp_insert_term(&addslashes(&tag.name), "post_tag", &args)
                    {
                        Some(id) => (id, true),
                        None => continue,
                    }
                }
            };
            self.state.processed_terms.insert(tag.term_id, term_id);
            if created {
                self.term_meta(&tag.meta, term_id);
            }
        }
    }

    /// `process_terms()`.
    fn terms(&mut self) {
        for term in &self.wxr.terms {
            let (term_id, created) = match self.site.term_exists(&term.slug, &term.taxonomy) {
                Some(id) => (id, false),
                None => {
                    let parent = if truthy(&term.parent) {
                        self.site
                            .term_exists(&term.parent, &term.taxonomy)
                            .unwrap_or(0)
                    } else {
                        0
                    };
                    let args = TermArgs {
                        slug: term.slug.clone(),
                        description: Some(addslashes(&term.description)),
                        parent: Some(parent),
                    };
                    match self
                        .site
                        .wp_insert_term(&addslashes(&term.name), &term.taxonomy, &args)
                    {
                        Some(id) => (id, true),
                        None => continue,
                    }
                }
            };
            self.state.processed_terms.insert(term.term_id, term_id);
            if created {
                self.term_meta(&term.meta, term_id);
            }
        }
    }

    /// `process_termmeta()`.
    fn term_meta(&mut self, meta: &[Meta], term_id: u64) {
        for m in meta.iter().filter(|m| truthy(&m.key)) {
            let value = m.php.clone().unwrap_or_default();
            self.site
                .add_term_meta(term_id, &addslashes(&m.key), &value.slashed());
        }
    }

    /// One pass of `process_posts()`'s loop.
    fn post(&mut self, post: &'a Post) {
        if !self.site.post_type_exists(&post.post_type)
            || post.id != 0 && self.state.processed_posts.contains_key(&post.id)
            || post.status == "auto-draft"
        {
            return;
        }
        if post.post_type == "nav_menu_item" {
            self.menu_item(post);
            return;
        }
        let Some(done) = self.insert_post(post) else {
            return;
        };
        self.post_terms(post, done.post_id);
        self.comments(post, done.exists, done.post_id);
        for meta in &post.meta {
            self.post_meta(meta, done.post_id);
        }
    }

    /// `process_post()`.
    fn insert_post(&mut self, post: &Post) -> Option<Done> {
        let exists = self
            .site
            .post_exists(&post.title, &post.date, &post.post_type);
        if exists != 0
            && self
                .site
                .get_post_type(exists)
                .is_some_and(|t| t == post.post_type)
        {
            self.state.processed_posts.insert(post.id, exists);
            return Some(Done {
                post_id: exists,
                exists: true,
            });
        }
        let mut parent = 0;
        if post.parent != 0 {
            match self.state.processed_posts.get(&post.parent) {
                Some(&local) => parent = local,
                None => put(&mut self.state.post_orphans, post.id, post.parent),
            }
        }
        let login = self.site.sanitize_user(&post.author);
        let author = match self.mapped_author(&login) {
            Some(id) => id,
            None => self.site.get_current_user_id(),
        };
        let data = PostData {
            import_id: post.id,
            author,
            date: addslashes(&post.date),
            date_gmt: addslashes(&post.date_gmt),
            content: addslashes(&post.content),
            excerpt: addslashes(&post.excerpt),
            title: addslashes(&post.title),
            status: addslashes(&post.status),
            name: addslashes(&post.name),
            comment_status: addslashes(&post.comment_status),
            ping_status: addslashes(&post.ping_status),
            guid: addslashes(&post.guid),
            parent,
            menu_order: post.menu_order,
            post_type: addslashes(&post.post_type),
            password: addslashes(&post.password),
        };
        let id = if data.post_type == "attachment" {
            self.attachment(post, &data)?
        } else {
            self.site.wp_insert_post(&data)?
        };
        if post.is_sticky == 1 {
            self.site.stick_post(id);
        }
        self.state.processed_posts.insert(post.id, id);
        Some(Done {
            post_id: id,
            exists: exists != 0,
        })
    }

    /// `process_attachment()`, with the upload folder `process_post()`
    /// takes from `_wp_attached_file`.
    fn attachment(&mut self, post: &Post, data: &PostData) -> Option<u64> {
        if !self.options.fetch_attachments {
            return None;
        }
        let mut upload_date = post.date.clone();
        if let Some(file) = post.meta.iter().find(|m| m.key == "_wp_attached_file") {
            let b = file.value.as_bytes();
            let dated = b.len() >= 7
                && b.iter().take(4).all(u8::is_ascii_digit)
                && b.get(4) == Some(&b'/')
                && b.iter().skip(5).take(2).all(u8::is_ascii_digit);
            if dated {
                upload_date = file.value.get(..7).unwrap_or_default().to_string();
            }
        }
        let mut url = match &post.attachment_url {
            Some(url) if truthy(url) => url.clone(),
            _ => post.guid.clone(),
        };
        if url.len() > 1 && url.starts_with('/') {
            let base = match &self.state.base_url {
                Some(base) => base.clone(),
                None => self.site.esc_url(&self.wxr.base_url),
            };
            url = alloc::format!("{}{url}", base.trim_end_matches('/'));
            self.state.base_url = Some(base);
        }
        let upload = self.site.sideload(data, &upload_date, &url)?;
        if upload.mime.starts_with("image/") {
            put(
                &mut self.state.url_remap,
                url_stub(&url),
                url_stub(&upload.url),
            );
        }
        Some(upload.id)
    }

    /// `process_post_terms()`.
    fn post_terms(&mut self, post: &Post, post_id: u64) {
        let mut sets: Vec<(&str, Vec<u64>)> = Vec::new();
        for term in &post.terms {
            let taxonomy = if term.domain == "tag" {
                "post_tag"
            } else {
                term.domain.as_str()
            };
            let id = match self.site.term_exists(&term.slug, taxonomy) {
                Some(id) => id,
                None => {
                    let args = TermArgs {
                        slug: term.slug.clone(),
                        description: None,
                        parent: None,
                    };
                    match self.site.wp_insert_term(&term.name, taxonomy, &args) {
                        Some(id) => id,
                        None => continue,
                    }
                }
            };
            match sets.iter_mut().find(|(t, _)| *t == taxonomy) {
                Some((_, ids)) => ids.push(id),
                None => sets.push((taxonomy, Vec::from([id]))),
            }
        }
        for (taxonomy, ids) in sets {
            self.site.wp_set_post_terms(post_id, &ids, taxonomy);
        }
    }

    /// `process_post_comments()`.
    fn comments(&mut self, post: &Post, exists: bool, post_id: u64) {
        let mut comments: Vec<(i64, CommentData, &[Meta])> = Vec::new();
        for c in &post.comments {
            let data = CommentData {
                post_id,
                author: c.author.clone(),
                author_email: c.author_email.clone(),
                author_ip: c.author_ip.clone(),
                author_url: c.author_url.clone(),
                date: c.date.clone(),
                date_gmt: c.date_gmt.clone(),
                content: c.content.clone(),
                approved: c.approved.clone(),
                comment_type: c.comment_type.clone(),
                parent: c.parent.clone(),
                user_id: self.mapped_user(c.user_id),
            };
            match comments.iter_mut().find(|(id, _, _)| *id == c.id) {
                Some(slot) => *slot = (c.id, data, &c.meta),
                None => comments.push((c.id, data, &c.meta)),
            }
        }
        comments.sort_by_key(|(id, _, _)| *id);
        let mut inserted: BTreeMap<i64, u64> = BTreeMap::new();
        for (key, mut data, meta) in comments {
            if let Some(&parent) = php::int_key(&data.parent).and_then(|k| inserted.get(&k)) {
                data.parent = parent.to_string();
            }
            if exists && self.site.comment_exists(&data.author, &data.date) {
                continue;
            }
            let slashed = CommentData {
                author: addslashes(&data.author),
                author_email: addslashes(&data.author_email),
                author_ip: addslashes(&data.author_ip),
                author_url: addslashes(&data.author_url),
                date: addslashes(&data.date),
                date_gmt: addslashes(&data.date_gmt),
                content: addslashes(&data.content),
                approved: addslashes(&data.approved),
                comment_type: addslashes(&data.comment_type),
                parent: addslashes(&data.parent),
                ..data
            };
            let Some(id) = self.site.wp_insert_comment(&slashed) else {
                continue;
            };
            for m in meta {
                let value = m.php.clone().unwrap_or_default();
                self.site
                    .add_comment_meta(id, &addslashes(&m.key), &value.slashed());
            }
            inserted.insert(key, id);
        }
    }

    /// `process_post_meta()`.
    fn post_meta(&mut self, meta: &Meta, post_id: u64) {
        if !is_valid_meta_key(&meta.key) || !truthy(&meta.key) {
            return;
        }
        let mut value = Value::Bool(false);
        if meta.key == "_edit_last" {
            match self.mapped_user(php::int(&meta.value)) {
                Some(user) => value = Value::Int(user as i64),
                None => return,
            }
        }
        if !value.truthy() {
            value = meta.php.clone().unwrap_or_default();
        }
        self.site
            .add_post_meta(post_id, &addslashes(&meta.key), &value.slashed());
        if meta.key == "_thumbnail_id" {
            put(&mut self.state.featured_images, post_id, value.int());
        }
    }

    /// `process_menu_item()`.
    fn menu_item(&mut self, item: &'a Post) {
        if item.status == "draft" {
            return;
        }
        let slug = item
            .terms
            .iter()
            .find(|t| t.domain == "nav_menu")
            .map(|t| t.slug.as_str());
        let Some(slug) = slug.filter(|s| truthy(s)) else {
            return;
        };
        let Some(menu) = self.site.term_exists(slug, "nav_menu") else {
            return;
        };
        let var = |name: &str| item.meta.iter().rev().find(|m| m.key == name);
        let text = |name: &str| var(name).map(|m| m.value.clone());
        let item_type = text("_menu_item_type");
        let object_id = text("_menu_item_object_id");
        let wanted = php::int(object_id.as_deref().unwrap_or_default());
        let object_id = match item_type.as_deref() {
            Some("taxonomy") if self.state.processed_terms.contains_key(&wanted) => {
                self.state.processed_terms.get(&wanted).map(u64::to_string)
            }
            Some("post_type") if self.state.processed_posts.contains_key(&wanted) => {
                self.state.processed_posts.get(&wanted).map(u64::to_string)
            }
            Some("custom") => object_id,
            _ => {
                self.state.missing_menu_items.push(item);
                return;
            }
        };
        let raw_parent = text("_menu_item_menu_item_parent");
        let parent_key = php::int(raw_parent.as_deref().unwrap_or_default());
        let parent_id = match self.state.processed_menu_items.get(&parent_key) {
            Some(id) => Some(id.to_string()),
            None if raw_parent.as_deref().is_some_and(truthy) => {
                put(&mut self.state.menu_item_orphans, item.id, parent_key);
                Some("0".to_string())
            }
            None => raw_parent,
        };
        let args = MenuItem {
            object_id,
            object: text("_menu_item_object"),
            parent_id,
            position: item.menu_order,
            item_type,
            title: item.title.clone(),
            url: text("_menu_item_url"),
            description: item.content.clone(),
            attr_title: item.excerpt.clone(),
            target: text("_menu_item_target"),
            classes: menu_classes(var("_menu_item_classes")).unwrap_or_default(),
            xfn: text("_menu_item_xfn"),
            status: item.status.clone(),
        };
        if let Some(id) = self.site.wp_update_nav_menu_item(menu, &args) {
            self.state.processed_menu_items.insert(item.id, id);
        }
    }

    /// `backfill_parents()`.
    fn backfill_parents(&mut self) {
        for (child, parent) in core::mem::take(&mut self.state.post_orphans) {
            let posts = &self.state.processed_posts;
            if let (Some(&child), Some(&parent)) = (posts.get(&child), posts.get(&parent)) {
                self.site.set_post_parent(child, parent);
            }
        }
        for item in core::mem::take(&mut self.state.missing_menu_items) {
            self.menu_item(item);
        }
        for (child, parent) in core::mem::take(&mut self.state.menu_item_orphans) {
            let items = &self.state.processed_menu_items;
            if let (Some(&child), Some(&parent)) = (items.get(&child), items.get(&parent)) {
                let parent = Value::Int(parent as i64);
                self.site
                    .update_post_meta(child, "_menu_item_menu_item_parent", &parent);
            }
        }
    }

    /// `backfill_attachment_urls()`: the longest URLs first.
    fn backfill_attachment_urls(&mut self) {
        let mut remap = core::mem::take(&mut self.state.url_remap);
        remap.sort_by_key(|(from, _)| core::cmp::Reverse(from.len()));
        for (from, to) in remap {
            self.site.replace_url(&from, &to);
        }
    }

    /// `remap_featured_images()`.
    fn remap_featured_images(&mut self) {
        for (post_id, old) in core::mem::take(&mut self.state.featured_images) {
            if let Some(&new) = self.state.processed_posts.get(&old)
                && new as i64 != old
            {
                self.site
                    .update_post_meta(post_id, "_thumbnail_id", &Value::Int(new as i64));
            }
        }
    }
}

#[cfg(test)]
mod tests;
