// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Twenty_Twenty_One_SVG_Icons`'s interface icons and `get_svg()`, which
//! `twenty_twenty_one_get_icon_svg()` calls; the icons derive from the
//! WordPress Icons Library (GPL-2.0-or-later).

use alloc::format;
use alloc::string::String;

/// The `ui` group, each icon after its opening `<svg `.
const UI: [(&str, &str); 6] = [
    (
        "arrow_right",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="m4 13v-2h12l-4-4 1-2 7 7-7 7-1-2 4-4z" fill="currentColor"/></svg>"#,
    ),
    (
        "arrow_left",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M20 13v-2H8l4-4-1-2-7 7 7 7 1-2-4-4z" fill="currentColor"/></svg>"#,
    ),
    (
        "close",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M12 10.9394L5.53033 4.46973L4.46967 5.53039L10.9393 12.0001L4.46967 18.4697L5.53033 19.5304L12 13.0607L18.4697 19.5304L19.5303 18.4697L13.0607 12.0001L19.5303 5.53039L18.4697 4.46973L12 10.9394Z" fill="currentColor"/></svg>"#,
    ),
    (
        "menu",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M4.5 6H19.5V7.5H4.5V6ZM4.5 12H19.5V13.5H4.5V12ZM19.5 18H4.5V19.5H19.5V18Z" fill="currentColor"/></svg>"#,
    ),
    (
        "plus",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M18 11.2h-5.2V6h-1.6v5.2H6v1.6h5.2V18h1.6v-5.2H18z" fill="currentColor"/></svg>"#,
    ),
    (
        "minus",
        r#"viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M6 11h12v2H6z" fill="currentColor"/></svg>"#,
    ),
];

/// `twenty_twenty_one_get_icon_svg( 'ui', $icon, $size )`: empty for an
/// icon it does not have.
pub fn ui(icon: &str, size: u32) -> String {
    UI.iter()
        .find(|(name, _)| *name == icon)
        .map_or_else(String::new, |(_, rest)| {
            format!("<svg class=\"svg-icon\" width=\"{size}\" height=\"{size}\" aria-hidden=\"true\" role=\"img\" focusable=\"false\" {rest}")
        })
}
