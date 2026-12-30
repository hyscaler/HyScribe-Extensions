// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form CFDB7 1.4.5 ported to HyScribe (ADR 0022): each Contact
//! Form 7 submission saved to `{prefix}db7_forms` as CFDB7 saves it, the
//! Contact Forms page with its lists, entry details, bulk actions and CSV
//! export, and the export's delimiter setting. Uploaded files are not
//! copied, and its notices and add-on pages are not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{
    Plugin, SdkError, Value, admin as pages, clock, context, db, hooks, options, roles,
};

pub mod admin;
pub mod csv;
mod host;
pub mod php;
pub mod save;
pub mod settings;
pub mod site;
pub mod table;
pub mod url;

use host::Host;
use php::Val;
use save::Submission;

/// The capability CFDB7 gives administrators.
pub const CAPABILITY: &str = "cfdb7_access";

/// The roles WordPress makes, which deactivation takes the capability from.
const ROLES: [&str; 5] = [
    "administrator",
    "editor",
    "author",
    "contributor",
    "subscriber",
];

hyscribe_sdk::callbacks! {
    enum Cb {
        Init => on_init,
        Save => on_send,
        Load => on_load,
        Page => on_page,
        Settings => on_settings,
        Field => on_field,
        Sanitize => on_sanitize,
        Delimiter => on_delimiter,
        Links => on_links,
        PlainLinks => on_plain_links,
        Styles => on_styles,
    }
}

type Answer = Result<Value, String>;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// `cfdb7_init()` on `init`: its own actions for add-ons.
fn on_init(_: Vec<Value>) -> Answer {
    hooks::fire::<FormEntries>("cfdb7_init", &[]);
    if context::is_admin().map_err(why)? {
        hooks::fire::<FormEntries>("cfdb7_admin_init", &[]);
    }
    Ok(Value::Null)
}

/// `cfdb7_before_send_mail()` on `wpcf7_before_send_mail`.
fn on_send(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter().map(host::val);
    let form = args.next().unwrap_or(Val::Null);
    let submission = args.nth(1).unwrap_or(Val::Null);
    let id = form.get("id").map_or(0, |id| php::intval(&id.text()));
    let tags = form.get("form_tags").map(Val::entries).unwrap_or_default();
    let tags = tags.iter().map(|(_, tag)| tag.get("name").map(Val::text));
    let files = Val::parse_json(&hyscribe_sdk::superglobals::files().unwrap_or_default());
    let files = files.unwrap_or(Val::Null);
    let submission = Submission {
        form: id.max(0).unsigned_abs(),
        tags: tags.map(Option::unwrap_or_default).collect(),
        posted: submission.get("posted_data").cloned().unwrap_or(Val::Null),
        files: files.entries().iter().map(|(key, _)| key.text()).collect(),
    };
    save::save(&Host::read(), &submission);
    Ok(Value::Null)
}

/// The page's load: its export, bulk actions and checks.
fn on_load(_: Vec<Value>) -> Answer {
    let done = match admin::load(&Host::read()) {
        admin::Load::Show => Ok(()),
        admin::Load::Die(message, title, status) => pages::wp_die(&message, &title, status),
        admin::Load::Csv(name, body) => {
            let now = clock::current_time("D, d M Y H:i:s", true).map_err(why)?;
            let modified = format!("{} GMT", host::val(now).text());
            let disposition = format!("attachment;filename={name}");
            let headers = [
                ("Expires", "Tue, 03 Jul 2001 06:00:00 GMT"),
                (
                    "Cache-Control",
                    "max-age=0, no-cache, must-revalidate, proxy-revalidate",
                ),
                ("Last-Modified", modified.as_str()),
                ("Content-Type", "text/csv; charset=UTF-8"),
                ("Content-Disposition", disposition.as_str()),
                ("Content-Transfer-Encoding", "binary"),
            ];
            hyscribe_sdk::rewrite::respond(200, &headers, &body)
        }
    };
    done.map(|()| Value::Null).map_err(why)
}

fn on_page(_: Vec<Value>) -> Answer {
    Ok(Value::Text(admin::page(&Host::read())))
}

fn on_settings(_: Vec<Value>) -> Answer {
    let fields = pages::settings_fields(settings::GROUP).map_err(why)?;
    let sections = pages::do_settings_sections::<FormEntries>(settings::GROUP);
    let page = settings::page(
        &String::from_utf8_lossy(&fields),
        &String::from_utf8_lossy(&sections),
        pages::SUBMIT_BUTTON,
    );
    Ok(Value::Text(page))
}

/// `get_option( 'cfdb7_csv_delimiter', ',' )`.
fn delimiter() -> Result<String, String> {
    match options::get(settings::OPTION).map_err(why)? {
        Some(value) => Ok(host::val(value).text()),
        None => Ok(",".into()),
    }
}

fn on_field(_: Vec<Value>) -> Answer {
    Ok(Value::Text(settings::field(&delimiter()?)))
}

fn on_sanitize(args: Vec<Value>) -> Answer {
    let given = args.into_iter().next().map(host::val).unwrap_or(Val::Null);
    Ok(Value::Text(settings::sanitize(&given.text()).into()))
}

