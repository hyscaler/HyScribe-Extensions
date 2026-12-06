// SPDX-License-Identifier: AGPL-3.0-or-later

//! The shortcode, menu anchor, alert, counter, progress bar, star rating,
//! rating and social icons widgets.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use super::boxes::utils_empty;
use crate::attributes::{Attributes, html_tag};
use crate::elements::Settings;
use crate::icons;
use crate::php::{Value, ceil, float_string, floor, trunc};
use crate::{Refused, Wp};

/// The most stars a rating prints; Elementor's controls offer at most 10.
const MOST_STARS: f64 = 100.0;

pub(crate) fn shortcode(settings: &Settings<'_>, wp: &dyn Wp) -> String {
    let shortcode = settings.get("shortcode");
    if shortcode.is_empty() {
        return String::new();
    }
    format!(
        "\t\t<div class=\"elementor-shortcode\">{}</div>\n\t\t",
        wp.shortcode(&shortcode.to_php_string())
    )
}

/// `sanitize_html_class()`: percent escapes taken out, then all but
/// `A-Za-z0-9_-`.
fn sanitize_html_class(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut kept = Vec::new();
    let mut at = 0;
    while let Some(&byte) = bytes.get(at) {
        let escape = byte == b'%'
            && bytes
                .get(at + 1..at + 3)
                .is_some_and(|hex| hex.iter().all(u8::is_ascii_hexdigit));
        if escape {
            at += 3;
            continue;
        }
        if byte.is_ascii_alphanumeric() || byte == b'_' || byte == b'-' {
            kept.push(char::from(byte));
        }
        at += 1;
    }
    kept.into_iter().collect()
}

pub(crate) fn menu_anchor(settings: &Settings<'_>, wp: &dyn Wp) -> String {
    let anchor = settings.get("anchor");
    if anchor.is_empty() {
        return String::new();
    }
    let mut attributes = Attributes::default();
    attributes.add("class", ["elementor-menu-anchor"]);
    attributes.add("id", [sanitize_html_class(&anchor.to_php_string())]);
    format!("\t\t<div {}></div>\n\t\t", attributes.render(wp))
}

pub(crate) fn alert(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let title = settings.get("alert_title");
    let description = settings.get("alert_description");
    if utils_empty(title) && utils_empty(description) {
        return Ok(String::new());
    }
    let mut out = String::from("\t\t<div class=\"elementor-alert\" role=\"alert\">\n\n\t\t\t");
    for (text, class) in [(title, "title"), (description, "description")] {
        if !utils_empty(text) {
            out.push_str(&format!(
                "\t\t\t<span class=\"elementor-alert-{class}\">{}</span>\n\t\t\t",
                wp.kses_post(&text.to_php_string())
            ));
        }
        out.push_str("\n\t\t\t");
    }
    if settings.get("show_dismiss").identical(&"show".into()) {
        out.push_str("\t\t\t<button type=\"button\" class=\"elementor-alert-dismiss\" aria-label=\"Dismiss this alert.\">\n\t\t\t\t");
        let icon = settings.get("dismiss_icon");
        if icon.get("value").is_empty() {
            out.push_str("\t\t\t\t\t<span aria-hidden=\"true\">&times;</span>\n\t\t\t\t");
        } else {
            out.push_str(&icons::hidden(icon, wp)?);
        }
        out.push_str("\t\t\t</button>\n\t\t\t");
    }
    out.push_str("\n\t\t</div>\n\t\t");
    Ok(out)
}

