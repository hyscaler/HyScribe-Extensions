// SPDX-License-Identifier: AGPL-3.0-or-later

//! The markup of a form's fields as `Frontend::render_field()` prints
//! them: the container, label or fieldset, the field itself, its
//! description. The classic render engine, and the modern one's changes of
//! `Frontend\Modern`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use crate::json::Json;
use crate::php::{self, Pairs, html_attributes, sanitize_html_class};

/// What a field renders against.
pub(crate) struct Ctx {
    /// `$form_data['id']`.
    pub(crate) form: String,
    /// The modern render engine.
    pub(crate) modern: bool,
}

/// A field's settings, read as PHP reads the array.
struct Field<'a>(&'a Json);

impl Field<'_> {
    fn s(&self, key: &str) -> String {
        self.0.get(key).map(Json::string).unwrap_or_default()
    }

    fn t(&self, key: &str) -> bool {
        self.0.get(key).is_some_and(Json::truthy)
    }

    fn isset(&self, key: &str) -> bool {
        self.0.get(key).is_some_and(|value| *value != Json::Null)
    }
}

/// `esc_html__( $text )`.
fn esc_html_tr(text: &str) -> String {
    esc_html(&translate(text))
}

fn class_list(items: &[&str]) -> Vec<String> {
    items.iter().map(|item| String::from(*item)).collect()
}

fn pair(name: &str, value: &str) -> (String, String) {
    (name.into(), value.into())
}

/// A text with none of the characters `wp_kses_post()`, shortcodes and
/// smart tags would change.
pub(crate) fn plain(text: &str) -> bool {
    !text.contains(['<', '>', '&', '{', '[', '\\'])
}

/// An input as its `properties` hold it.
struct Input {
    id: String,
    class: Vec<String>,
    data: Pairs,
    attr: Pairs,
    required: &'static str,
}

impl Input {
    fn attributes(&self) -> String {
        html_attributes(&self.id, &self.class, &self.data, &self.attr)
    }
}

fn required_attr(field: &Field) -> &'static str {
    if field.t("required") { "required" } else { "" }
}

/// The base class list of an input: size and required.
fn input_classes(field: &Field) -> Vec<String> {
    let mut class = Vec::new();
    if field.t("size") {
        class.push(format!(
            "wpforms-field-{}",
            sanitize_html_class(&field.s("size"))
        ));
    }
    if field.t("required") {
        class.push("wpforms-field-required".into());
    }
    class
}

struct Env<'a> {
    ctx: &'a Ctx,
    field: Field<'a>,
    /// The field's id as the markup writes it, `wpforms_validate_field_id()`.
    id: u64,
}

impl Env<'_> {
    fn input_id(&self, suffix: &str) -> String {
        format!("wpforms-{}-field_{}{suffix}", self.ctx.form, self.id)
    }

    /// The modern engine's `aria-errormessage` and `aria-describedby`.
    fn aria(&self, input_id: &str, attr: &mut Pairs) {
        if !self.ctx.modern {
            return;
        }
        attr.push(pair("aria-errormessage", &format!("{input_id}-error")));
        if self.field.t("description") {
            let raw = self.field.s("id");
            let described = format!("wpforms-{}-field_{raw}-description", self.ctx.form);
            attr.push(pair("aria-describedby", &described));
        }
    }

    /// The primary input of the field types that have one.
    fn primary(&self, value: &str, placeholder: &str) -> Input {
        let id = self.input_id("");
        let mut attr = alloc::vec![pair("name", &format!("wpforms[fields][{}]", self.id))];
        attr.push(pair("value", value));
        attr.push(pair("placeholder", placeholder));
        Input {
            id,
            class: input_classes(&self.field),
            data: Pairs::new(),
            attr,
            required: required_attr(&self.field),
        }
    }

    /// `wpforms_process_smart_tags()` of a value with none in it.
    fn default_value(&self, key: &str) -> Option<String> {
        let value = self.field.s(key);
        (!value.contains('{')).then_some(value)
    }

    /// `field_display_sublabel()` after an input.
    fn sublabel(&self, input_id: &str, text: &str) -> String {
        let mut classes = class_list(&["wpforms-field-sublabel", "after"]);
        if self.field.t("sublabel_hide") {
            classes.push("wpforms-sublabel-hide".into());
        }
        format!(
            "<label for=\"{}\" class=\"{}\">{}</label>",
            esc_attr(input_id),
            php::sanitize_classes(&classes),
            esc_html_tr(text)
        )
    }
}

