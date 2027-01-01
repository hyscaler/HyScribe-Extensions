// SPDX-License-Identifier: AGPL-3.0-or-later

//! The form-tag handlers of `modules/`: what each form-tag the port takes
//! prints in a form that was not posted.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, hooks};

use crate::escape::esc_textarea;
use crate::form_tag::{FormTag, Pattern};
use crate::json::Json;
use crate::posted::Posted;
use crate::text::{Att, format_atts, trim, truthy};

/// What a form's form-tags share while it renders: the shortcode's
/// attributes, the submission when the form was posted, the ids taken and
/// the responses printed.
#[derive(Debug, Default)]
pub(crate) struct Render {
    /// The shortcode's attributes, for `default:shortcode_attr`.
    atts: BTreeMap<String, String>,
    /// The request's submission of this form.
    pub(crate) posted: Option<Posted>,
    /// `get_id_option()`'s ids already used.
    used_ids: Vec<String>,
    /// `responses_count`.
    pub(crate) responses: u32,
    /// The form, as `hyscribe_wpcf7_form_tag_html` hands it on.
    pub(crate) form: Json,
    /// The services' keys, for their form-tags.
    pub(crate) services: crate::services::Services,
    /// The form's form-tags, which a count looks its field up in.
    pub(crate) tags: Vec<FormTag>,
}

/// A form-tag's markup, or why the port cannot print it.
type Markup = Result<String, String>;

/// `wpcf7_form_controls_class( $type, $default )`.
fn controls_class(kind: &str, default: &str) -> String {
    let mut classes: Vec<String> = Vec::new();
    let mut add = |class: &str| {
        if truthy(class) && !classes.iter().any(|held| held == class) {
            classes.push(class.into());
        }
    };
    let kind = trim(kind);
    add("wpcf7-form-control");
    add(&format!("wpcf7-{}", kind.trim_end_matches('*')));
    if kind.ends_with('*') {
        add("wpcf7-validates-as-required");
    }
    default.split(' ').for_each(add);
    classes.join(" ")
}

/// The first value, as `(string) reset( $tag->values )`.
fn first_value(tag: &FormTag) -> String {
    tag.values.first().cloned().unwrap_or_default()
}

/// The control's own wrapper, `<span class="wpcf7-form-control-wrap">`.
fn wrap(tag: &FormTag, inner: &str) -> String {
    format!(
        "<span class=\"wpcf7-form-control-wrap\" data-name=\"{}\">{inner}</span>",
        esc_attr(&tag.name)
    )
}

/// `aria-required`.
fn required(tag: &FormTag) -> (&'static str, Att) {
    (
        "aria-required",
        Att::of(tag.is_required().then(|| "true".into())),
    )
}

/// `in_array( $value, (array) $chosen, true )`.
fn among(value: &str, chosen: &Json) -> bool {
    let chosen = match chosen {
        Json::List(_) | Json::Map(_) => chosen.items(),
        scalar => Vec::from([scalar]),
    };
    chosen.iter().any(|held| **held == Json::text(value))
}

/// `tabindex`: `get_option( 'tabindex', 'signed_int', true )`.
fn tabindex(tag: &FormTag) -> Att {
    Att::of(tag.get_option("tabindex", Pattern::SignedInt))
}

/// The `placeholder` attribute and the value left, from the first value.
fn placeholder(tag: &FormTag, value: String) -> (Att, String) {
    if tag.has_option("placeholder") || tag.has_option("watermark") {
        (Att::Text(value), String::new())
    } else {
        (Att::Off, value)
    }
}

impl Render {
    /// A form's render, with its shortcode's attributes.
    pub(crate) fn new(atts: BTreeMap<String, String>) -> Render {
        Render {
            atts,
            ..Render::default()
        }
    }

    /// `wpcf7_get_validation_error( $name )`: the tip of a field the
    /// submission found invalid, through `wpcf7_validation_error` with the
    /// name, as the form's object cannot cross.
    fn validation_error(&self, name: &str) -> Option<String> {
        let posted = self.posted.as_ref()?;
        let (_, reason, _) = posted.invalid.iter().find(|(held, ..)| held == name)?;
        let reason = trim(reason);
        if !truthy(reason) {
            return None;
        }
        let tip = format!(
            "<span class=\"wpcf7-not-valid-tip\" aria-hidden=\"true\">{}</span>",
            esc_html(reason)
        );
        let args = [Value::Text(name.into())];
        let tip =
            hooks::filter::<crate::ContactForm7>("wpcf7_validation_error", Value::Text(tip), &args);
        match tip {
            Value::Text(tip) if truthy(&tip) => Some(tip),
            _ => None,
        }
    }

