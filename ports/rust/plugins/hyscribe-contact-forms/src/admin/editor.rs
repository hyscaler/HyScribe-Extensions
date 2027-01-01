// SPDX-License-Identifier: AGPL-3.0-or-later

//! Add and Edit Contact Form (`admin/edit-contact-form.php`) with
//! `WPCF7_Editor`'s tabs and the form-tag generators.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_html;
use hyscribe_sdk::i18n::translate;

use super::kses;
use super::{Here, Site, is_name, link, nonce_field, notices, request, taggen};
use crate::escape::esc_textarea;
use crate::escape::esc_url;
use crate::form::{ContactForm, admin_json};
use crate::form_tag::{Feature, scan, supports};
use crate::formatter::Formatter;
use crate::json::Json;
use crate::text::{Att, trim};

/// A form the editor shows: the form, its `_hash`, and whether it is a
/// new one, not saved yet.
pub struct Editing<'a> {
    /// The form.
    pub form: &'a ContactForm,
    /// Its `_hash` meta.
    pub hash: &'a str,
    /// `initial()`: the template of Add Contact Form.
    pub initial: bool,
}

/// `wpcf7_messages()`' descriptions, in order; `captcha_not_match` is left
/// out, as the editor leaves it out without Really Simple CAPTCHA.
const MESSAGES: [(&str, &str); 22] = [
    (
        "mail_sent_ok",
        "Sender&#8217;s message was sent successfully",
    ),
    ("mail_sent_ng", "Sender&#8217;s message failed to send"),
    ("validation_error", "Validation errors occurred"),
    ("spam", "Submission was referred to as spam"),
    (
        "accept_terms",
        "There are terms that the sender must accept",
    ),
    (
        "invalid_required",
        "There is a field that the sender must fill in",
    ),
    (
        "invalid_too_long",
        "There is a field with input that is longer than the maximum allowed length",
    ),
    (
        "invalid_too_short",
        "There is a field with input that is shorter than the minimum allowed length",
    ),
    ("upload_failed", "Uploading a file fails for any reason"),
    (
        "upload_file_type_invalid",
        "Uploaded file is not allowed for file type",
    ),
    ("upload_file_too_large", "Uploaded file is too large"),
    (
        "upload_failed_php_error",
        "Uploading a file fails for PHP error",
    ),
    (
        "invalid_date",
        "Date format that the sender entered is invalid",
    ),
    ("date_too_early", "Date is earlier than minimum limit"),
    ("date_too_late", "Date is later than maximum limit"),
    (
        "invalid_number",
        "Number format that the sender entered is invalid",
    ),
    ("number_too_small", "Number is smaller than minimum limit"),
    ("number_too_large", "Number is larger than maximum limit"),
    (
        "quiz_answer_not_correct",
        "Sender does not enter the correct answer to the quiz",
    ),
    (
        "invalid_email",
        "Email address that the sender entered is invalid",
    ),
    ("invalid_url", "URL that the sender entered is invalid"),
    (
        "invalid_tel",
        "Telephone number that the sender entered is invalid",
    ),
];

/// `wpcf7_format_atts()`' reading of a PHP value.
pub(super) fn att(value: Option<&Json>) -> Att {
    match value {
        Some(Json::Bool(on)) => Att::flag(*on),
        Some(Json::Number(n)) => Att::Text(n.clone()),
        Some(Json::Text(text)) => Att::Text(text.clone()),
        _ => Att::Off,
    }
}

/// `collect_mail_tags()`: the form-tags of the types that are not
/// `not-for-mail`.
fn mail_tags(form: &ContactForm) -> Vec<String> {
    let mut tags: Vec<String> = Vec::new();
    for tag in scan(&form.form) {
        let kept = !supports(&tag.kind, Feature::NotForMail);
        if kept && !tag.name.is_empty() && !tags.contains(&tag.name) {
            tags.push(tag.name);
        }
    }
    tags
}