/// `TextLengthLimit::add_length_limit_attributes()`.
fn limit_attributes(env: &Env, input: &mut Input) {
    let absint = |key: &str| {
        if env.field.t(key) {
            php::absint(&env.field.s(key))
        } else {
            0
        }
    };
    let (mut min, max) = if env.field.t("limit_enabled") {
        let (min, max) = (absint("limit_min"), absint("limit_count"));
        (if max > 0 { min.min(max) } else { min }, max)
    } else {
        (0, 0)
    };
    if env.field.t("read_only") || env.field.t("calculation_is_enabled") {
        min = 0;
    }
    if min == 0 && max == 0 {
        return;
    }
    let words =
        env.field.t("limit_mode") && php::sanitize_key(&env.field.s("limit_mode")) != "characters";
    let mode = if words { "words" } else { "characters" };
    input.data.push(pair("form-id", &env.ctx.form));
    input.data.push(pair("field-id", &env.field.s("id")));
    input.class.push(if max > 0 {
        format!("wpforms-limit-{mode}-enabled")
    } else {
        format!("wpforms-limit-min-{mode}-enabled")
    });
    if max > 0 {
        input.data.push(pair("text-limit", &max.to_string()));
    }
    if max > 0 && !words {
        input.attr.push(pair("maxlength", &max.to_string()));
    }
    if min > 0 {
        input
            .data
            .push(pair("rule-text-limit-min", &min.to_string()));
    }
}

/// `WPForms_Field_Text::field_properties()`: the input mask.
fn input_mask(env: &Env, input: &mut Input) {
    let mask = env.field.s("input_mask");
    if !env.field.t("input_mask") {
        return;
    }
    input.class.push("wpforms-masked-input".into());
    input.data.push(pair("rule-inputmask-incomplete", "1"));
    let (name, value) = if mask.contains("alias:") {
        ("inputmask-alias", mask.replace("alias:", ""))
    } else if mask.contains("regex:") {
        ("inputmask-regex", mask.replace("regex:", ""))
    } else if mask.contains("date:") {
        let format = mask.replace("date:", "");
        input.data.push(pair("inputmask-alias", "datetime"));
        input.data.push(pair("inputmask-inputformat", &format));
        let mode = if format.contains(['t', 'T']) {
            "text"
        } else {
            "numeric"
        };
        input.data.push(pair("inputmask-inputmode", mode));
        return;
    } else {
        ("inputmask-mask", mask)
    };
    input.data.push(pair(name, &value));
}

fn text(env: &Env) -> Option<(String, Option<String>)> {
    let value = env.default_value("default_value")?;
    let mut input = env.primary(&value, &env.field.s("placeholder"));
    env.aria(&input.id.clone(), &mut input.attr);
    input_mask(env, &mut input);
    limit_attributes(env, &mut input);
    let markup = format!(
        "<input type=\"text\" {} {}>",
        input.attributes(),
        input.required
    );
    Some((markup, Some(input.id)))
}

fn textarea(env: &Env) -> Option<(String, Option<String>)> {
    let value = env.default_value("default_value")?;
    let mut input = env.primary("", &env.field.s("placeholder"));
    input.attr.retain(|(name, _)| name != "value");
    env.aria(&input.id.clone(), &mut input.attr);
    let decoded = php::entity_decode(&value)?;
    let shown = php::encode_shortcode_delimiters(&php::esc_textarea(&decoded));
    limit_attributes(env, &mut input);
    let markup = format!(
        "<textarea {} {}>{}</textarea>",
        input.attributes(),
        input.required,
        shown
    );
    Some((markup, Some(input.id)))
}

