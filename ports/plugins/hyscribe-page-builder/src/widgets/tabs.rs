// SPDX-License-Identifier: AGPL-3.0-or-later

//! The tabs, accordion and toggle widgets.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::attributes::html_tag;
use crate::elements::Settings;
use crate::icons;
use crate::json;
use crate::php::{Key, Value};
use crate::{Refused, Wp};

/// `substr( $this->get_id_int(), 0, 3 )`: the id read as hexadecimal,
/// other characters skipped, as `hexdec()` reads it.
fn id_int(id: &str) -> Result<String, Refused> {
    let mut number: u64 = 0;
    for digit in id.chars().filter_map(|c| c.to_digit(16)) {
        number = number
            .checked_mul(16)
            .and_then(|n| n.checked_add(u64::from(digit)))
            .filter(|n| i64::try_from(*n).is_ok())
            .ok_or_else(|| Refused::new("an element id past PHP's integers"))?;
    }
    Ok(number.to_string().chars().take(3).collect())
}

/// The repeater's items, as `foreach` reads them.
fn items<'a>(settings: &'a Settings<'_>) -> Result<&'a [(Key, Value)], Refused> {
    let tabs = settings.get("tabs");
    if !matches!(tabs, Value::Arr(_)) {
        return Err(Refused::new("tabs that are not a list"));
    }
    Ok(tabs.entries())
}

/// An item's number: its index plus one.
fn count(key: &Key) -> Result<i64, Refused> {
    match key {
        Key::Int(n) => n
            .checked_add(1)
            .ok_or_else(|| Refused::new("a tab index past PHP's integers")),
        Key::Str(_) => Err(Refused::new("a tab with a name for an index")),
    }
}

pub(crate) fn tabs(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let id = id_int(settings.id)?;
    let tabs = items(settings)?;
    let mut titles = String::new();
    let mut contents = String::new();
    for (key, item) in tabs {
        let n = count(key)?;
        let first = n == 1;
        let title = item.get("tab_title").to_php_string();
        let (selected, tabindex) = if first {
            ("true", "0")
        } else {
            ("false", "-1")
        };
        let tab = |id_attribute: &str, kind: &str| {
            format!(
                "<div {id_attribute}class=\"elementor-tab-title elementor-tab-{kind}-title\" aria-selected=\"{selected}\" data-tab=\"{n}\" role=\"tab\" tabindex=\"{tabindex}\" aria-controls=\"elementor-tab-content-{id}{n}\" aria-expanded=\"false\">{title}</div>"
            )
        };
        let title_id = format!("id=\"elementor-tab-title-{id}{n}\" ");
        titles.push_str(&format!(
            "\t\t\t\t\t{}\n\t\t\t\t",
            tab(&title_id, "desktop")
        ));
        contents.push_str(&format!(
            "\t\t\t\t\t{}\n\t\t\t\t\t<div id=\"elementor-tab-content-{id}{n}\" class=\"elementor-tab-content elementor-clearfix\" data-tab=\"{n}\" role=\"tabpanel\" aria-labelledby=\"elementor-tab-title-{id}{n}\" tabindex=\"0\" hidden=\"{}\">{}</div>\n\t\t\t\t",
            tab("", "mobile"),
            if first { "false" } else { "hidden" },
            wp.parse_text_editor(&item.get("tab_content").to_php_string())
        ));
    }
    Ok(format!(
        "\t\t<div class=\"elementor-tabs\">\n\t\t\t<div class=\"elementor-tabs-wrapper\" role=\"tablist\" >\n\t\t\t\t{titles}\t\t\t</div>\n\t\t\t<div class=\"elementor-tabs-content-wrapper\" role=\"tablist\" aria-orientation=\"vertical\">\n\t\t\t\t{contents}\t\t\t</div>\n\t\t</div>\n\t\t"
    ))
}

