// SPDX-License-Identifier: AGPL-3.0-or-later

//! The admin screens on the site: the menu, the pages' callbacks and `wpcf7_map_meta_cap()`;
//! what SDK 0.7 does not serve on an admin page goes through stubs that refuse.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{
    ObjectKind, SdkError, Value, admin, auth, context, format as wp, meta, options, posts, query,
    superglobals, transients,
};

use super::dashboard;
use super::editor::{self, Editing};
use super::list::{self, Listed, Row};
use super::save::{self, Plan};
use super::validator::Errors;
use super::{Site, request};
use crate::form::{ContactForm, POST_TYPE};
use crate::json::Json;
use crate::{Answer, Cb, why};

/// `superglobals::get()` (SDK 0.8): `$_GET` as JSON.
fn get_superglobal() -> Result<String, SdkError> {
    Err(SdkError::Invalid(
        "$_GET on an admin page is SDK 0.8's".into(),
    ))
}

/// `superglobals::request()` (SDK 0.8): `$_REQUEST` as JSON.
fn request_superglobal() -> Result<String, SdkError> {
    Err(SdkError::Invalid(
        "$_REQUEST on an admin page is SDK 0.8's".into(),
    ))
}

/// `superglobals::server( 'REQUEST_METHOD' )` on an admin page (SDK 0.8).
fn request_method() -> Result<String, SdkError> {
    Err(SdkError::Invalid(
        "$_SERVER['REQUEST_METHOD'] on an admin page is SDK 0.8's".into(),
    ))
}

/// `wp_safe_redirect()` or `wp_die()` from an admin action (SDK 0.8).
fn leave(_: &Plan) -> Result<Value, SdkError> {
    Err(SdkError::Invalid(
        "wp_safe_redirect() and wp_die() from an admin action are SDK 0.8's".into(),
    ))
}

/// `wp_add_inline_script( 'wpcf7-admin', $code, 'before' )` on an admin
/// page, which the host does not serve.
fn admin_script(_: &str) -> Result<(), SdkError> {
    Err(SdkError::Invalid(
        "scripts on hs-admin's extension pages are not served".into(),
    ))
}

/// The host calls being added to the SDK, by their WordPress names:
/// stubs that refuse until they land, which tests replace.
pub(crate) struct Pending {
    /// `get_user_option( $option )` of the current user.
    pub(crate) get_user_option: fn(&str) -> Result<Option<Value>, SdkError>,
    /// `get_date_from_gmt( $date_gmt )`.
    pub(crate) get_date_from_gmt: fn(&str) -> Result<String, SdkError>,
    /// `wp_update_post( $postarr )`, slashed: the post's ID, 0 for none.
    pub(crate) wp_update_post: fn(&str) -> Result<u64, SdkError>,
    /// `wp_delete_post( $id, $force_delete )`.
    pub(crate) wp_delete_post: fn(u64, bool) -> Result<bool, SdkError>,
}

fn not_yet<T>(name: &str) -> Result<T, SdkError> {
    Err(SdkError::Invalid(format!("{name}() is not served yet")))
}

/// [`Pending`]'s stubs.
const PENDING: Pending = Pending {
    get_user_option: |_| not_yet("get_user_option"),
    get_date_from_gmt: |_| not_yet("get_date_from_gmt"),
    wp_update_post: |_| not_yet("wp_update_post"),
    wp_delete_post: |_, _| not_yet("wp_delete_post"),
};

/// What the SDK answers for a request to an admin page, read once.
pub(crate) struct Host {
    admin: String,
    uri: String,
    get: String,
    post: String,
    method: String,
    request: Json,
    locale: String,
    validated: (String, u64),
    /// The `wpcf7` option.
    option: Json,
    calls: &'static Pending,
    /// The `admin_email` and `home` options.
    site: [String; 2],
}

fn text(value: Value) -> String {
    match value {
        Value::Text(text) => text,
        _ => String::new(),
    }
}

