// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `[honeypot]` form-tag (`honeypot4cf7_form_tag_handler_legacy()` of
//! `legacy-honeypot/includes/honeypot4cf7.php`): a text field hidden from
//! people, its label for screen readers, the time check's hidden fields,
//! and its container's style inline or in a stylesheet of its own; and
//! the parts of `WPCF7_FormTag` it reads, its options as `get_option()`
//! and `get_class_option()` match them.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, hooks, random};

use crate::config::{self, now};
use crate::php::{Val, sanitize_html_class};
use crate::{Honeypot, why};

/// The type the form-tag registers.
pub const TYPE: &str = "honeypot";

/// `honeypot4cf7_get_default_container_css()`.
pub const CONTAINER_CSS: &str = "position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0;";

/// `wpcf7_form_controls_class( 'text' )`.
const CONTROLS_CLASS: &str = "wpcf7-form-control wpcf7-text";

/// A form-tag as Contact Forms hands it over: its type, name, options and
/// values.
#[derive(Debug, Default)]
pub struct Tag {
    /// Its type, `honeypot` for this one.
    pub kind: String,
    /// Its name.
    pub name: String,
    /// Its options, each `name:value` or a word.
    pub options: Vec<String>,
    /// Its values.
    pub values: Vec<String>,
}

/// What an option's value may hold: `get_option()`'s `id` preset, or any
/// text.
#[derive(Clone, Copy)]
pub enum Pattern {
    /// `[-0-9a-zA-Z_]+`.
    Id,
    /// `.+`.
    Any,
}

impl Tag {
    /// The form-tag of a JSON object with `type`, `name`, `options` and
    /// `values`.
    pub fn of(json: &Val) -> Tag {
        let texts = |key: &str| {
            json.at(key)
                .entries()
                .iter()
                .map(|(_, v)| v.text())
                .collect()
        };
        Tag {
            kind: json.at("type").text(),
            name: json.at("name").text(),
            options: texts("options"),
            values: texts("values"),
        }
    }

    /// `get_option( $name, $pattern )`: the value of each option that
    /// matches `/^name:pattern$/i`, in order; empty where PHP answers
    /// false.
    pub fn option(&self, name: &str, pattern: Pattern) -> Vec<String> {
        let matches = |value: &str| match pattern {
            Pattern::Id => value
                .bytes()
                .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'_'),
            Pattern::Any => !value.contains('\n'),
        };
        let found = self.options.iter().filter_map(|option| {
            let (head, rest) = option.split_at_checked(name.len())?;
            let value = rest.strip_prefix(':')?;
            (head.eq_ignore_ascii_case(name) && !value.is_empty() && matches(value))
                .then(|| value.into())
        });
        found.collect()
    }

    /// `get_option( $name )` as PHP's array, or false for none.
    fn option_val(&self, name: &str) -> Val {
        let found = self.option(name, Pattern::Any);
        match found.is_empty() {
            true => Val::Bool(false),
            false => {
                let entries = found.iter().enumerate().map(|(n, value)| {
                    let key = crate::php::Key::Int(i64::try_from(n).unwrap_or(i64::MAX));
                    (key, Val::str(value))
                });
                Val::Arr(entries.collect())
            }
        }
    }

    /// `get_class_option( $default )`: the default classes and those of
    /// each `class:` option, sanitized, once each.
    pub fn class_option(&self, default: &str) -> String {
        let given = self.option("class", Pattern::Any);
        let mut classes: Vec<String> = Vec::new();
        for class in default.split(' ').map(String::from).chain(given) {
            let class = sanitize_html_class(&class);
            if !class.is_empty() && !classes.contains(&class) {
                classes.push(class);
            }
        }
        classes.join(" ")
    }
}

/// `$value[0]`: an array's first entry by key 0, a string's first byte.
fn first(value: &Val) -> Val {
    match value {
        Val::Arr(_) => value.at("0").clone(),
        Val::Str(text) => Val::str(text.get(..1).unwrap_or_default()),
        _ => Val::Null,
    }
}

/// `$value[0] === $text`.
fn first_is(value: &Val, text: &str) -> bool {
    first(value) == Val::str(text)
}

/// `honeypot4cf7_timecheck_is_enabled()`.
pub fn timecheck_enabled(value: &Val) -> bool {
    match value {
        value if !value.truthy() => false,
        Val::Arr(_) => {
            let first = value.at("0");
            *first != Val::Null && *first != Val::str("false") && first.filter_bool()
        }
        Val::Str(text) if text.eq_ignore_ascii_case("false") => false,
        value => value.filter_bool(),
    }
}

/// `honeypot4cf7_is_timecheck_live_enabled( $tag )`: the form-tag's
/// `timecheck_enabled`, else the configuration's.
pub fn timecheck_live(tag: &Tag, config: &Val) -> bool {
    match tag.option_val("timecheck_enabled") {
        own @ Val::Arr(_) => timecheck_enabled(&own),
        _ => match config.get("timecheck_enabled") {
            Some(set) if *set != Val::Null => timecheck_enabled(set),
            _ => false,
        },
    }
}

/// `uniqid( 'wpcf7-' )`: the seconds and microseconds now in hex.
fn uniqid() -> String {
    let (seconds, micros) = random::microtime();
    format!("wpcf7-{seconds:08x}{micros:05x}")
}

/// The form-tag's option where it has one, else the configuration's.
fn own_or(tag: &Tag, name: &str, config: &Val, key: &str) -> Val {
    match tag.option_val(name) {
        own @ Val::Arr(_) => own,
        _ => config.at(key).clone(),
    }
}