/// The row of an input with sublabels: the blocks of its inputs.
fn row(env: &Env, blocks: &str) -> String {
    format!(
        "<div class=\"wpforms-field-row wpforms-field-{}\">{blocks}</div>",
        sanitize_html_class(&env.field.s("size"))
    )
}

fn block(classes: &[&str], inner: &str) -> String {
    format!(
        "<div {}>{inner}</div>",
        html_attributes("", &class_list(classes), &Pairs::new(), &Pairs::new())
    )
}

fn email(env: &Env) -> Option<(String, Option<String>)> {
    if env.field.t("filter_type") {
        return None;
    }
    let value = env.default_value("default_value")?;
    let mut primary = env.primary(&value, &env.field.s("placeholder"));
    primary.attr.push(pair("spellcheck", "false"));
    let disable = env.field.t("disable_suggestions");
    let id = primary.id.clone();
    if !env.field.t("confirmation") {
        env.aria(&id, &mut primary.attr);
        if disable {
            primary.data.push(pair("disable-suggestions", "1"));
        }
        let markup = format!(
            "<input type=\"email\" {} {}>",
            primary.attributes(),
            esc_attr(primary.required)
        );
        return Some((markup, Some(id)));
    }
    let size_class = format!(
        "wpforms-field-{}",
        sanitize_html_class(&env.field.s("size"))
    );
    primary.class.retain(|class| *class != size_class);
    primary.class.push("wpforms-field-email-primary".into());
    primary.attr = alloc::vec![
        pair("name", &format!("wpforms[fields][{}][primary]", env.id)),
        pair("value", &value),
        pair("placeholder", &env.field.s("placeholder")),
        pair("spellcheck", "false"),
    ];
    env.aria(&id, &mut primary.attr);
    let secondary_id = env.input_id("-secondary");
    let mut secondary = Input {
        id: secondary_id.clone(),
        class: class_list(&["wpforms-field-email-secondary"]),
        data: alloc::vec![pair("rule-confirm", &format!("#{id}"))],
        attr: alloc::vec![
            pair("name", &format!("wpforms[fields][{}][secondary]", env.id)),
            pair("value", ""),
            pair("placeholder", &env.field.s("confirmation_placeholder")),
            pair("spellcheck", "false"),
        ],
        required: required_attr(&env.field),
    };
    if env.field.t("required") {
        secondary.class.push("wpforms-field-required".into());
    }
    env.aria(&secondary_id, &mut secondary.attr);
    if disable {
        primary.data.push(pair("disable-suggestions", "1"));
        secondary.data.push(pair("disable-suggestions", "1"));
    }
    let one = |input: &Input, blocks: &[&str], label: &str| {
        let sub = env.sublabel(&input.id, label);
        let tag = format!(
            "<input type=\"email\" {} {}>",
            input.attributes(),
            esc_attr(input.required)
        );
        block(blocks, &format!("{tag}{sub}"))
    };
    let blocks = format!(
        "{}{}",
        one(
            &primary,
            &[
                "wpforms-field-row-block",
                "wpforms-one-half",
                "wpforms-first"
            ],
            "Email"
        ),
        one(
            &secondary,
            &["wpforms-field-row-block", "wpforms-one-half"],
            "Confirm Email"
        ),
    );
    let label_for = env.field.t("sublabel_hide").then_some(id);
    Some((row(env, &blocks), label_for))
}