    /// `aria-describedby`: `wpcf7_get_validation_error_reference( $name )`
    /// of a field with a tip, which asks for the tip again.
    fn described(&self, name: &str, error: bool) -> (&'static str, Att) {
        let reference = (error && self.validation_error(name).is_some()).then(|| {
            let posted = self
                .posted
                .as_ref()
                .map_or("", |posted| posted.unit_tag.as_str());
            reference(posted, name)
        });
        ("aria-describedby", Att::of(reference))
    }

    /// `aria-invalid` and `aria-describedby`.
    fn invalid(&self, name: &str, error: bool) -> [(&'static str, Att); 2] {
        let invalid = Att::text(if error { "true" } else { "false" });
        [("aria-invalid", invalid), self.described(name, error)]
    }

    /// `wpcf7_get_hangover( $name, $default )` for a control of one text:
    /// none for an array, which is no text.
    fn hangover(&self, name: &str, default: String) -> Option<String> {
        match self
            .posted
            .as_ref()
            .and_then(|posted| posted.hangover(name))
        {
            None => Some(default),
            Some(Json::List(_) | Json::Map(_)) => None,
            Some(value) => Some(value.string()),
        }
    }

    /// Whether a choice is chosen: by the hangover when there is one, else
    /// by the defaults.
    fn chosen(&self, name: &str, value: &str, defaults: &[String]) -> bool {
        let hangover = self
            .posted
            .as_ref()
            .and_then(|posted| posted.hangover(name));
        match hangover.filter(|hangover| hangover.truthy()) {
            Some(hangover) => among(value, hangover),
            None => defaults.iter().any(|held| held == value),
        }
    }

    /// `get_id_option()`.
    fn id(&mut self, tag: &FormTag) -> Att {
        let id = tag
            .get_option("id", Pattern::Id)
            .filter(|id| truthy(id) && !id.starts_with("wpcf7") && !self.used_ids.contains(id));
        if let Some(id) = &id {
            self.used_ids.push(id.clone());
        }
        Att::of(id)
    }

    /// `get_default_option()`'s values, only the first when `single`.
    fn defaults(&self, tag: &FormTag, single: bool) -> Result<Vec<String>, String> {
        let mut values: Vec<String> = Vec::new();
        for option in tag.get_options("default", Pattern::Any) {
            let option = sanitize_key(&option);
            let found: Vec<String> = if option.starts_with("user_") {
                // Only a logged in user's own fields are read.
                if hyscribe_sdk::auth::current_user() != 0 {
                    return Err("default:user_* needs the current user's fields".into());
                }
                Vec::new()
            } else if ["post_meta", "get", "post"].contains(&option.as_str()) {
                return Err(format!(
                    "default:{option} needs the request, which a shortcode lacks"
                ));
            } else if option == "shortcode_attr" {
                let value = self.atts.get(&tag.name).filter(|value| !value.is_empty());
                value.cloned().into_iter().collect()
            } else if option.bytes().all(|b| b.is_ascii_digit() || b == b'_') {
                let picked = option.split('_').filter_map(|n| {
                    let n = n
                        .parse::<usize>()
                        .unwrap_or(if n.is_empty() { 0 } else { usize::MAX });
                    n.checked_sub(1).and_then(|n| tag.values.get(n)).cloned()
                });
                picked.collect()
            } else {
                Vec::new()
            };
            for value in found {
                if single {
                    return Ok(Vec::from([value]));
                }
                if !values.contains(&value) {
                    values.push(value);
                }
            }
        }
        Ok(values)
    }

    /// `get_default_option( $default )`.
    fn default_value(&self, tag: &FormTag, default: String) -> Result<String, String> {
        let found = self.defaults(tag, true)?;
        Ok(found.into_iter().next().unwrap_or(default))
    }

    /// The handler of `tag`'s type: what replaces it in the form.
    pub(crate) fn tag(&mut self, tag: &FormTag) -> Markup {
        if tag.kind == "recaptcha" && self.services.recaptcha.is_some() {
            return Ok(String::new());
        }
        if !crate::form_tag::is_builtin(&tag.kind) {
            return Ok(self.added(tag));
        }
        match tag.basetype.as_str() {
            "text" | "email" | "url" | "tel" => self.text(tag),
            "textarea" => self.textarea(tag),
            "select" => self.select(tag),
            "checkbox" | "radio" => self.checkbox(tag),
            "acceptance" => self.acceptance(tag),
            "number" | "range" => self.number(tag),
            "date" => self.date(tag),
            "submit" => Ok(self.submit(tag)),
            "hidden" => self.hidden(tag),
            "response" => Ok(self.response()),
            "quiz" => self.quiz(tag),
            "count" => Ok(self.count(tag)),
            "reflection" => self.reflection(tag),
            "output" => self.output(tag),
            "file" => Ok(self.file(tag)),
            "turnstile" => Ok(self
                .services
                .turnstile
                .as_ref()
                .map_or_else(String::new, |keys| {
                    crate::services::turnstile_widget(keys, tag)
                })),
            other => Err(format!("the [{other}] form-tag is not ported")),
        }
    }

    /// The handler of a type another extension adds:
    /// `hyscribe_wpcf7_form_tag_html` of an empty string with the form-tag
    /// and the form as JSON and the tip `wpcf7_get_validation_error()`
    /// gives its name, the answer printed where PHP prints what the
    /// type's callback returns; an answer that is no string prints
    /// nothing.
    fn added(&self, tag: &FormTag) -> String {
        let tip = self.validation_error(&tag.name);
        let args = [
            Value::Json(crate::form::tag_json(tag).encode()),
            Value::Json(self.form.encode()),
            Value::Text(tip.unwrap_or_default()),
        ];
        let empty = Value::Text(String::new());
        let html =
            hooks::filter::<crate::ContactForm7>("hyscribe_wpcf7_form_tag_html", empty, &args);
        match html {
            Value::Text(html) => html,
            _ => String::new(),
        }
    }

    /// `wpcf7_text_form_tag_handler()`.
    fn text(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "wpcf7-text");
        if ["email", "url", "tel"].contains(&tag.basetype.as_str()) {
            class.push_str(" wpcf7-validates-as-");
            class.push_str(&tag.basetype);
        }
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let (max, min) = tag.lengths(Some("400"));
        let (placeholder, value) = placeholder(tag, first_value(tag));
        let value = self.default_value(tag, value)?;
        let value = self.hangover(&tag.name, value);
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let atts = [
            ("size", Att::of(tag.get_size_option(Some("40")))),
            ("maxlength", Att::of(max)),
            ("minlength", Att::of(min)),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("list", Att::of(tag.get_option("list", Pattern::Id))),
            ("tabindex", tabindex(tag)),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required(tag),
            invalid,
            described,
            ("placeholder", placeholder),
            ("value", Att::of(value)),
            ("type", Att::text(&tag.basetype)),
            ("name", Att::text(&tag.name)),
        ];
        let error = error.unwrap_or_default();
        Ok(wrap(
            tag,
            &format!("<input {} />{error}", format_atts(&atts)),
        ))
    }

