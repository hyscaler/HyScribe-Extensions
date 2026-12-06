// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `render()` of each widget the port prints, with Elementor's
//! optimized markup on (no inner wrapper, as for new sites): heading, text
//! editor, image, button, spacer, divider and icon here, the others in the
//! modules below.

mod boxes;
mod content;
mod gallery;
mod media;
mod tabs;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::attributes::{Attributes, html_tag};
use crate::elements::Settings;
use crate::php::{Value, trim};
use crate::{Refused, Site, Wp, icons};

/// A widget's content, empty when it prints none.
pub fn render(
    name: &str,
    settings: &Settings<'_>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    match name {
        "heading" => heading(settings, wp),
        "text-editor" => Ok(text_editor(settings, wp)),
        "image" => image(settings, site, wp),
        "button" => button(settings, wp),
        "spacer" => Ok(spacer(settings)),
        "divider" => divider(settings, wp),
        "icon" => icon(settings, wp),
        "icon-list" => boxes::icon_list(settings, wp),
        "icon-box" => boxes::icon_box(settings, wp),
        "image-box" => boxes::image_box(settings, wp),
        "testimonial" => boxes::testimonial(settings, wp),
        "html" => Ok(settings.get("html").to_php_string()),
        "shortcode" => Ok(content::shortcode(settings, wp)),
        "menu-anchor" => Ok(content::menu_anchor(settings, wp)),
        "alert" => content::alert(settings, wp),
        "counter" => Ok(content::counter(settings, wp)),
        "progress" => Ok(content::progress(settings, wp)),
        "star-rating" => content::star_rating(settings, wp),
        "rating" => content::rating(settings, wp),
        "social-icons" => content::social_icons(settings, wp),
        "tabs" => tabs::tabs(settings, wp),
        "accordion" => tabs::accordion(settings, wp, "accordion"),
        "toggle" => tabs::accordion(settings, wp, "toggle"),
        "video" => media::video(settings, wp),
        "google_maps" => media::google_maps(settings, site, wp),
        "text-path" => media::text_path(settings, site, wp),
        "image-gallery" => gallery::image_gallery(settings, site, wp),
        "image-carousel" => gallery::image_carousel(settings, site, wp),
        "sidebar" => gallery::sidebar(settings, wp),
        _ => Ok(format!(
            "<!--more {}-->",
            wp.kses_post(&settings.get("link_text").to_php_string())
        )),
    }
}

fn heading(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let title = settings.get("title");
    if title.identical(&"".into()) {
        return Ok(String::new());
    }
    let mut attributes = Attributes::default();
    attributes.add("class", ["elementor-heading-title"]);
    let size = settings.get("size");
    let size = if size.is_empty() {
        String::from("default")
    } else {
        size.to_php_string()
    };
    attributes.add("class", [format!("elementor-size-{size}")]);
    let mut title = wp.kses_post(&title.to_php_string());
    let link = settings.get("link");
    if !link.get("url").is_empty() {
        let mut url = Attributes::default();
        url.link(link, wp)?;
        title = format!("<a {}>{title}</a>", url.render(wp));
    }
    let tag = html_tag(settings.get("header_size"));
    Ok(format!("<{tag} {}>{title}</{tag}>", attributes.render(wp)))
}

fn text_editor(settings: &Settings<'_>, wp: &dyn Wp) -> String {
    let content = wp.parse_text_editor(&settings.get("editor").to_php_string());
    if Value::Str(content.clone()).is_empty() {
        return String::new();
    }
    format!("\t\t\t\t{content}\t\t\t\t")
}

/// `base64_encode()`.
fn base64(bytes: &[u8]) -> String {
    const LETTERS: &[u8; 64] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
    let letter = |n: u32| char::from(LETTERS.get((n & 63) as usize).copied().unwrap_or(b'A'));
    let mut out = String::new();
    for chunk in bytes.chunks(3) {
        let at = |i: usize| u32::from(chunk.get(i).copied().unwrap_or(0));
        let n = (at(0) << 16) + (at(1) << 8) + at(2);
        out.push(letter(n >> 18));
        out.push(letter(n >> 12));
        out.push(if chunk.len() > 1 { letter(n >> 6) } else { '=' });
        out.push(if chunk.len() > 2 { letter(n) } else { '=' });
    }
    out
}

