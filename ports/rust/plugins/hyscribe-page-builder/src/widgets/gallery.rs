// SPDX-License-Identifier: AGPL-3.0-or-later

//! The basic gallery, image carousel and sidebar widgets, over the host's
//! attachment lookups, `[gallery]` and `dynamic_sidebar()`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use super::{attachment_id, lightbox};
use crate::attributes::Attributes;
use crate::elements::Settings;
use crate::icons;
use crate::php::{Value, trim};
use crate::{Refused, Site, Wp};

/// A repeater or gallery value's items, as `foreach` reads them.
fn items<'a>(
    settings: &'a Settings<'_>,
    name: &str,
) -> Result<&'a [(crate::php::Key, Value)], Refused> {
    let list = settings.get(name);
    if !matches!(list, Value::Arr(_)) {
        return Err(Refused::new("images that are not a list"));
    }
    Ok(list.entries())
}

pub(crate) fn image_gallery(
    settings: &Settings<'_>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    if !settings.get("wp_gallery").truthy() {
        return Ok(String::new());
    }
    let ids: Vec<String> = items(settings, "wp_gallery")?
        .iter()
        .map(|(_, image)| image.get("id").to_php_string())
        .collect();
    let mut shortcode = Attributes::default();
    shortcode.add("ids", [ids.join(",")]);
    shortcode.add("size", [settings.get("thumbnail_size").to_php_string()]);
    for (name, setting) in [("columns", "gallery_columns"), ("link", "gallery_link")] {
        let value = settings.get(setting);
        if value.truthy() {
            shortcode.add(name, [value.to_php_string()]);
        }
    }
    let random = settings.get("gallery_rand");
    if !random.is_empty() {
        shortcode.add("orderby", [random.to_php_string()]);
    }
    let open = settings.get("open_lightbox");
    // add_lightbox_data_to_image_link(): each link opened with its lightbox
    // data, set over the last link's, whose others stay.
    let mut attributes = Attributes::default();
    let mut filter = |link: &str, id: u64| {
        let given = Value::Int(i64::try_from(id).unwrap_or(i64::MAX));
        for (key, value) in lightbox(Some((&given, id)), open, Some(settings.id), site, wp) {
            attributes.set(key, value);
        }
        match link.strip_prefix("<a") {
            Some(rest) => format!("<a {}{rest}", attributes.render(wp)),
            None => String::from(link),
        }
    };
    let html = wp.do_shortcode_linked(&format!("[gallery {}]", shortcode.render(wp)), &mut filter);
    Ok(format!(
        "\t\t<div class=\"elementor-image-gallery\">\n\t\t\t{html}\t\t</div>\n\t\t"
    ))
}

/// `Group_Control_Image_Size::get_attachment_image_src()` of a library
/// image: its size's file, or its thumbnail's, for the size control `key`.
pub(crate) fn image_src(
    id: u64,
    key: &str,
    settings: &Settings<'_>,
    wp: &dyn Wp,
) -> Result<Option<String>, Refused> {
    let size = settings.get(&format!("{key}_size")).to_php_string();
    let mut size = size.as_str();
    if size == "custom" {
        let dimension = settings.get(&format!("{key}_custom_dimension"));
        if !dimension.get("width").is_empty() || !dimension.get("height").is_empty() {
            return Err(Refused::new("an image of a custom size"));
        }
        size = "full";
    }
    let mut source = wp.wp_get_attachment_image_src(id, size);
    // PHP asks again for the thumbnail only for other sizes; the answer is the same.
    if source.as_deref().is_none_or(|s| Value::from(s).is_empty()) {
        source = wp.wp_get_attachment_image_src(id, "thumbnail");
    }
    Ok(source.filter(|s| !Value::from(s.as_str()).is_empty()))
}

