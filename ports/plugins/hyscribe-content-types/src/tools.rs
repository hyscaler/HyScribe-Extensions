// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Tools screen of Custom Post Type UI: `cptui_do_import_types_taxes()`
//! with `cptui_import_types_taxes_settings()`, the export of the two options,
//! and the markup of its Post types and Taxonomies tabs.
//!
//! The original stores whatever JSON an import box decodes to. This port
//! stores it only when it has the shape the plugin's own export has (see
//! [`valid`]) and answers `import_fail` for anything else, writing nothing.

use alloc::format;
use alloc::string::String;

use crate::json::{EXPORT, Json, encode, parse};
use crate::php;

/// The longest post type name WordPress takes, in bytes.
pub const POST_TYPE_NAME: usize = 20;
/// The longest taxonomy name WordPress takes, in bytes.
pub const TAXONOMY_NAME: usize = 32;

/// How many entries an import may hold.
const ENTRIES: usize = 1000;
/// How many members an array inside an entry may hold.
const MEMBERS: usize = 256;
/// The longest text inside an entry, in bytes.
const TEXT: usize = 65_536;

/// Which of the two options exist, as `delete_option()` needs them.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Exists {
    /// `cptui_post_types` is stored.
    pub post_types: bool,
    /// `cptui_taxonomies` is stored.
    pub taxonomies: bool,
}

/// What an import does to one option.
#[derive(Clone, Debug, PartialEq)]
pub enum Change {
    /// `update_option()` with this value.
    Set(Json),
    /// `delete_option()`.
    Delete,
}

/// What `cptui_do_import_types_taxes()` leaves behind.
#[derive(Debug, PartialEq)]
pub struct Import {
    /// The admin notice it adds: `import_success` or `import_fail`.
    pub notice: Option<&'static str>,
    /// The change to `cptui_post_types`.
    pub post_types: Option<Change>,
    /// The change to `cptui_taxonomies`.
    pub taxonomies: Option<Change>,
    /// `set_transient( 'cptui_flush_rewrite_rules' )`.
    pub flush: bool,
}

/// One import box as the original reads it.
struct Posted {
    /// `json_decode( stripslashes_deep( trim( $box ) ), true )`, `null` kept out.
    decoded: Option<Json>,
    /// The box is the delete marker `{""}`.
    marker: bool,
}

impl Posted {
    fn decoded_empty(&self) -> bool {
        self.decoded.as_ref().is_none_or(php::empty)
    }
}

/// A box PHP's `empty()` does not skip. `text` is what the visitor typed;
/// WordPress slashes `$_POST` and the original strips the slashes again after
/// `trim()`, which leaves a difference only at the edges.
fn read(text: Option<&str>) -> Option<Posted> {
    let slashed = php::addslashes(text?);
    if slashed.is_empty() || slashed == "0" {
        return None;
    }
    let unslashed = php::stripslashes(php::trim(&slashed));
    Some(Posted {
        marker: unslashed == "{\"\"}",
        decoded: parse(&unslashed).filter(|value| *value != Json::Null),
    })
}

/// Whether a decoded import has the shape of an export: an object of entries,
/// each an object with a `name` of a legal length, whose other members are
/// texts, whole numbers, booleans or nulls, or arrays of those. No float, no
/// control character in a name, and the sizes bounded.
pub fn valid(data: &Json, name_max: usize) -> bool {
    let Json::Map(entries) = data else {
        return false;
    };
    if entries.len() > ENTRIES {
        return false;
    }
    entries.iter().all(|(key, entry)| {
        plain_name(key, name_max)
            && matches!(entry, Json::Map(_))
            && matches!(entry.get("name"), Json::Str(name) if plain_name(name, name_max))
            && entry.entries().iter().all(|(_, member)| member_ok(member))
    })
}

fn plain_name(name: &str, max: usize) -> bool {
    !name.is_empty() && name.len() <= max && !name.chars().any(char::is_control)
}

fn member_ok(member: &Json) -> bool {
    match member {
        Json::List(items) => items.len() <= MEMBERS && items.iter().all(scalar_ok),
        Json::Map(pairs) => {
            pairs.len() <= MEMBERS
                && pairs
                    .iter()
                    .all(|(key, value)| key.len() <= TEXT && scalar_ok(value))
        }
        scalar => scalar_ok(scalar),
    }
}

fn scalar_ok(value: &Json) -> bool {
    match value {
        Json::Null | Json::Bool(_) | Json::Int(_) => true,
        Json::Str(text) => text.len() <= TEXT,
        Json::Float(_) | Json::List(_) | Json::Map(_) => false,
    }
}

/// Which option a box is for.
#[derive(Clone, Copy, PartialEq, Eq)]
enum Kind {
    PostTypes,
    Taxonomies,
}