/// `/\[(_[a-z]+_)?{name}([ \t]+[^]]+)?\]/` somewhere in `text`.
fn uses(text: &str, name: &str) -> bool {
    let closes = |rest: &str| match rest.strip_prefix(']') {
        Some(_) => true,
        None => rest.starts_with([' ', '\t']) && rest.find(']').is_some_and(|end| end >= 2),
    };
    let named = |rest: &str| rest.strip_prefix(name).is_some_and(closes);
    text.match_indices('[').any(|(at, _)| {
        let rest = text.get(at + 1..).unwrap_or_default();
        let prefixed = rest.strip_prefix('_').and_then(|after| {
            let letters = after
                .find(|c: char| !c.is_ascii_lowercase())
                .unwrap_or(after.len());
            let tail = after.get(letters..).unwrap_or_default();
            (letters > 0).then(|| tail.strip_prefix('_')).flatten()
        });
        named(rest) || prefixed.is_some_and(named)
    })
}

/// `suggest_mail_tags( $template_name )`.
fn suggest_mail_tags(form: &ContactForm, mail: &Json) -> String {
    let texts: Vec<String> = mail
        .items()
        .into_iter()
        .filter(|value| value.truthy())
        .map(Json::string)
        .collect();
    let mut out = String::new();
    for tag in mail_tags(form) {
        let used = texts.iter().any(|text| uses(text, &tag));
        out.push_str(&format!(
            "<span class=\"mailtag code {}\">[{}]</span>",
            if used { "used" } else { "unused" },
            esc_html(&tag)
        ));
    }
    out
}

/// One row of the mail box's table: its label, then its field.
fn mail_row(f: &mut Formatter, id: &str, field: &str, label: &str) {
    f.start("tr", &[]);
    f.start("th", &[("scope", Att::text("row"))]);
    f.start("label", &[("for", Att::Text(format!("{id}-{field}")))]);
    f.append_preformatted(&esc_html(&translate(label)));
    f.start("td", &[]);
}

/// A mail box's text input.
fn mail_input(f: &mut Formatter, (id, name): (&str, &str), mail: &Json, key: &str) {
    let field = key.replace('_', "-");
    let atts = [
        ("type", Att::text("text")),
        ("id", Att::Text(format!("{id}-{field}"))),
        ("name", Att::Text(format!("{id}[{key}]"))),
        ("class", Att::text("large-text code")),
        ("size", Att::text("70")),
        ("value", att(mail.get(key))),
        ("data-config-field", Att::Text(format!("{name}.{key}"))),
    ];
    f.start("input", &atts);
}

/// A mail box's textarea.
fn mail_textarea(
    f: &mut Formatter,
    (id, name): (&str, &str),
    mail: &Json,
    (key, rows): (&str, &str),
) {
    let field = key.replace('_', "-");
    let atts = [
        ("id", Att::Text(format!("{id}-{field}"))),
        ("name", Att::Text(format!("{id}[{key}]"))),
        ("cols", Att::text("100")),
        ("rows", Att::text(rows)),
        ("class", Att::text("large-text code")),
        ("data-config-field", Att::Text(format!("{name}.{key}"))),
    ];
    f.start("textarea", &atts);
    let text = mail.get(key).map(Json::string).unwrap_or_default();
    f.append_preformatted(&esc_textarea(&text));
}

/// A mail box's checkbox under the body.
fn mail_checkbox(f: &mut Formatter, id: &str, mail: &Json, (key, label): (&str, &str)) {
    let field = key.replace('_', "-");
    f.start("p", &[]);
    f.start("label", &[("for", Att::Text(format!("{id}-{field}")))]);
    let atts = [
        ("type", Att::text("checkbox")),
        ("id", Att::Text(format!("{id}-{field}"))),
        ("name", Att::Text(format!("{id}[{key}]"))),
        ("value", Att::text("1")),
        ("checked", att(mail.get(key))),
    ];
    f.start("input", &atts);
    f.append_preformatted(" ");
    f.append_preformatted(&esc_html(&translate(label)));
}