/// `honeypot4cf7_form_tag_handler()`: nothing while the app is off or for
/// a form-tag with no name, else the field after the
/// `wpcf7_honeypot_accessibility_message`,
/// `wpcf7_honeypot_container_css` and `wpcf7_honeypot_html_output`
/// filters. `tip` is the field's validation error.
pub fn html(tag: &Tag, tip: &str) -> Result<String, String> {
    let settings = config::option(config::SETTINGS)?;
    if !config::enabled(&settings) || tag.name.is_empty() {
        return Ok(String::new());
    }
    let config = config::config(&settings)?;
    let class = tag.class_option(CONTROLS_CLASS);
    let own = Val::str(tag.values.first().map(String::as_str).unwrap_or_default());
    let placeholder = match own.truthy() {
        true => own,
        false => config.at("placeholder").clone(),
    };
    let message = match config.at("accessibility_message") {
        set if set.truthy() => set.text(),
        _ => translate("Please leave this field empty."),
    };
    let message = Val::of(&hooks::filter::<Honeypot>(
        "wpcf7_honeypot_accessibility_message",
        Value::Text(message),
        &[],
    ))
    .text();
    let id = tag.option("id", Pattern::Id).into_iter().next();
    let wrapper = tag.option_val("wrapper-id");
    let autocomplete = own_or(tag, "validautocomplete", &config, "w3c_valid_autocomplete");
    let inline = own_or(tag, "move-inline-css", &config, "move_inline_css");
    let nomessage = own_or(tag, "nomessage", &config, "nomessage");
    let timecheck = own_or(tag, "timecheck_enabled", &config, "timecheck_enabled");
    let value = match tag.option_val("timecheck_value") {
        own @ Val::Arr(_) => own.at("0").clone(),
        _ => config.at("timecheck_value").clone(),
    };
    let css = Val::of(&hooks::filter::<Honeypot>(
        "wpcf7_honeypot_container_css",
        Value::Text(CONTAINER_CSS.into()),
        &[],
    ))
    .text();
    let unique = uniqid();
    let wrapper_id = match wrapper.first() {
        Some(first) => first.text(),
        None => format!("{unique}-wrapper"),
    };
    let input_id = match &id {
        Some(id) if Val::str(id).truthy() => id.clone(),
        _ => format!("{unique}-field"),
    };
    // PHP prints the placeholder as it is; the port escapes it.
    let input_placeholder = match placeholder.truthy() {
        true => format!(" placeholder=\"{}\" ", esc_attr(&placeholder.text())),
        false => String::new(),
    };
    let autocomplete_value = if first_is(&autocomplete, "true") {
        "off"
    } else {
        "new-password"
    };
    let el_css = match inline.truthy() && first_is(&inline, "true") {
        true => {
            let handle = format!("{unique}-inline");
            let style = Asset {
                kind: AssetKind::Style,
                handle: handle.clone(),
                src: String::new(),
                deps: Vec::new(),
                version: None,
                placement: "all".into(),
            };
            assets::register(&style).map_err(why)?;
            assets::enqueue(AssetKind::Style, &handle).map_err(why)?;
            let code = format!("#{wrapper_id} {{{css}}}");
            assets::add_inline(AssetKind::Style, &handle, &code, false).map_err(why)?;
            String::new()
        }
        false => format!("style=\"{css}\""),
    };
    let name = esc_attr(&tag.name);
    let mut html = format!(
        "<span id=\"{}\" class=\"wpcf7-form-control-wrap cf7apps-honeypot-wrap {name}-wrap\" {el_css}>",
        esc_attr(&wrapper_id)
    );
    if timecheck_live(tag, &config) {
        html.push_str(&format!(
            "<input type=\"hidden\" name=\"{name}-time-start\" value=\"{}\"><input type=\"hidden\" name=\"{name}-time-check\" value=\"{}\">",
            now()?,
            esc_attr(&value.text())
        ));
    }
    if !nomessage.truthy() || first_is(&nomessage, "false") {
        html.push_str(&format!(
            "<label for=\"{}\" class=\"hp-message\">{}</label>",
            esc_attr(&input_id),
            esc_html(&message)
        ));
    }
    html.push_str(&format!(
        "<input id=\"{}\" {input_placeholder} class=\"{}\" type=\"text\" name=\"{name}\" value=\"\" autocomplete=\"{autocomplete_value}\" tabindex=\"1000\" data-cf7apps-tabindex=\"1000\" />{tip}</span>",
        esc_attr(&input_id),
        esc_attr(&class),
    ));
    let id = id.as_deref().map_or(Val::Bool(false), Val::str);
    let atts = Val::map(Vec::from([
        ("class", Val::str(&class)),
        ("id", id),
        ("wrapper_id", wrapper),
        ("placeholder", placeholder),
        ("message", Val::str(&message)),
        ("name", Val::str(&tag.name)),
        ("type", Val::str(&tag.kind)),
        ("validautocomplete", autocomplete),
        ("move_inline_css", inline),
        ("nomessage", nomessage),
        ("timecheck_enabled", timecheck),
        ("timecheck_value", value),
        ("validation_error", Val::str(tip)),
        ("css", Val::str(&css)),
    ]));
    let args = [atts.value()];
    let filtered =
        hooks::filter::<Honeypot>("wpcf7_honeypot_html_output", Value::Text(html), &args);
    Ok(Val::of(&filtered).text())
}

#[cfg(test)]
mod tests;
