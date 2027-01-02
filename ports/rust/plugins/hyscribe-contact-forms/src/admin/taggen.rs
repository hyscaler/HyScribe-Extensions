// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPCF7_TagGenerator` (`admin/includes/tag-generator.php`): the form-tag
//! generators' buttons and dialogs the editor prints.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use super::editor::att;
use super::{Site, is_name, kses};
use crate::formatter::Formatter;
use crate::json::Json;
use crate::text::{Att, trim};

/// The controls a dialog shows between its name and its insert box.
#[derive(Clone)]
enum Body {
    /// `min_max` with its title and options, then `default_value` with its type,
    /// whether it may be the placeholder and whether it is the content.
    Ranged {
        kind: &'static str,
        title: &'static str,
        options: (&'static str, &'static str),
        value: &'static str,
        placeholder: bool,
        content: bool,
    },
    /// `selectable_values` with `first_as_label` or `use_label_element`.
    Values {
        first_as_label: bool,
    },
    Acceptance,
    Quiz,
    File,
    /// `default_value` titled Label, without a field name.
    Submit,
}

/// A generator: its ID, title, callback, heading, description, URL, field
/// types, the purpose its name may have, its required or optional box, and
/// its controls.
#[derive(Clone)]
struct Generator {
    id: &'static str,
    title: &'static str,
    callback: &'static str,
    heading: &'static str,
    description: &'static str,
    url: &'static str,
    types: &'static [(&'static str, &'static str)],
    purpose: &'static str,
    suffix: Option<bool>,
    body: Body,
}

const TEXT_URL: &str = "https://contactform7.com/text-fields/";
const CHOICES_URL: &str = "https://contactform7.com/checkboxes-radio-buttons-and-menus/";

/// A text field's generator.
fn text(
    (id, title): (&'static str, &'static str),
    types: &'static [(&'static str, &'static str)],
    heading: &'static str,
    description: &'static str,
    purpose: &'static str,
) -> Generator {
    Generator {
        id,
        title,
        callback: "wpcf7_tag_generator_text",
        heading,
        description,
        url: TEXT_URL,
        types,
        purpose,
        suffix: Some(true),
        body: Body::Ranged {
            kind: "number",
            title: "Length",
            options: ("minlength:", "maxlength:"),
            value: "text",
            placeholder: true,
            content: false,
        },
    }
}

