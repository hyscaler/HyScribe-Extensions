// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Contact Forms page (`inc/admin-mainpage.php`, `admin-subpage.php`,
//! `admin-form-details.php`): the forms with their entry counts, a form's
//! entries, one entry, and the bulk actions and export its load answers.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};

use crate::csv;
use crate::php::{self, Key, Val};
use crate::site::{Entry, Order, Site};
use crate::table::{self, Table};

/// The page's slug, as CFDB7 names it.
pub const SLUG: &str = "cfdb7-list.php";

/// Its slug on a host that takes no `.php` in one (hyscaler/HyScribe#84).
/// The page hook and screen ID are the same as under [`SLUG`].
pub const PLAIN_SLUG: &str = "cfdb7-list";

/// The link to the page registered as `slug`, with `query` after it.
pub fn link(slug: &str, query: &str) -> String {
    format!("admin.php?page={slug}{query}")
}

/// The slug the page was asked by, which is the one it is registered as.
fn asked(site: &dyn Site) -> &'static str {
    match site.get("page").as_deref() {
        Some(PLAIN_SLUG) => PLAIN_SLUG,
        _ => SLUG,
    }
}

/// Its screen ID.
pub const SCREEN: &str = "toplevel_page_cfdb7-list";

/// Entries a page of the list shows.
const PER_PAGE: u64 = 100;

/// What the page's load answers before the page prints.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Load {
    /// The page prints.
    Show,
    /// `wp_die( $message, $title, $status )`.
    Die(String, String, u16),
    /// `wp_safe_redirect( $location )`: the export's next request.
    Redirect(String),
    /// The export's file, kept at its path, sent under its name.
    Serve(String, String),
}

/// `wp_die( $message )`.
pub fn die(message: &str) -> Load {
    Load::Die(message.into(), String::new(), 500)
}

/// What a PHP fatal error answers.
pub fn fatal() -> Load {
    die(
        "<p>There has been a critical error on this website. Please check your site admin email inbox for instructions. If you continue to have problems, please try the <a href=\"https://wordpress.org/support/forums/\">support forums</a>.</p><p><a href=\"https://wordpress.org/documentation/article/faq-troubleshooting/\">Learn more about troubleshooting WordPress.</a></p>",
    )
}

/// `wp_nonce_ays()` of an action other than logging out.
fn expired() -> Load {
    let message = "The link you followed has expired.";
    Load::Die(message.into(), "An error occurred.".into(), 403)
}

const NOT_ALLOWED: &str = "You are not allowed to perform this action.";

/// Which view `list_table_page()` shows.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum View {
    Forms,
    Entries(i64),
    Details(i64, i64),
}

/// The view `$_GET['fid']` and `$_GET['ufid']` ask for, read as PHP
/// reads them.
fn view(site: &dyn Site) -> View {
    let int = |name: &str| site.get(name).filter(|v| !php::empty(Some(v)));
    let fid = int("fid").map_or(0, |fid| php::intval(&fid));
    let ufid = int("ufid");
    let uid = ufid.as_deref().map_or(0, php::intval);
    match (fid, ufid) {
        (0, _) => View::Forms,
        (fid, None) => View::Entries(fid),
        (fid, Some(_)) if uid != 0 => View::Details(fid, uid),
        _ => View::Forms,
    }
}

fn may_act(site: &dyn Site) -> bool {
    site.can("cfdb7_access") || site.can("manage_options")
}

/// `cfdb7_init()`'s export, `process_bulk_action()` and the details' check,
/// which PHP runs before or while the page prints.
pub fn load(site: &dyn Site) -> Load {
    let csv = site.request("csv");
    if let (Some(csv), Some(nonce)) = (csv, site.request("nonce"))
        && !php::empty(Some(&csv))
    {
        if !site.verify_nonce(&nonce, "dnonce") {
            return die("Invalid nonce..!!");
        }
        if !may_act(site) {
            return die(NOT_ALLOWED);
        }
        let form = id(php::intval(&site.request("fid").unwrap_or_default()));
        return match site.request("export") {
            Some(token) => csv::resume(site, form, &token, csv::STEP),
            None => csv::export(site, form, csv::STEP),
        };
    }
    match view(site) {
        View::Forms => Load::Show,
        View::Entries(_) => bulk(site),
        View::Details(fid, ufid) => match entry(site, fid, ufid) {
            Some(_) => Load::Show,
            None => die("Not valid contact form"),
        },
    }
}

/// An ID PHP reads with `(int)`; 0 for none, which no row has.
fn id(id: i64) -> u64 {
    id.max(0).unsigned_abs()
}