/// `wpcf7_editor_box_mail( $post, $options )`: `mail`, or `mail_2` with
/// its box to use it.
fn mail_box(form: &ContactForm, second: bool) -> String {
    let (id, name, title, mail) = match second {
        false => ("wpcf7-mail", "mail", "Mail", &form.mail),
        true => ("wpcf7-mail-2", "mail_2", "Mail (2)", &form.mail_2),
    };
    let mut f = Formatter::new();
    let atts = [
        ("class", Att::text("contact-form-editor-box-mail")),
        ("id", Att::text(id)),
    ];
    f.start("div", &atts);
    f.start("h2", &[]);
    f.append_preformatted(&esc_html(&translate(title)));
    f.end_tag("h2");
    if second {
        let active = format!("{id}-active");
        f.start("label", &[("for", Att::text(&active))]);
        let atts = [
            ("type", Att::text("checkbox")),
            ("id", Att::text(&active)),
            ("name", Att::Text(format!("{id}[active]"))),
            ("data-config-field", Att::text("")),
            ("data-toggle", Att::Text(format!("{id}-fieldset"))),
            ("value", Att::text("1")),
            ("checked", att(mail.get("active"))),
        ];
        f.start("input", &atts);
        f.append_preformatted(" ");
        f.append_preformatted(&esc_html(&translate("Use Mail (2)")));
        f.end_tag("label");
        f.start("p", &[("class", Att::text("description"))]);
        let text =
            translate("Mail (2) is an additional mail template often used as an autoresponder.");
        f.append_preformatted(&esc_html(&text));
        f.end_tag("p");
    }
    f.start("fieldset", &[("id", Att::Text(format!("{id}-fieldset")))]);
    f.start("legend", &[]);
    let text = translate(
        "You can edit the email template here. For details, see <a href=\"%s\">Setting up mail</a>.",
    );
    f.append_preformatted(&text.replace("%s", "https://contactform7.com/setting-up-mail/"));
    f.start("br", &[]);
    let text = translate("In the following fields, you can use these mail-tags:");
    f.append_preformatted(&esc_html(&text));
    f.start("br", &[]);
    f.call(&suggest_mail_tags(form, mail));
    f.end_tag("legend");
    f.start("table", &[("class", Att::text("form-table"))]);
    f.start("tbody", &[]);
    let box_ = (id, name);
    for (key, label) in [
        ("recipient", "To"),
        ("sender", "From"),
        ("subject", "Subject"),
    ] {
        mail_row(&mut f, id, key, label);
        mail_input(&mut f, box_, mail, key);
        f.end_tag("tr");
    }
    mail_row(&mut f, id, "additional-headers", "Additional headers");
    mail_textarea(&mut f, box_, mail, ("additional_headers", "4"));
    f.end_tag("tr");
    mail_row(&mut f, id, "body", "Message body");
    mail_textarea(&mut f, box_, mail, ("body", "18"));
    f.end_tag("textarea");
    let exclude = "Exclude a line from output if all of its mail-tags are blank";
    mail_checkbox(&mut f, id, mail, ("exclude_blank", exclude));
    mail_checkbox(&mut f, id, mail, ("use_html", "Use HTML content type"));
    f.end_tag("tr");
    mail_row(&mut f, id, "attachments", "File attachments");
    mail_textarea(&mut f, box_, mail, ("attachments", "4"));
    f.end_tag("textarea");
    f.end_tag("tr");
    f.print()
}

/// A panel's heading and its fieldset's legend, linking to `url`.
fn panel_head(f: &mut Formatter, heading: &str, description: &str, url: &str) {
    f.start("h2", &[]);
    f.append_preformatted(&esc_html(&translate(heading)));
    f.end_tag("h2");
    f.start("fieldset", &[]);
    f.start("legend", &[]);
    f.append_preformatted(&translate(description).replace("%s", url));
    f.end_tag("legend");
}

/// `wpcf7_editor_panel_form()`, with the form-tag generators' buttons.
fn form_panel(form: &ContactForm, generators: &taggen::List) -> String {
    let mut f = Formatter::new();
    let description = "You can edit the form template here. For details, see <a href=\"%s\">Editing form template</a>.";
    panel_head(
        &mut f,
        "Form",
        description,
        "https://contactform7.com/editing-form-template/",
    );
    f.call(&generators.buttons());
    let atts = [
        ("for", Att::text("wpcf7-form")),
        ("class", Att::text("screen-reader-text")),
    ];
    f.start("label", &atts);
    f.append_preformatted(&esc_html(&translate("Form template")));
    f.end_tag("label");
    let atts = [
        ("id", Att::text("wpcf7-form")),
        ("name", Att::text("wpcf7-form")),
        ("cols", Att::text("100")),
        ("rows", Att::text("24")),
        ("class", Att::text("large-text code")),
        ("data-config-field", Att::text("form.body")),
    ];
    f.start("textarea", &atts);
    f.append_preformatted(&esc_textarea(&form.form));
    f.end_tag("textarea");
    f.print()
}