/// The generators the modules add, in order.
fn generators() -> [Generator; 14] {
    [
        text(
            ("text", "text"),
            &[("text", "Text field")],
            "Text field form-tag generator",
            "Generates a form-tag for a <a href=\"%s\">single-line plain text input field</a>.",
            "author_name",
        ),
        text(
            ("email", "email"),
            &[("email", "Email address field")],
            "Email address field form-tag generator",
            "Generates a form-tag for an <a href=\"%s\">email address input field</a>.",
            "author_email",
        ),
        text(
            ("url", "URL"),
            &[("url", "URL field")],
            "URL field form-tag generator",
            "Generates a form-tag for a <a href=\"%s\">URL input field</a>.",
            "author_url",
        ),
        text(
            ("tel", "tel"),
            &[("tel", "Telephone number field")],
            "Telephone number field form-tag generator",
            "Generates a form-tag for a <a href=\"%s\">telephone number input field</a>.",
            "author_tel",
        ),
        Generator {
            id: "number",
            title: "number",
            callback: "wpcf7_tag_generator_number",
            heading: "Number field form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">number input field</a>.",
            url: "https://contactform7.com/number-fields/",
            types: &[("number", "Spinbox"), ("range", "Slider")],
            purpose: "",
            suffix: Some(true),
            body: Body::Ranged {
                kind: "number",
                title: "Range",
                options: ("min:", "max:"),
                value: "number",
                placeholder: false,
                content: false,
            },
        },
        Generator {
            id: "date",
            title: "date",
            callback: "wpcf7_tag_generator_date",
            heading: "Date field form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">date input field</a>.",
            url: "https://contactform7.com/date-field/",
            types: &[("date", "Date field")],
            purpose: "",
            suffix: Some(true),
            body: Body::Ranged {
                kind: "date",
                title: "Range",
                options: ("min:", "max:"),
                value: "date",
                placeholder: false,
                content: false,
            },
        },
        Generator {
            id: "textarea",
            title: "text area",
            callback: "wpcf7_tag_generator_textarea",
            heading: "Text area form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">multi-line plain text input area</a>.",
            url: TEXT_URL,
            types: &[("textarea", "Text area")],
            purpose: "",
            suffix: Some(true),
            body: Body::Ranged {
                kind: "number",
                title: "Length",
                options: ("minlength:", "maxlength:"),
                value: "text",
                placeholder: true,
                content: true,
            },
        },
        Generator {
            id: "menu",
            title: "drop-down menu",
            callback: "wpcf7_tag_generator_menu",
            heading: "Drop-down menu form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">drop-down menu</a>.",
            url: CHOICES_URL,
            types: &[("select", "Drop-down menu")],
            purpose: "",
            suffix: Some(true),
            body: Body::Values {
                first_as_label: true,
            },
        },
        Generator {
            id: "checkbox",
            title: "checkboxes",
            callback: "wpcf7_tag_generator_checkbox",
            heading: "Checkboxes form-tag generator",
            description: "Generates a form-tag for a group of <a href=\"%s\">checkboxes</a>.",
            url: CHOICES_URL,
            types: &[("checkbox", "Checkboxes")],
            purpose: "",
            suffix: Some(true),
            body: Body::Values {
                first_as_label: false,
            },
        },
        Generator {
            id: "radio",
            title: "radio buttons",
            callback: "wpcf7_tag_generator_checkbox",
            heading: "Radio buttons form-tag generator",
            description: "Generates a form-tag for a group of <a href=\"%s\">radio buttons</a>.",
            url: CHOICES_URL,
            types: &[("radio", "Radio buttons")],
            purpose: "",
            suffix: None,
            body: Body::Values {
                first_as_label: false,
            },
        },
        Generator {
            id: "acceptance",
            title: "acceptance",
            callback: "wpcf7_tag_generator_acceptance",
            heading: "Acceptance checkbox form-tag generator",
            description: "Generates a form-tag for an <a href=\"%s\">acceptance checkbox</a>.",
            url: "https://contactform7.com/acceptance-checkbox/",
            types: &[("acceptance", "Acceptance checkbox")],
            purpose: "",
            suffix: Some(false),
            body: Body::Acceptance,
        },
        Generator {
            id: "quiz",
            title: "quiz",
            callback: "wpcf7_tag_generator_quiz",
            heading: "Quiz form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">quiz</a>.",
            url: "https://contactform7.com/quiz/",
            types: &[("quiz", "Quiz")],
            purpose: "",
            suffix: None,
            body: Body::Quiz,
        },
        Generator {
            id: "file",
            title: "file",
            callback: "wpcf7_tag_generator_file",
            heading: "File uploading field form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">file uploading field</a>.",
            url: "https://contactform7.com/file-uploading-and-attachment/",
            types: &[("file", "File uploading field")],
            purpose: "",
            suffix: Some(true),
            body: Body::File,
        },
        Generator {
            id: "submit",
            title: "submit",
            callback: "wpcf7_tag_generator_submit",
            heading: "Submit button form-tag generator",
            description: "Generates a form-tag for a <a href=\"%s\">submit button</a>.",
            url: "https://contactform7.com/submit-button/",
            types: &[("submit", "Submit button")],
            purpose: "",
            suffix: None,
            body: Body::Submit,
        },
    ]
}

/// `ref( $suffix )` of a dialog's content ID.
fn r(key: &str, suffix: &str) -> String {
    format!("{key}-{suffix}")
}

/// `field_type`: the required box when `suffix` is `Some(true)`, the
/// optional one when `Some(false)`.
fn field_type(key: &str, types: &[(&str, &str)], suffix: Option<bool>) -> String {
    let mut f = Formatter::new();
    let legend = r(key, "type-legend");
    f.start("fieldset", &[]);
    f.start("legend", &[("id", Att::text(&legend))]);
    f.append_preformatted(&esc_html(&translate("Field type")));
    f.end_tag("legend");
    let atts = [
        ("data-tag-part", Att::text("basetype")),
        ("aria-labelledby", Att::text(&legend)),
    ];
    f.start("select", &atts);
    for (basetype, title) in types {
        f.start("option", &[("value", Att::text(basetype))]);
        f.append_preformatted(&esc_html(&translate(title)));
    }
    f.end_tag("select");
    let (atts, text) = match suffix {
        Some(true) => (
            Vec::from([
                ("type", Att::text("checkbox")),
                ("data-tag-part", Att::text("type-suffix")),
                ("value", Att::text("*")),
            ]),
            "This is a required field.",
        ),
        Some(false) => (
            Vec::from([
                ("type", Att::text("checkbox")),
                ("data-tag-part", Att::text("option")),
                ("data-tag-option", Att::text("optional")),
                ("checked", Att::On),
            ]),
            "This checkbox is optional.",
        ),
        None => return f.print(),
    };
    f.start("br", &[]);
    f.start("label", &[]);
    f.start("input", &atts);
    f.append_preformatted(" ");
    f.append_preformatted(&esc_html(&translate(text)));
    f.print()
}

