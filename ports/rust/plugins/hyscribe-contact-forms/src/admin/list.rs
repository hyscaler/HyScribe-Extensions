// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Contact Forms screen (`admin/contact-forms.php`) and its
//! `WPCF7_List_Table`, with the parts of `WP_List_Table` it prints.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use super::kses;
use super::{Here, Site, link, nonce_field, notices, number, request};
use crate::escape::esc_url;
use crate::form::ContactForm;
use crate::formatter::Formatter;
use crate::text::Att;

/// A form as the list shows it.
pub struct Row {
    /// The form.
    pub form: ContactForm,
    /// Its author's display name, none for an author who is gone.
    pub author: Option<String>,
    /// `post_date`, in the site's time zone.
    pub date: String,
    /// How many configuration errors `_config_validation` keeps.
    pub errors: usize,
}

/// `prepare_items()`'s page: the rows `WPCF7_ContactForm::find()` gave and
/// the total it counted.
pub struct Listed {
    /// The forms of the page.
    pub rows: Vec<Row>,
    /// `WPCF7_ContactForm::count()`.
    pub total: u64,
}

/// A sortable column: its key and `orderby`, whether it sorts descending first,
/// its label and caption; the title's is the initial order, ascending.
struct Sortable {
    key: &'static str,
    desc_first: bool,
    label: &'static str,
    caption: &'static str,
}

const SORTABLE: [Sortable; 3] = [
    Sortable {
        key: "title",
        desc_first: false,
        label: "Title",
        caption: "Table ordered by Title.",
    },
    Sortable {
        key: "author",
        desc_first: false,
        label: "Author",
        caption: "Table ordered by Author.",
    },
    Sortable {
        key: "date",
        desc_first: true,
        label: "Date",
        caption: "Table ordered by Date.",
    },
];

/// `get_items_per_page( 'wpcf7_contact_forms_per_page' )` of the user's
/// option.
pub fn per_page(option: Option<&str>) -> u64 {
    let given = crate::post_id(option.unwrap_or_default().trim_start());
    if given < 1 { 20 } else { given }
}

/// `get_pagenum()` before the pagination's arguments are set.
fn pagenum(site: &dyn Site) -> u64 {
    let paged = site.arg("paged").unwrap_or_default();
    crate::post_id(paged.strip_prefix('-').unwrap_or(&paged)).max(1)
}

/// The query variables `prepare_items()` gives `WPCF7_ContactForm::find()`.
pub fn find_args(site: &dyn Site, per_page: u64) -> Vec<(&'static str, String)> {
    let get = |name| request(site, name);
    let (mut orderby, mut order) = (get("orderby"), get("order"));
    if orderby.is_empty() {
        (orderby, order) = ("title".into(), "asc".into());
    }
    let offset = (pagenum(site) - 1) * per_page;
    Vec::from([
        ("posts_per_page", per_page.to_string()),
        ("orderby", orderby),
        ("order", order),
        ("offset", offset.to_string()),
        ("s", get("s")),
    ])
}

/// The sorted column and its direction, as `print_column_headers()` reads
/// `$_GET`.
fn sorted(site: &dyn Site) -> (String, &'static str) {
    let direction = match site.arg("order").as_deref() {
        Some("desc") => "desc",
        _ => "asc",
    };
    match site.arg("orderby").filter(|orderby| !orderby.is_empty()) {
        Some(orderby) => (orderby, direction),
        None => ("title".into(), "asc"),
    }
}

/// `print_table_description()`.
fn caption(site: &dyn Site) -> String {
    let (orderby, direction) = sorted(site);
    let Some(column) = SORTABLE.iter().find(|column| column.key == orderby) else {
        return String::new();
    };
    let direction = match direction {
        "asc" => translate("Ascending."),
        _ => translate("Descending."),
    };
    format!(
        "<caption class=\"screen-reader-text\">{} {direction}</caption>",
        translate(column.caption)
    )
}