/// `wp_json_encode()` of the FAQ page schema of the items.
fn faq(tabs: &[(Key, Value)], wp: &dyn Wp) -> String {
    let mut questions = Vec::new();
    for (n, (_, item)) in tabs.iter().enumerate() {
        let mut answer = Value::Arr(Vec::new());
        answer.set("@type", Value::from("Answer"));
        let text = wp.parse_text_editor(&item.get("tab_content").to_php_string());
        answer.set("text", Value::Str(text));
        let mut question = Value::Arr(Vec::new());
        question.set("@type", Value::from("Question"));
        let name = wp.strip_all_tags(&item.get("tab_title").to_php_string());
        question.set("name", Value::Str(name));
        question.set("acceptedAnswer", answer);
        questions.push((Key::Int(n as i64), question));
    }
    let mut schema = Value::Arr(Vec::new());
    schema.set("@context", Value::from("https://schema.org"));
    schema.set("@type", Value::from("FAQPage"));
    schema.set("mainEntity", Value::Arr(questions));
    // Strings and arrays of them always encode.
    json::encode(&schema).unwrap_or_default()
}

/// The accordion (`kind` `accordion`) or toggle (`toggle`): the same
/// markup with their own class names and white space.
pub(crate) fn accordion(
    settings: &Settings<'_>,
    wp: &dyn Wp,
    kind: &str,
) -> Result<String, Refused> {
    let id = id_int(settings.id)?;
    let old = settings.get("icon");
    if !old.is_empty() && !settings.get("__fa4_migrated").has("selected_icon") {
        return Err(Refused::new("a Font Awesome 4 icon"));
    }
    let has_icon = !old.is_empty() || !settings.get("selected_icon").get("value").is_empty();
    let toggle = kind == "toggle";
    let indent = if toggle { "" } else { "\t" };
    let tag = html_tag(settings.get("title_html_tag"));
    let tabs = items(settings)?;
    let mut out = format!("\t\t<div class=\"elementor-{kind}\">\n\t\t\t");
    for (key, item) in tabs {
        let n = count(key)?;
        out.push_str(&format!(
            "\t\t\t\t<div class=\"elementor-{kind}-item\">\n\t\t\t\t\t<{tag} id=\"elementor-tab-title-{id}{n}\" class=\"elementor-tab-title\" data-tab=\"{n}\" role=\"button\" aria-controls=\"elementor-tab-content-{id}{n}\" aria-expanded=\"false\">\n\t\t\t\t\t\t"
        ));
        if has_icon {
            let opened = if toggle {
                &[("class", "elementor-toggle-icon-opened")][..]
            } else {
                &[]
            };
            out.push_str(&format!(
                "\t\t\t\t\t\t{indent}<span class=\"elementor-{kind}-icon elementor-{kind}-icon-{}\" aria-hidden=\"true\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t\t\t<span class=\"elementor-{kind}-icon-closed\">{}</span>\n\t\t\t\t\t\t\t\t<span class=\"elementor-{kind}-icon-opened\">{}</span>\n\t\t\t\t\t\t\t\t\t\t\t\t\t{indent}</span>\n\t\t\t\t\t\t",
                wp.esc_attr(&settings.get("icon_align").to_php_string()),
                icons::render(settings.get("selected_icon"), &[], wp)?,
                icons::render(settings.get("selected_active_icon"), opened, wp)?
            ));
        }
        let gap = if toggle { "\n" } else { "" };
        out.push_str(&format!(
            "\t\t\t\t\t\t<a class=\"elementor-{kind}-title\" tabindex=\"0\">{}</a>\n\t\t\t\t\t</{tag}>\n{gap}\t\t\t\t\t<div id=\"elementor-tab-content-{id}{n}\" class=\"elementor-tab-content elementor-clearfix\" data-tab=\"{n}\" role=\"region\" aria-labelledby=\"elementor-tab-title-{id}{n}\">{}</div>\n\t\t\t\t</div>\n\t\t\t",
            item.get("tab_title").to_php_string(),
            wp.parse_text_editor(&item.get("tab_content").to_php_string())
        ));
    }
    out.push_str("\t\t\t");
    if settings.get("faq_schema").identical(&"yes".into()) {
        out.push_str(&format!(
            "\t\t\t\t<script type=\"application/ld+json\">{}</script>\n\t\t\t",
            faq(tabs, wp)
        ));
    }
    out.push_str("\t\t</div>\n\t\t");
    Ok(out)
}

#[cfg(test)]
mod tests;
