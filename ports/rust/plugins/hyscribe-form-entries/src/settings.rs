// SPDX-License-Identifier: AGPL-3.0-or-later

//! `CFDB7_Settings` (`inc/settings.php`): the export's delimiter, and the
//! plugin's Submissions link. The section of premium add-ons is not ported.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};

use crate::admin;
use crate::php::{Key, Val};

/// The Settings submenu's slug.
pub const PAGE: &str = "cfdb7-settings";

/// The option group and the page its sections are on.
pub const GROUP: &str = "cfdb7_settings";

/// The option.
pub const OPTION: &str = "cfdb7_csv_delimiter";

/// `sanitize_delimiter()`: a comma, semicolon, pipe or tab, else a comma.
pub fn sanitize(value: &str) -> &str {
    match value {
        "," | ";" | "|" | "\t" => value,
        _ => ",",
    }
}

/// `delimiter_field()` with the option at `value`.
pub fn field(value: &str) -> String {
    let mut options = String::new();
    for (delimiter, label) in [
        (",", "Comma (,)"),
        (";", "Semicolon (;)"),
        ("|", "Pipe (|)"),
    ] {
        let selected = if value == delimiter {
            " selected='selected'"
        } else {
            ""
        };
        options.push_str(&format!(
            "                            <option value=\"{}\" {selected}>\n                    {}                </option>\n",
            esc_attr(delimiter),
            esc_html(label)
        ));
    }
    format!(
        "\n        <select name=\"{OPTION}\">\n{options}                    </select>\n\n        "
    )
}

/// `settings_page()` around what the host prints of its settings.
pub fn page(fields: &str, sections: &str, submit: &str) -> String {
    format!(
        "        <div class=\"wrap\">\n            <h1>CFDB7 Settings</h1>\n\n            <form method=\"post\" action=\"options.php\">\n                {fields}{sections}{submit}            </form>\n        </div>\n        "
    )
}

/// `cfdb7_settings_link()`: Submissions first, as `array_unshift()` puts it,
/// the integer keys numbered again, linking to the page registered as `slug`.
pub fn links(links: &Val, slug: &str) -> Val {
    let first = format!("<a href=\"{}\">Submissions</a>", admin::link(slug, ""));
    let mut entries = Vec::from([(Key::Int(0), Val::Str(first))]);
    let mut next = 1;
    for (key, value) in links.entries() {
        let key = match key {
            Key::Int(_) => {
                next += 1;
                Key::Int(next - 1)
            }
            key => key.clone(),
        };
        entries.push((key, value.clone()));
    }
    Val::Arr(entries)
}

#[cfg(test)]
mod tests;
