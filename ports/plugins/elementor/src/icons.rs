// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Icons_Manager::render_icon()` with Elementor's inline font icons on
//! (`e_font_icon_svg`, on for new sites): a Font Awesome icon as an inline
//! SVG. Only the icons below are carried, from Font Awesome Free 5.15.3's
//! `json/*.json` in Elementor's archive (icons CC BY 4.0, by Fonticons,
//! Inc., https://fontawesome.com); any other icon is refused.

use alloc::format;
use alloc::string::String;

use crate::attributes::Attributes;
use crate::php::Value;
use crate::{Refused, Wp};

/// Font Awesome icons: the file, the name, the width and height, the path.
const ICONS: [(&str, &str, u32, u32, &str); 4] = [
    (
        "solid",
        "star",
        576,
        512,
        "M259.3 17.8L194 150.2 47.9 171.5c-26.2 3.8-36.7 36.1-17.7 54.6l105.7 103-25 145.5c-4.5 26.3 23.2 46 46.4 33.7L288 439.6l130.7 68.7c23.2 12.2 50.9-7.4 46.4-33.7l-25-145.5 105.7-103c19-18.5 8.5-50.8-17.7-54.6L382 150.2 316.7 17.8c-11.7-23.6-45.6-23.9-57.4 0z",
    ),
    (
        "solid",
        "heart",
        512,
        512,
        "M462.3 62.6C407.5 15.9 326 24.3 275.7 76.2L256 96.5l-19.7-20.3C186.1 24.3 104.5 15.9 49.7 62.6c-62.8 53.6-66.1 149.8-9.9 207.9l193.5 199.8c12.5 12.9 32.8 12.9 45.3 0l193.5-199.8c56.3-58.1 53-154.3-9.8-207.9z",
    ),
    (
        "solid",
        "arrow-right",
        448,
        512,
        "M190.5 66.9l22.2-22.2c9.4-9.4 24.6-9.4 33.9 0L441 239c9.4 9.4 9.4 24.6 0 33.9L246.6 467.3c-9.4 9.4-24.6 9.4-33.9 0l-22.2-22.2c-9.5-9.5-9.3-25 .4-34.3L311.4 296H24c-13.3 0-24-10.7-24-24v-32c0-13.3 10.7-24 24-24h287.4L190.9 101.2c-9.8-9.3-10-24.8-.4-34.3z",
    ),
    (
        "regular",
        "star",
        576,
        512,
        "M528.1 171.5L382 150.2 316.7 17.8c-11.7-23.6-45.6-23.9-57.4 0L194 150.2 47.9 171.5c-26.2 3.8-36.7 36.1-17.7 54.6l105.7 103-25 145.5c-4.5 26.3 23.2 46 46.4 33.7L288 439.6l130.7 68.7c23.2 12.2 50.9-7.4 46.4-33.7l-25-145.5 105.7-103c19-18.5 8.5-50.8-17.7-54.6zM388.6 312.3l23.7 138.4L288 385.4l-124.3 65.3 23.7-138.4-100.6-98 139-20.2 62.2-126 62.2 126 139 20.2-100.6 98z",
    ),
];

/// `Icons_Manager::render_icon( $icon, [ 'aria-hidden' => 'true' ] )`:
/// nothing for an icon without a library.
pub fn render(icon: &Value, wp: &dyn Wp) -> Result<String, Refused> {
    let library = icon.get("library");
    if library.is_empty() {
        return Ok(String::new());
    }
    let library = library.to_php_string();
    let Some(file) = library.strip_prefix("fa-") else {
        return Err(Refused::new(&format!("icons of the {library} library")));
    };
    let value = icon.get("value").to_php_string();
    // The name after `/fa(.*) fa-/`, as Font_Awesome::get_config() takes it.
    let name = value.find("fa").and_then(|start| {
        let at = value.rfind(" fa-").filter(|&at| at >= start + 2)?;
        let (head, _) = value.split_at(at + 4);
        Some(value.replace(head.split_at(start).1, ""))
    });
    let found = name.and_then(|name| ICONS.iter().find(|(f, n, ..)| *f == file && *n == name));
    let Some((_, _, width, height, path)) = found else {
        return Err(Refused::new(&format!("the icon {value}")));
    };
    let mut attributes = Attributes::default();
    attributes.add("aria-hidden", ["true"]);
    attributes.add(
        "class",
        [
            String::from("e-font-icon-svg"),
            format!("e-{}", value.replace(" fa-", "-")),
        ],
    );
    attributes.add("viewBox", [format!("0 0 {width} {height}")]);
    attributes.add("xmlns", ["http://www.w3.org/2000/svg"]);
    Ok(format!(
        "<svg {}><path d=\"{}\"></path></svg>",
        attributes.render(wp),
        wp.esc_attr(path)
    ))
}

#[cfg(test)]
mod tests;
