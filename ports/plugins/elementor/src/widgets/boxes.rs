// SPDX-License-Identifier: AGPL-3.0-or-later

//! The icon list, icon box, image box and testimonial widgets.

use alloc::format;
use alloc::string::String;

use super::image_html;
use crate::attributes::{Attributes, html_tag};
use crate::elements::Settings;
use crate::icons;
use crate::php::Value;
use crate::{Refused, Wp};

/// `Utils::is_empty( $value )`: empty but for `'0'`, an array by its
/// first entry.
pub(crate) fn utils_empty(value: &Value) -> bool {
    let value = match value {
        Value::Arr(_) => value.get("0"),
        _ => value,
    };
    !value.identical(&"0".into()) && value.is_empty()
}

/// Whether settings print their `selected_icon` (`$is_new || $migrated`);
/// a Font Awesome 4 `icon` printed instead is refused.
pub(crate) fn new_icon(settings: &Value) -> Result<bool, Refused> {
    let old = settings.get("icon");
    if !old.is_set() || settings.get("__fa4_migrated").has("selected_icon") {
        return Ok(true);
    }
    if old.is_empty() {
        Ok(false)
    } else {
        Err(Refused::new("a Font Awesome 4 icon"))
    }
}

pub(crate) fn icon_list(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let mut list = Attributes::default();
    let mut item_attributes = Attributes::default();
    list.add("class", ["elementor-icon-list-items"]);
    item_attributes.add("class", ["elementor-icon-list-item"]);
    if settings.get("view").identical(&"inline".into()) {
        list.add("class", ["elementor-inline-items"]);
        item_attributes.add("class", ["elementor-inline-item"]);
    }
    let mut out = format!("\t\t<ul {}>\n\t\t\t", list.render(wp));
    for (_, item) in settings.get("icon_list").entries() {
        out.push_str(&format!(
            "\t\t\t\t<li {}>\n\t\t\t\t\t",
            item_attributes.render(wp)
        ));
        let link = item.get("link");
        let linked = !link.get("url").is_empty();
        if linked {
            let mut attributes = Attributes::default();
            attributes.link(link, wp)?;
            out.push_str(&format!(
                "\t\t\t\t\t\t<a {}>\n\n\t\t\t\t\t\t",
                attributes.render(wp)
            ));
        }
        let icon = item.get("selected_icon");
        if !icon.get("value").is_empty() && new_icon(item)? {
            out.push_str(&format!(
                "\t\t\t\t\t\t<span class=\"elementor-icon-list-icon\">\n\t\t\t\t\t\t\t{}\t\t\t\t\t\t</span>\n\t\t\t\t\t",
                icons::hidden(icon, wp)?
            ));
        }
        out.push_str(&format!(
            "\t\t\t\t\t<span class=\"elementor-icon-list-text\">{}</span>\n\t\t\t\t\t",
            wp.kses_post(&item.get("text").to_php_string())
        ));
        if linked {
            out.push_str("\t\t\t\t\t\t</a>\n\t\t\t\t\t");
        }
        out.push_str("\t\t\t\t</li>\n\t\t\t\t");
    }
    out.push_str("\t\t</ul>\n\t\t");
    Ok(out)
}

pub(crate) fn icon_box(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let link = settings.get("link");
    let has_link = !link.get("url").is_empty();
    let tag = if has_link { "a" } else { "span" };
    let mut icon_attributes = Attributes::default();
    icon_attributes.add("class", ["elementor-icon"]);
    let animation = settings.get("hover_animation");
    if !animation.is_empty() {
        icon_attributes.add(
            "class",
            [format!("elementor-animation-{}", animation.to_php_string())],
        );
    }
    let icon = settings.get("selected_icon");
    let has_icon = !icon.get("value").is_empty();
    let title = settings.get("title_text");
    let description = settings.get("description_text");
    let has_content = !utils_empty(title) || !utils_empty(description);
    if !has_icon && !has_content {
        return Ok(String::new());
    }
    let mut link_attributes = Attributes::default();
    if has_link {
        link_attributes.link(link, wp)?;
        icon_attributes.add("tabindex", ["-1"]);
        if !title.is_empty() {
            icon_attributes.add("aria-label", [title.to_php_string()]);
        }
    }
    let svg = if has_icon && new_icon(&settings.display)? {
        icons::hidden(icon, wp)?
    } else {
        String::new()
    };
    let link_attributes = link_attributes.render(wp);
    let mut out = String::from("\t\t<div class=\"elementor-icon-box-wrapper\">\n\n\t\t\t");
    if has_icon {
        out.push_str(&format!(
            "\t\t\t<div class=\"elementor-icon-box-icon\">\n\t\t\t\t<{tag} {link_attributes} {}>\n\t\t\t\t{svg}\t\t\t\t</{tag}>\n\t\t\t</div>\n\t\t\t",
            icon_attributes.render(wp)
        ));
    }
    out.push_str("\n\t\t\t");
    if has_content {
        out.push_str("\t\t\t<div class=\"elementor-icon-box-content\">\n\n\t\t\t\t");
        if !utils_empty(title) {
            let size = html_tag(settings.get("title_size"));
            out.push_str(&format!(
                "\t\t\t\t\t<{size} class=\"elementor-icon-box-title\">\n\t\t\t\t\t\t<{tag} {link_attributes} >\n\t\t\t\t\t\t\t{}\t\t\t\t\t\t</{tag}>\n\t\t\t\t\t</{size}>\n\t\t\t\t",
                wp.kses_post(&title.to_php_string())
            ));
        }
        out.push_str("\n\t\t\t\t");
        if !utils_empty(description) {
            out.push_str(&format!(
                "\t\t\t\t\t<p class=\"elementor-icon-box-description\">\n\t\t\t\t\t\t{}\t\t\t\t\t</p>\n\t\t\t\t",
                wp.kses_post(&description.to_php_string())
            ));
        }
        out.push_str("\n\t\t\t</div>\n\t\t\t");
    }
    out.push_str("\n\t\t</div>\n\t\t");
    Ok(out)
}