/// `wpcf7_editor_panel_mail()`.
fn mail_panel(form: &ContactForm, _: &taggen::List) -> String {
    format!(
        "{}<br class=\"clear\" />{}",
        mail_box(form, false),
        mail_box(form, true)
    )
}

/// `wpcf7_editor_panel_messages()`.
fn messages_panel(form: &ContactForm, _: &taggen::List) -> String {
    let mut f = Formatter::new();
    let description = "You can edit messages used in various situations here. For details, see <a href=\"%s\">Editing messages</a>.";
    panel_head(
        &mut f,
        "Messages",
        description,
        "https://contactform7.com/editing-messages/",
    );
    for (key, description) in MESSAGES {
        let id = format!("wpcf7-message-{}", key.replace('_', "-"));
        f.start("p", &[("class", Att::text("description"))]);
        f.start("label", &[("for", Att::text(&id))]);
        f.append_preformatted(&esc_html(&translate(description)));
        f.start("br", &[]);
        let atts = [
            ("type", Att::text("text")),
            ("id", Att::text(&id)),
            ("name", Att::Text(format!("wpcf7-messages[{key}]"))),
            ("class", Att::text("large-text")),
            ("size", Att::text("70")),
            ("value", att(form.messages.get(key))),
            ("data-config-field", Att::Text(format!("messages.{key}"))),
        ];
        f.start("input", &atts);
    }
    f.print()
}

/// `wpcf7_editor_panel_additional_settings()`.
fn settings_panel(form: &ContactForm, _: &taggen::List) -> String {
    let mut f = Formatter::new();
    let description = "You can add customization code snippets here. For details, see <a href=\"%s\">Additional settings</a>.";
    panel_head(
        &mut f,
        "Additional Settings",
        description,
        "https://contactform7.com/additional-settings/",
    );
    let atts = [
        ("for", Att::text("wpcf7-additional-settings")),
        ("class", Att::text("screen-reader-text")),
    ];
    f.start("label", &atts);
    f.append_preformatted(&esc_html(&translate("Additional settings")));
    f.end_tag("label");
    let atts = [
        ("id", Att::text("wpcf7-additional-settings")),
        ("name", Att::text("wpcf7-additional-settings")),
        ("cols", Att::text("100")),
        ("rows", Att::text("24")),
        ("class", Att::text("large-text")),
        ("data-config-field", Att::text("additional_settings.body")),
    ];
    f.start("textarea", &atts);
    f.append_preformatted(&esc_textarea(&form.additional_settings));
    f.end_tag("textarea");
    f.print()
}

/// What one of the port's own panels prints of a form, with the form-tag
/// generators.
type Panel = fn(&ContactForm, &taggen::List) -> String;

/// The port's own panels: each panel's callback in PHP, and what it prints.
const PANELS: [(&str, Panel); 4] = [
    ("wpcf7_editor_panel_form", form_panel),
    ("wpcf7_editor_panel_mail", mail_panel),
    ("wpcf7_editor_panel_messages", messages_panel),
    ("wpcf7_editor_panel_additional_settings", settings_panel),
];

/// The panels of `edit-contact-form.php` for a user who may edit the form,
/// none for one who may not, as JSON: each panel's title and callback.
fn own_panels(form: &ContactForm, editable: bool) -> Json {
    if !editable {
        return Json::List(Vec::new());
    }
    let settings = trim(&form.additional_settings)
        .split('\n')
        .filter(|line| crate::text::truthy(line))
        .count();
    let settings_title = match settings {
        0 => translate("Additional Settings"),
        n => translate("Additional Settings (%d)").replace("%d", &n.to_string()),
    };
    let titles = [
        ("form-panel", translate("Form")),
        ("mail-panel", translate("Mail")),
        ("messages-panel", translate("Messages")),
        ("additional-settings-panel", settings_title),
    ];
    let panels = titles
        .into_iter()
        .zip(PANELS)
        .map(|((id, title), (callback, _))| {
            let panel = Json::map(Vec::from([
                ("title", Json::Text(title)),
                ("callback", Json::text(callback)),
            ]));
            (id, panel)
        });
    Json::map(panels.collect())
}