/// `Control_Media::get_image_alt()`: an inserted image's own alt text, an
/// attachment's alt, caption or title.
fn image_alt(image: &Value, id: Option<u64>, wp: &dyn Wp) -> Result<String, Refused> {
    let alt = match id {
        None => image.get("alt").to_php_string(),
        Some(id) => {
            if wp.get_post_field("post_type", id).is_none() {
                return Ok(String::new());
            }
            let mut alt = wp.get_post_meta(id, "_wp_attachment_image_alt");
            if Value::from(alt.as_str()).is_empty() {
                image_attachment(id, wp)?;
                for field in ["post_excerpt", "post_title"] {
                    if Value::from(alt.as_str()).is_empty() {
                        alt = wp.get_post_field(field, id).unwrap_or_default();
                    }
                }
            }
            alt
        }
    };
    if alt.contains(['<', '\0']) {
        return Err(Refused::new("an image alt text with tags"));
    }
    Ok(String::from(trim(&wp.esc_attr(&alt))))
}

/// `Utils::has_invalid_post_permissions()` is false for an image
/// attachment; the port reads no other post.
fn image_attachment(id: u64, wp: &dyn Wp) -> Result<(), Refused> {
    let image = wp.get_post_field("post_type", id).as_deref() == Some("attachment")
        && wp
            .get_post_field("post_mime_type", id)
            .is_some_and(|mime| mime.starts_with("image/"));
    if image {
        Ok(())
    } else {
        Err(Refused::new("an attachment that is not an image"))
    }
}

/// `get_image_caption()` of a carousel's image.
fn caption(kind: &Value, id: Option<u64>, wp: &dyn Wp) -> Result<String, Refused> {
    let Some(id) = id.filter(|_| !kind.is_empty()) else {
        return Ok(String::new());
    };
    if wp.get_post_field("post_type", id).is_none() {
        return Ok(String::new());
    }
    image_attachment(id, wp)?;
    let field = match kind.as_str() {
        Some("caption") => "post_excerpt",
        Some("title") => "post_title",
        _ => "post_content",
    };
    Ok(wp.get_post_field(field, id).unwrap_or_default())
}