/// `field_name`, with the box saying what the field expects for a
/// `purpose`.
fn field_name(key: &str, purpose: &str) -> String {
    let legend = esc_attr(&r(key, "name-legend"));
    let mut out = format!(
        "<fieldset>\n\t<legend id=\"{legend}\">{}</legend>\n\t<input type=\"text\" data-tag-part=\"name\" pattern=\"[A-Za-z][A-Za-z0-9_\\-]*\" aria-labelledby=\"{legend}\" />\n\n",
        esc_html(&translate("Field name"))
    );
    let asked = match purpose {
        "author_name" => Some((
            "autocomplete:name",
            "This field expects the submitter name.",
        )),
        "author_email" => Some((
            "autocomplete:email",
            "This field expects the submitter email.",
        )),
        "author_url" => Some(("autocomplete:url", "This field expects the submitter URL.")),
        "author_tel" => Some((
            "autocomplete:tel",
            "This field expects the submitter telephone number.",
        )),
        _ => None,
    };
    if let Some((option, label)) = asked {
        out.push_str(&format!(
            "\t<br />\n\t<label>\n\t\t<input type=\"checkbox\" data-tag-part=\"option\" data-tag-option=\"{}\" />\n\t\t{}\t</label>\n",
            esc_attr(option),
            esc_html(&translate(label))
        ));
    }
    out.push_str("</fieldset>\n");
    out
}

/// `class_attr`.
fn class_attr(key: &str) -> String {
    let legend = esc_attr(&r(key, "class-legend"));
    format!(
        "<fieldset>\n\t<legend id=\"{legend}\">{}</legend>\n\t<input type=\"text\" data-tag-part=\"option\" data-tag-option=\"class:\" pattern=\"[A-Za-z0-9_\\-\\s]*\" aria-labelledby=\"{legend}\" />\n</fieldset>\n",
        esc_html(&translate("Class attribute"))
    )
}

/// `min_max` of `kind` inputs.
fn min_max(kind: &str, title: &str, (min, max): (&str, &str)) -> String {
    let mut f = Formatter::new();
    f.start("fieldset", &[]);
    f.start("legend", &[]);
    f.append_preformatted(&esc_html(&translate(title)));
    f.end_tag("legend");
    for (at, (label, option)) in [("Min", min), ("Max", max)].into_iter().enumerate() {
        if at > 0 {
            f.append_preformatted(" &#8660; ");
        }
        f.start("label", &[]);
        f.append_preformatted(&esc_html(&translate(label)));
        f.append_preformatted(" ");
        let atts = [
            ("type", Att::text(kind)),
            ("data-tag-part", Att::text("option")),
            ("data-tag-option", Att::text(option)),
            ("min", Att::text("0")),
        ];
        f.start("input", &atts);
        f.end_tag("label");
    }
    f.print()
}

/// `default_value` of a `kind` input titled `title`.
fn default_value(key: &str, kind: &str, title: &str, placeholder: bool, content: bool) -> String {
    let mut f = Formatter::new();
    let legend = r(key, "value-legend");
    f.start("fieldset", &[]);
    f.start("legend", &[("id", Att::text(&legend))]);
    f.append_preformatted(&esc_html(&translate(title)));
    f.end_tag("legend");
    let part = if content { "content" } else { "value" };
    let atts = [
        ("type", Att::text(kind)),
        ("data-tag-part", Att::text(part)),
        ("aria-labelledby", Att::text(&legend)),
    ];
    f.start("input", &atts);
    if placeholder {
        f.start("br", &[]);
        f.start("label", &[]);
        let atts = [
            ("type", Att::text("checkbox")),
            ("data-tag-part", Att::text("option")),
            ("data-tag-option", Att::text("placeholder")),
        ];
        f.start("input", &atts);
        f.append_preformatted(" ");
        let text = translate("Use this text as the placeholder.");
        f.append_preformatted(&esc_html(&text));
    }
    f.print()
}