    /// `wpcf7_textarea_form_tag_handler()`.
    fn textarea(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let (max, min) = tag.lengths(Some("2000"));
        let value = if truthy(&tag.content) {
            tag.content.clone()
        } else {
            first_value(tag)
        };
        let (placeholder, value) = placeholder(tag, value);
        let value = self.default_value(tag, value)?;
        let value = self.hangover(&tag.name, value);
        // PHP's esc_textarea() fails on an array.
        let value = value.ok_or("an array posted to a textarea")?;
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let atts = [
            ("cols", Att::Text(tag.get_cols_option("40"))),
            ("rows", Att::Text(tag.get_rows_option("10"))),
            ("maxlength", Att::of(max)),
            ("minlength", Att::of(min)),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required(tag),
            invalid,
            described,
            ("placeholder", placeholder),
            ("name", Att::text(&tag.name)),
        ];
        let inner = format!(
            "<textarea {}>{}</textarea>{}",
            format_atts(&atts),
            esc_textarea(&value),
            error.unwrap_or_default()
        );
        Ok(wrap(tag, &inner))
    }

    /// `wpcf7_select_form_tag_handler()`.
    fn select(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let multiple = tag.has_option("multiple");
        let size = tag.has_option("size").then(|| {
            let size = tag
                .get_option("size", Pattern::Int)
                .filter(|size| truthy(size));
            size.unwrap_or_else(|| if multiple { "4" } else { "1" }.into())
        });
        let chosen = self.defaults(tag, !multiple)?;
        let (mut values, mut labels) = (tag.values.clone(), tag.labels.clone());
        if tag.has_option("include_blank") || values.is_empty() {
            labels.insert(0, translate("&#8212;Please choose an option&#8212;"));
            values.insert(0, String::new());
        } else if tag.has_option("first_as_label")
            && let Some(first) = values.first_mut()
        {
            first.clear();
        }
        let mut options = String::new();
        for (n, value) in values.iter().enumerate() {
            let label = labels.get(n).unwrap_or(value);
            let atts = [
                ("value", Att::text(value)),
                (
                    "selected",
                    Att::flag(self.chosen(&tag.name, value, &chosen)),
                ),
            ];
            options.push_str(&format!(
                "<option {}>{}</option>",
                format_atts(&atts),
                esc_html(label)
            ));
        }
        let name = if multiple {
            format!("{}[]", tag.name)
        } else {
            tag.name.clone()
        };
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required(tag),
            invalid,
            described,
            ("size", Att::of(size)),
            ("multiple", Att::flag(multiple)),
            ("name", Att::Text(name)),
        ];
        let error = error.unwrap_or_default();
        Ok(wrap(
            tag,
            &format!("<select {}>{options}</select>{error}", format_atts(&atts)),
        ))
    }

    /// `wpcf7_checkbox_form_tag_handler()`, for checkboxes and radio buttons.
    fn checkbox(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let label_first = tag.has_option("label_first");
        let use_label_element = tag.has_option("use_label_element");
        let free_text = tag.has_option("free_text");
        let checkbox = tag.basetype == "checkbox";
        let exclusive = checkbox && tag.has_option("exclusive");
        let multiple = checkbox && !exclusive;
        if exclusive {
            class.push_str(" wpcf7-exclusive-checkbox");
        }
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            self.described(&tag.name, error.is_some()),
        ];
        let mut tabindex = tag
            .get_option("tabindex", Pattern::SignedInt)
            .map(|n| php_int(&n));
        let chosen = self.defaults(tag, !multiple)?;
        let count = tag.values.len();
        let name = if multiple {
            format!("{}[]", tag.name)
        } else {
            tag.name.clone()
        };
        let mut items = String::new();
        for (n, value) in tag.values.iter().enumerate() {
            let label = tag.labels.get(n).unwrap_or(value);
            let number = Att::of(tabindex.map(|n| n.to_string()));
            let item_atts = [
                ("type", Att::text(&tag.basetype)),
                ("name", Att::text(&name)),
                ("value", Att::text(value)),
                ("checked", Att::flag(self.chosen(&tag.name, value, &chosen))),
                ("tabindex", number),
            ];
            let input = format!("<input {} />", format_atts(&item_atts));
            let label_span = format!(
                "<span class=\"wpcf7-list-item-label\">{}</span>",
                esc_html(label)
            );
            let mut item = if label_first {
                format!("{label_span}{input}")
            } else {
                format!("{input}{label_span}")
            };
            if use_label_element {
                item = format!("<label>{item}</label>");
            }
            if let Some(n) = tabindex.as_mut().filter(|n| **n > 0) {
                *n = n.saturating_add(1);
            }
            let mut class = String::from("wpcf7-list-item");
            if n == 0 {
                class.push_str(" first");
            }
            if n + 1 == count {
                class.push_str(" last");
                if free_text {
                    let aria_label =
                        translate("Free text for the \"%s\" option").replacen("%s", label, 1);
                    let free_name = format!("_wpcf7_free_text_{}", tag.name);
                    // Posted, the free text is kept even once the mail is sent.
                    let typed = self.posted.as_ref().map(|posted| {
                        match posted
                            .value(&free_name)
                            .cloned()
                            .unwrap_or_else(|| Json::text(""))
                        {
                            Json::List(_) | Json::Map(_) => Att::Off,
                            typed => Att::Text(typed.string()),
                        }
                    });
                    let free_atts = [
                        ("type", Att::text("text")),
                        ("name", Att::Text(free_name)),
                        ("class", Att::text("wpcf7-free-text")),
                        ("tabindex", Att::of(tabindex.map(|n| n.to_string()))),
                        ("aria-label", Att::Text(aria_label)),
                        ("value", typed.unwrap_or(Att::Off)),
                    ];
                    item.push_str(&format!(" <input {} />", format_atts(&free_atts)));
                    class.push_str(" has-free-text");
                }
            }
            items.push_str(&format!(
                "<span class=\"{}\">{item}</span>",
                esc_attr(&class)
            ));
        }
        let error = error.unwrap_or_default();
        Ok(wrap(
            tag,
            &format!("<span {}>{items}</span>{error}", format_atts(&atts)),
        ))
    }

    /// `wpcf7_acceptance_form_tag_handler()`.
    fn acceptance(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        if tag.has_option("invert") {
            class.push_str(" invert");
        }
        if tag.has_option("optional") {
            class.push_str(" optional");
        }
        let item_atts = [
            ("type", Att::text("checkbox")),
            ("name", Att::text(&tag.name)),
            ("value", Att::text("1")),
            ("tabindex", tabindex(tag)),
            ("checked", Att::flag(tag.has_option("default:on"))),
            ("class", Att::of(tag.get_class_option(""))),
            ("id", self.id(tag)),
        ];
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let item_atts = [item_atts.as_slice(), &[invalid, described]].concat();
        let item_atts = format_atts(&item_atts);
        let content = if truthy(&tag.content) {
            tag.content.clone()
        } else {
            first_value(tag)
        };
        // The condition is the form author's markup, printed as it is.
        let content = trim(&content);
        let item = if truthy(content) {
            let label = format!("<span class=\"wpcf7-list-item-label\">{content}</span>");
            let input = format!("<input {item_atts} />");
            let inner = if tag.has_option("label_first") {
                format!("{label}{input}")
            } else {
                format!("{input}{label}")
            };
            format!("<span class=\"wpcf7-list-item\"><label>{inner}</label></span>")
        } else {
            format!("<span class=\"wpcf7-list-item\"><input {item_atts} /></span>")
        };
        let atts = [("class", Att::text(trim(&class)))];
        let error = error.unwrap_or_default();
        Ok(wrap(
            tag,
            &format!("<span {}>{item}</span>{error}", format_atts(&atts)),
        ))
    }

    /// `wpcf7_number_form_tag_handler()`, for numbers and ranges.
    fn number(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let class = controls_class(&tag.kind, "") + " wpcf7-validates-as-number";
        let mut min = tag.get_option("min", Pattern::SignedNum);
        let mut max = tag.get_option("max", Pattern::SignedNum);
        let (placeholder, value) = placeholder(tag, first_value(tag));
        let mut value = self.default_value(tag, value)?;
        if tag.basetype == "range" {
            let min = min.get_or_insert_with(|| "0".into());
            let max = max.get_or_insert_with(|| "100".into());
            if value.is_empty() {
                value = midpoint(min, max)?;
            }
        }
        let [invalid, described] = self.invalid(&tag.name, false);
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("min", Att::of(min)),
            ("max", Att::of(max)),
            ("step", Att::of(tag.get_option("step", Pattern::Num))),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required(tag),
            invalid,
            described,
            ("placeholder", placeholder),
            ("value", Att::Text(value)),
            ("type", Att::text(&tag.basetype)),
            ("name", Att::text(&tag.name)),
        ];
        Ok(wrap(tag, &format!("<input {} />", format_atts(&atts))))
    }

    /// `wpcf7_date_form_tag_handler()`.
    fn date(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let class = controls_class(&tag.kind, "") + " wpcf7-validates-as-date";
        let bound = |name: &str| match tag.get_option(name, Pattern::Any) {
            Some(value) if truthy(&value) => calendar_date(&value).map(Some),
            _ => Ok(None),
        };
        let (min, max) = (bound("min")?, bound("max")?);
        let (placeholder, value) = placeholder(tag, first_value(tag));
        let value = self.default_value(tag, value)?;
        let value = if truthy(&value) {
            calendar_date(&value)?
        } else {
            value
        };
        let [invalid, described] = self.invalid(&tag.name, false);
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("min", Att::of(min)),
            ("max", Att::of(max)),
            ("step", Att::of(tag.get_option("step", Pattern::Int))),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required(tag),
            invalid,
            described,
            ("placeholder", placeholder),
            ("value", Att::Text(value)),
            ("type", Att::text(&tag.basetype)),
            ("name", Att::text(&tag.name)),
        ];
        Ok(wrap(tag, &format!("<input {} />", format_atts(&atts))))
    }

    /// `wpcf7_submit_form_tag_handler()`.
    fn submit(&mut self, tag: &FormTag) -> String {
        let class = controls_class(&tag.kind, "has-spinner");
        let value = tag.values.first().filter(|value| truthy(value));
        let value = value.cloned().unwrap_or_else(|| translate("Send"));
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("type", Att::text("submit")),
            ("value", Att::Text(value)),
        ];
        format!("<input {} />", format_atts(&atts))
    }

    /// `wpcf7_hidden_form_tag_handler()`.
    fn hidden(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let class = controls_class(&tag.kind, "");
        let value = self.default_value(tag, first_value(tag))?;
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("value", Att::Text(value)),
            ("type", Att::text("hidden")),
            ("name", Att::text(&tag.name)),
        ];
        Ok(format!("<input {} />", format_atts(&atts)))
    }

    /// `wpcf7_quiz_form_tag_handler()`, with the question and answer
    /// `random_pipe()` draws.
    fn quiz(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let pairs = quiz_pairs(tag);
        let (question, answer) = pairs.get(draw(pairs.len())?).cloned().unwrap_or_default();
        self.quiz_with(tag, &question, &answer)
    }

    /// The quiz's markup with this question and answer.
    pub(crate) fn quiz_with(&mut self, tag: &FormTag, question: &str, answer: &str) -> Markup {
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let (max, min) = tag.lengths(None);
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let atts = [
            ("size", Att::of(tag.get_size_option(Some("40")))),
            ("maxlength", Att::of(max)),
            ("minlength", Att::of(min)),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("autocomplete", Att::text("off")),
            ("aria-required", Att::text("true")),
            invalid,
            described,
            ("type", Att::text("text")),
            ("name", Att::text(&tag.name)),
        ];
        Ok(format!(
            "<span class=\"wpcf7-form-control-wrap\" data-name=\"{}\"><label><span class=\"wpcf7-quiz-label\">{}</span> <input {} /></label><input type=\"hidden\" name=\"_wpcf7_quiz_answer_{}\" value=\"{}\" />{}</span>",
            esc_attr(&tag.name),
            esc_html(question),
            format_atts(&atts),
            tag.name,
            quiz_hash(answer)?,
            error.unwrap_or_default()
        ))
    }

    /// `wpcf7_count_form_tag_handler()`: the lengths of the first other
    /// form-tag of its name.
    fn count(&mut self, tag: &FormTag) -> String {
        if tag.name.is_empty() {
            return String::new();
        }
        let target = self
            .tags
            .iter()
            .find(|t| t.name == tag.name && t.kind != "count");
        let (mut max, mut min) = target.map_or((None, None), |target| {
            (
                target.get_maxlength_option(None),
                target.get_minlength_option(),
            )
        });
        if let (Some(high), Some(low)) = (&max, &min)
            && truthy(high)
            && truthy(low)
            && php_int(high) < php_int(low)
        {
            (max, min) = (None, None);
        }
        let (value, class) = match tag.has_option("down") {
            true => (
                php_int(max.as_deref().unwrap_or("0")).to_string(),
                "wpcf7-character-count down",
            ),
            false => ("0".into(), "wpcf7-character-count up"),
        };
        let atts = [
            ("id", self.id(tag)),
            ("class", Att::of(tag.get_class_option(class))),
            ("data-target-name", Att::text(&tag.name)),
            ("data-starting-value", Att::text(&value)),
            ("data-current-value", Att::text(&value)),
            ("data-maximum-value", Att::of(max)),
            ("data-minimum-value", Att::of(min)),
        ];
        format!("<span {}>{value}</span>", format_atts(&atts))
    }

    /// What a reflection shows of its field: what was posted, unless the
    /// field is invalid or the mail was sent, as `array_filter( (array)
    /// wpcf7_get_hangover( $name ) )` keeps it; none when nothing is kept.
    fn reflected(&self, name: &str) -> Result<Vec<String>, String> {
        if self.validation_error(name).is_some() {
            return Ok(Vec::new());
        }
        let posted = self
            .posted
            .as_ref()
            .and_then(|posted| posted.hangover(name));
        let items = match posted {
            None => Vec::new(),
            Some(Json::List(_) | Json::Map(_)) => posted.map(Json::items).unwrap_or_default(),
            Some(scalar) => Vec::from([scalar]),
        };
        let mut kept = Vec::new();
        for item in items {
            match item {
                Json::List(_) | Json::Map(_) if item.truthy() => {
                    return Err("an array posted to a reflection".into());
                }
                item if item.truthy() => kept.push(item.string()),
                _ => {}
            }
        }
        Ok(kept)
    }

    /// `wpcf7_reflection_form_tag_handler()`.
    fn reflection(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let mut values = match tag.values.is_empty() {
            true => Vec::from([String::new()]),
            false => tag.values.clone(),
        };
        let reflected = self.reflected(&tag.name)?;
        if !reflected.is_empty() {
            values = reflected;
        }
        let mut content = String::new();
        for item in values {
            let atts = [
                ("name", Att::text(&tag.name)),
                ("data-default", Att::text(&item)),
            ];
            let shown = match item.is_empty() {
                true => "&nbsp;".into(),
                false => esc_html(&item),
            };
            content.push_str(&format!("<output {}>{shown}</output>", format_atts(&atts)));
        }
        let class = controls_class(&tag.kind, "");
        let atts = [
            ("data-reflection-of", Att::text(&tag.name)),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
        ];
        Ok(format!(
            "<fieldset {}>{content}</fieldset>",
            format_atts(&atts)
        ))
    }

    /// `wpcf7_output_form_tag_handler()`.
    fn output(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let reflected = self.reflected(&tag.name)?;
        let value = reflected
            .into_iter()
            .next()
            .unwrap_or_else(|| first_value(tag));
        let class = controls_class(&tag.kind, "");
        let atts = [
            ("data-reflection-of", Att::text(&tag.name)),
            ("data-default", Att::text(&value)),
            ("name", Att::text(&tag.name)),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
        ];
        Ok(format!(
            "<output {}>{}</output>",
            format_atts(&atts),
            esc_html(&value)
        ))
    }

    /// `wpcf7_file_form_tag_handler()`.
    fn file(&mut self, tag: &FormTag) -> String {
        if tag.name.is_empty() {
            return String::new();
        }
        let error = self.validation_error(&tag.name);
        let mut class = controls_class(&tag.kind, "");
        if error.is_some() {
            class.push_str(" wpcf7-not-valid");
        }
        let accept = crate::file::acceptable_filetypes(&tag.get_options("filetypes", Pattern::Any));
        let [invalid, described] = self.invalid(&tag.name, error.is_some());
        let atts = [
            ("size", Att::of(tag.get_size_option(Some("40")))),
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            (
                "capture",
                Att::of(tag.get_option("capture", Pattern::Capture)),
            ),
            ("tabindex", tabindex(tag)),
            ("accept", Att::Text(accept)),
            required(tag),
            invalid,
            described,
            ("type", Att::text("file")),
            ("name", Att::text(&tag.name)),
        ];
        let error = error.unwrap_or_default();
        wrap(tag, &format!("<input {} />{error}", format_atts(&atts)))
    }

    /// `form_response_output()`: the submission's response when posted.
    pub(crate) fn response(&mut self) -> String {
        self.responses += 1;
        let atts = [
            ("class", Att::text("wpcf7-response-output")),
            ("aria-hidden", Att::text("true")),
        ];
        let content = self.posted.as_ref().map_or("", |posted| &posted.response);
        format!("<div {}>{}</div>", format_atts(&atts), esc_html(content))
    }
}