/// The entry `ufid` of form `fid`.
fn entry(site: &dyn Site, fid: i64, ufid: i64) -> Option<Entry> {
    site.entry(Some(id(fid)), id(ufid))
}

/// `process_bulk_action()`: read, unread and delete of the checked entries.
fn bulk(site: &dyn Site) -> Load {
    if !may_act(site) {
        return die(NOT_ALLOWED);
    }
    let filtered = site
        .request("filter_action")
        .filter(|f| !php::empty(Some(f)));
    let action = site
        .request("action")
        .filter(|a| a != "-1" && filtered.is_none());
    let Some(action) = action.filter(|a| !php::empty(Some(a))) else {
        return Load::Show;
    };
    let nonce = site.request("_wpnonce").unwrap_or_default();
    if !site.verify_nonce(&nonce, "bulk-contact_forms") {
        return expired();
    }
    for checked in site.checked() {
        let id = id(php::intval(&checked));
        let Some(entry) = site.entry(None, id) else {
            continue;
        };
        match action.as_str() {
            "delete" => site.delete(id),
            "read" | "unread" => mark(site, &entry, &action),
            _ => {}
        }
    }
    Load::Show
}

/// Sets an entry's `cfdb7_status`, when its value can be read back.
fn mark(site: &dyn Site, entry: &Entry, status: &str) {
    if let Some(mut fields @ Val::Arr(_)) = Val::unserialize(&entry.value) {
        fields.set("cfdb7_status", Val::str(status));
        site.set_value(entry.id, &fields.serialize());
    }
}

/// The token of the export under way a request carries, with its nonce.
fn exporting(site: &dyn Site) -> Option<String> {
    let csv = site.request("csv").filter(|csv| !php::empty(Some(csv)));
    let nonce = site.request("nonce").filter(|_| csv.is_some())?;
    let token = site.request("export")?;
    (site.verify_nonce(&nonce, "dnonce") && may_act(site)).then_some(token)
}

/// `list_table_page()`: the forms, a form's entries, or an entry; or how
/// far an export is.
pub fn page(site: &dyn Site) -> String {
    if let Some(token) = exporting(site) {
        return csv::progress(site, asked(site), &token);
    }
    match view(site) {
        View::Forms => forms(site),
        View::Entries(fid) => entries(site, fid),
        View::Details(fid, ufid) => details(site, fid, ufid),
    }
}

/// `CFDB7_Main_List_Table`: ten forms a page, each with its entry count.
fn forms(site: &dyn Site) -> String {
    let start = (table::paged(site).max(1) - 1) * 10;
    let (forms, total) = site.forms(start);
    let ids: Vec<u64> = forms.iter().map(|(id, _)| *id).collect();
    let counts = site.counts(&ids);
    let count = |id: u64| counts.iter().find(|c| c.0 == id).map_or(0, |c| c.1);
    let slug = asked(site);
    let items = forms
        .into_iter()
        .map(|(id, title)| {
            let href = link(slug, &format!("&fid={id}"));
            let link = |text: &str| format!("<a class='row-title' href={href}>{text}</a>");
            let mut item = Val::Arr(Vec::new());
            item.set("name", Val::Str(link(&title)));
            item.set("count", Val::Str(link(&count(id).to_string())));
            item
        })
        .collect();
    let list = Table {
        site,
        singular: "",
        plural: SCREEN,
        columns: Vec::from([
            ("name".into(), "Name".into()),
            ("count".into(), "Count".into()),
        ]),
        sortable: false,
        items,
        total,
        per_page: 10,
        bulk: [String::new(), String::new()],
    };
    format!(
        "            <div class=\"wrap\">\n                <div id=\"icon-users\" class=\"icon32\"></div>\n                <h2>Contact Forms</h2>\n                {}            </div>\n        ",
        list.display()
    )
}

/// `cfdb7_remove_underscore_data`.
fn underscored(site: &dyn Site) -> bool {
    site.filter("cfdb7_remove_underscore_data", Val::Bool(true), &[])
        .truthy()
}

/// A key `preg_match( '/^_.*$/m', $key )` matches.
pub fn hidden(key: &str) -> bool {
    key.split('\n').any(|line| line.starts_with('_'))
}

