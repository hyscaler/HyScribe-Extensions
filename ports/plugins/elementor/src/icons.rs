// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Icons_Manager::render_icon()` with Elementor's inline font icons on
//! (`e_font_icon_svg`, on for new sites): an icon as an inline SVG, from
//! `icons/icons.tsv`: Font Awesome Free 5.15.3's icons (CC BY 4.0, by
//! Fonticons, Inc., https://fontawesome.com) and four eicons. Others print
//! as a font icon's tag, as Elementor prints them; uploaded SVGs are refused.

use alloc::format;
use alloc::string::String;

use crate::attributes::Attributes;
use crate::php::Value;
use crate::{Refused, Wp};

/// Each icon: `<file>\t<name>\t<width>\t<height>\t<path>`.
const ICONS: &str = include_str!("icons/icons.tsv");

/// An icon's width, height and path in a table of icons.
fn find<'a>(table: &'a str, file: &str, name: &str) -> Option<(&'a str, &'a str, &'a str)> {
    table.lines().find_map(|line| {
        let mut parts = line.split('\t');
        if parts.next() != Some(file) || parts.next() != Some(name) {
            return None;
        }
        Some((parts.next()?, parts.next()?, parts.next()?))
    })
}

/// `Icons_Manager::try_get_icon_html( $icon, $attributes )`: nothing for an
/// icon without a library.
pub fn render(icon: &Value, attributes: &[(&str, &str)], wp: &dyn Wp) -> Result<String, Refused> {
    let library = icon.get("library");
    if library.is_empty() {
        return Ok(String::new());
    }
    let library = library.to_php_string();
    let value = icon.get("value").to_php_string();
    if library == "svg" {
        return Err(Refused::new("icons of the svg library"));
    }
    let (file, name, key) = if library == "eicons" {
        ("eicons", value.replace("eicon-", ""), value.clone())
    } else if let Some(file) = library.strip_prefix("fa-") {
        // The name after `/fa(.*) fa-/`, as Font_Awesome::get_config() takes it.
        // With text before the first `fa` the name keeps it and is never found.
        let name = value
            .strip_prefix("fa")
            .and_then(|_| value.rsplit_once(" fa-"))
            .map_or_else(String::new, |(_, name)| String::from(name));
        (file, name, value.replace(" fa-", "-"))
    } else {
        ("", String::new(), String::new())
    };
    let mut svg = Attributes::default();
    for (key, value) in attributes {
        svg.add(key, [*value]);
    }
    // An icon without inline data is a font icon's tag, its value its class.
    let Some((width, height, path)) = find(ICONS, file, &name) else {
        svg.add("class", [value]);
        return Ok(format!("<i {}></i>", svg.render(wp)));
    };
    svg.add(
        "class",
        [String::from("e-font-icon-svg"), format!("e-{key}")],
    );
    svg.add("viewBox", [format!("0 0 {width} {height}")]);
    svg.add("xmlns", ["http://www.w3.org/2000/svg"]);
    Ok(format!(
        "<svg {}><path d=\"{}\"></path></svg>",
        svg.render(wp),
        wp.esc_attr(path)
    ))
}

/// `render_icon( $icon, [ 'aria-hidden' => 'true' ] )`, as most widgets
/// print an icon.
pub fn hidden(icon: &Value, wp: &dyn Wp) -> Result<String, Refused> {
    render(icon, &[("aria-hidden", "true")], wp)
}

#[cfg(test)]
mod tests;