/// `print_column_headers( $with_id )`, the select all box numbered
/// `counter`.
fn headers(site: &dyn Site, here: &Here, counter: u32, with_id: bool) -> String {
    let current = here.uri.at(&site.origin()).without(&["paged"]);
    let (orderby, direction) = sorted(site);
    let id = |key: &str| match with_id {
        true => format!("id='{key}'"),
        false => String::new(),
    };
    let mut out = format!(
        "<td  {} class='manage-column column-cb check-column'  ><input id=\"cb-select-all-{counter}\" type=\"checkbox\" />\n\t\t\t<label for=\"cb-select-all-{counter}\"><span class=\"screen-reader-text\">{}</span></label></td>",
        id("cb"),
        translate("Select All")
    );
    for column in &SORTABLE {
        let key = column.key;
        let primary = if key == "title" {
            " column-primary"
        } else {
            ""
        };
        let (state, next, text, aria) = if orderby == key {
            let (next, aria) = match direction {
                "asc" => ("desc", "ascending"),
                _ => ("asc", "descending"),
            };
            let aria = format!(" aria-sort=\"{aria}\"");
            (format!("sorted {direction}"), next, String::new(), aria)
        } else if column.desc_first {
            let text = translate("Sort descending.");
            ("sortable asc".into(), "desc", text, String::new())
        } else {
            let text = translate("Sort ascending.");
            ("sortable desc".into(), "asc", text, String::new())
        };
        let text = match text.is_empty() {
            true => text,
            false => format!(" <span class=\"screen-reader-text\">{text}</span>"),
        };
        let href = current.with(&[("orderby", key), ("order", next)]).text();
        let label = translate(column.label);
        out.push_str(&format!(
            "<th scope=\"col\" {} class='manage-column column-{key}{primary} {state}' {aria}  abbr=\"{}\"><a href=\"{}\"><span>{label}</span><span class=\"sorting-indicators\"><span class=\"sorting-indicator asc\" aria-hidden=\"true\"></span><span class=\"sorting-indicator desc\" aria-hidden=\"true\"></span></span>{text}</a></th>",
            id(key),
            esc_attr(&label),
            esc_url(&href)
        ));
    }
    out
}

/// `pagination( $which )` of `total` forms, `per_page` a page.
fn pagination(site: &dyn Site, here: &Here, which: &str, total: u64, per_page: u64) -> String {
    if total == 0 {
        return format!(
            "<div class=\"tablenav-pages no-pages\"><span class=\"displaying-num\">{}</span></div>",
            items(0)
        );
    }
    let pages = total.div_ceil(per_page);
    let current = pagenum(site).min(pages);
    let page = here.uri.at(&site.origin()).without(&REMOVABLE);
    let disabled = |glyph: &str| {
        format!(
            "<span class=\"tablenav-pages-navspan button disabled\" aria-hidden=\"true\">{glyph}</span>"
        )
    };
    let to = |class: &str, label: &str, glyph: &str, href: String| {
        format!(
            "<a class='{class} button' href='{}'><span class='screen-reader-text'>{}</span><span aria-hidden='true'>{glyph}</span></a>",
            esc_url(&href),
            translate(label)
        )
    };
    let paged = |n: u64| page.with(&[("paged", &n.to_string())]).text();
    let (first, previous) = match current {
        1 => (disabled("&laquo;"), disabled("&lsaquo;")),
        n => (
            to(
                "first-page",
                "First page",
                "&laquo;",
                page.without(&["paged"]).text(),
            ),
            to("prev-page", "Previous page", "&lsaquo;", paged(n - 1)),
        ),
    };
    let here = match which {
        "bottom" => format!(
            "<span class=\"screen-reader-text\">{}</span><span id=\"table-paging\" class=\"paging-input\"><span class=\"tablenav-paging-text\">{current} of <span class='total-pages'>{}</span></span></span>",
            translate("Current Page"),
            number(pages)
        ),
        _ => format!(
            "<span class=\"paging-input\"><label for=\"current-page-selector\" class=\"screen-reader-text\">{}</label><input class='current-page' id='current-page-selector' type='text'\n\t\t\t\t\tname='paged' value='{current}' size='{}' aria-describedby='table-paging' /><span class='tablenav-paging-text'> of <span class='total-pages'>{}</span></span></span>",
            translate("Current Page"),
            pages.to_string().len(),
            number(pages)
        ),
    };
    let next = to(
        "next-page",
        "Next page",
        "&rsaquo;",
        paged((current + 1).min(pages)),
    );
    let last = to("last-page", "Last page", "&raquo;", paged(pages));
    let class = if pages > 1 { "" } else { " one-page" };
    format!(
        "<div class='tablenav-pages{class}'><span class=\"displaying-num\">{}</span>\n<span class='pagination-links'>{first}\n{previous}\n{here}\n{next}\n{last}</span></div>",
        items(total)
    )
}