fn name(env: &Env) -> Option<(String, Option<String>)> {
    let format_name = if env.field.t("format") {
        esc_attr(&env.field.s("format"))
    } else {
        "first-last".into()
    };
    if format_name == "simple" {
        let value = env.default_value("simple_default")?;
        let mut input = env.primary(&value, &env.field.s("simple_placeholder"));
        env.aria(&input.id.clone(), &mut input.attr);
        let markup = format!(
            "<input type=\"text\" {} {}>",
            input.attributes(),
            esc_attr(input.required)
        );
        return Some((markup, Some(input.id)));
    }
    let required = required_attr(&env.field);
    let wide = if format_name == "first-last" {
        "wpforms-one-half"
    } else {
        "wpforms-two-fifths"
    };
    let part = |key: &str, suffix: &str, label: &str, blocks: &[&str], req: &'static str| {
        let default = env.default_value(&format!("{key}_default"))?;
        let id = env.input_id(suffix);
        let mut class = class_list(&[&format!("wpforms-field-name-{key}")]);
        if !req.is_empty() {
            class.push("wpforms-field-required".into());
        }
        let mut attr = alloc::vec![
            pair("name", &format!("wpforms[fields][{}][{key}]", env.id)),
            pair("value", &default),
            pair("placeholder", &env.field.s(&format!("{key}_placeholder"))),
        ];
        env.aria(&id, &mut attr);
        let input = Input {
            id: id.clone(),
            class,
            data: Pairs::new(),
            attr,
            required: req,
        };
        let tag = format!(
            "<input type=\"text\" {} {}>",
            input.attributes(),
            esc_attr(req)
        );
        let sub = env.sublabel(&id, label);
        Some(block(blocks, &format!("{tag}{sub}")))
    };
    let mut blocks = part(
        "first",
        "",
        "First",
        &["wpforms-field-row-block", "wpforms-first", wide],
        required,
    )?;
    if format_name == "first-middle-last" {
        blocks.push_str(&part(
            "middle",
            "-middle",
            "Middle",
            &["wpforms-field-row-block", "wpforms-one-fifth"],
            "",
        )?);
    }
    blocks.push_str(&part(
        "last",
        "-last",
        "Last",
        &["wpforms-field-row-block", "", wide],
        required,
    )?);
    let label_for = env.field.t("sublabel_hide").then(|| env.input_id(""));
    Some((row(env, &blocks), label_for))
}

fn number(env: &Env) -> Option<(String, Option<String>)> {
    let value = env.default_value("default_value")?;
    let mut input = env.primary(&value, &env.field.s("placeholder"));
    for key in ["min", "max"] {
        let given = env.field.s(key);
        if env.field.isset(key) && php::is_numeric(&given) {
            input
                .attr
                .push(pair(key, &php::float_string(php::to_float(&given))));
        }
    }
    input.attr.push(pair("step", "any"));
    env.aria(&input.id.clone(), &mut input.attr);
    let markup = format!(
        "<input type=\"number\" {} {}>",
        input.attributes(),
        esc_attr(input.required)
    );
    Some((markup, Some(input.id)))
}

/// The number slider, its hint left out when `wp_kses_post()` would rewrite it.
fn slider(env: &Env) -> Option<(String, Option<String>)> {
    let value = env.default_value("default_value")?;
    let mut input = env.primary(&value, &env.field.s("placeholder"));
    env.aria(&input.id.clone(), &mut input.attr);
    let display = if env.field.isset("value_display") {
        let shown = env.field.s("value_display");
        (plain(&shown.replace(['{', '}'], "")) && !shown.contains(['"', '\''])).then_some(shown)?
    } else {
        translate("Selected Value: {value}")
    };
    let hint_value = if php::empty(&value) {
        0.0
    } else {
        php::to_float(&value)
    };
    let hint = display.replace(
        "{value}",
        &format!("<b>{}</b>", php::float_string(hint_value)),
    );
    let numeric = |key: &str, default: &str| {
        let given = env.field.s(key);
        if env.field.isset(key) && php::is_numeric(&given) {
            php::float_string(php::to_float(&given))
        } else {
            default.into()
        }
    };
    let required = if input.required.is_empty() {
        ""
    } else {
        "required"
    };
    let markup = format!(
        "\n<input\n\ttype=\"range\"\n\t{}\t{}\tmin=\"{}\"\n\tmax=\"{}\"\n\tstep=\"{}\">\n\n<div class=\"wpforms-field-number-slider-hint\"\n\tdata-hint=\"{}\">\n\t{}</div>\n",
        input.attributes(),
        required,
        esc_attr(&numeric("min", "0")),
        esc_attr(&numeric("max", "10")),
        esc_attr(&numeric("step", "1")),
        esc_attr(&display),
        hint
    );
    Some((markup, Some(input.id)))
}