pub(crate) fn image_carousel(
    settings: &Settings<'_>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    if settings.get("carousel").is_empty() {
        return Ok(String::new());
    }
    let images = items(settings, "carousel")?;
    let lazy = settings.get("lazyload").identical(&"yes".into());
    let link_to = settings.get("link_to");
    let mut slides = String::new();
    for (n, (_, image)) in images.iter().enumerate() {
        let given = image.get("id");
        let id = attachment_id(given)?;
        let source = match id {
            Some(id) => image_src(id, "thumbnail", settings, wp)?,
            None => None,
        }
        .unwrap_or_else(|| image.get("url").to_php_string());
        let source = wp.esc_url(&source, false);
        let alt = wp.esc_attr(&image_alt(image, id, wp)?);
        let mut html = if lazy {
            format!(
                "<img class=\"swiper-slide-image swiper-lazy\" data-src=\"{source}\" alt=\"{alt}\" />"
            )
        } else {
            format!("<img class=\"swiper-slide-image\" src=\"{source}\" alt=\"{alt}\" />")
        };
        let link = if link_to.identical(&"none".into()) {
            None
        } else if link_to.identical(&"custom".into()) {
            Some(settings.get("link").clone()).filter(|link| !link.get("url").is_empty())
        } else {
            let mut link = Value::Arr(Vec::new());
            let url = id.and_then(|id| wp.wp_get_attachment_url(id));
            link.set("url", url.map_or(Value::Bool(false), Value::Str));
            Some(link)
        };
        let mut slide = format!(
            "<div class=\"swiper-slide\" role=\"group\" aria-roledescription=\"slide\" aria-label=\"{} of {}\">",
            n + 1,
            images.len()
        );
        if let Some(link) = &link {
            let mut attributes = Attributes::default();
            let image = id.map(|id| (given, id));
            let open = settings.get("open_lightbox");
            for (key, value) in lightbox(image, open, Some(settings.id), site, wp) {
                attributes.add(key, [value]);
            }
            attributes.link(link, wp)?;
            slide.push_str(&format!("<a {}>", attributes.render(wp)));
        }
        if lazy {
            html.push_str("<div class=\"swiper-lazy-preloader\"></div>");
        }
        let text = caption(settings.get("caption_type"), id, wp)?;
        if !Value::from(text.as_str()).is_empty() {
            html.push_str(&format!(
                "<figcaption class=\"elementor-image-carousel-caption\">{}</figcaption>",
                wp.kses_post(&text)
            ));
        }
        slide.push_str(&format!(
            "<figure class=\"swiper-slide-inner\">{html}</figure>"
        ));
        if link.is_some() {
            slide.push_str("</a>");
        }
        slide.push_str("</div>");
        slides.push_str(&slide);
    }
    let mut carousel = Attributes::default();
    carousel.add("class", ["elementor-image-carousel swiper-wrapper"]);
    let autoplay = settings.get("autoplay").identical(&"yes".into());
    carousel.add("aria-live", [if autoplay { "off" } else { "polite" }]);
    if settings.get("image_stretch").identical(&"yes".into()) {
        carousel.add("class", ["swiper-image-stretch"]);
    }
    let mut wrapper = Attributes::default();
    wrapper.add("class", ["elementor-image-carousel-wrapper swiper"]);
    wrapper.add("role", ["region"]);
    wrapper.add("aria-roledescription", ["carousel"]);
    wrapper.add(
        "aria-label",
        [settings.get("carousel_name").to_php_string()],
    );
    wrapper.add("dir", [settings.get("direction").to_php_string()]);
    let navigation = settings.get("navigation").as_str().unwrap_or_default();
    let mut out = format!(
        "\t\t<div {}>\n\t\t\t<div {}>\n\t\t\t\t\t\t\t\t{slides}\t\t\t</div>\n\t\t\t",
        wrapper.render(wp),
        carousel.render(wp)
    );
    if images.len() > 1 {
        out.push_str("\t\t\t\t");
        if matches!(navigation, "arrows" | "both") {
            let button = |kind: &str, direction: &str| {
                let icon = settings.get(&format!("navigation_{kind}_icon"));
                let mut fallback = Value::Arr(Vec::new());
                fallback.set("library", Value::from("eicons"));
                fallback.set("value", Value::Str(format!("eicon-chevron-{direction}")));
                let icon = if icon.get("value").is_empty() {
                    &fallback
                } else {
                    icon
                };
                icons::hidden(icon, wp)
            };
            out.push_str(&format!(
                "\t\t\t\t\t<div class=\"elementor-swiper-button elementor-swiper-button-prev\" role=\"button\" tabindex=\"0\">\n\t\t\t\t\t\t{}\t\t\t\t\t</div>\n\t\t\t\t\t<div class=\"elementor-swiper-button elementor-swiper-button-next\" role=\"button\" tabindex=\"0\">\n\t\t\t\t\t\t{}\t\t\t\t\t</div>\n\t\t\t\t",
                button("previous", "left")?,
                button("next", "right")?
            ));
        }
        out.push_str("\n\t\t\t\t");
        if matches!(navigation, "dots" | "both") {
            out.push_str("\t\t\t\t\t<div class=\"swiper-pagination\"></div>\n\t\t\t\t");
        }
        out.push_str("\t\t\t");
    }
    out.push_str("\t\t</div>\n\t\t");
    Ok(out)
}

/// The sidebar widget; one not saved would show the site's first sidebar,
/// which the host does not answer yet.
pub(crate) fn sidebar(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    if !settings.saved.get("sidebar").is_set() {
        return Err(Refused::new("a sidebar widget without its sidebar chosen"));
    }
    let sidebar = settings.get("sidebar");
    if sidebar.is_empty() {
        return Ok(String::new());
    }
    Ok(wp.dynamic_sidebar(&sidebar.to_php_string()))
}

#[cfg(test)]
mod tests;