impl Host {
    /// The request, its `$_GET`, `$_REQUEST` and method as given.
    pub(crate) fn read(
        get: Result<String, SdkError>,
        request: Result<String, SdkError>,
        method: Result<String, SdkError>,
    ) -> Result<Host, SdkError> {
        let admin = text(context::get(
            "admin_url",
            &[Value::Text("admin.php".into())],
        )?);
        let names = ["wpcf7", "admin_email", "home"];
        let read: Result<Vec<Option<Value>>, SdkError> =
            names.iter().map(|name| options::get(name)).collect();
        let mut read = read?.into_iter().map(|value| value.unwrap_or(Value::Null));
        let option = match read.next() {
            Some(Value::Json(json)) => Json::parse(&json).unwrap_or_default(),
            _ => Json::Null,
        };
        let mut text_of = || read.next().map(text).unwrap_or_default();
        let site = [text_of(), text_of()];
        let bulk = option.get("bulk_validate").cloned().unwrap_or_default();
        let version = bulk.get("version").map(Json::string).unwrap_or_default();
        let invalid = bulk
            .get("count_invalid")
            .map_or(0, |n| crate::post_id(&n.string()));
        Ok(Host {
            admin,
            uri: context::request_uri()?,
            get: get?,
            post: superglobals::post()?,
            method: method?,
            request: Json::parse(&request?).unwrap_or_default(),
            locale: context::determine_locale()?,
            site,
            validated: (version, invalid),
            option,
            calls: &PENDING,
        })
    }
}

impl Site for Host {
    fn can(&self, cap: &str, post: Option<u64>) -> bool {
        let args = post.map(|id| Value::Int(id as i64));
        auth::can(cap, args.as_slice())
    }
    fn nonce(&self, action: &str) -> String {
        auth::create_nonce(action)
    }
    fn page_url(&self, slug: &str) -> String {
        format!("{}?page={slug}", self.admin)
    }
    fn request_uri(&self) -> String {
        self.uri.clone()
    }
    fn origin(&self) -> String {
        let after = self.admin.find("://").map_or(0, |at| at + 3);
        let end = self
            .admin
            .get(after..)
            .and_then(|rest| rest.find('/'))
            .map_or(self.admin.len(), |at| after + at);
        String::from(self.admin.get(..end).unwrap_or_default())
    }
    fn arg(&self, name: &str) -> Option<String> {
        match self.request.get(name) {
            Some(Json::Text(text)) => Some(text.clone()),
            _ => None,
        }
    }
    fn get(&self) -> String {
        self.get.clone()
    }
    fn post(&self) -> String {
        self.post.clone()
    }
    fn verify_nonce(&self, nonce: &str, action: &str) -> bool {
        auth::verify_nonce(nonce, action) > 0
    }
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> Result<String, String> {
        wp::wp_strip_all_tags(text, remove_breaks).map_err(why)
    }
    fn locale(&self) -> String {
        self.locale.clone()
    }
    fn bulk_validate(&self) -> (String, u64) {
        self.validated.clone()
    }
    fn method(&self) -> String {
        self.method.clone()
    }
    fn site(&self) -> [String; 2] {
        self.site.clone()
    }
    fn rest_url(&self, path: &str) -> Result<String, String> {
        context::get_rest_url(path).map_err(why)
    }
    fn captcha(&self) -> bool {
        ["recaptcha", "turnstile"]
            .iter()
            .any(|service| self.option.get(service).is_some_and(Json::truthy))
    }
}

/// `wpcf7_admin_menu()`: Contact and its pages; the Integration page waits
/// for a service, as Contact Form 7 adds it only with one.
pub(crate) fn menu() -> Result<(), SdkError> {
    let (read, edit) = ("wpcf7_read_contact_forms", "wpcf7_edit_contact_forms");
    let (forms, add) = (translate("Contact Forms"), translate("Add Contact Form"));
    let parent = "wpcf7-dashboard";
    let added = [
        admin::add_menu_page(
            &translate("Contact Form 7 Dashboard"),
            &translate("Contact"),
            read,
            parent,
            Cb::Dashboard,
            "dashicons-email",
            Some(30),
        ),
        admin::add_submenu_page(parent, &forms, &forms, read, "wpcf7", Cb::Forms, None),
        admin::add_submenu_page(parent, &add, &add, edit, "wpcf7-new", Cb::AddNew, None),
    ];
    added.into_iter().collect()
}

/// `wpcf7_admin_dashboard_page()`.
pub(crate) fn dashboard(_: Vec<Value>) -> Answer {
    dashboard_of(Host::read(
        get_superglobal(),
        request_superglobal(),
        request_method(),
    ))
}