/// `get_columns()`: the newest entry's first four fields and the date,
/// then `cfdb7_admin_subpage_columns`; and the column titles it keeps.
fn columns(site: &dyn Site, fid: i64) -> (Vec<(String, String)>, Vec<String>) {
    let latest = u64::try_from(fid).ok().and_then(|fid| site.latest(fid));
    let fields = latest.map_or(Val::Arr(Vec::new()), |entry| entry.fields());
    let mut columns = Val::Arr(Vec::new());
    let mut titles = Vec::new();
    if !fields.entries().is_empty() {
        let remove = underscored(site);
        columns.set("cb", Val::str("<input type=\"checkbox\" />"));
        for (key, _) in fields.entries() {
            let key = esc_html(&key.text());
            if key == "cfdb7_status" || remove && hidden(&key) {
                continue;
            }
            let title = php::str_replace(&[("your-", ""), ("cfdb7_file", "")], &key);
            let title = php::str_replace(&[("_", " "), ("-", " ")], &title);
            columns.set(&key, Val::Str(php::ucwords(&title)));
            titles.push(title);
            if columns.entries().len() > 4 {
                break;
            }
        }
        columns.set("form-date", Val::str("Date"));
    }
    let columns = site.filter("cfdb7_admin_subpage_columns", columns, &[Val::Int(fid)]);
    let columns = columns.entries().iter();
    let columns = columns.map(|(key, label)| (key.text(), label.text()));
    (columns.collect(), titles)
}

/// The `LIKE` pattern of `$_REQUEST['s']`, which keeps its wildcards.
fn search(site: &dyn Site) -> Option<String> {
    let search = site.request("s").filter(|s| !php::empty(Some(s)))?;
    Some(format!("%{}%", search.replace('\\', "\\\\")))
}

/// `table_data()`: each entry's fields as links, a field it lacks holding
/// the entry before's, as PHP's loop never empties its row.
fn items(site: &dyn Site, fid: i64, titles: &[String]) -> Vec<Val> {
    let Ok(form) = u64::try_from(fid) else {
        return Vec::new();
    };
    let start = (table::paged(site).max(1) - 1) * PER_PAGE;
    let order = Order {
        by_date: site.get("orderby").is_some(),
        asc: site.get("order").as_deref() == Some("asc"),
    };
    let like = search(site);
    let slug = asked(site);
    let mut row = Val::Arr(Vec::new());
    let mut items = Vec::new();
    for entry in site.entries(form, like.as_deref(), order, start, PER_PAGE) {
        let mut fields = entry.fields();
        let read = fields.get("cfdb7_status") == Some(&Val::str("read"));
        let href = link(slug, &format!("&fid={}&ufid={}", entry.form, entry.id));
        let link = |text: &str| match read {
            true => format!("<a href={href}>{text}</a>"),
            false => format!("<b><a href={href}>{text}</a></b>"),
        };
        row.set("form_id", Val::Str(entry.id.to_string()));
        for title in titles {
            if !fields.isset(title) {
                fields.set(title, Val::str(""));
            }
        }
        for (key, value) in fields.entries() {
            let text = match value {
                Val::Arr(_) => value.implode(),
                value => value.text(),
            };
            let text = esc_html(&text);
            let text = match text.len() > 150 {
                true => format!("{}...", php::cut(&text, 150)),
                false => text,
            };
            row.set(&key.text(), Val::Str(link(&text)));
        }
        row.set("form-date", Val::Str(link(&entry.date)));
        items.push(row.clone());
    }
    items
}

/// `CFDB7_List_Table::bulk_actions()` above and below the list.
fn bulk_actions(site: &dyn Site) -> [String; 2] {
    let defaults = Val::Arr(Vec::from([
        (Key::of("read"), Val::str("Read")),
        (Key::of("unread"), Val::str("Unread")),
        (Key::of("delete"), Val::str("Delete")),
    ]));
    let hook = format!("cfdb7_bulk_actions-{SCREEN}");
    let actions = site.filter(&hook, defaults, &[]);
    if actions.entries().is_empty() {
        return [String::new(), String::new()];
    }
    let mut options = String::new();
    for (name, title) in actions.entries() {
        let name = name.text();
        let class = if name == "edit" {
            " class=\"hide-if-no-js\""
        } else {
            ""
        };
        options.push_str(&format!(
            "\t<option value=\"{name}\"{class}>{}</option>\n",
            title.text()
        ));
    }
    let export = format!(
        "<a href='{}&csv=true&nonce={}' style='float:right; margin:0;' class='button'>Export CSV</a>",
        esc_html(&site.request_uri()),
        site.nonce("dnonce")
    );
    let which = |which: &str, two: &str| {
        site.fire("cfdb7_after_export_button", &[]);
        format!(
            "<label for=\"bulk-action-selector-{which}\" class=\"screen-reader-text\">Select bulk action</label><select name=\"action{two}\" id=\"bulk-action-selector-{which}\">\n<option value=\"-1\">Bulk Actions</option>\n{options}</select>\n<input type=\"submit\" id=\"doaction{two}\" class=\"button action\" value=\"Apply\"  />\n{export}"
        )
    };
    [which("top", ""), which("bottom", "2")]
}

