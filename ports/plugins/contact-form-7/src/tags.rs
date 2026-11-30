// SPDX-License-Identifier: AGPL-3.0-or-later

//! The form-tag handlers of `modules/`: what each form-tag the port takes
//! prints in a form that was not posted.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use crate::escape::esc_textarea;
use crate::form_tag::{FormTag, Pattern};
use crate::text::{Att, format_atts, trim, truthy};

/// What a form's form-tags share while it renders: the shortcode's
/// attributes, the ids taken and the responses printed.
#[derive(Debug, Default)]
pub(crate) struct Render {
    /// The shortcode's attributes, for `default:shortcode_attr`.
    atts: BTreeMap<String, String>,
    /// `get_id_option()`'s ids already used.
    used_ids: Vec<String>,
    /// `responses_count`.
    pub(crate) responses: u32,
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

/// The `aria-required` and `aria-invalid` attributes of a control.
fn aria(tag: &FormTag) -> [(&'static str, Att); 2] {
    let required = Att::of(tag.is_required().then(|| "true".into()));
    [
        ("aria-required", required),
        ("aria-invalid", Att::text("false")),
    ]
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
            "turnstile" => Ok(String::new()),
            other => Err(format!("the [{other}] form-tag is not ported")),
        }
    }

    /// `wpcf7_text_form_tag_handler()`.
    fn text(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let mut class = controls_class(&tag.kind, "wpcf7-text");
        if ["email", "url", "tel"].contains(&tag.basetype.as_str()) {
            class.push_str(" wpcf7-validates-as-");
            class.push_str(&tag.basetype);
        }
        let (max, min) = tag.lengths(Some("400"));
        let (placeholder, value) = placeholder(tag, first_value(tag));
        let value = self.default_value(tag, value)?;
        let [required, invalid] = aria(tag);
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
            required,
            invalid,
            ("placeholder", placeholder),
            ("value", Att::Text(value)),
            ("type", Att::text(&tag.basetype)),
            ("name", Att::text(&tag.name)),
        ];
        Ok(wrap(tag, &format!("<input {} />", format_atts(&atts))))
    }

    /// `wpcf7_textarea_form_tag_handler()`.
    fn textarea(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let class = controls_class(&tag.kind, "");
        let (max, min) = tag.lengths(Some("2000"));
        let value = if truthy(&tag.content) {
            tag.content.clone()
        } else {
            first_value(tag)
        };
        let (placeholder, value) = placeholder(tag, value);
        let value = self.default_value(tag, value)?;
        let [required, invalid] = aria(tag);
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
            required,
            invalid,
            ("placeholder", placeholder),
            ("name", Att::text(&tag.name)),
        ];
        let inner = format!(
            "<textarea {}>{}</textarea>",
            format_atts(&atts),
            esc_textarea(&value)
        );
        Ok(wrap(tag, &inner))
    }

    /// `wpcf7_select_form_tag_handler()`.
    fn select(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let class = controls_class(&tag.kind, "");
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
                ("selected", Att::flag(chosen.contains(value))),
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
        let [required, invalid] = aria(tag);
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required,
            invalid,
            ("size", Att::of(size)),
            ("multiple", Att::flag(multiple)),
            ("name", Att::Text(name)),
        ];
        Ok(wrap(
            tag,
            &format!("<select {}>{options}</select>", format_atts(&atts)),
        ))
    }

    /// `wpcf7_checkbox_form_tag_handler()`, for checkboxes and radio buttons.
    fn checkbox(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let mut class = controls_class(&tag.kind, "");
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
                ("checked", Att::flag(chosen.contains(value))),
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
                    let free_atts = [
                        ("type", Att::text("text")),
                        ("name", Att::Text(format!("_wpcf7_free_text_{}", tag.name))),
                        ("class", Att::text("wpcf7-free-text")),
                        ("tabindex", Att::of(tabindex.map(|n| n.to_string()))),
                        ("aria-label", Att::Text(aria_label)),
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
        Ok(wrap(
            tag,
            &format!("<span {}>{items}</span>", format_atts(&atts)),
        ))
    }

    /// `wpcf7_acceptance_form_tag_handler()`.
    fn acceptance(&mut self, tag: &FormTag) -> Markup {
        if tag.name.is_empty() {
            return Ok(String::new());
        }
        let mut class = controls_class(&tag.kind, "");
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
            ("aria-invalid", Att::text("false")),
        ];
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
        Ok(wrap(
            tag,
            &format!("<span {}>{item}</span>", format_atts(&atts)),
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
        let [required, invalid] = aria(tag);
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("min", Att::of(min)),
            ("max", Att::of(max)),
            ("step", Att::of(tag.get_option("step", Pattern::Num))),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required,
            invalid,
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
        let [required, invalid] = aria(tag);
        let atts = [
            ("class", Att::of(tag.get_class_option(&class))),
            ("id", self.id(tag)),
            ("tabindex", tabindex(tag)),
            ("min", Att::of(min)),
            ("max", Att::of(max)),
            ("step", Att::of(tag.get_option("step", Pattern::Int))),
            ("readonly", Att::flag(tag.has_option("readonly"))),
            ("autocomplete", Att::of(tag.get_autocomplete_option())),
            required,
            invalid,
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

    /// `form_response_output()` of a form not posted.
    pub(crate) fn response(&mut self) -> String {
        self.responses += 1;
        let atts = [
            ("class", Att::text("wpcf7-response-output")),
            ("aria-hidden", Att::text("true")),
        ];
        format!("<div {}></div>", format_atts(&atts))
    }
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
fn php_int(text: &str) -> i64 {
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