/// [`dashboard`] of what the request answered.
fn dashboard_of(site: Result<Host, SdkError>) -> Answer {
    let site = site.map_err(why)?;
    for name in ["closedpostboxes", "metaboxhidden", "meta-box-order"] {
        let name = format!("{name}_toplevel_page_wpcf7-dashboard");
        if (site.calls.get_user_option)(&name).map_err(why)?.is_some() {
            return Err(format!(
                "the dashboard with the user option {name} is not ported"
            ));
        }
    }
    let forms = query::Query::new()
        .var("post_type", &hyscribe_sdk::json::string(POST_TYPE))
        .var("post_status", "\"any\"")
        .var("posts_per_page", "-1");
    let key = dashboard::news_key(&site.locale);
    let read = |(name, site): (&str, bool)| match site {
        true => transients::get_site(name),
        false => transients::get(name),
    };
    let held: Result<Vec<Option<Value>>, SdkError> =
        [(key.as_str(), false), ("update_plugins", true)]
            .into_iter()
            .map(read)
            .collect();
    let mut held = held.map_err(why)?.into_iter();
    let (news, updates) = (held.next().flatten(), held.next().flatten());
    let updates = match updates {
        Some(Value::Json(json)) => Json::parse(&json).unwrap_or_default(),
        _ => Json::Null,
    };
    let services = ["sendinblue", "turnstile", "recaptcha", "stripe"];
    let board = dashboard::Board {
        forms: forms.posts().map_err(why)?.total,
        news: news.map(text),
        integrations: services
            .iter()
            .any(|name| site.option.get(name).is_some_and(Json::truthy)),
        update: updates
            .get("response")
            .and_then(|response| response.get("contact-form-7/wp-contact-form-7.php"))
            .is_some(),
    };
    dashboard::page(&site, &board).map(Value::Text)
}

/// A form by its ID, none for no form or a failed read.
fn find(id: u64) -> Option<ContactForm> {
    ContactForm::find(id).ok().flatten()
}

/// The single `_hash` or `_config_validation` value of a form; a read the
/// host fails is none, as [`find`] reads a form.
fn single(id: u64, key: &str) -> Option<Value> {
    let values = meta::get(ObjectKind::Post, id, key).ok();
    values.and_then(|values| values.into_iter().next())
}

/// `save()` of the configuration validator: `_config_validation`
/// deleted, then the errors found written.
fn keep_validation(id: u64, errors: &Option<Json>) -> Result<(), String> {
    let key = "_config_validation";
    meta::delete(ObjectKind::Post, id, key, None).map_err(why)?;
    if let Some(errors) = errors {
        let value = Value::Json(errors.encode());
        meta::update(ObjectKind::Post, id, key, &value, None).map_err(why)?;
    }
    Ok(())
}

/// Every form, as `WPCF7_ContactForm::find()` reads them.
fn all_forms() -> Result<Vec<ContactForm>, String> {
    let query = query::Query::new()
        .var("post_type", &hyscribe_sdk::json::string(POST_TYPE))
        .var("post_status", "\"any\"")
        .var("posts_per_page", "-1")
        .var("orderby", "\"ID\"")
        .var("order", "\"ASC\"");
    let found = query.posts().map_err(why)?;
    Ok(found
        .posts
        .iter()
        .filter_map(|post| find(post.id))
        .collect())
}

/// A form's `_config_validation`.
fn stored(id: u64) -> Json {
    match single(id, "_config_validation") {
        Some(Value::Json(json)) => Json::parse(&json).unwrap_or_default(),
        _ => Json::Null,
    }
}

/// Runs a plan: the writes it makes, then where it sends the browser.
fn run(site: &Host, plan: Plan) -> Answer {
    match plan {
        Plan::Write(write, then) => {
            let [_, home] = &site.site;
            let id = match write.id {
                Some(id) => update(site, &write, id, home).map(|()| id)?,
                None => insert(&write, home)?,
            };
            if let Some(errors) = &write.validation {
                keep_validation(id, errors)?;
            }
            leave(&Plan::Redirect(save::redirect(&then, id))).map_err(why)
        }
        Plan::Validate(url) => {
            let now = hyscribe_sdk::clock::time().map_err(why)?;
            let (kept, option) = save::bulk(site, &all_forms()?, &site.option, now)?;
            for (id, errors) in &kept {
                keep_validation(*id, errors)?;
            }
            options::set("wpcf7", &Value::Json(option.encode()), None).map_err(why)?;
            leave(&Plan::Redirect(url)).map_err(why)
        }
        Plan::Delete(ids, then) => {
            for id in ids {
                if !(site.calls.wp_delete_post)(id, true).map_err(why)? {
                    let die = Plan::Die(translate("Error in deleting."), 500);
                    return leave(&die).map_err(why);
                }
            }
            run(site, *then)
        }
        plan => leave(&plan).map_err(why),
    }
}