pub(crate) fn counter(settings: &Settings<'_>, wp: &dyn Wp) -> String {
    let mut number = Attributes::default();
    number.add("class", ["elementor-counter-number"]);
    for (name, setting) in [
        ("data-duration", "duration"),
        ("data-to-value", "ending_number"),
        ("data-from-value", "starting_number"),
    ] {
        number.add(name, [settings.get(setting).to_php_string()]);
    }
    if !settings.get("thousand_separator").is_empty() {
        let delimiter = settings.get("thousand_separator_char");
        let delimiter = if delimiter.is_empty() {
            String::from(",")
        } else {
            delimiter.to_php_string()
        };
        number.add("data-delimiter", [delimiter]);
    }
    let mut out = String::from("\t\t<div class=\"elementor-counter\">\n\t\t\t");
    let title = settings.get("title");
    if title.truthy() {
        let tag = html_tag(settings.get("title_tag"));
        out.push_str(&format!(
            "<{tag} class=\"elementor-counter-title\">{}</{tag}>",
            wp.kses_post(&title.to_php_string())
        ));
    }
    let text = |name: &str| wp.kses_post(&settings.get(name).to_php_string());
    out.push_str(&format!(
        "\t\t\t<div class=\"elementor-counter-number-wrapper\">\n\t\t\t\t<span class=\"elementor-counter-number-prefix\">{}</span>\n\t\t\t\t<span {}>{}</span>\n\t\t\t\t<span class=\"elementor-counter-number-suffix\">{}</span>\n\t\t\t</div>\n\t\t</div>\n\t\t",
        text("prefix"),
        number.render(wp),
        text("starting_number"),
        text("suffix")
    ));
    out
}

pub(crate) fn progress(settings: &Settings<'_>, wp: &dyn Wp) -> String {
    let title = settings.get("title");
    let size = settings.get("percent").get("size");
    if title.is_empty() && size.is_empty() {
        return String::new();
    }
    let id = format!("elementor-progress-bar-{}", settings.id);
    let mut percentage = if size.is_numeric() {
        size.clone()
    } else {
        Value::from("0")
    };
    if Value::Int(100).compare(&percentage) == Some(core::cmp::Ordering::Less) {
        percentage = Value::Int(100);
    }
    let percentage = percentage.to_php_string();
    let shown = !utils_empty(title) && settings.get("title_display").identical(&"yes".into());
    let mut wrapper = Attributes::default();
    if shown {
        wrapper.add("aria-labelledby", [id.as_str()]);
    } else if !utils_empty(title) {
        wrapper.add("aria-label", [title.to_php_string()]);
    }
    wrapper.add("class", ["elementor-progress-wrapper"]);
    wrapper.add("role", ["progressbar"]);
    wrapper.add("aria-valuemin", ["0"]);
    wrapper.add("aria-valuemax", ["100"]);
    wrapper.add("aria-valuenow", [percentage.as_str()]);
    let inner = settings.get("inner_text");
    if !inner.is_empty() {
        wrapper.add(
            "aria-valuetext",
            [format!("{percentage}% ({})", inner.to_php_string())],
        );
    }
    let kind = settings.get("progress_type");
    if !kind.is_empty() {
        wrapper.add("class", [format!("progress-{}", kind.to_php_string())]);
    }
    let mut out = String::new();
    if shown {
        let tag = html_tag(settings.get("title_tag"));
        out.push_str(&format!(
            "\t\t\t<{tag} class=\"elementor-title\" id=\"{}\">\n\t\t\t\t{}\t\t\t</{tag}>\n\t\t",
            wp.esc_attr(&id),
            wp.kses_post(&title.to_php_string())
        ));
    }
    out.push_str(&format!(
        "\n\t\t<div {}>\n\t\t\t<div class=\"elementor-progress-bar\" data-max=\"{}\">\n\t\t\t\t<span class=\"elementor-progress-text\">{}</span>\n\t\t\t\t",
        wrapper.render(wp),
        wp.esc_attr(&percentage),
        wp.kses_post(&inner.to_php_string())
    ));
    if settings.get("display_percentage").identical(&"show".into()) {
        out.push_str(&format!(
            "\t\t\t\t\t<span class=\"elementor-progress-percentage\">{percentage}%</span>\n\t\t\t\t"
        ));
    }
    out.push_str("\t\t\t</div>\n\t\t</div>\n\t\t");
    out
}