/// `wp_removable_query_args()`.
const REMOVABLE: [&str; 28] = [
    "activate",
    "activated",
    "admin_email_remind_later",
    "approved",
    "core-major-auto-updates-saved",
    "deactivate",
    "delete_count",
    "deleted",
    "disabled",
    "doing_wp_cron",
    "enabled",
    "error",
    "hotkeys_highlight_first",
    "hotkeys_highlight_last",
    "ids",
    "locked",
    "message",
    "same",
    "saved",
    "settings-updated",
    "skipped",
    "spammed",
    "trashed",
    "unapproved",
    "untrashed",
    "unspammed",
    "updated",
    "wp-post-new-reload",
];

/// `_n( '%s item', '%s items', $total )`.
fn items(total: u64) -> String {
    hyscribe_sdk::i18n::plural("%s item", "%s items", total).replace("%s", &number(total))
}

/// `display_tablenav( $which )`.
fn tablenav(site: &dyn Site, here: &Here, which: &str, listed: &Listed, per_page: u64) -> String {
    let mut out = String::new();
    if which == "top" {
        out.push_str(&nonce_field(site, here, "bulk-posts"));
    }
    let hidden = if listed.rows.is_empty() {
        " hidden"
    } else {
        ""
    };
    out.push_str(&format!(
        "\t<div class=\"tablenav {which}\">\n\n\t\t\t\t<div class=\"alignleft actions bulkactions{hidden}\">\n\t\t\t"
    ));
    if site.can("wpcf7_edit_contact_forms", None) {
        let two = if which == "bottom" { "2" } else { "" };
        out.push_str(&format!(
            "<label for=\"bulk-action-selector-{which}\" class=\"screen-reader-text\">{}</label><select name=\"action{two}\" id=\"bulk-action-selector-{which}\">\n<option value=\"-1\">{}</option>\n\t<option value=\"delete\">{}</option>\n</select>\n<input type=\"submit\" name=\"bulk_action\" id=\"doaction{two}\" class=\"button action button-compact\" value=\"{}\"  />\n",
            translate("Select bulk action"),
            translate("Bulk actions"),
            translate("Delete"),
            esc_attr(&translate("Apply"))
        ));
    }
    out.push_str("\t\t</div>\n\t\t");
    out.push_str(&pagination(site, here, which, listed.total, per_page));
    out.push_str("\n\t\t<br class=\"clear\" />\n\t</div>\n\t\t");
    out
}

/// `get_post_datetime()` of `date` formatted `'%1$s at %2$s'` with
/// `Y/m/d` and `g:i a`; empty for a date it cannot read.
fn when(date: &str) -> String {
    let field = |from: usize, to: usize| date.get(from..to).and_then(|f| f.parse::<u32>().ok());
    let parts = (
        field(0, 4),
        field(5, 7),
        field(8, 10),
        field(11, 13),
        field(14, 16),
    );
    let (Some(year), Some(month), Some(day), Some(hour), Some(minute)) = parts else {
        return String::new();
    };
    if month == 0 || day == 0 {
        return String::new();
    }
    let twelve = match hour % 12 {
        0 => 12,
        h => h,
    };
    let meridiem = if hour < 12 { "am" } else { "pm" };
    translate("%1$s at %2$s")
        .replace("%1$s", &format!("{year:04}/{month:02}/{day:02}"))
        .replace("%2$s", &format!("{twelve}:{minute:02} {meridiem}"))
}