/// One choice of a select, radio or checkbox field.
struct Choice {
    key: i64,
    label: String,
    value: String,
    default: bool,
    depth: u64,
}

/// The field's choices, the three of a field with none saved, none when
/// the field uses a feature this port does not print.
fn choices(env: &Env) -> Option<Vec<Choice>> {
    if env.field.t("choices_images")
        || env.field.t("choices_icons")
        || env.field.t("dynamic_choices")
    {
        return None;
    }
    let Some(saved) = env.field.0.get("choices") else {
        return Some(
            ["First Choice", "Second Choice", "Third Choice"]
                .iter()
                .enumerate()
                .map(|(at, label)| Choice {
                    key: i64::try_from(at).unwrap_or(0) + 1,
                    label: esc_html_tr(label),
                    value: String::new(),
                    default: true,
                    depth: 1,
                })
                .collect(),
        );
    };
    let mut out = Vec::new();
    for (key, choice) in saved.entries() {
        let choice = Field(choice);
        let label = choice.s("label");
        if choice.t("other") || !plain(&label) {
            return None;
        }
        out.push(Choice {
            key: key.parse().ok()?,
            label,
            value: choice.s("value"),
            default: choice.isset("default"),
            depth: if choice.isset("depth") {
                php::absint(&choice.s("depth"))
            } else {
                1
            },
        });
    }
    Some(out)
}

/// `get_choices_label()`.
fn choice_label(choice: &Choice) -> String {
    let label = php::trim(&choice.label);
    if label.is_empty() {
        translate("Choice %d").replace("%d", &choice.key.to_string())
    } else {
        label.into()
    }
}

fn selected(on: bool) -> &'static str {
    if on { " selected='selected'" } else { "" }
}

fn select(env: &Env) -> Option<(String, Option<String>)> {
    let choices = choices(env)?;
    let id = env.input_id("");
    let mut class = Vec::new();
    let mut data = Pairs::new();
    let modern_style = env.field.s("style") == "modern";
    let multiple = env.field.t("multiple");
    let brackets = if multiple { "[]" } else { "" };
    let mut attr = alloc::vec![pair(
        "name",
        &format!("wpforms[fields][{}]{brackets}", env.id)
    )];
    if env.field.t("size") {
        class.push(format!(
            "wpforms-field-{}",
            sanitize_html_class(&env.field.s("size"))
        ));
    }
    if env.field.t("required") {
        class.push("wpforms-field-required".into());
        attr.push(pair("required", "required"));
    }
    if multiple {
        attr.push(pair("multiple", "multiple"));
    }
    if modern_style {
        class.push("choicesjs-select".into());
        if env.field.t("size") {
            let size = sanitize_html_class(&env.field.s("size"));
            data.push(pair(
                "size-class",
                &format!("wpforms-field-row wpforms-field-{size}"),
            ));
        }
        data.push(pair(
            "search-enabled",
            if choices.len() >= 8 { "1" } else { "" },
        ));
    }
    if choices.is_empty() {
        return Some((String::new(), Some(id)));
    }
    let has_default = choices.iter().any(|choice| choice.default);
    let mut out = format!("<select {}>", html_attributes(&id, &class, &data, &attr));
    let placeholder = env.field.s("placeholder");
    if !php::empty(&placeholder) || modern_style {
        out.push_str(&format!(
            "<option value=\"\" class=\"placeholder\" disabled {}>{}</option>",
            selected(!(has_default || multiple)),
            esc_html(&placeholder)
        ));
    }
    let show_values = env.field.isset("show_values");
    for choice in &choices {
        let label = choice_label(choice);
        let attr_value = if show_values {
            &choice.value
        } else {
            &choice.label
        };
        let value = if attr_value.is_empty() {
            &label
        } else {
            attr_value
        };
        let classes = [
            format!("choice-{}", choice.key),
            format!("depth-{}", choice.depth),
        ];
        out.push_str(&format!(
            "<option value=\"{}\" {} class=\"{}\"  >{}</option>",
            esc_attr(value),
            selected(choice.default),
            esc_attr(&php::sanitize_classes(&classes)),
            label
        ));
    }
    out.push_str("</select>");
    Some((out, Some(id)))
}

