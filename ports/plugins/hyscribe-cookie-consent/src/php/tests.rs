// SPDX-License-Identifier: AGPL-3.0-or-later

//! The functions over the corpus PHP answered (`reference/functions.php`).

use super::*;
use crate::tests::{Native, replay};

fn text(value: &Json) -> &str {
    value.str().expect("a string")
}

fn string(text: String) -> Json {
    Json::Str(text)
}

#[test]
fn text_fields_are_cleaned_as_php_cleans_them() {
    replay("sanitize_text_field", |v| {
        string(sanitize_text_field(&Native, text(v)))
    });
    replay("sanitize_textarea_field", |v| {
        string(sanitize_textarea_field(&Native, text(v)))
    });
    replay("cky_sanitize_text", |v| sanitize_text(&Native, v));
}

#[test]
fn flags_and_colors_are_read_as_php_reads_them() {
    replay("cky_sanitize_bool", |v| Json::Bool(sanitize_bool(v)));
    replay("sanitize_hex_color", |v| {
        sanitize_hex_color(text(v)).map_or(Json::Null, string)
    });
    replay("cky_sanitize_color", |v| sanitize_color(&Native, v));
}

#[test]
fn strings_are_converted_as_php_converts_them() {
    replay("stripslashes", |v| string(stripslashes(text(v))));
    replay("absint", |v| Json::Num(absint(v).to_string()));
    replay("html_entity_decode", |v| {
        string(html_entity_decode(text(v)))
    });
    replay("sanitize_title", |v| string(sanitize_title(text(v))));
    replay("cky_kses", |v| string(kses(text(v))));
}