/// `set_delimiter()` on `cfdb7_csv_delimiter`.
fn on_delimiter(_: Vec<Value>) -> Answer {
    Ok(Value::Text(delimiter()?))
}

fn on_links(args: Vec<Value>) -> Answer {
    Ok(submissions(args, admin::SLUG))
}

fn on_plain_links(args: Vec<Value>) -> Answer {
    Ok(submissions(args, admin::PLAIN_SLUG))
}

fn submissions(args: Vec<Value>, slug: &str) -> Value {
    let links = args.into_iter().next().map(host::val).unwrap_or(Val::Null);
    host::value(&settings::links(&links, slug))
}

/// `admin-style.css`, which CFDB7 adds to every admin page.
fn on_styles(_: Vec<Value>) -> Answer {
    let style = Asset {
        kind: AssetKind::Style,
        handle: "cfdb7-admin-style".into(),
        src: "css/admin-style.css".into(),
        deps: Vec::new(),
        version: Some("1.4.1".into()),
        placement: "all".into(),
    };
    assets::register(&style)
        .and_then(|()| assets::enqueue(AssetKind::Style, "cfdb7-admin-style"))
        .map(|()| Value::Null)
        .map_err(why)
}

/// `cfdb7_create_table()`'s statement.
fn schema(table: &str, charset: &str) -> String {
    format!(
        "CREATE TABLE {table} (\n            form_id bigint(20) NOT NULL AUTO_INCREMENT,\n            form_post_id bigint(20) NOT NULL,\n            form_value longtext NOT NULL,\n            form_date datetime DEFAULT '0000-00-00 00:00:00' NOT NULL,\n            PRIMARY KEY  (form_id)\n        ) {charset}"
    )
}

/// The Contact Forms menu, under [`admin::SLUG`] or, when the host refuses
/// it as no page slug, [`admin::PLAIN_SLUG`], and the Submissions link to
/// the one taken. Requests run in instances `init` did not, so the link's
/// slug is carried by which callback is on its filter. A page the host
/// refuses otherwise leaves the rest working.
fn add_pages(mut menu: impl FnMut(&str) -> Result<(), SdkError>) -> Result<(), SdkError> {
    let (mut slug, mut link) = (admin::SLUG, Cb::Links);
    let mut added = menu(slug);
    if matches!(&added, Err(SdkError::Invalid(why)) if why.ends_with("is not a page slug")) {
        (slug, link) = (admin::PLAIN_SLUG, Cb::PlainLinks);
        added = menu(slug);
    }
    let _refused = added.and_then(|()| {
        pages::add_submenu_page(
            slug,
            "CFDB7 Settings",
            "Settings",
            "manage_options",
            settings::PAGE,
            Cb::Settings,
            None,
        )
    });
    let filter = "plugin_action_links_contact-form-cfdb7/contact-form-cfdb-7.php";
    hooks::on_filter(filter, link, 10, 1)
}

/// The plugin.
pub struct FormEntries;

impl Plugin for FormEntries {
    fn init() -> Result<(), String> {
        let (export, title) = ("cfdb7_export_section", "CSV Export");
        let done = [
            hooks::on_action("init", Cb::Init, 10, 0),
            hooks::on_action("wpcf7_before_send_mail", Cb::Save, 10, 3),
            hooks::on_action(&format!("load-{}", admin::SCREEN), Cb::Load, 10, 0),
            hooks::on_action("admin_enqueue_scripts", Cb::Styles, 10, 1),
            hooks::on_filter("cfdb7_csv_delimiter", Cb::Delimiter, 10, 1),
            pages::register_setting(
                settings::GROUP,
                settings::OPTION,
                "{\"type\":\"string\"}",
                Some(Cb::Sanitize as u32),
            ),
            pages::add_settings_section(export, title, None, settings::GROUP),
            pages::add_settings_field(
                settings::OPTION,
                "Delimiter",
                Cb::Field,
                settings::GROUP,
                export,
                "{}",
            ),
            add_pages(|slug| {
                pages::add_menu_page(
                    "Contact Forms",
                    "Contact Forms",
                    CAPABILITY,
                    slug,
                    Cb::Page,
                    "dashicons-list-view",
                    None,
                )
            }),
        ];
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map_err(why)?;
        Ok(())
    }

    fn activate() -> Result<(), String> {
        let table = db::table(host::TABLE).map_err(why)?;
        let charset = db::charset_collate().map_err(why)?;
        db::delta(&schema(&table, &charset)).map_err(why)?;
        let date = clock::current_time("Y-m-d G:i:s", true).map_err(why)?;
        let date = Value::Text(host::val(date).text());
        options::add("cfdb7_view_install_date", &date, Some(true)).map_err(why)?;
        roles::add_cap("administrator", CAPABILITY, true).map_err(why)?;
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        // A role the site no longer has has nothing to take back.
        for role in ROLES {
            let _gone = roles::remove_cap(role, CAPABILITY);
        }
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::FormEntries);
}

#[cfg(test)]
mod golden;
#[cfg(test)]
mod tests;