/// `column_title()` and `handle_row_actions()`.
fn title(site: &dyn Site, here: &Here, row: &Row) -> String {
    let form = &row.form;
    let id = form.id.to_string();
    let edit = here.list.with(&[("post", &id), ("action", "edit")]).text();
    let label = translate("Edit &#8220;%s&#8221;").replace("%s", &form.title);
    let mut f = Formatter::new();
    f.start("strong", &[]);
    f.start(
        "a",
        &[
            ("class", Att::text("row-title")),
            ("href", Att::Text(esc_url(&edit))),
            ("aria-label", Att::text(&label)),
        ],
    );
    f.append_preformatted(&esc_html(&form.title));
    f.end_tag("strong");
    let tags = [
        ("subscribers_only", "subscribers only"),
        ("demo_mode", "demo mode"),
        ("skip_mail", "skip mail"),
        ("do_not_store", "do not store"),
    ];
    for (setting, text) in tags {
        if form.is_true(setting) {
            f.start("span", &[("class", Att::text("tag info"))]);
            f.append_preformatted(&esc_html(&translate(text)));
            f.end_tag("span");
        }
    }
    let editable = site.can("wpcf7_edit_contact_form", Some(form.id));
    if editable && row.errors > 0 {
        f.start("span", &[("class", Att::text("tag warning"))]);
        f.append_preformatted(&esc_html(&translate("has config errors")));
        f.end_tag("span");
    }
    let mut out = f.print();
    let mut actions = Vec::from([("edit", link(&edit, &translate("Edit"), None))]);
    if editable {
        let nonce = site.nonce(&format!("wpcf7-copy-contact-form_{id}"));
        let copy = here
            .list
            .with(&[("post", &id), ("action", "copy"), ("_wpnonce", &nonce)]);
        actions.push(("copy", link(&copy.text(), &translate("Duplicate"), None)));
    }
    let count = actions.len();
    let spans: String = actions
        .iter()
        .enumerate()
        .map(|(at, (class, link))| {
            let bar = if at + 1 < count { " | " } else { "" };
            format!("<span class='{class}'>{link}{bar}</span>")
        })
        .collect();
    out.push_str(&format!(
        "<div class=\"row-actions\">{spans}</div><button type=\"button\" class=\"toggle-row\"><span class=\"screen-reader-text\">{}</span></button>",
        translate("Show more details")
    ));
    out
}

/// `single_row( $item )`.
fn single_row(site: &dyn Site, here: &Here, row: &Row) -> String {
    let form = &row.form;
    let mut checkbox = Formatter::new();
    if site.can("wpcf7_edit_contact_form", Some(form.id)) {
        let id = format!("cb-select-{}", form.id);
        checkbox.start(
            "input",
            &[
                ("id", Att::text(&id)),
                ("type", Att::text("checkbox")),
                ("name", Att::text("post[]")),
                ("value", Att::Text(form.id.to_string())),
            ],
        );
        checkbox.start("label", &[("for", Att::text(&id))]);
        checkbox.start("span", &[("class", Att::text("screen-reader-text"))]);
        let select = translate("Select %s").replace("%s", &form.title);
        checkbox.append_preformatted(&esc_html(&select));
    }
    let author = row.author.as_deref().map(esc_html).unwrap_or_default();
    format!(
        "<tr><td class=\"check-column\">{}</td><th class='title column-title has-row-actions column-primary' data-colname=\"{}\" scope=\"row\">{}</th><td class='author column-author' data-colname=\"{}\">{author}</td><td class='date column-date' data-colname=\"{}\">{}</td></tr>",
        checkbox.print(),
        esc_attr(&translate("Title")),
        title(site, here, row),
        esc_attr(&translate("Author")),
        esc_attr(&translate("Date")),
        esc_html(&when(&row.date))
    )
}

/// `display()`.
fn display(site: &dyn Site, here: &Here, listed: &Listed, per_page: u64) -> String {
    let mut out = tablenav(site, here, "top", listed, per_page);
    out.push_str(&format!(
        "<table class=\"wp-list-table widefat fixed striped table-view-list posts\">\n\t\t{}\t<thead>\n\t<tr>\n\t\t{}\t</tr>\n\t</thead>\n\n\t<tbody id=\"the-list\"\n\t\t data-wp-lists='list:post'\t\t>\n\t\t",
        caption(site),
        headers(site, here, 1, true)
    ));
    if listed.rows.is_empty() {
        out.push_str(&format!(
            "<tr class=\"no-items\"><td class=\"colspanchange\" colspan=\"4\">{}</td></tr>",
            translate("No items found.")
        ));
    }
    for row in &listed.rows {
        out.push_str(&single_row(site, here, row));
    }
    out.push_str(&format!(
        "\t</tbody>\n\n\t<tfoot>\n\t<tr>\n\t\t{}\t</tr>\n\t</tfoot>\n\n</table>\n\t\t",
        headers(site, here, 2, false)
    ));
    if !listed.rows.is_empty() {
        out.push_str(&tablenav(site, here, "bottom", listed, per_page));
    }
    out
}

