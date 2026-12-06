// SPDX-License-Identifier: AGPL-3.0-or-later

//! The admin screens on the site: the menu, the pages' callbacks and `wpcf7_map_meta_cap()`;
//! what SDK 0.7 does not serve on an admin page goes through stubs that refuse.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{
    ObjectKind, SdkError, Value, admin, auth, context, format as wp, meta, options, posts, query,
    superglobals,
};

use super::editor::{self, Editing};
use super::list::{self, Listed, Row};
use super::save::{self, Plan};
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

/// `wp_safe_redirect()` or `wp_die()` from an admin action (SDK 0.8).
fn leave(_: &Plan) -> Result<Value, SdkError> {
    Err(SdkError::Invalid(
        "wp_safe_redirect() and wp_die() from an admin action are SDK 0.8's".into(),
    ))
}

/// `wp_update_post()` and `update_post_meta()` of a form, or
/// `wp_delete_post( $id, true )`, which the SDK does not serve.
fn change(_: u64) -> Result<Value, SdkError> {
    Err(SdkError::Invalid(
        "wp_update_post() and wp_delete_post() are not served".into(),
    ))
}

/// What the SDK answers for a request to an admin page, read once.
pub(crate) struct Host {
    admin: String,
    uri: String,
    get: String,
    post: String,
    request: Json,
    locale: String,
    validated: (String, u64),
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
    /// The request, its `$_GET` and `$_REQUEST` as given.
    pub(crate) fn read(
        get: Result<String, SdkError>,
        request: Result<String, SdkError>,
    ) -> Result<Host, SdkError> {
        let admin = text(context::get(
            "admin_url",
            &[Value::Text("admin.php".into())],
        )?);
        let names = ["wpcf7", "admin_email", "home"];
        let read: Result<Vec<Option<Value>>, SdkError> =
            names.iter().map(|name| options::get(name)).collect();
        let mut read = read?.into_iter().map(|value| value.unwrap_or(Value::Null));
        let bulk = match read.next() {
            Some(Value::Json(json)) => Json::parse(&json).unwrap_or_default(),
            _ => Json::Null,
        };
        let mut text_of = || read.next().map(text).unwrap_or_default();
        let site = [text_of(), text_of()];
        let bulk = bulk.get("bulk_validate").cloned().unwrap_or_default();
        let version = bulk.get("version").map(Json::string).unwrap_or_default();
        let invalid = bulk
            .get("count_invalid")
            .map_or(0, |n| crate::post_id(&n.string()));
        Ok(Host {
            admin,
            uri: context::request_uri()?,
            get: get?,
            post: superglobals::post()?,
            request: Json::parse(&request?).unwrap_or_default(),
            locale: context::determine_locale()?,
            site,
            validated: (version, invalid),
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
    fn strip_all_tags(&self, text: &str) -> Result<String, String> {
        wp::wp_strip_all_tags(text, true).map_err(why)
    }
    fn locale(&self) -> String {
        self.locale.clone()
    }
    fn bulk_validate(&self) -> (String, u64) {
        self.validated.clone()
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

/// `wpcf7_admin_dashboard_page()`, whose widgets are not ported.
pub(crate) fn dashboard(_: Vec<Value>) -> Answer {
    Err("Contact Form 7's dashboard is not ported".into())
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

/// Runs a plan: the writes it makes, then where it sends the browser.
fn run(site: &Host, plan: Plan) -> Answer {
    match plan {
        Plan::Write(write, then) => match write.id {
            Some(id) => change(id).map_err(why),
            None => {
                let [_, home] = &site.site;
                let id = insert(&write, home)?;
                leave(&Plan::Redirect(save::redirect(&then, id))).map_err(why)
            }
        },
        Plan::Delete(ids, then) => match ids.first() {
            Some(id) => change(*id).map_err(why),
            None => run(site, *then),
        },
        plan => leave(&plan).map_err(why),
    }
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
    forms_of(Host::read(get_superglobal(), request_superglobal()))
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
    let per_page = list::per_page(None);
    let args = list::find_args(&site, per_page);
    let args: Vec<(&str, String)> = args.into_iter().collect();
    let page = found(&args)?;
    let mut rows = Vec::new();
    for post in page.posts {
        let Some(form) = find(post.id) else {
            continue;
        };
        let errors = match single(post.id, "_config_validation") {
            Some(Value::Json(json)) => Json::parse(&json)
                .unwrap_or_default()
                .items()
                .iter()
                .map(|errors| errors.items().len())
                .sum(),
            _ => 0,
        };
        let author =
            hyscribe_sdk::reads::get_the_author_meta("display_name", post.author).map_err(why)?;
        rows.push(Row {
            form,
            author: Some(author),
            date: post.date_gmt,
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
    add_new_of(Host::read(get_superglobal(), request_superglobal()))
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