/// A rating scale as an integer the port loops over, refused past
/// [`MOST_STARS`].
fn scale(value: &Value) -> Result<f64, Refused> {
    let scale = trunc(value.to_float());
    if scale > MOST_STARS {
        return Err(Refused::new("a rating scale past 100"));
    }
    Ok(scale)
}

pub(crate) fn star_rating(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let scale = scale(settings.get("rating_scale"))?;
    let given = settings.get("rating").to_float();
    // min( $rating, $scale ): the float when not greater, else the integer.
    let rating = given.min(scale);
    let printed = if given <= scale {
        float_string(given)
    } else {
        float_string(scale)
    };
    let text = format!("Rated {printed} out of {}", float_string(scale));
    let outline = settings
        .get("unmarked_star_style")
        .identical(&"outline".into());
    let icon = match settings.get("star_style").as_str() {
        Some("star_fontawesome") if outline => "&#xE933;",
        Some("star_unicode") if outline => "&#9734;",
        Some("star_unicode") => "&#9733;",
        _ => "&#xE934;",
    };
    let floored = floor(rating);
    let mut stars = String::new();
    let mut star = 1.0;
    while star <= scale {
        let class = if star <= floored {
            String::from("full")
        } else if floored + 1.0 == star && rating != floored {
            float_string((rating - floored) * 10.0)
        } else {
            String::from("empty")
        };
        stars.push_str(&format!(
            "<i class=\"elementor-star-{class}\" aria-hidden=\"true\">{icon}</i>"
        ));
        star += 1.0;
    }
    let mut out = String::from("\t\t<div class=\"elementor-star-rating__wrapper\">\n\t\t\t");
    let title = settings.get("title");
    if !utils_empty(title) {
        out.push_str(&format!(
            "\t\t\t\t<div class=\"elementor-star-rating__title\">{}</div>\n\t\t\t",
            wp.esc_html(&title.to_php_string())
        ));
    }
    out.push_str(&format!(
        "\t\t\t<div class=\"elementor-star-rating\" itemtype=\"http://schema.org/Rating\" itemscope=\"\" itemprop=\"reviewRating\">\n\t\t\t\t{stars}\t\t\t\t<span itemprop=\"ratingValue\" class=\"elementor-screen-only\">{}</span>\n\t\t\t</div>\n\t\t</div>\n\t\t",
        wp.esc_html(&text)
    ));
    Ok(out)
}

/// `round( $value, 2 )` of a value with two decimals at most, which it
/// leaves as it is; others are refused, not rounded.
fn round_2(value: f64) -> Result<f64, Refused> {
    let decimals = format!("{value}")
        .split_once('.')
        .map_or(0, |(_, fraction)| fraction.len());
    if decimals > 2 {
        return Err(Refused::new("a rating value of more than two decimals"));
    }
    Ok(value)
}

