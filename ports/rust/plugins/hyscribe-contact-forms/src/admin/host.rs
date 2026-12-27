// SPDX-License-Identifier: AGPL-3.0-or-later

//! The admin screens on the site: the menu, the pages' load and print
//! callbacks and `wpcf7_map_meta_cap()`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{
    ObjectKind, SdkError, Value, admin, auth, context, format as wp, meta, options, posts, query,
    reads, superglobals,
};

use super::editor::{self, Editing};
use super::list::{self, Listed, Row};
use super::save::{self, Plan};
use super::{Kses, Site, request};
use crate::form::{ContactForm, POST_TYPE};
use crate::json::Json;
use crate::{Answer, Cb, why};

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
    pub(crate) fn read() -> Result<Host, SdkError> {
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
            uri: crate::request_uri()?,
            get: superglobals::get()?,
            post: superglobals::post()?,
            request: Json::parse(&superglobals::request()?).unwrap_or_default(),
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
    fn kses(&self, html: &str, context: Kses) -> Result<String, String> {
        let kept = match context {
            Kses::Form => hyscribe_sdk::wp::wp_kses(html, &super::kses::form_html()),
            Kses::Mail => hyscribe_sdk::wp::wp_kses_post(html),
        };
        kept.map_err(why)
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

/// `wpcf7_load_contact_form_admin()` on each page's `load-` action: the
/// save, copy or delete asked for. One that cannot finish ends the request
/// too, so no page prints as if it had.
pub(crate) fn load(_: Vec<Value>) -> Answer {
    let done = Host::read().map_err(why).and_then(|site| {
        let action = request(&site, "action");
        save::plan(&site, &action, &find)?.map_or(Ok(()), |plan| run(&site, plan))
    });
    let ended = done.or_else(|error| admin::wp_die(&wp::esc_html(&error), "", 501).map_err(why));
    ended.map(|()| Value::Null)
}

/// Runs a plan: the writes it makes, then where it sends the browser.
fn run(site: &Host, plan: Plan) -> Result<(), String> {
    match plan {
        Plan::Die(message, status) => admin::wp_die(&message, "", status).map_err(why),
        Plan::Redirect(url) => admin::wp_safe_redirect(&url, 302).map_err(why),
        Plan::Write(write, then) => {
            let [_, home] = &site.site;
            let id = store(&write, home)?;
            run(site, Plan::Redirect(save::redirect(&then, id)))
        }
        Plan::Delete(ids, then) => {
            let then = delete(ids, *then, |id| posts::delete(id, true))?;
            run(site, then)
        }
    }
}

/// The forms deleted in order, then `then`; one that `one` does not delete
/// ends the request there.
fn delete(
    ids: Vec<u64>,
    then: Plan,
    one: fn(u64) -> Result<bool, SdkError>,
) -> Result<Plan, String> {
    for id in ids {
        if !one(id).map_err(why)? {
            return Ok(Plan::Die(translate("Error in deleting."), 500));
        }
    }
    Ok(then)
}

/// `save()`: `wp_insert_post()` or `wp_update_post()` with the form's
/// meta, then its `_hash` when it has none.
fn store(write: &save::Write, home: &str) -> Result<u64, String> {
    let slashed = |text: &str| crate::install::slash(&Json::text(text));
    let meta = write.meta.iter().map(|(key, value)| {
        let value = Json::parse(value).unwrap_or_default();
        (key.clone(), crate::install::slash(&value))
    });
    let mut postarr = Vec::from([
        ("post_status", Json::text("publish")),
        ("post_title", slashed(&write.title)),
        ("post_content", slashed(&write.content)),
        ("meta_input", Json::Map(meta.collect())),
    ]);
    let id = match write.id {
        Some(id) => {
            postarr.push(("ID", Json::Number(id.to_string())));
            posts::update(&Json::map(postarr).encode())
        }
        None => {
            postarr.push(("post_type", Json::text(POST_TYPE)));
            posts::insert(&Json::map(postarr).encode())
        }
    };
    let id = id.map_err(why)?;
    crate::install::add_hash(id, home)?;
    Ok(id)
}

/// A form's author; a site that refuses the plugin the names of its users
/// lists the forms without them.
fn named(answer: Result<String, SdkError>) -> Result<Option<String>, String> {
    match answer {
        Err(SdkError::Denied(_)) => Ok(None),
        answer => answer.map(Some).map_err(why),
    }
}

/// `wpcf7_admin_management_page()`: the editor of a form, the validation
/// page or the list.
pub(crate) fn forms(_: Vec<Value>) -> Answer {
    let site = Host::read().map_err(why)?;
    let action = request(&site, "action");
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
        let author = named(reads::get_the_author_meta("display_name", post.author))?;
        rows.push(Row {
            form,
            author,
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
    let site = Host::read().map_err(why)?;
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