/// `selectable_values`: its first item as a label, or each item wrapped
/// in a label, checked.
fn selectable_values(key: &str, first_as_label: bool) -> String {
    let mut f = Formatter::new();
    let (legend, description) = (
        r(key, "selectable-values-legend"),
        r(key, "selectable-values-description"),
    );
    f.start("fieldset", &[]);
    f.start("legend", &[("id", Att::text(&legend))]);
    f.append_preformatted(&esc_html(&translate("Selectable values")));
    f.end_tag("legend");
    f.start("span", &[("id", Att::text(&description))]);
    f.append_preformatted(&esc_html(&translate("One item per line.")));
    f.end_tag("span");
    f.start("br", &[]);
    let atts = [
        ("required", Att::On),
        ("data-tag-part", Att::text("value")),
        ("aria-labelledby", Att::text(&legend)),
        ("aria-describedby", Att::text(&description)),
    ];
    f.start("textarea", &atts);
    f.append_preformatted(&esc_html(&translate("Option 1\nOption 2\nOption 3")));
    f.end_tag("textarea");
    let (option, text) = match first_as_label {
        true => ("first_as_label", "Use the first item as a label."),
        false => ("use_label_element", "Wrap each item with a label element."),
    };
    f.start("br", &[]);
    f.start("label", &[]);
    let atts = [
        ("type", Att::text("checkbox")),
        ("checked", Att::flag(!first_as_label)),
        ("data-tag-part", Att::text("option")),
        ("data-tag-option", Att::text(option)),
    ];
    f.start("input", &atts);
    f.append_preformatted(" ");
    f.append_preformatted(&esc_html(&translate(text)));
    f.end_tag("label");
    f.print()
}

/// `insert_box_content`, and `mail_tag_tip` when `tip`.
fn insert_box(tip: bool) -> String {
    let mut f = Formatter::new();
    f.start("div", &[("class", Att::text("flex-container"))]);
    let label = translate("The form-tag to be inserted into the form template");
    let atts = [
        ("type", Att::text("text")),
        ("class", Att::text("code selectable")),
        ("readonly", Att::On),
        ("data-tag-part", Att::text("tag")),
        ("aria-label", Att::text(&label)),
    ];
    f.start("input", &atts);
    f.append_preformatted(" ");
    let atts = [
        ("type", Att::text("button")),
        ("class", Att::text("button button-primary")),
        ("data-taggen", Att::text("insert-tag")),
    ];
    f.start("button", &atts);
    f.append_preformatted(&esc_html(&translate("Insert Tag")));
    f.end_tag("button");
    let mut out = f.print();
    if tip {
        let mut f = Formatter::new();
        f.start("p", &[("class", Att::text("mail-tag-tip"))]);
        let text = translate(
            "To use the user input in the email, insert the corresponding mail-tag %s into the email template.",
        );
        let tag = "<strong data-tag-part=\"mail-tag\"></strong>";
        f.append_preformatted(&esc_html(&text).replace("%s", tag));
        out.push_str(&f.print());
    }
    out
}

/// A fieldset of one text input: its legend, its description when given,
/// and the input's attributes.
fn fieldset(
    f: &mut Formatter,
    legend: (&str, &str),
    description: Option<(&str, &str)>,
    atts: &[(&str, Att)],
) {
    f.start("fieldset", &[]);
    f.start("legend", &[("id", Att::text(legend.0))]);
    f.append_preformatted(&esc_html(&translate(legend.1)));
    f.end_tag("legend");
    if let Some((id, text)) = description {
        f.start("label", &[]);
        f.start("span", &[("id", Att::text(id))]);
        f.append_preformatted(&esc_html(&translate(text)));
        f.end_tag("span");
        f.start("br", &[]);
    }
    f.start("input", atts);
    f.end_tag("fieldset");
}