/// What a panel prints: the markup another extension's panel answers as
/// its `content`, or the port's own panel its `callback` names, or nothing,
/// as PHP prints nothing for a callback that is not callable.
fn panel_body(form: &ContactForm, panel: &Json, generators: &taggen::List) -> String {
    if let Some(Json::Text(content)) = panel.get("content") {
        return content.clone();
    }
    let callback = panel.get("callback").map(Json::string).unwrap_or_default();
    let own = PANELS.iter().find(|(name, _)| *name == callback);
    own.map(|(_, print)| print(form, generators))
        .unwrap_or_default()
}

/// `WPCF7_Editor::add_panel()` of each of `panels` with a valid ID, in
/// order, one added again keeping its place: its ID, title and markup.
fn added(
    form: &ContactForm,
    panels: &Json,
    generators: &taggen::List,
) -> Vec<(String, String, String)> {
    let mut added: Vec<(String, String, String)> = Vec::new();
    let Json::Map(entries) = panels else {
        return added;
    };
    for (id, panel) in entries.iter().filter(|(id, _)| is_name(id)) {
        let title = panel.get("title").map(Json::string).unwrap_or_default();
        let body = panel_body(form, panel, generators);
        match added.iter_mut().find(|(held, ..)| held == id) {
            Some(entry) => (entry.1, entry.2) = (title, body),
            None => added.push((id.clone(), title, body)),
        }
    }
    added
}

/// `WPCF7_Editor::display()` of the panels `wpcf7_editor_panels` leaves of
/// those the user may edit with.
fn tabs(site: &dyn Site, form: &ContactForm, editable: bool, generators: &taggen::List) -> String {
    let given = own_panels(form, editable).encode();
    let answer = site.editor_panels(given, admin_json(form).encode());
    let answer = Json::parse(&answer).unwrap_or(Json::Null);
    let panels = added(form, &answer, generators);
    if panels.is_empty() {
        return String::new();
    }
    let asked = request(site, "active-tab");
    let active = panels.iter().position(|(id, ..)| *id == asked).unwrap_or(0);
    let mut f = Formatter::new();
    let atts = [
        ("id", Att::text("contact-form-editor-tabs")),
        ("role", Att::text("tablist")),
        (
            "aria-label",
            Att::Text(translate("Contact form editor tabs")),
        ),
        ("data-active-tab", Att::Text(active.to_string())),
    ];
    f.start("nav", &atts);
    for (at, (id, title, _)) in panels.iter().enumerate() {
        let selected = at == active;
        let atts = [
            ("type", Att::text("button")),
            ("role", Att::text("tab")),
            (
                "aria-selected",
                Att::text(if selected { "true" } else { "false" }),
            ),
            ("aria-controls", Att::text(id)),
            ("id", Att::Text(format!("{id}-tab"))),
            ("tabindex", Att::text(if selected { "0" } else { "-1" })),
            ("data-panel", Att::text(id)),
        ];
        f.start("button", &atts);
        f.append_preformatted(&esc_html(title));
    }
    f.end_tag("nav");
    for (at, (id, _, body)) in panels.iter().enumerate() {
        let atts = [
            ("role", Att::text("tabpanel")),
            ("aria-labelledby", Att::Text(format!("{id}-tab"))),
            ("id", Att::text(id)),
            ("class", Att::text("contact-form-editor-panel")),
            ("tabindex", Att::text("0")),
            ("hidden", Att::flag(at != active)),
        ];
        f.start("section", &atts);
        f.call(body);
        f.end_tag("section");
    }
    f.print()
}