/// `save()` of a form saved before: `wp_update_post()`, then each
/// property's meta, `_locale` and a missing `_hash`; nothing more when
/// the post is gone.
fn update(site: &Host, write: &save::Write, id: u64, home: &str) -> Result<(), String> {
    let slashed = |text: &str| crate::install::slash(&Json::text(text));
    let postarr = Json::map(Vec::from([
        ("ID", Json::Number(id.to_string())),
        ("post_status", Json::text("publish")),
        ("post_title", slashed(&write.title)),
        ("post_content", slashed(&write.content)),
    ]));
    let id = (site.calls.wp_update_post)(&postarr.encode()).map_err(why)?;
    if id == 0 {
        return Ok(());
    }
    for (key, value) in &write.meta {
        let value = match Json::parse(value).unwrap_or_default() {
            Json::Text(text) => Value::Text(text),
            other => Value::Json(other.encode()),
        };
        meta::update(ObjectKind::Post, id, key, &value, None).map_err(why)?;
    }
    crate::install::add_hash(id, home)?;
    Ok(())
}

/// `save()` of a new form: `wp_insert_post()` with its meta, then its
/// `_hash`, as `wpcf7_install()` writes the first form.
fn insert(write: &save::Write, home: &str) -> Result<u64, String> {
    let meta: Vec<(String, Json)> = write
        .meta
        .iter()
        .map(|(key, value)| {
            (
                key.clone(),
                crate::install::slash(&Json::parse(value).unwrap_or_default()),
            )
        })
        .collect();
    let slashed = |text: &str| crate::install::slash(&Json::text(text));
    let postarr = Json::map(Vec::from([
        ("post_type", Json::text(POST_TYPE)),
        ("post_status", Json::text("publish")),
        ("post_title", slashed(&write.title)),
        ("post_content", slashed(&write.content)),
        ("meta_input", Json::Map(meta)),
    ]));
    let id = posts::insert(&postarr.encode()).map_err(why)?;
    crate::install::add_hash(id, home)?;
    Ok(id)
}

/// `wpcf7_admin_management_page()` after its `load-` action: a save, copy
/// or delete, the editor of a form, the validation page or the list.
pub(crate) fn forms(_: Vec<Value>) -> Answer {
    forms_of(Host::read(
        get_superglobal(),
        request_superglobal(),
        request_method(),
    ))
}

/// [`forms`] of what the request answered.
fn forms_of(site: Result<Host, SdkError>) -> Answer {
    let site = site.map_err(why)?;
    let action = request(&site, "action");
    if let Some(plan) = save::plan(&site, &action, &find)? {
        return run(&site, plan);
    }
    let post = crate::post_id(&request(&site, "post"));
    if let Some(form) = find(post) {
        let hash = single(form.id, "_hash").map(text).unwrap_or_default();
        let editing = Editing {
            form: &form,
            hash: &hash,
            initial: false,
        };
        return editor::page(&site, &editing).map(Value::Text);
    }
    let found = |args: &[(&str, String)]| {
        let mut query = query::Query::new()
            .var("post_type", &hyscribe_sdk::json::string(POST_TYPE))
            .var("post_status", "\"any\"");
        for (name, value) in args {
            query = query.var(name, &hyscribe_sdk::json::string(value));
        }
        query.posts().map_err(why)
    };
    if action == "validate" && site.can("wpcf7_edit_contact_forms", None) {
        let all = found(&[("posts_per_page", "-1".into())])?;
        return list::validate_page(&site, all.total).map(Value::Text);
    }
    let option = (site.calls.get_user_option)("wpcf7_contact_forms_per_page").map_err(why)?;
    let per_page = list::per_page(option.map(text).as_deref());
    let args = list::find_args(&site, per_page);
    let args: Vec<(&str, String)> = args.into_iter().collect();
    let page = found(&args)?;
    let mut rows = Vec::new();
    for post in page.posts {
        let Some(form) = find(post.id) else {
            continue;
        };
        let errors = Errors::restore(&stored(post.id)).count();
        let author =
            hyscribe_sdk::reads::get_the_author_meta("display_name", post.author).map_err(why)?;
        rows.push(Row {
            form,
            author: Some(author),
            date: (site.calls.get_date_from_gmt)(&post.date_gmt).map_err(why)?,
            errors,
        });
    }
    let listed = Listed {
        rows,
        total: page.total,
    };
    list::page(&site, &listed, per_page).map(Value::Text)
}