/// A quiz's questions and answers, its pipes' befores and afters, or
/// the default quiz when it has none.
pub(crate) fn quiz_pairs(tag: &FormTag) -> Vec<(String, String)> {
    match tag.pipes.as_deref() {
        Some(pipes) if !pipes.is_empty() => pipes.to_vec(),
        _ => Vec::from([("1+1=?".into(), "2".into())]),
    }
}

/// `array_rand()` of `len` items: the host's `wp_rand()`.
pub(crate) fn draw(len: usize) -> Result<usize, String> {
    let last = i64::try_from(len.saturating_sub(1)).unwrap_or(i64::MAX);
    let n = hyscribe_sdk::random::wp_rand(0, last).map_err(crate::why)?;
    Ok(usize::try_from(n).unwrap_or(0))
}

/// `wp_hash( wpcf7_canonicalize( $answer, 'strip_separators=1' ),
/// 'wpcf7_quiz' )`.
pub(crate) fn quiz_hash(answer: &str) -> Markup {
    let unported = || format!("the quiz answer {answer:?} needs PHP's canonicalization");
    let answer = crate::text::canonicalize(answer, true, true).ok_or_else(unported)?;
    hyscribe_sdk::format::wp_hash_scheme(&answer, "wpcf7_quiz").map_err(crate::why)
}