/// A radio or checkbox list.
fn list(env: &Env, checkbox: bool) -> Option<(String, Option<String>)> {
    if checkbox && env.field.t("disclaimer_format") {
        return None;
    }
    let choices = choices(env)?;
    let id = env.input_id("");
    let mut class = alloc::vec![if env.field.t("random") {
        "wpforms-randomize".to_string()
    } else {
        String::new()
    }];
    let mut data = Pairs::new();
    let limit =
        checkbox && env.field.t("choice_limit") && php::absint(&env.field.s("choice_limit")) > 0;
    if limit {
        data.push(pair("choice-limit", &env.field.s("choice_limit")));
    }
    if env.field.t("required") {
        class.push("wpforms-field-required".into());
    }
    if choices.is_empty() {
        return Some((String::new(), None));
    }
    let kind = if checkbox { "checkbox" } else { "radio" };
    let mut out = format!(
        "<ul {}>",
        html_attributes(&id, &class, &data, &Pairs::new())
    );
    for choice in &choices {
        let input_id = format!("{id}_{}", choice.key);
        let mut value = if checkbox {
            if env.field.isset("show_values") {
                choice.value.clone()
            } else {
                choice.label.clone()
            }
        } else if env.field.t("show_values") {
            choice.value.clone()
        } else {
            choice.label.clone()
        };
        if value.is_empty() {
            value = if checkbox && choices.len() == 1 {
                esc_html_tr("Checked")
            } else {
                esc_html_tr("Choice %s").replace("%s", &choice.key.to_string())
            };
        }
        let name = if checkbox {
            format!("wpforms[fields][{}][]", env.id)
        } else {
            format!("wpforms[fields][{}]", env.id)
        };
        let mut attr = alloc::vec![pair("name", &name), pair("value", &value)];
        env.aria(&input_id, &mut attr);
        let mut data = Pairs::new();
        if limit {
            data.push(pair("rule-check-limit", "true"));
        }
        let mut item = class_list(&[]);
        item.push(format!("choice-{}", choice.key));
        item.push(format!("depth-{}", choice.depth));
        if choice.default {
            item.push("wpforms-selected".into());
        }
        let required = if env.field.t("required") {
            "required"
        } else {
            ""
        };
        let checked = if choice.default {
            " checked='checked'"
        } else {
            ""
        };
        let input = html_attributes(&input_id, &[], &data, &attr);
        let label_attr = alloc::vec![pair("for", &input_id)];
        let label = html_attributes(
            "",
            &class_list(&["wpforms-field-label-inline"]),
            &Pairs::new(),
            &label_attr,
        );
        out.push_str(&format!(
            "<li {}><input type=\"{kind}\" {input} {} {checked}><label {label}>{}</label></li>",
            html_attributes("", &item, &Pairs::new(), &Pairs::new()),
            esc_attr(required),
            choice_label(choice)
        ));
    }
    out.push_str("</ul>");
    Some((out, None))
}