/// `wpcf7_admin_add_new_page()`: the editor of the template.
pub(crate) fn add_new(_: Vec<Value>) -> Answer {
    add_new_of(Host::read(
        get_superglobal(),
        request_superglobal(),
        request_method(),
    ))
}

/// [`add_new`] of what the request answered.
fn add_new_of(site: Result<Host, SdkError>) -> Answer {
    let site = site.map_err(why)?;
    let action = request(&site, "action");
    if let Some(plan) = save::plan(&site, &action, &find)? {
        return run(&site, plan);
    }
    let [email, home] = &site.site;
    let template = crate::install::get_template(email, home, &site.locale);
    let editing = Editing {
        form: &template,
        hash: "",
        initial: true,
    };
    editor::page(&site, &editing).map(Value::Text)
}

/// `wpcf7_admin_enqueue_scripts( $hook_suffix )`: on Contact Form 7's
/// pages, the `wpcf7` object before its admin script, with the form edited.
pub(crate) fn admin_scripts(args: Vec<Value>) -> Answer {
    let suffix = match args.first() {
        Some(Value::Text(suffix)) => suffix.clone(),
        _ => String::new(),
    };
    if !suffix.contains("wpcf7") {
        return Ok(Value::Null);
    }
    admin_scripts_of(Host::read(
        get_superglobal(),
        request_superglobal(),
        request_method(),
    ))
}

/// [`admin_scripts`] of what the request answered.
fn admin_scripts_of(site: Result<Host, SdkError>) -> Answer {
    let site = site.map_err(why)?;
    let page = request(&site, "page");
    let [email, home] = &site.site;
    let template = crate::install::get_template(email, home, &site.locale);
    let form = match page.as_str() {
        "wpcf7" => find(crate::post_id(&request(&site, "post"))),
        "wpcf7-new" => Some(template),
        _ => None,
    };
    let errors = match &form {
        Some(form) if page == "wpcf7" => Errors::restore(&stored(form.id)),
        _ => Errors::default(),
    };
    let editing = form.as_ref().map(|form| Editing {
        form,
        hash: "",
        initial: page == "wpcf7-new",
    });
    let code = editor::script(&site, editing.as_ref().map(|editing| (editing, &errors)))?;
    admin_script(&code).map_err(why)?;
    Ok(Value::Null)
}

/// `wpcf7_map_meta_cap( $caps, $cap )`: Contact Form 7's capabilities
/// as the primitive ones they need.
pub(crate) fn map_meta_cap(args: Vec<Value>) -> Answer {
    let caps = match args.first() {
        Some(Value::Json(json)) => Json::parse(json).unwrap_or_default(),
        _ => Json::Null,
    };
    let cap = match args.get(1) {
        Some(Value::Text(cap)) => cap.as_str(),
        _ => "",
    };
    let mapped = |name: &str| match name {
        "wpcf7_edit_contact_form"
        | "wpcf7_edit_contact_forms"
        | "wpcf7_delete_contact_form"
        | "wpcf7_delete_contact_forms" => Some("publish_pages"),
        "wpcf7_read_contact_form" | "wpcf7_read_contact_forms" => Some("edit_posts"),
        "wpcf7_manage_integration" => Some("manage_options"),
        "wpcf7_submit" => Some("read"),
        _ => None,
    };
    let mut kept: Vec<Json> = caps
        .items()
        .into_iter()
        .filter(|held| mapped(&held.string()).is_none())
        .cloned()
        .collect();
    if let Some(primitive) = mapped(cap) {
        kept.push(Json::text(primitive));
    }
    Ok(Value::Json(Json::List(kept).encode()))
}

#[cfg(test)]
mod tests;