pub(crate) fn rating(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let scale = scale(settings.get("rating_scale").get("size"))?;
    let given = settings.get("rating_value");
    let value = if given.identical(&"".into()) {
        scale
    } else {
        given.to_float()
    };
    let value = round_2(value)?;
    let icon = settings.get("rating_icon");
    let svg = icons::hidden(icon, wp)?;
    let mut markup = String::new();
    let mut index = 1.0;
    while index <= scale {
        let width = if value >= index {
            None
        } else if ceil(value) == index {
            Some(format!(
                "{}%",
                float_string((value - (index - 1.0)) * 100.0)
            ))
        } else {
            Some(String::from("0%"))
        };
        let mut marked = Attributes::default();
        marked.add("class", ["e-icon-wrapper e-icon-marked"]);
        if let Some(width) = width {
            marked.add("style", [format!("--e-rating-icon-marked-width: {width};")]);
        }
        markup.push_str(&format!(
            "\t\t\t<div class=\"e-icon\">\n\t\t\t\t<div {}>\n\t\t\t\t\t{svg}\t\t\t\t</div>\n\t\t\t\t<div class=\"e-icon-wrapper e-icon-unmarked\">\n\t\t\t\t\t{svg}\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t",
            marked.render(wp)
        ));
        index += 1.0;
    }
    let (value, scale) = (float_string(value), float_string(scale));
    let mut wrapper = Attributes::default();
    wrapper.add("class", ["e-rating-wrapper"]);
    wrapper.add("itemprop", ["ratingValue"]);
    wrapper.add("content", [value.as_str()]);
    wrapper.add("role", ["img"]);
    wrapper.add("aria-label", [format!("Rated {value} out of {scale}")]);
    Ok(format!(
        "\t\t<div class=\"e-rating\" itemtype=\"https://schema.org/Rating\" itemscope=\"\" itemprop=\"reviewRating\">\n\t\t\t<meta itemprop=\"worstRating\" content=\"0\">\n\t\t\t<meta itemprop=\"bestRating\" content=\"{scale}\">\n\t\t\t<div {}>\n\t\t\t\t{markup}\t\t\t</div>\n\t\t</div>\n\t\t",
        wrapper.render(wp)
    ))
}

/// `ucwords()`: the first letter of each word upper cased, in ASCII.
fn ucwords(text: &str) -> String {
    let mut out = String::new();
    let mut start = true;
    for c in text.chars() {
        out.push(if start { c.to_ascii_uppercase() } else { c });
        start = matches!(c, ' ' | '\t' | '\r' | '\n' | '\u{b}' | '\u{c}');
    }
    out
}

pub(crate) fn social_icons(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let list = settings.get("social_icon_list");
    if !matches!(list, Value::Arr(_)) {
        return Err(Refused::new("social icons that are not a list"));
    }
    let mut wrapper = Attributes::default();
    let mut item_wrapper = Attributes::default();
    wrapper.add(
        "class",
        ["elementor-social-icons-wrapper", "elementor-grid"],
    );
    item_wrapper.add("class", ["elementor-grid-item"]);
    if list.entries().len() > 1 {
        wrapper.add("role", ["list"]);
        item_wrapper.add("role", ["listitem"]);
    }
    let animation = settings.get("hover_animation");
    let animation = if animation.is_empty() {
        String::new()
    } else {
        format!(" elementor-animation-{}", animation.to_php_string())
    };
    let mut out = format!("\t\t<div {}>\n\t\t\t", wrapper.render(wp));
    for (_, item) in list.entries() {
        let migrated = item.get("__fa4_migrated").has("social_icon");
        if !item.get("social").is_empty() && !migrated {
            return Err(Refused::new("a Font Awesome 4 icon"));
        }
        let icon = item.get("social_icon");
        let value = icon.get("value").to_php_string();
        let social = match value.split_once(' ') {
            Some((_, name)) if !Value::from(name).is_empty() => name.replace("fa-", ""),
            _ => String::new(),
        };
        let mut link = Attributes::default();
        link.add(
            "class",
            [
                String::from("elementor-icon"),
                String::from("elementor-social-icon"),
                format!("elementor-social-icon-{social}{animation}"),
                format!(
                    "elementor-repeater-item-{}",
                    item.get("_id").to_php_string()
                ),
            ],
        );
        link.link(item.get("link"), wp)?;
        out.push_str(&format!(
            "\t\t\t\t<span {}>\n\t\t\t\t\t<a {}>\n\t\t\t\t\t\t<span class=\"elementor-screen-only\">{}</span>\n\t\t\t\t\t\t{}\t\t\t\t\t</a>\n\t\t\t\t</span>\n\t\t\t",
            item_wrapper.render(wp),
            link.render(wp),
            wp.esc_html(&ucwords(&social)),
            icons::hidden(icon, wp)?
        ));
    }
    out.push_str("\t\t</div>\n\t\t");
    Ok(out)
}

#[cfg(test)]
mod tests;