/// Whether the modern engine puts the field in a fieldset.
fn fieldset(kind: &str, field: &Field) -> bool {
    match kind {
        "radio" | "checkbox" => true,
        "name" => field.isset("format") && field.s("format") != "simple",
        "email" => field.t("confirmation"),
        _ => false,
    }
}

/// The field's container, label, display and description, none for a type
/// the port does not print.
pub(crate) fn render(ctx: &Ctx, field: &Json) -> Option<String> {
    let field_json = field;
    let field = Field(field);
    let kind = field.s("type");
    let env = Env {
        ctx,
        field: Field(field_json),
        id: php::absint(&field.s("id")),
    };
    let (display, label_for) = match kind.as_str() {
        "text" => text(&env)?,
        "textarea" => textarea(&env)?,
        "email" => email(&env)?,
        "name" => name(&env)?,
        "number" => number(&env)?,
        "number-slider" => slider(&env)?,
        "select" => select(&env)?,
        "radio" => list(&env, false)?,
        "checkbox" => list(&env, true)?,
        _ => return None,
    };
    let mut classes = class_list(&["wpforms-field"]);
    classes.push(format!("wpforms-field-{}", sanitize_html_class(&kind)));
    if field.t("css") {
        let css: Vec<String> = php::trim(&field.s("css"))
            .split(' ')
            .map(String::from)
            .collect();
        let css: Vec<String> = php::sanitize_classes(&css)
            .split(' ')
            .map(String::from)
            .collect();
        classes.extend(css);
    }
    match field.s("input_columns").as_str() {
        "2" => classes.push("wpforms-list-2-columns".into()),
        "3" => classes.push("wpforms-list-3-columns".into()),
        "inline" => classes.push("wpforms-list-inline".into()),
        _ => {}
    }
    let style = field.s("style");
    if kind == "select" && (style == "classic" || style == "modern") {
        classes.push(format!("wpforms-field-select-style-{style}"));
    }
    if field.t("read_only") {
        classes.push("wpforms-field-readonly".into());
    }
    let data = alloc::vec![pair("field-id", &env.id.to_string())];
    let mut out = format!(
        "<div {}>",
        html_attributes(&env.input_id("-container"), &classes, &data, &Pairs::new())
    );
    let needs_fieldset = ctx.modern && fieldset(&kind, &field);
    let required_label = if !field.t("required") {
        ""
    } else if ctx.modern {
        " <span class=\"wpforms-required-label\" aria-hidden=\"true\">*</span>"
    } else {
        " <span class=\"wpforms-required-label\">*</span>"
    };
    let mut label_class = class_list(&["wpforms-field-label"]);
    let mut label_attr = Pairs::new();
    if field.t("label_hide") {
        label_class.push("wpforms-label-hide".into());
    }
    if let Some(input) = label_for.filter(|_| !needs_fieldset) {
        label_attr.push(pair("for", &input));
    }
    if ctx.modern && field.t("label_hide") {
        label_attr.push(pair("aria-hidden", "false"));
    }
    let label = format!("{}{required_label}", esc_html(&field.s("label")),);
    let label_tag = html_attributes("", &label_class, &Pairs::new(), &label_attr);
    if needs_fieldset {
        out.push_str(&format!("<fieldset><legend {label_tag}>{label}</legend>"));
    } else if field.t("label") && !field.t("label_disable") {
        out.push_str(&format!("<label {label_tag}>{label}</label>"));
    }
    out.push_str(&display);
    let description = field.s("description");
    if field.t("description") && plain(&description) {
        let id = if ctx.modern {
            format!("wpforms-{}-field_{}-description", ctx.form, field.s("id"))
        } else {
            String::new()
        };
        let class = class_list(&["wpforms-field-description"]);
        out.push_str(&format!(
            "<div {}>{description}</div>",
            html_attributes(&id, &class, &Pairs::new(), &Pairs::new())
        ));
    }
    if needs_fieldset {
        out.push_str("</fieldset>");
    }
    out.push_str("</div>");
    Some(out)
}

#[cfg(test)]
mod tests;