/// The Status box: save, copy and delete.
fn status(f: &mut Formatter, initial: bool) {
    let save = translate("Save");
    let save_button = [
        ("type", Att::text("submit")),
        ("class", Att::text("button-primary")),
        ("name", Att::text("wpcf7-save")),
        ("value", Att::text(&save)),
    ];
    f.start(
        "section",
        &[
            ("id", Att::text("submitdiv")),
            ("class", Att::text("postbox")),
        ],
    );
    f.start("h2", &[]);
    f.append_preformatted(&esc_html(&translate("Status")));
    f.end_tag("h2");
    f.start("div", &[("class", Att::text("inside"))]);
    f.start(
        "div",
        &[
            ("class", Att::text("submitbox")),
            ("id", Att::text("submitpost")),
        ],
    );
    f.start("div", &[("id", Att::text("minor-publishing-actions"))]);
    f.start("div", &[("class", Att::text("hidden"))]);
    f.start("button", &save_button);
    f.append_preformatted(&esc_html(&save));
    f.end_tag("div");
    if !initial {
        let copy = translate("Duplicate");
        let atts = [
            ("type", Att::text("submit")),
            ("name", Att::text("wpcf7-copy")),
            ("class", Att::text("copy button-link")),
            ("value", Att::text(&copy)),
        ];
        f.start("button", &atts);
        f.append_preformatted(&esc_html(&copy));
        f.end_tag("button");
    }
    f.end_tag("div");
    f.start("div", &[("id", Att::text("misc-publishing-actions"))]);
    f.call("");
    f.end_tag("div");
    f.start("div", &[("id", Att::text("major-publishing-actions"))]);
    if !initial {
        let delete = translate("Delete");
        f.start("div", &[("id", Att::text("delete-action"))]);
        let atts = [
            ("type", Att::text("submit")),
            ("name", Att::text("wpcf7-delete")),
            ("class", Att::text("delete submitdelete")),
            ("value", Att::text(&delete)),
        ];
        f.start("button", &atts);
        f.append_preformatted(&esc_html(&delete));
        f.end_tag("div");
    }
    f.start("div", &[("id", Att::text("publishing-action"))]);
    f.append_preformatted("<span class=\"spinner\"></span>");
    f.start("button", &save_button);
    f.append_preformatted(&esc_html(&save));
    f.end_tag("div");
    f.append_preformatted("<div class=\"clear\"></div>");
    f.end_tag("section");
}

/// The shortcode box of a saved form.
fn shortcode(f: &mut Formatter, form: &ContactForm, hash: &str) {
    let atts = [
        ("id", Att::text("wpcf7-shortcode-wrap")),
        ("class", Att::text("hide-shortcode")),
    ];
    f.start("div", &atts);
    let atts = [
        (
            "class",
            Att::text("toggle-shortcode alignright button-link"),
        ),
        ("type", Att::text("button")),
    ];
    f.start("button", &atts);
    f.append_preformatted(&esc_html(&translate("Toggle shortcode")));
    f.end_tag("button");
    f.start("div", &[("id", Att::text("wpcf7-shortcode-inside"))]);
    f.start("p", &[("class", Att::text("description"))]);
    f.start("label", &[("for", Att::text("wpcf7-shortcode"))]);
    let text = "Shortcodes are only needed in the Classic Editor environment; otherwise, use the Contact Form 7 block in the Block Editor.";
    f.append_preformatted(&esc_html(&translate(text)));
    f.end_tag("label");
    f.append_preformatted(" ");
    f.start("span", &[("class", Att::text("shortcode wp-ui-highlight"))]);
    let title = form.title.replace(['"', '[', ']'], "");
    let hash: String = hash.chars().take(7).collect();
    let code = format!("[contact-form-7 id=\"{hash}\" title=\"{title}\"]");
    let atts = [
        ("type", Att::text("text")),
        ("id", Att::text("wpcf7-shortcode")),
        ("readonly", Att::On),
        ("class", Att::text("large-text code selectable")),
        ("value", Att::Text(code)),
    ];
    f.start("input", &atts);
    f.end_tag("p");
    f.end_tag("div");
    f.end_tag("div");
}