/// A generator's callback: its dialog's content.
fn callback(g: &Generator, key: &str) -> String {
    let mut f = Formatter::new();
    f.start("header", &[("class", Att::text("description-box"))]);
    f.start("h3", &[]);
    f.append_preformatted(&esc_html(&translate(g.heading)));
    f.end_tag("h3");
    f.start("p", &[]);
    f.append_preformatted(&translate(g.description).replace("%s", g.url));
    f.end_tag("header");
    f.start("div", &[("class", Att::text("control-box"))]);
    let mut controls = field_type(key, g.types, g.suffix);
    if !matches!(g.body, Body::Submit) {
        controls.push_str(&field_name(key, g.purpose));
    }
    controls.push_str(&class_attr(key));
    match &g.body {
        Body::Ranged {
            kind,
            title,
            options,
            value,
            placeholder,
            content,
        } => {
            controls.push_str(&min_max(kind, title, *options));
            controls.push_str(&default_value(
                key,
                value,
                "Default value",
                *placeholder,
                *content,
            ));
        }
        Body::Values { first_as_label } => {
            controls.push_str(&selectable_values(key, *first_as_label))
        }
        Body::Submit => controls.push_str(&default_value(key, "text", "Label", false, false)),
        _ => {}
    }
    f.call(&controls);
    match &g.body {
        Body::Acceptance => {
            let legend = r(key, "value-legend");
            let value = translate("Put the condition for consent here.");
            let atts = [
                ("type", Att::text("text")),
                ("required", Att::On),
                ("value", Att::text(&value)),
                ("data-tag-part", Att::text("content")),
                ("aria-labelledby", Att::text(&legend)),
            ];
            fieldset(&mut f, (&legend, "Condition"), None, &atts);
        }
        Body::Quiz => {
            let (legend, description) = (
                r(key, "selectable-values-legend"),
                r(key, "selectable-values-description"),
            );
            f.start("fieldset", &[]);
            f.start("legend", &[("id", Att::text(&legend))]);
            f.append_preformatted(&esc_html(&translate("Questions and answers")));
            f.end_tag("legend");
            f.start("span", &[("id", Att::text(&description))]);
            let text =
                translate("One pipe-separated question-answer pair (question|answer) per line.");
            f.append_preformatted(&esc_html(&text));
            f.end_tag("span");
            f.start("br", &[]);
            let atts = [
                ("required", Att::On),
                ("data-tag-part", Att::text("value")),
                ("aria-labelledby", Att::text(&legend)),
                ("aria-describedby", Att::text(&description)),
            ];
            f.start("textarea", &atts);
            f.append_preformatted(&esc_html(&translate("The capital of Brazil? | Rio")));
            f.end_tag("textarea");
        }
        Body::File => {
            let options = [
                (
                    "filetypes",
                    "[0-9a-z*\\/\\|]*",
                    "audio/*|video/*|image/*",
                    "Acceptable file types",
                    "Pipe-separated file types list. You can use file extensions and MIME types.",
                ),
                (
                    "limit",
                    "[1-9][0-9]*([kKmM]?[bB])?",
                    "1mb",
                    "File size limit",
                    "In bytes. You can use kb and mb suffixes.",
                ),
            ];
            for (name, pattern, value, legend, description) in options {
                let legend_id = r(key, &format!("{name}-option-legend"));
                let description_id = r(key, &format!("{name}-option-description"));
                let option = format!("{name}:");
                let atts = [
                    ("type", Att::text("text")),
                    ("pattern", Att::text(pattern)),
                    ("value", Att::text(value)),
                    ("aria-labelledby", Att::text(&legend_id)),
                    ("aria-describedby", Att::text(&description_id)),
                    ("data-tag-part", Att::text("option")),
                    ("data-tag-option", Att::text(&option)),
                ];
                fieldset(
                    &mut f,
                    (&legend_id, legend),
                    Some((&description_id, description)),
                    &atts,
                );
            }
        }
        _ => {}
    }
    f.end_tag("div");
    f.start("footer", &[("class", Att::text("insert-box"))]);
    f.call(&insert_box(!matches!(g.body, Body::Quiz | Body::Submit)));
    f.print()
}

/// What a generator's dialog prints: one of Contact Form 7's, or the markup
/// another extension's callback prints.
enum Content {
    Own(Generator),
    Markup(String),
}

/// A generator as `WPCF7_TagGenerator::add()` keeps it: its ID, title,
/// `version` and dialog.
struct Panel {
    id: String,
    title: String,
    version: Att,
    content: Content,
}

/// `WPCF7_TagGenerator`'s generators, in the order they were added.
pub(crate) struct List(Vec<Panel>);