/// `rawurlencode()`.
pub(crate) fn rawurlencode(text: &str) -> String {
    let mut out = String::new();
    for byte in text.bytes() {
        if byte.is_ascii_alphanumeric() || b"-_.~".contains(&byte) {
            out.push(char::from(byte));
        } else {
            out.push_str(&format!("%{byte:02X}"));
        }
    }
    out
}

/// An attachment's id as WordPress reads it: `None` when empty, refused
/// when not a number.
pub(crate) fn attachment_id(id: &Value) -> Result<Option<u64>, Refused> {
    if id.is_empty() {
        return Ok(None);
    }
    let text = id.to_php_string();
    match text.parse::<u64>() {
        Ok(n) if !matches!(id, Value::Float(_) | Value::Bool(_)) => Ok(Some(n)),
        _ => Err(Refused::new("an attachment id that is not a number")),
    }
}

/// `add_lightbox_data_attributes( $element, $id, $open, $group )`: the data
/// attributes Elementor's lightbox opens a linked image by.
pub(crate) fn lightbox(
    image: Option<(&Value, u64)>,
    open: &Value,
    group: Option<&str>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Vec<(&'static str, String)> {
    let mut attributes = Vec::new();
    if open.identical(&"no".into()) {
        if site.globals.lightbox {
            attributes.push(("data-elementor-open-lightbox", String::from("no")));
        }
        return attributes;
    }
    if !open.identical(&"yes".into()) && !site.globals.lightbox {
        return attributes;
    }
    attributes.push(("data-elementor-open-lightbox", String::from("yes")));
    let mut params = Value::Arr(alloc::vec::Vec::new());
    if let Some((given, id)) = image {
        params.set("id", given.clone());
        let url = wp
            .wp_get_attachment_url(id)
            .map_or(Value::Bool(false), Value::Str);
        params.set("url", url);
    }
    if let Some(group) = group {
        attributes.push(("data-elementor-lightbox-slideshow", String::from(group)));
        params.set("slideshow", Value::from(group));
    }
    if let Some((_, id)) = image {
        let sources = [
            (
                "data-elementor-lightbox-title",
                site.globals.lightbox_title_src,
            ),
            (
                "data-elementor-lightbox-description",
                site.globals.lightbox_description_src,
            ),
        ];
        for (name, source) in sources {
            let field = match source {
                "alt" => Some(wp.get_post_meta(id, "_wp_attachment_image_alt")),
                "caption" => wp.get_post_field("post_excerpt", id),
                "description" => wp.get_post_field("post_content", id),
                "title" => wp.get_post_field("post_title", id),
                _ => None,
            };
            if let Some(text) = field.filter(|text| !Value::from(text.as_str()).is_empty()) {
                attributes.push((name, text));
            }
        }
    }
    // An array of strings and an integer always encodes.
    let json = crate::json::encode(&params).unwrap_or_default();
    attributes.push(("data-e-action-hash", action_hash(&json)));
    attributes
}

/// `create_action_hash( 'lightbox', $settings )` of the settings' JSON.
pub(crate) fn action_hash(json: &str) -> String {
    let hash = format!(
        "elementor-action:action=lightbox&settings={}",
        base64(json.as_bytes())
    );
    format!("#{}", rawurlencode(&hash))
}

/// `Group_Control_Image_Size::get_attachment_image_html( $settings, $key )`
/// for an image with a URL, not in the media library.
pub(crate) fn image_html(
    settings: &Settings<'_>,
    key: &str,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    let image = settings.get(key);
    if !image.get("id").is_empty() {
        return Err(Refused::new("an image from the media library"));
    }
    let url = image.get("url");
    let animation = settings.get("hover_animation");
    let class = if animation.is_empty() {
        String::new()
    } else {
        format!(
            " class=\"{}\"",
            wp.esc_attr(&format!(
                "elementor-animation-{}",
                animation.to_php_string()
            ))
        )
    };
    let alt = image.get("alt");
    let alt = if alt.is_set() {
        let alt = alt.to_php_string();
        if alt.contains(['<', '\0']) {
            return Err(Refused::new("an image alt text with tags"));
        }
        String::from(trim(&wp.esc_attr(&alt)))
    } else {
        String::new()
    };
    Ok(format!(
        "<img src=\"{}\" title=\"\" alt=\"{}\"{class} loading=\"lazy\" />",
        wp.esc_url(&url.to_php_string(), false),
        wp.esc_attr(&alt)
    ))
}

fn image(settings: &Settings<'_>, site: &Site<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let image = settings.get("image");
    if image.get("url").is_empty() {
        return Ok(String::new());
    }
    let source = settings.get("caption_source");
    let caption = !source.is_empty() && !source.identical(&"none".into());
    let link_to = settings.get("link_to");
    let link = if link_to.identical(&"none".into()) {
        None
    } else if link_to.identical(&"custom".into()) {
        Some(settings.get("link").clone()).filter(|link| !link.get("url").is_empty())
    } else {
        let mut link = Value::Arr(alloc::vec::Vec::new());
        link.set("url", image.get("url").clone());
        Some(link)
    };
    let mut attributes = Attributes::default();
    if let Some(link) = &link {
        attributes.link(link, wp)?;
        if !link_to.identical(&"custom".into()) {
            for (key, value) in lightbox(None, settings.get("open_lightbox"), None, site, wp) {
                attributes.add(key, [value]);
            }
        }
    }
    let html = image_html(settings, "image", wp)?;
    let text = match source.as_str() {
        Some("custom") => {
            let text = settings.get("caption");
            if text.is_empty() && !text.identical(&"0".into()) {
                String::new()
            } else {
                text.to_php_string()
            }
        }
        _ => String::new(),
    };
    let mut out = String::from("\t\t\t");
    if caption {
        out.push_str("\t\t\t\t<figure class=\"wp-caption\">\n\t\t\t");
    }
    out.push_str("\t\t\t");
    if link.is_some() {
        out.push_str(&format!("\t\t\t\t\t<a {}>\n\t\t\t", attributes.render(wp)));
    }
    out.push_str(&format!("\t\t\t\t{html}\t\t\t"));
    if link.is_some() {
        out.push_str("\t\t\t\t\t</a>\n\t\t\t");
    }
    out.push_str("\t\t\t");
    if caption {
        out.push_str(&format!(
            "\t\t\t\t\t<figcaption class=\"widget-image-caption wp-caption-text\">{}</figcaption>\n\t\t\t",
            wp.kses_post(&text)
        ));
    }
    out.push_str("\t\t\t");
    if caption {
        out.push_str("\t\t\t\t</figure>\n\t\t\t");
    }
    out.push_str("\t\t");
    Ok(out)
}

/// An old Font Awesome 4 `icon` setting, which the port does not print.
fn old_icon(settings: &Settings<'_>) -> Result<(), Refused> {
    if settings.get("icon").is_empty() {
        Ok(())
    } else {
        Err(Refused::new("a Font Awesome 4 icon"))
    }
}

fn button(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let text = settings.get("text");
    let icon = settings.get("selected_icon");
    if text.is_empty() && icon.get("value").is_empty() {
        return Ok(String::new());
    }
    old_icon(settings)?;
    let mut attributes = Attributes::default();
    attributes.add("class", ["elementor-button"]);
    let link = settings.get("link");
    if link.get("url").is_empty() {
        attributes.add("role", ["button"]);
    } else {
        attributes.link(link, wp)?;
        attributes.add("class", ["elementor-button-link"]);
    }
    let id = settings.get("button_css_id");
    if !id.is_empty() {
        attributes.add("id", [id.to_php_string()]);
    }
    let size = settings.get("size");
    let size = if size.is_empty() {
        String::from("sm")
    } else {
        size.to_php_string()
    };
    attributes.add("class", [format!("elementor-size-{size}")]);
    let animation = settings.get("hover_animation");
    if !animation.is_empty() {
        attributes.add(
            "class",
            [format!("elementor-animation-{}", animation.to_php_string())],
        );
    }
    let mut inner = String::from("\t\t\t");
    if !icon.get("value").is_empty() {
        let svg = icons::hidden(icon, wp)?;
        inner.push_str(&format!(
            "\t\t\t<span class=\"elementor-button-icon\">\n\t\t\t\t{svg}\t\t\t</span>\n\t\t\t"
        ));
    }
    inner.push_str("\t\t\t");
    if !text.is_empty() {
        inner.push_str(&format!(
            "\t\t\t<span class=\"elementor-button-text\">{}</span>\n\t\t\t",
            wp.kses_post(&text.to_php_string())
        ));
    }
    Ok(format!(
        "\t\t\t\t\t<a {}>\n\t\t\t\t\t\t<span class=\"elementor-button-content-wrapper\">\n{inner}\t\t</span>\n\t\t\t\t\t</a>\n\t\t\t\t",
        attributes.render(wp)
    ))
}

fn spacer(settings: &Settings<'_>) -> String {
    let space = settings.get("space");
    if space.is_empty() || space.get("size").is_empty() {
        return String::new();
    }
    String::from(
        "\t\t<div class=\"elementor-spacer\">\n\t\t\t<div class=\"elementor-spacer-inner\"></div>\n\t\t</div>\n\t\t",
    )
}

/// A divider pattern: its shape, whether it keeps its aspect ratio, its
/// view box when not `0 0 24 24`, and whether it is drawn as a line.
type Pattern = (&'static str, &'static str, bool, Option<&'static str>, bool);

/// The divider's patterns (`get_separator_styles()`).
const PATTERNS: [Pattern; 22] = [
    (
        "curly",
        "<path d=\"M0,21c3.3,0,8.3-0.9,15.7-7.1c6.6-5.4,4.4-9.3,2.4-10.3c-3.4-1.8-7.7,1.3-7.3,8.8C11.2,20,17.1,21,24,21\"/>",
        false,
        None,
        true,
    ),
    (
        "curved",
        "<path d=\"M0,6c6,0,6,13,12,13S18,6,24,6\"/>",
        false,
        None,
        true,
    ),
    (
        "multiple",
        "<path d=\"M24,8v12H0V8H24z M24,4v1H0V4H24z\"/>",
        false,
        None,
        false,
    ),
    (
        "slashes",
        "<g transform=\"translate(-12.000000, 0)\"><path d=\"M28,0L10,18\"/><path d=\"M18,0L0,18\"/><path d=\"M48,0L30,18\"/><path d=\"M38,0L20,18\"/></g>",
        false,
        Some("0 0 20 16"),
        true,
    ),
    (
        "squared",
        "<polyline points=\"0,6 6,6 6,18 18,18 18,6 24,6 \t\"/>",
        false,
        None,
        true,
    ),
    (
        "wavy",
        "<path d=\"M0,6c6,0,0.9,11.1,6.9,11.1S18,6,24,6\"/>",
        false,
        None,
        true,
    ),
    (
        "zigzag",
        "<polyline points=\"0,18 12,6 24,18 \"/>",
        false,
        None,
        true,
    ),
    (
        "arrows",
        "<path d=\"M14.2,4c0.3,0,0.5,0.1,0.7,0.3l7.9,7.2c0.2,0.2,0.3,0.4,0.3,0.7s-0.1,0.5-0.3,0.7l-7.9,7.2c-0.2,0.2-0.4,0.3-0.7,0.3s-0.5-0.1-0.7-0.3s-0.3-0.4-0.3-0.7l0-2.9l-11.5,0c-0.4,0-0.7-0.3-0.7-0.7V9.4C1,9,1.3,8.7,1.7,8.7l11.5,0l0-3.6c0-0.3,0.1-0.5,0.3-0.7S13.9,4,14.2,4z\"/>",
        true,
        None,
        false,
    ),
    (
        "pluses",
        "<path d=\"M21.4,9.6h-7.1V2.6c0-0.9-0.7-1.6-1.6-1.6h-1.6c-0.9,0-1.6,0.7-1.6,1.6v7.1H2.6C1.7,9.6,1,10.3,1,11.2v1.6c0,0.9,0.7,1.6,1.6,1.6h7.1v7.1c0,0.9,0.7,1.6,1.6,1.6h1.6c0.9,0,1.6-0.7,1.6-1.6v-7.1h7.1c0.9,0,1.6-0.7,1.6-1.6v-1.6C23,10.3,22.3,9.6,21.4,9.6z\"/>",
        true,
        None,
        false,
    ),
    (
        "rhombus",
        "<path d=\"M12.7,2.3c-0.4-0.4-1.1-0.4-1.5,0l-8,9.1c-0.3,0.4-0.3,0.9,0,1.2l8,9.1c0.4,0.4,1.1,0.4,1.5,0l8-9.1c0.3-0.4,0.3-0.9,0-1.2L12.7,2.3z\"/>",
        false,
        None,
        false,
    ),
    (
        "parallelogram",
        "<polygon points=\"9.4,2 24,2 14.6,21.6 0,21.6\"/>",
        false,
        None,
        false,
    ),
    (
        "rectangles",
        "<rect x=\"15\" y=\"0\" width=\"30\" height=\"30\"/>",
        false,
        Some("0 0 60 30"),
        false,
    ),
    (
        "dots_tribal",
        "<path d=\"M3,10.2c2.6,0,2.6,2,2.6,3.2S4.4,16.5,3,16.5s-3-1.4-3-3.2S0.4,10.2,3,10.2z M18.8,10.2c1.7,0,3.2,1.4,3.2,3.2s-1.4,3.2-3.2,3.2c-1.7,0-3.2-1.4-3.2-3.2S17,10.2,18.8,10.2z M34.6,10.2c1.5,0,2.6,1.4,2.6,3.2s-0.5,3.2-1.9,3.2c-1.5,0-3.4-1.4-3.4-3.2S33.1,10.2,34.6,10.2z M50.5,10.2c1.7,0,3.2,1.4,3.2,3.2s-1.4,3.2-3.2,3.2c-1.7,0-3.3-0.9-3.3-2.6S48.7,10.2,50.5,10.2z M66.2,10.2c1.5,0,3.4,1.4,3.4,3.2s-1.9,3.2-3.4,3.2c-1.5,0-2.6-0.4-2.6-2.1S64.8,10.2,66.2,10.2z M82.2,10.2c1.7,0.8,2.6,1.4,2.6,3.2s-0.1,3.2-1.6,3.2c-1.5,0-3.7-1.4-3.7-3.2S80.5,9.4,82.2,10.2zM98.6,10.2c1.5,0,2.6,0.4,2.6,2.1s-1.2,4.2-2.6,4.2c-1.5,0-3.7-0.4-3.7-2.1S97.1,10.2,98.6,10.2z M113.4,10.2c1.2,0,2.2,0.9,2.2,3.2s-0.1,3.2-1.3,3.2s-3.1-1.4-3.1-3.2S112.2,10.2,113.4,10.2z\"/>",
        true,
        Some("0 0 126 26"),
        false,
    ),
    (
        "trees_2_tribal",
        "<path d=\"M111.9,18.3v3.4H109v-3.4H111.9z M90.8,18.3v3.4H88v-3.4H90.8z M69.8,18.3v3.4h-2.9v-3.4H69.8z M48.8,18.3v3.4h-2.9v-3.4H48.8z M27.7,18.3v3.4h-2.9v-3.4H27.7z M6.7,18.3v3.4H3.8v-3.4H6.7z M46.4,4l4.3,4.8l-1.8,0l3.5,4.4l-2.2-0.1l3,3.3l-11,0.4l3.6-3.8l-2.9-0.1l3.1-4.2l-1.9,0L46.4,4z M111.4,4l2.4,4.8l-1.8,0l3.5,4.4l-2.5-0.1l3.3,3.3h-11l3.1-3.4l-2.5-0.1l3.1-4.2l-1.9,0L111.4,4z M89.9,4l2.9,4.8l-1.9,0l3.2,4.2l-2.5,0l3.5,3.5l-11-0.4l3-3.1l-2.4,0L88,8.8l-1.9,0L89.9,4z M68.6,4l3,4.4l-1.9,0.1l3.4,4.1l-2.7,0.1l3.8,3.7H63.8l2.9-3.6l-2.9,0.1L67,8.7l-2,0.1L68.6,4z M26.5,4l3,4.4l-1.9,0.1l3.7,4.7l-2.5-0.1l3.3,3.3H21l3.1-3.4l-2.5-0.1l3.2-4.3l-2,0.1L26.5,4z M4.9,4l3.7,4.8l-1.5,0l3.1,4.2L7.6,13l3.4,3.4H0l3-3.3l-2.3,0.1l3.5-4.4l-2.3,0L4.9,4z\"/>",
        true,
        Some("0 0 126 26"),
        false,
    ),
    (
        "rounds_tribal",
        "<path d=\"M11.9,15.9L11.9,15.9L0,16c-0.2-3.7,1.5-5.7,4.9-6C10,9.6,12.4,14.2,11.9,15.9zM26.9,15.9L26.9,15.9L15,16c0.5-3.7,2.5-5.7,5.9-6C26,9.6,27.4,14.2,26.9,15.9z M37.1,10c3.4,0.3,5.1,2.3,4.9,6H30.1C29.5,14.4,31.9,9.6,37.1,10z M57,15.9L57,15.9L45,16c0-3.4,1.6-5.4,4.9-5.9C54.8,9.3,57.4,14.2,57,15.9z M71.9,15.9L71.9,15.9L60,16c-0.2-3.7,1.5-5.7,4.9-6C70,9.6,72.4,14.2,71.9,15.9z M82.2,10c3.4,0.3,5,2.3,4.8,6H75.3C74,13,77.1,9.6,82.2,10zM101.9,15.9L101.9,15.9L90,16c-0.2-3.7,1.5-5.7,4.9-6C100,9.6,102.4,14.2,101.9,15.9z M112.1,10.1c2.7,0.5,4.3,2.5,4.9,5.9h-11.9l0,0C104.5,14.4,108,9.3,112.1,10.1z\"/>",
        true,
        Some("0 0 120 26"),
        false,
    ),
    (
        "leaves_tribal",
        "<path d=\"M3,1.5C5,4.9,6,8.8,6,13s-1.7,8.1-5,11.5C0.3,21.1,0,17.2,0,13S1,4.9,3,1.5z M16,1.5c2,3.4,3,7.3,3,11.5s-1,8.1-3,11.5c-2-4.1-3-8.3-3-12.5S14,4.3,16,1.5z M29,1.5c2,4.8,3,9.3,3,13.5s-1,7.4-3,9.5c-2-3.4-3-7.3-3-11.5S27,4.9,29,1.5z M41.1,1.5C43.7,4.9,45,8.8,45,13s-1,8.1-3,11.5c-2-3.4-3-7.3-3-11.5S39.7,4.9,41.1,1.5zM55,1.5c2,2.8,3,6.3,3,10.5s-1.3,8.4-4,12.5c-1.3-3.4-2-7.3-2-11.5S53,4.9,55,1.5z M68,1.5c2,3.4,3,7.3,3,11.5s-0.7,8.1-2,11.5c-2.7-4.8-4-9.3-4-13.5S66,3.6,68,1.5z M82,1.5c1.3,4.8,2,9.3,2,13.5s-1,7.4-3,9.5c-2-3.4-3-7.3-3-11.5S79.3,4.9,82,1.5z M94,1.5c2,3.4,3,7.3,3,11.5s-1.3,8.1-4,11.5c-1.3-1.4-2-4.3-2-8.5S92,6.9,94,1.5z M107,1.5c2,2.1,3,5.3,3,9.5s-0.7,8.7-2,13.5c-2.7-3.4-4-7.3-4-11.5S105,4.9,107,1.5z\"/>",
        true,
        Some("0 0 117 26"),
        false,
    ),
    (
        "stripes_tribal",
        "<path d=\"M54,1.6V26h-9V2.5L54,1.6z M69,1.6v23.3L60,26V1.6H69z M24,1.6v23.5l-9-0.6V1.6H24z M30,0l9,0.7v24.5h-9V0z M9,2.5v22H0V3.7L9,2.5z M75,1.6l9,0.9v22h-9V1.6z M99,2.7v21.7h-9V3.8L99,2.7z M114,3.8v20.7l-9-0.5V3.8L114,3.8z\"/>",
        true,
        Some("0 0 120 26"),
        false,
    ),
    (
        "squares_tribal",
        "<path d=\"M46.8,7.8v11.5L36,18.6V7.8H46.8z M82.4,7.8L84,18.6l-12,0.7L70.4,7.8H82.4z M0,7.8l12,0.9v9.9H1.3L0,7.8z M30,7.8v10.8H19L18,7.8H30z M63.7,7.8L66,18.6H54V9.5L63.7,7.8z M89.8,7L102,7.8v10.8H91.2L89.8,7zM108,7.8l12,0.9v8.9l-12,1V7.8z\"/>",
        true,
        Some("0 0 126 26"),
        false,
    ),
    (
        "trees_tribal",
        "<path d=\"M6.4,2l4.2,5.7H7.7v2.7l3.8,5.2l-3.8,0v7.8H4.8v-7.8H0l4.8-5.2V7.7H1.1L6.4,2z M25.6,2L31,7.7h-3.7v2.7l4.8,5.2h-4.8v7.8h-2.8v-7.8l-3.8,0l3.8-5.2V7.7h-2.9L25.6,2z M47.5,2l4.2,5.7h-3.3v2.7l3.8,5.2l-3.8,0l0.4,7.8h-2.8v-7.8H41l4.8-5.2V7.7h-3.7L47.5,2z M66.2,2l5.4,5.7h-3.7v2.7l4.8,5.2h-4.8v7.8H65v-7.8l-3.8,0l3.8-5.2V7.7h-2.9L66.2,2zM87.4,2l4.8,5.7h-2.9v3.1l3.8,4.8l-3.8,0v7.8h-2.8v-7.8h-4.8l4.8-4.8V7.7h-3.7L87.4,2z M107.3,2l5.4,5.7h-3.7v2.7l4.8,5.2h-4.8v7.8H106v-7.8l-3.8,0l3.8-5.2V7.7h-2.9L107.3,2z\"/>",
        true,
        Some("0 0 123 26"),
        false,
    ),
    (
        "planes_tribal",
        "<path d=\"M29.6,10.3l2.1,2.2l-3.6,3.3h7v2.9h-7l3.6,3.5l-2.1,1.7l-5.2-5.2h-5.8v-2.9h5.8L29.6,10.3z M70.9,9.6l2.1,1.7l-3.6,3.5h7v2.9h-7l3.6,3.3l-2.1,2.2l-5.2-5.5h-5.8v-2.9h5.8L70.9,9.6z M111.5,9.6l2.1,1.7l-3.6,3.5h7v2.9h-7l3.6,3.3l-2.1,2.2l-5.2-5.5h-5.8v-2.9h5.8L111.5,9.6z M50.2,2.7l2.1,1.7l-3.6,3.5h7v2.9h-7l3.6,3.3l-2.1,2.2L45,10.7h-5.8V7.9H45L50.2,2.7z M11,2l2.1,1.7L9.6,7.2h7V10h-7l3.6,3.3L11,15.5L5.8,10H0V7.2h5.8L11,2z M91.5,2l2.1,2.2l-3.6,3.3h7v2.9h-7l3.6,3.5l-2.1,1.7l-5.2-5.2h-5.8V7.5h5.8L91.5,2z\"/>",
        true,
        Some("0 0 121 26"),
        false,
    ),
    (
        "x_tribal",
        "<path d=\"M10.7,6l2.5,2.6l-4,4.3l4,5.4l-2.5,1.9l-4.5-5.2l-3.9,4.2L0.7,17L4,13.1L0,8.6l2.3-1.3l3.9,3.9L10.7,6z M23.9,6.6l4.2,4.5L32,7.2l2.3,1.3l-4,4.5l3.2,3.9L32,19.1l-3.9-3.3l-4.5,4.3l-2.5-1.9l4.4-5.1l-4.2-3.9L23.9,6.6zM73.5,6L76,8.6l-4,4.3l4,5.4l-2.5,1.9l-4.5-5.2l-3.9,4.2L63.5,17l4.1-4.7L63.5,8l2.3-1.3l4.1,3.6L73.5,6z M94,6l2.5,2.6l-4,4.3l4,5.4L94,20.1l-3.9-5l-3.9,4.2L84,17l3.2-3.9L84,8.6l2.3-1.3l3.2,3.9L94,6z M106.9,6l4.5,5.1l3.9-3.9l2.3,1.3l-4,4.5l3.2,3.9l-1.6,2.1l-3.9-4.2l-4.5,5.2l-2.5-1.9l4-5.4l-4-4.3L106.9,6z M53.1,6l2.5,2.6l-4,4.3l4,4.6l-2.5,1.9l-4.5-4.5l-3.5,4.5L43.1,17l3.2-3.9l-4-4.5l2.3-1.3l3.9,3.9L53.1,6z\"/>",
        true,
        Some("0 0 126 26"),
        false,
    ),
    (
        "zigzag_tribal",
        "<polygon points=\"0,14.4 0,21 11.5,12.4 21.3,20 30.4,11.1 40.3,20 51,12.4 60.6,20 69.6,11.1 79.3,20 90.1,12.4 99.6,20 109.7,11.1 120,21 120,14.4 109.7,5 99.6,13 90.1,5 79.3,14.5 71,5.7 60.6,12.4 51,5 40.3,14.5 31.1,5 21.3,13 11.5,5 \t\"/>",
        true,
        Some("0 0 120 26"),
        false,
    ),
];

/// `build_svg()`: the pattern's SVG, none for a line divider.
fn pattern(settings: &Settings<'_>, wp: &dyn Wp) -> Option<String> {
    let style = settings.get("style");
    if settings.get("separator_type").as_str() != Some("pattern") {
        return None;
    }
    // The pattern type shows only for these styles, so one is found.
    let style = style.to_php_string();
    PATTERNS
        .iter()
        .find(|p| p.0 == style)
        .map(|(_, shape, keep, view_box, line)| {
            let mut attributes = Attributes::default();
            attributes.add(
                "preserveAspectRatio",
                [if *keep { "xMidYMid meet" } else { "none" }],
            );
            attributes.add("overflow", ["visible"]);
            attributes.add("height", ["100%"]);
            attributes.add("viewBox", [view_box.unwrap_or("0 0 24 24")]);
            if *line {
                attributes.add("fill", ["none"]);
                attributes.add("stroke", ["black"]);
                attributes.add(
                    "stroke-width",
                    [settings.get("weight").get("size").to_php_string()],
                );
                attributes.add("stroke-linecap", ["square"]);
                attributes.add("stroke-miterlimit", ["10"]);
            } else {
                attributes.add("fill", ["black"]);
                attributes.add("stroke", ["none"]);
            }
            format!(
                "<svg xmlns=\"http://www.w3.org/2000/svg\" {}>{shape}</svg>",
                attributes.render(wp)
            )
        })
}

fn divider(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let look = settings.get("look");
    let icon = settings.get("icon");
    let text = settings.get("text");
    let mut wrapper = Attributes::default();
    wrapper.add("class", ["elementor-divider"]);
    if let Some(svg) = pattern(settings, wp) {
        let uri = svg
            .replace('<', "%3C")
            .replace('>', "%3E")
            .replace('"', "'")
            .replace('#', "%23");
        wrapper.add(
            "style",
            [format!(
                "--divider-pattern-url: url(\"data:image/svg+xml,{uri}\");"
            )],
        );
    }
    // A shown icon is never empty: an empty saved one takes the default.
    let element = if look.identical(&"line_icon".into()) {
        format!(
            "\t\t\t\t<div class=\"elementor-icon elementor-divider__element\">\n\t\t\t\t\t{}</div>\n\t\t\t",
            icons::hidden(icon, wp)?
        )
    } else if look.identical(&"line_text".into()) && !text.is_empty() {
        let tag = html_tag(settings.get("html_tag"));
        format!(
            "\t\t\t\t<{tag} class=\"elementor-divider__text elementor-divider__element\">\n\t\t\t\t{}\t\t\t\t</{tag}>\n\t\t\t",
            text.to_php_string()
        )
    } else {
        String::new()
    };
    Ok(format!(
        "\t\t<div {}>\n\t\t\t<span class=\"elementor-divider-separator\">\n\t\t\t{element}\t\t\t</span>\n\t\t</div>\n\t\t",
        wrapper.render(wp)
    ))
}

fn icon(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let icon = settings.get("selected_icon");
    if icon.get("value").is_empty() {
        return Ok(String::new());
    }
    old_icon(settings)?;
    let mut attributes = Attributes::default();
    attributes.add("class", ["elementor-icon"]);
    let animation = settings.get("hover_animation");
    if !animation.is_empty() {
        attributes.add(
            "class",
            [format!("elementor-animation-{}", animation.to_php_string())],
        );
    }
    let link = settings.get("link");
    let tag = if link.get("url").is_empty() {
        "div"
    } else {
        attributes.link(link, wp)?;
        "a"
    };
    Ok(format!(
        "\t\t<div class=\"elementor-icon-wrapper\">\n\t\t\t<{tag} {}>\n\t\t\t{}\t\t\t</{tag}>\n\t\t</div>\n\t\t",
        attributes.render(wp),
        icons::hidden(icon, wp)?
    ))
}

#[cfg(test)]
mod tests;