/// `search_box( 'Search', 'search' )`.
fn search_box(site: &dyn Site, has_items: bool) -> String {
    if php::empty(site.request("s").as_deref()) && !has_items {
        return String::new();
    }
    let mut out = String::new();
    for name in ["orderby", "order", "post_mime_type", "detached"] {
        if let Some(value) = site.request(name).filter(|v| !php::empty(Some(v))) {
            out.push_str(&format!(
                "<input type=\"hidden\" name=\"{name}\" value=\"{}\" />",
                esc_attr(&value)
            ));
        }
    }
    let query = esc_attr(&site.request("s").unwrap_or_default());
    out.push_str(&format!(
        "<p class=\"search-box\">\n\t<label class=\"screen-reader-text\" for=\"search-search-input\">Search:</label>\n\t<input type=\"search\" id=\"search-search-input\" name=\"s\" value=\"{query}\" />\n\t\t<input type=\"submit\" id=\"search-submit\" class=\"button button-compact\" value=\"Search\"  /></p>\n\t\t"
    ));
    out
}

/// `CFDB7_Wp_Sub_Page`: a form's entries, a hundred a page.
fn entries(site: &dyn Site, fid: i64) -> String {
    let (columns, titles) = columns(site, fid);
    let items = items(site, fid, &titles);
    let form = u64::try_from(fid).unwrap_or_default();
    let total = site.count(form, search(site).as_deref());
    let list = Table {
        site,
        singular: "contact_form",
        plural: "contact_forms",
        columns,
        sortable: true,
        items,
        total,
        per_page: PER_PAGE,
        bulk: bulk_actions(site),
    };
    format!(
        "            <div class=\"wrap\">\n                <div id=\"icon-users\" class=\"icon32\"></div>\n                <h2>{}</h2>\n                <form method=\"post\" action=\"\">\n                    {}                    {}                </form>\n            </div>\n        ",
        site.title(form),
        search_box(site, !list.items.is_empty()),
        list.display()
    )
}

/// A field's label: `your-`, then dashes and underscores taken out.
fn label(key: &str) -> String {
    let label = php::str_replace(&[("your-", "")], key);
    esc_html(&php::ucwords(&php::str_replace(
        &[("-", " "), ("_", " ")],
        &label,
    )))
}

/// `CFDB7_Form_Details`: an entry's fields, then the entry marked read.
fn details(site: &dyn Site, fid: i64, ufid: i64) -> String {
    let Some(entry) = entry(site, fid, ufid) else {
        return String::new();
    };
    let remove = underscored(site);
    let form = [Val::Int(fid)];
    site.fire("cfdb7_before_formdetails_title", &form);
    site.fire("cfdb7_after_formdetails_title", &form);
    let uploads = format!("{}/cfdb7_uploads", site.uploads_url());
    let fields = entry.fields();
    let mut printed = String::new();
    for (key, data) in fields.entries() {
        let key = esc_html(&key.text());
        if key == "cfdb7_status" || remove && hidden(&key) {
            continue;
        }
        if key.contains("cfdb7_file") {
            let name = data.text();
            let url = site.esc_url(&format!("{uploads}/{name}"));
            printed.push_str(&format!(
                "<p><b>{}</b>: <a href=\"{url}\">{}</a></p>",
                label(&php::str_replace(&[("cfdb7_file", "")], &key)),
                esc_html(&name)
            ));
            continue;
        }
        let text = match data {
            Val::Arr(_) => data.implode(),
            data => data.text(),
        };
        printed.push_str(&format!(
            "<p><b>{}</b>: {}</p>",
            label(&key),
            php::nl2br(&esc_html(&text))
        ));
    }
    mark(site, &entry, "read");
    site.fire("cfdb7_after_formdetails", &form);
    format!(
        "        <div class=\"wrap\">\n            <div id=\"welcome-panel\" class=\"cfdb7-panel\">\n                <div class=\"cfdb7-panel-content\">\n                    <div class=\"welcome-panel-column-container\">\n                        \n                        <h3>{}</h3>\n                        \n                                                \n                        <p></span>{}</p>\n                        \n                        {printed}                    </div>\n                </div>\n            </div>\n        </div>\n        ",
        esc_html(&site.title(id(fid))),
        esc_html(&entry.date)
    )
}

#[cfg(test)]
mod tests;