pub(crate) fn image_box(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let description = wp.kses_post(&settings.get("description_text").to_php_string());
    let title = wp.kses_post(&settings.get("title_text").to_php_string());
    let has_image = !settings.get("image").get("url").is_empty();
    let has_content =
        !utils_empty(&Value::Str(title.clone())) || !utils_empty(&Value::Str(description.clone()));
    if !has_image && !has_content {
        return Ok(String::new());
    }
    let link = settings.get("link");
    let linked = !link.get("url").is_empty();
    let mut attributes = Attributes::default();
    if linked {
        attributes.link(link, wp)?;
    }
    let link_attributes = attributes.render(wp);
    let mut html = String::from("<div class=\"elementor-image-box-wrapper\">");
    if has_image {
        let mut image = wp.kses_post(&image_html(settings, "image", wp)?);
        if linked {
            image = format!("<a {link_attributes} tabindex=\"-1\">{image}</a>");
        }
        html.push_str(&format!(
            "<figure class=\"elementor-image-box-img\">{image}</figure>"
        ));
    }
    if has_content {
        html.push_str("<div class=\"elementor-image-box-content\">");
        if !utils_empty(&Value::Str(title.clone())) {
            let text = if linked {
                format!("<a {link_attributes}>{title}</a>")
            } else {
                title
            };
            let tag = html_tag(settings.get("title_size"));
            html.push_str(&format!(
                "<{tag} class=\"elementor-image-box-title\">{text}</{tag}>"
            ));
        }
        if !utils_empty(&Value::Str(description.clone())) {
            html.push_str(&format!(
                "<p class=\"elementor-image-box-description\">{description}</p>"
            ));
        }
        html.push_str("</div>");
    }
    html.push_str("</div>");
    Ok(html)
}

pub(crate) fn testimonial(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let content = settings.get("testimonial_content");
    let image = settings.get("testimonial_image");
    let name = settings.get("testimonial_name");
    let job = settings.get("testimonial_job");
    let has_image = !image.get("url").is_empty();
    if content.is_empty() && !has_image && name.is_empty() && job.is_empty() {
        return Ok(String::new());
    }
    let mut meta = Attributes::default();
    meta.add("class", ["elementor-testimonial-meta"]);
    if has_image {
        meta.add("class", ["elementor-has-image"]);
    }
    let position = settings.get("testimonial_image_position");
    if position.truthy() {
        meta.add(
            "class",
            [format!(
                "elementor-testimonial-image-position-{}",
                position.to_php_string()
            )],
        );
    }
    let link = settings.get("link");
    let linked = !link.get("url").is_empty();
    let mut attributes = Attributes::default();
    if linked {
        attributes.link(link, wp)?;
    }
    let link_attributes = attributes.render(wp);
    let mut out = String::from("\t\t<div class=\"elementor-testimonial-wrapper\">\n\t\t\t");
    if !content.is_empty() {
        out.push_str(&format!(
            "\t\t\t\t<div class=\"elementor-testimonial-content\">{}</div>\n\t\t\t",
            wp.kses_post(&content.to_php_string())
        ));
    }
    out.push_str("\n\t\t\t");
    if has_image || !name.is_empty() || !job.is_empty() {
        out.push_str(&format!(
            "\t\t\t<div {}>\n\t\t\t\t<div class=\"elementor-testimonial-meta-inner\">\n\t\t\t\t\t",
            meta.render(wp)
        ));
        if has_image {
            let mut html = image_html(settings, "testimonial_image", wp)?;
            if linked {
                html = format!("<a {link_attributes}>{html}</a>");
            }
            out.push_str(&format!(
                "\t\t\t\t\t\t<div class=\"elementor-testimonial-image\">\n\t\t\t\t\t\t\t{}\t\t\t\t\t\t</div>\n\t\t\t\t\t",
                wp.kses_post(&html)
            ));
        }
        out.push_str("\n\t\t\t\t\t");
        if !name.is_empty() || !job.is_empty() {
            out.push_str("\t\t\t\t\t<div class=\"elementor-testimonial-details\">\n\t\t\t\t\t\t");
            let line = |value: &Value, class: &str| {
                let text = wp.kses_post(&value.to_php_string());
                let line = if linked {
                    format!(
                        "<a class=\"elementor-testimonial-{class}\" {link_attributes}>{text}</a>"
                    )
                } else {
                    format!("<div class=\"elementor-testimonial-{class}\">{text}</div>")
                };
                format!("\t\t\t\t\t\t\t\t{line}\n\t\t\t\t\t\t\t\t")
            };
            if !name.is_empty() {
                out.push_str(&line(name, "name"));
            }
            out.push_str("\t\t\t\t\t\t");
            if !job.is_empty() {
                out.push_str(&line(job, "job"));
            }
            out.push_str("\t\t\t\t\t</div>\n\t\t\t\t\t");
        }
        out.push_str("\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t");
    }
    out.push_str("\t\t</div>\n\t\t");
    Ok(out)
}

#[cfg(test)]
mod tests;