/// `wpcf7_get_validation_error_reference( $name, $unit_tag )`.
pub(crate) fn reference(unit_tag: &str, name: &str) -> String {
    let reference = format!("{unit_tag}-ve-{name}");
    let kept = |c: &char| c.is_ascii_alphanumeric() || *c == '_' || *c == '-';
    reference.chars().filter(kept).collect()
}

/// `sanitize_key( $key )`.
fn sanitize_key(key: &str) -> String {
    let lower = key.to_ascii_lowercase();
    lower
        .chars()
        .filter(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || *c == '_' || *c == '-')
        .collect()
}

/// PHP's `(int)` of a `[-]?[0-9]+`, saturating as it does.
pub(crate) fn php_int(text: &str) -> i64 {
    text.parse().unwrap_or(if text.starts_with('-') {
        i64::MIN
    } else {
        i64::MAX
    })
}

/// A range's value when none is given: `( $min + $max ) / 2` if `$min`
/// is the smaller, else `$min`, the sum as PHP adds numeric strings: a
/// float past the integers.
fn midpoint(min: &str, max: &str) -> Markup {
    let (low, high): (f64, f64) = (min.parse().unwrap_or(0.0), max.parse().unwrap_or(0.0));
    if low >= high {
        return Ok(min.into());
    }
    let integer = |text: &str| text.parse::<i64>().ok();
    if let (Some(a), Some(b)) = (integer(min), integer(max))
        && let Some(sum) = a.checked_add(b).filter(|sum| sum % 2 == 0)
    {
        return Ok((sum / 2).to_string());
    }
    float((low + high) / 2.0)
}