/// `cptui_do_import_types_taxes()` for the two boxes, `None` for a box that
/// was not posted.
pub fn import(post: Option<&str>, tax: Option<&str>, exists: Exists) -> Import {
    let (post, tax) = (read(post), read(tax));
    let mut result = Import {
        notice: None,
        post_types: None,
        taxonomies: None,
        flush: false,
    };
    if post.is_none() && tax.is_none() {
        return result;
    }
    // Both boxes filled, neither a delete marker, and nothing decoded from either.
    let useless = |posted: &Option<Posted>| {
        posted
            .as_ref()
            .is_some_and(|p| !p.marker && p.decoded_empty())
    };
    if useless(&post) && useless(&tax) {
        return result;
    }
    let delete = if tax.as_ref().is_some_and(|t| t.marker) {
        Some(Kind::Taxonomies)
    } else if post.as_ref().is_some_and(|p| p.marker) {
        Some(Kind::PostTypes)
    } else {
        None
    };
    let post_data = post.and_then(|p| p.decoded);
    let tax_data = tax.and_then(|t| t.decoded);
    if post_data.is_none() && tax_data.is_none() && delete.is_none() {
        return result;
    }
    let (kind, data, name_max, present) = if post_data.as_ref().is_some_and(|d| !php::empty(d))
        || delete == Some(Kind::PostTypes)
    {
        (
            Kind::PostTypes,
            post_data,
            POST_TYPE_NAME,
            exists.post_types,
        )
    } else if tax_data.as_ref().is_some_and(|d| !php::empty(d)) || delete == Some(Kind::Taxonomies)
    {
        (Kind::Taxonomies, tax_data, TAXONOMY_NAME, exists.taxonomies)
    } else {
        result.notice = Some("import_fail");
        return result;
    };
    let settings = data.filter(|d| !php::empty(d));
    let change = match settings {
        None => present.then_some(Change::Delete),
        Some(settings) if valid(&settings, name_max) => Some(Change::Set(settings)),
        Some(_) => {
            result.notice = Some("import_fail");
            return result;
        }
    };
    result.notice = Some(if change.is_some() {
        "import_success"
    } else {
        "import_fail"
    });
    result.flush = true;
    match kind {
        Kind::PostTypes => result.post_types = change,
        Kind::Taxonomies => result.taxonomies = change,
    }
    result
}

/// `wp_json_encode()` of an option for the export box, its non-empty
/// descriptions as `wp_slash( html_entity_decode() )`; `None` for a value
/// PHP would fail on (a description that is an array) or print by rules the
/// port does not hold (a float).
pub fn export(stored: &Json) -> Option<String> {
    let mut data = stored.clone();
    if let Json::Map(types) = &mut data {
        for (_, values) in types.iter_mut() {
            let Json::Map(fields) = values else { continue };
            let description = fields
                .iter()
                .find(|(key, _)| key == "description")
                .map(|(_, v)| v.clone());
            let Some(description) = description.filter(|d| !php::empty(d)) else {
                continue;
            };
            let text = match &description {
                Json::List(_) | Json::Map(_) => return None,
                other => php::to_str(other)?,
            };
            Json::set(
                fields,
                "description",
                Json::Str(php::addslashes(&php::html_entity_decode(&text))),
            );
        }
    }
    encode(&data, EXPORT)
}

/// The tab of the Tools screen this port prints.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tab {
    /// Post types, the default.
    PostTypes,
    /// Taxonomies.
    Taxonomies,
}

/// What the screen prints, every URL and attribute already escaped.
pub struct Screen<'a> {
    /// The open tab.
    pub tab: Tab,
    /// `cptui_get_post_type_data()` or `cptui_get_taxonomy_data()`, for the open tab.
    pub stored: &'a Json,
    /// The four tab links, `esc_url( admin_url( 'admin.php?page=cptui_tools' ) )` and its `action` variants.
    pub links: [&'a str; 4],
    /// The nonce field's value, `esc_attr()`ed.
    pub nonce: &'a str,
    /// The `_wp_http_referer` value, `esc_attr()`ed.
    pub referer: &'a str,
    /// The admin page title, escaped.
    pub title: &'a str,
}

const LEAD: &str = "If you are wanting to migrate registered post types or taxonomies from this site to another, that will also use Custom Post Type UI, use the import and export functionality. If you are moving away from Custom Post Type UI, use the information in the &quot;Get Code&quot; tab.";