/// `admin/edit-contact-form.php` with the form-tag generators' dialogs
/// after it; a request whose URL has an argument with brackets is refused.
pub fn page(site: &dyn Site, editing: &Editing) -> Result<String, String> {
    let here = Here::new(site)?;
    let form = editing.form;
    let generators = taggen::List::of(site, admin_json(form).encode());
    let id = match editing.initial {
        true => String::from("-1"),
        false => form.id.to_string(),
    };
    let editable = site.can("wpcf7_edit_contact_form", Some(form.id));
    let mut f = Formatter::with(kses::EDITOR);
    let atts = [
        ("class", Att::text("wrap")),
        ("id", Att::text("wpcf7-contact-form-editor")),
    ];
    f.start("div", &atts);
    f.start("h1", &[("class", Att::text("wp-heading-inline"))]);
    let heading = if editing.initial {
        "Add Contact Form"
    } else {
        "Edit Contact Form"
    };
    f.append_preformatted(&esc_html(&translate(heading)));
    f.end_tag("h1");
    if !editing.initial && site.can("wpcf7_edit_contact_forms", None) {
        f.append_preformatted(" ");
        let new = site.page_url("wpcf7-new");
        let add = translate("Add Contact Form");
        f.append_preformatted(&link(&new, &add, Some("page-title-action")));
    }
    f.start("hr", &[("class", Att::text("wp-header-end"))]);
    let page = if editing.initial {
        "wpcf7-new"
    } else {
        "wpcf7"
    };
    let action = request(site, "action");
    f.call(&notices(site, &here, page, &action, Some(form.id)));
    let atts = [
        ("method", Att::text("post")),
        (
            "action",
            Att::Text(esc_url(&here.list.with(&[("post", &id)]).text())),
        ),
        ("id", Att::text("wpcf7-admin-form-element")),
        ("disabled", Att::flag(!editable)),
    ];
    f.start("form", &atts);
    if editable {
        f.call(&nonce_field(
            site,
            &here,
            &format!("wpcf7-save-contact-form_{id}"),
        ));
    }
    let hidden = |name: &str, id: &str, value: String| {
        [
            ("type", Att::text("hidden")),
            ("id", Att::Text(String::from(id))),
            ("name", Att::Text(String::from(name))),
            ("value", Att::Text(value)),
        ]
    };
    f.start("input", &hidden("post_ID", "post_ID", id.clone()));
    f.start(
        "input",
        &hidden("wpcf7-locale", "wpcf7-locale", form.locale().into()),
    );
    f.start("input", &hidden("action", "hiddenaction", "save".into()));
    f.start(
        "input",
        &hidden("active-tab", "active-tab", request(site, "active-tab")),
    );
    f.start("div", &[("id", Att::text("poststuff"))]);
    let atts = [
        ("id", Att::text("post-body")),
        ("class", Att::text("metabox-holder columns-2 wp-clearfix")),
    ];
    f.start("div", &atts);
    f.start("div", &[("id", Att::text("post-body-content"))]);
    f.start("div", &[("id", Att::text("titlediv"))]);
    f.start("div", &[("id", Att::text("titlewrap"))]);
    let placeholder = translate("Enter title here");
    let title = if editing.initial {
        String::new()
    } else {
        form.title.clone()
    };
    let atts = [
        ("type", Att::text("text")),
        ("name", Att::text("post_title")),
        ("value", Att::Text(title)),
        ("id", Att::text("title")),
        ("spellcheck", Att::text("true")),
        ("autocomplete", Att::text("off")),
        ("disabled", Att::flag(!editable)),
        ("placeholder", Att::text(&placeholder)),
        ("aria-label", Att::text(&placeholder)),
    ];
    f.start("input", &atts);
    f.end_tag("div");
    f.start("div", &[("class", Att::text("inside"))]);
    if !editing.initial {
        shortcode(&mut f, form, editing.hash);
    }
    f.end_tag("div");
    f.end_tag("div");
    f.end_tag("div");
    let atts = [
        ("id", Att::text("postbox-container-1")),
        ("class", Att::text("postbox-container")),
    ];
    f.start("div", &atts);
    if editable {
        status(&mut f, editing.initial);
    }
    f.end_tag("div");
    let atts = [
        ("id", Att::text("postbox-container-2")),
        ("class", Att::text("postbox-container")),
    ];
    f.start("div", &atts);
    f.start("div", &[("id", Att::text("contact-form-editor"))]);
    f.call(&tabs(site, form, editable, &generators));
    f.end_tag("div");
    f.end_tag("div");
    f.end_tag("div");
    f.append_preformatted("<br class=\"clear\" />");
    f.end_tag("div");
    f.end_tag("form");
    f.end_tag("div");
    let mut out = f.print();
    out.push_str(&generators.panels());
    out.push_str(&site.admin_footer(admin_json(form).encode()));
    Ok(out)
}

#[cfg(test)]
mod tests;