/// `search_box( __( 'Search Contact Forms' ), 'wpcf7-contact' )`.
fn search_box(site: &dyn Site, listed: &Listed) -> String {
    let search = site.arg("s").unwrap_or_default();
    if !crate::text::truthy(&search) && listed.rows.is_empty() {
        return String::new();
    }
    let mut out = String::new();
    for name in ["orderby", "order"] {
        let value = site.arg(name).unwrap_or_default();
        if crate::text::truthy(&value) {
            out.push_str(&format!(
                "<input type=\"hidden\" name=\"{name}\" value=\"{}\" />",
                esc_attr(&value)
            ));
        }
    }
    let text = translate("Search Contact Forms");
    out.push_str(&format!(
        "<p class=\"search-box\">\n\t<label class=\"screen-reader-text\" for=\"wpcf7-contact-search-input\">{text}:</label>\n\t<input type=\"search\" id=\"wpcf7-contact-search-input\" name=\"s\" value=\"{}\" />\n\t\t<input type=\"submit\" id=\"search-submit\" class=\"button button-compact\" value=\"{}\"  /></p>\n\t\t",
        esc_attr(&search),
        esc_attr(&text)
    ));
    out
}

/// `admin/contact-forms.php`: the list of `listed`, `per_page` a page; a
/// request whose URL has an argument with brackets is refused.
pub fn page(site: &dyn Site, listed: &Listed, per_page: u64) -> Result<String, String> {
    let here = Here::new(site)?;
    let mut f = Formatter::with(kses::LIST);
    f.start(
        "div",
        &[
            ("class", Att::text("wrap")),
            ("id", Att::text("wpcf7-contact-form-list-table")),
        ],
    );
    f.start("h1", &[("class", Att::text("wp-heading-inline"))]);
    f.append_preformatted(&esc_html(&translate("Contact Forms")));
    f.end_tag("h1");
    if site.can("wpcf7_edit_contact_forms", None) {
        let new = site.page_url("wpcf7-new");
        let add = translate("Add Contact Form");
        f.append_preformatted(&link(&new, &add, Some("page-title-action")));
    }
    let search = request(site, "s");
    if crate::text::truthy(&search) {
        f.start("span", &[("class", Att::text("subtitle"))]);
        let text = translate("Search results for: <strong>%s</strong>");
        f.append_preformatted(&text.replace("%s", &esc_html(&search)));
        f.end_tag("span");
    }
    f.start("hr", &[("class", Att::text("wp-header-end"))]);
    let action = request(site, "action");
    f.call(&notices(site, &here, "wpcf7", &action, None));
    f.start("form", &[("method", Att::text("get"))]);
    f.start(
        "input",
        &[
            ("type", Att::text("hidden")),
            ("name", Att::text("page")),
            ("value", Att::Text(request(site, "page"))),
        ],
    );
    let mut printed = search_box(site, listed);
    printed.push_str(&display(site, &here, listed, per_page));
    f.call(&printed);
    Ok(f.print())
}

/// `wpcf7_admin_bulk_validate_page()` for `count` forms.
pub fn validate_page(site: &dyn Site, count: u64) -> Result<String, String> {
    let here = Here::new(site)?;
    let submit = hyscribe_sdk::i18n::plural(
        "Validate %s contact form now",
        "Validate %s contact forms now",
        count,
    )
    .replace("%s", &number(count));
    let mut f = Formatter::with(kses::ACTION_FORM);
    f.start("div", &[("class", Att::text("wrap"))]);
    f.start("h1", &[]);
    f.append_preformatted(&esc_html(&translate("Validate Configuration")));
    f.end_tag("h1");
    f.start(
        "form",
        &[("method", Att::text("post")), ("action", Att::text(""))],
    );
    f.start("p", &[]);
    f.call(&nonce_field(site, &here, "wpcf7-bulk-validate"));
    let atts = [
        ("type", Att::text("hidden")),
        ("name", Att::text("action")),
        ("value", Att::text("validate")),
    ];
    f.start("input", &atts);
    let atts = [
        ("type", Att::text("submit")),
        ("class", Att::text("button")),
        ("value", Att::Text(submit)),
    ];
    f.start("input", &atts);
    f.end_tag("form");
    let faq = translate("FAQ about Configuration Validator");
    f.append_preformatted(&link(
        "https://contactform7.com/configuration-validator-faq/",
        &faq,
        None,
    ));
    Ok(f.print())
}

#[cfg(test)]
mod tests;