/// A float as PHP's `(string)` prints it, `%.14G`; its exponent form is
/// not ported.
fn float(value: f64) -> Markup {
    // The exponent of the value rounded to 14 digits, as `%.14G` picks.
    let rounded = format!("{value:.13e}");
    let exponent: i32 = rounded
        .rsplit('e')
        .next()
        .and_then(|e| e.parse().ok())
        .unwrap_or(0);
    if !(-4..14).contains(&exponent) {
        return Err("a range's value PHP prints with an exponent".into());
    }
    let places = usize::try_from(13 - exponent).unwrap_or(0);
    let fixed = format!("{value:.places$}");
    let fixed = if fixed.contains('.') {
        fixed.trim_end_matches('0').trim_end_matches('.')
    } else {
        &fixed
    };
    Ok(fixed.to_string())
}

/// A date option or value as `date_create_immutable()` reads it, then
/// `format( 'Y-m-d' )`: only `YYYY-MM-DD` dates are ported.
fn calendar_date(text: &str) -> Markup {
    let text = text.replace('_', " ");
    let parts: Vec<&str> = text.split('-').collect();
    let valid = match parts.as_slice() {
        [year, month, day] if year.len() == 4 && month.len() == 2 && day.len() == 2 => {
            let numbers: Vec<u32> = parts.iter().filter_map(|part| part.parse().ok()).collect();
            matches!(numbers.as_slice(), [y, m, d] if checkdate(*y, *m, *d))
                && parts
                    .iter()
                    .all(|part| part.bytes().all(|b| b.is_ascii_digit()))
        }
        _ => false,
    };
    if valid {
        Ok(text)
    } else {
        Err(format!("the date {text:?} needs PHP's date parser"))
    }
}

/// `checkdate( $month, $day, $year )`.
fn checkdate(year: u32, month: u32, day: u32) -> bool {
    let leap = year.is_multiple_of(4) && (!year.is_multiple_of(100) || year.is_multiple_of(400));
    let days = match month {
        1 | 3 | 5 | 7 | 8 | 10 | 12 => 31,
        4 | 6 | 9 | 11 => 30,
        2 if leap => 29,
        2 => 28,
        _ => 0,
    };
    (1..=days).contains(&day)
}

#[cfg(test)]
mod tests;