/// Contact Form 7's generators as `hyscribe_wpcf7_tag_generators` is handed
/// them: `{id: {title, version, callback}}`.
fn own() -> Vec<(String, Json)> {
    let entries = generators().into_iter().map(|g| {
        let entry = Json::map(Vec::from([
            ("title", Json::Text(translate(g.title))),
            ("version", Json::text("2")),
            ("callback", Json::text(g.callback)),
        ]));
        (String::from(g.id), entry)
    });
    entries.collect()
}

impl List {
    /// The generators `wpcf7_admin_init` leaves: Contact Form 7's, as other
    /// extensions change them through `hyscribe_wpcf7_tag_generators` with
    /// `form` as JSON. An answer that is no JSON object leaves Contact Form
    /// 7's as they are.
    pub(crate) fn of(site: &dyn Site, form: String) -> List {
        let own = own();
        let given = Json::Map(own.clone()).encode();
        match Json::parse(&site.tag_generators(given, form)) {
            Some(Json::Map(entries)) => List::added(&entries),
            _ => List::added(&own),
        }
    }

    /// `WPCF7_TagGenerator::add()` of each entry in order: its ID trimmed
    /// and a `wpcf7_is_name()`, with the markup of its `content` or, as
    /// its callback, the one of Contact Form 7's its `callback` names for
    /// that ID; one added again keeps its place.
    fn added(entries: &[(String, Json)]) -> List {
        let mut list: Vec<Panel> = Vec::new();
        let own = generators();
        for (id, entry) in entries {
            let id = trim(id);
            let content = match entry.get("content") {
                Some(Json::Text(markup)) => Some(Content::Markup(markup.clone())),
                _ => {
                    let callback = entry.get("callback").map(Json::string);
                    let callable =
                        |g: &Generator| g.id == id && callback.as_deref() == Some(g.callback);
                    own.iter().find(|g| callable(g)).cloned().map(Content::Own)
                }
            };
            let Some(content) = content.filter(|_| is_name(id)) else {
                continue;
            };
            let panel = Panel {
                id: id.into(),
                title: entry.get("title").map(Json::string).unwrap_or_default(),
                version: match entry.get("version") {
                    None => Att::text("1"),
                    version => att(version),
                },
                content,
            };
            match list.iter_mut().find(|held| held.id == panel.id) {
                Some(held) => *held = panel,
                None => list.push(panel),
            }
        }
        List(list)
    }

    /// `print_buttons()`.
    pub(crate) fn buttons(&self) -> String {
        let mut f = Formatter::new();
        let atts = [
            ("id", Att::text("tag-generator-list")),
            ("class", Att::text("hide-if-no-js")),
        ];
        f.start("span", &atts);
        for panel in &self.0 {
            let atts = [
                ("type", Att::text("button")),
                ("data-taggen", Att::text("open-dialog")),
                (
                    "data-target",
                    Att::Text(format!("tag-generator-panel-{}", panel.id)),
                ),
                (
                    "title",
                    Att::Text(translate("Form-tag Generator: %s").replace("%s", &panel.title)),
                ),
            ];
            f.start("button", &atts);
            f.append_preformatted(&esc_html(&panel.title));
        }
        f.print()
    }

    /// `print_panels()`.
    pub(crate) fn panels(&self) -> String {
        let mut f = Formatter::with(kses::PANELS);
        for panel in &self.0 {
            let key = format!("tag-generator-panel-{}", panel.id);
            let atts = [
                ("id", Att::text(&key)),
                ("class", Att::text("tag-generator-dialog")),
            ];
            f.start("dialog", &atts);
            let atts = [
                ("class", Att::text("close-button")),
                ("title", Att::Text(translate("Close this dialog box"))),
                ("data-taggen", Att::text("close-dialog")),
            ];
            f.start("button", &atts);
            f.append_preformatted(&esc_html(&translate("Close")));
            f.end_tag("button");
            let atts = [
                ("method", Att::text("dialog")),
                ("class", Att::text("tag-generator-panel")),
                ("data-id", Att::text(&panel.id)),
                ("data-version", panel.version.clone()),
            ];
            f.start("form", &atts);
            match &panel.content {
                Content::Own(g) => f.call(&callback(g, &key)),
                Content::Markup(markup) => f.call(markup),
            }
            f.close_all();
        }
        f.print()
    }
}

#[cfg(test)]
mod tests;