/// `cptui_tools()` for the Post types and Taxonomies tabs; `None` when the
/// export holds what the port cannot print.
pub fn page(screen: &Screen<'_>) -> Option<String> {
    let (key, plural, lower, singular, empty, name) = match screen.tab {
        Tab::PostTypes => (
            "post",
            "Post Types",
            "post types",
            "post type",
            "No post types registered yet.",
            "Post types",
        ),
        Tab::Taxonomies => (
            "tax",
            "Taxonomies",
            "taxonomies",
            "taxonomy",
            "No taxonomies registered yet.",
            "Taxonomies",
        ),
    };
    let content = if php::empty(screen.stored) {
        String::from(empty)
    } else {
        export(screen.stored)?
    };
    let select = if screen.tab == Tab::PostTypes {
        "this.select();"
    } else {
        "this.select()"
    };
    let open = |tab: Tab| {
        if tab == screen.tab {
            (" nav-tab-active", "true")
        } else {
            ("", "false")
        }
    };
    let names = [
        ("Post types", Tab::PostTypes),
        ("Taxonomies", Tab::Taxonomies),
        ("Get code", Tab::PostTypes),
        ("Debug info", Tab::PostTypes),
    ];
    let mut tabs = String::new();
    for (at, ((label, tab), link)) in names.iter().zip(screen.links).enumerate() {
        let (class, selected) = if at < 2 { open(*tab) } else { ("", "false") };
        tabs.push_str(&format!(
            "<a class=\"nav-tab{class}\" href=\"{}\" aria-selected=\"{selected}\">{label}</a>",
            link
        ));
    }
    let mut out = String::new();
    out.push_str("<div class=\"wrap\">\t<a class=\"button button-secondary cptui-back-to-top\" href=\"#\">Back to top &uarr;</a>\n");
    out.push_str(&format!("\t<h1>{name} - {}</h1>", screen.title));
    out.push_str(&format!(
        "<nav class=\"nav-tab-wrapper wp-clearfix\" aria-label=\"Secondary menu\">{tabs}</nav>\n"
    ));
    out.push_str(&format!("\t<p>{LEAD}</p>\n\n"));
    out.push_str("\t<p>\n\t\t<strong>NOTE</strong>: This will not export the associated posts or taxonomy terms, just the settings.\t</p>\n");
    out.push_str("\t<table class=\"form-table cptui-table\">\n\t\t\t\t\t<tr>\n\t\t\t\t<td class=\"outer\">\n");
    out.push_str(&format!(
        "\t\t\t\t\t<h2><label for=\"cptui_{key}_import\">Import {plural}</label></h2>\n\n"
    ));
    out.push_str("\t\t\t\t\t<form method=\"post\">\n");
    out.push_str(&format!("\t\t\t\t\t\t<textarea class=\"cptui_{key}_import\" placeholder=\"Paste content here.\" id=\"cptui_{key}_import\" name=\"cptui_{key}_import\"></textarea>\n\n"));
    out.push_str("\t\t\t\t\t\t<p class=\"wp-ui-highlight\">\n\t\t\t\t\t\t\t<strong>Note:</strong> Importing will overwrite previous registered settings.\t\t\t\t\t\t</p>\n\n");
    out.push_str(&format!("\t\t\t\t\t\t<p>\n\t\t\t\t\t\t\t<strong>To import {lower} from a different WordPress site, paste the exported content from that site and click the &quot;Import&quot; button.</strong>\n\t\t\t\t\t\t</p>\n\n"));
    out.push_str("\t\t\t\t\t\t<p>\n\t\t\t\t\t\t\t<input class=\"button button-primary\" type=\"submit\" value=\"Import\" />\n\t\t\t\t\t\t</p>\n");
    out.push_str(&format!("\t\t\t\t\t\t<input type=\"hidden\" id=\"cptui_typetaximport_nonce_field\" name=\"cptui_typetaximport_nonce_field\" value=\"{}\" /><input type=\"hidden\" name=\"_wp_http_referer\" value=\"{}\" />", screen.nonce, screen.referer));
    out.push_str("\t\t\t\t\t</form>\n\t\t\t\t</td>\n\t\t\t\t<td class=\"outer\">\n");
    out.push_str(&format!("\t\t\t\t\t<h2><label for=\"cptui_{key}_export\">Export {plural} settings</label></h2>\n\t\t\t\t\t\t\t\t\t\t"));
    out.push_str(&format!("<textarea title=\"To copy the system info, click below then press Ctrl + C (PC) or Cmd + C (Mac).\" onclick=\"this.focus();{select}\" onfocus=\"this.focus();this.select();\" readonly=\"readonly\" aria-readonly=\"true\" class=\"cptui_{key}_import\" id=\"cptui_{key}_export\" name=\"cptui_{key}_export\">{}</textarea>\n\n", php::htmlspecialchars(&content)));
    out.push_str(&format!("\t\t\t\t\t<p>\n\t\t\t\t\t\t<strong>Use the content above to import current {lower} into a different WordPress site. You can also use this to simply back up your {singular} settings.</strong>\n\t\t\t\t\t</p>\n"));
    out.push_str("\t\t\t\t</td>\n\t\t\t</tr>\n\t\t\t</table>\n\t</div><!-- End .wrap -->");
    Some(out)
}
