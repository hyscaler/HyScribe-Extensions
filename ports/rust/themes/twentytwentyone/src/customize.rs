// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Twenty_Twenty_One_Customize`: the site title and tagline partials, the
//! title and tagline setting, the excerpt section and setting, and the
//! Customizer's scripts. Changing core's settings (`blogname` and
//! `blogdescription` to `postMessage`) and the background colour's custom
//! control wait for the SDK.

use alloc::vec::Vec;

use hyscribe_sdk::assets::AssetKind;
use hyscribe_sdk::customize::{self, CustomizeKind};
use hyscribe_sdk::{Value, json};

use crate::{Answer, Cb, all, asset, bytes, bytes_value, enqueue, esc_html__, first, text};

/// `Twenty_Twenty_One_Customize::register()`, on `customize_register`.
pub(crate) fn register(_: Vec<Value>) -> Answer {
    let partial = |selector: &str| json::object(&[("selector", &json::string(selector))]);
    let capability = json::string("edit_theme_options");
    let title_control = json::object(&[
        ("type", "\"checkbox\""),
        ("section", "\"title_tagline\""),
        (
            "label",
            &json::string(&esc_html__("Display Site Title & Tagline")),
        ),
    ]);
    let section = json::object(&[
        ("title", &json::string(&esc_html__("Excerpt Settings"))),
        ("priority", "120"),
    ]);
    let choices = json::object(&[
        ("excerpt", &json::string(&esc_html__("Summary"))),
        ("full", &json::string(&esc_html__("Full text"))),
    ]);
    let excerpt_control = json::object(&[
        ("type", "\"radio\""),
        ("section", "\"excerpt_settings\""),
        (
            "label",
            &json::string(&esc_html__("On Archive Pages, posts show:")),
        ),
        ("choices", &choices),
    ]);
    all([
        customize::add(
            CustomizeKind::Partial,
            "blogname",
            &partial(".site-title"),
            &[("render_callback", Cb::PartialBlogname.into())],
        ),
        customize::add(
            CustomizeKind::Partial,
            "blogdescription",
            &partial(".site-description"),
            &[("render_callback", Cb::PartialBlogdescription.into())],
        ),
        customize::add(
            CustomizeKind::Setting,
            "display_title_and_tagline",
            &json::object(&[("capability", &capability), ("default", "true")]),
            &[("sanitize_callback", Cb::SanitizeCheckbox.into())],
        ),
        customize::add(
            CustomizeKind::Control,
            "display_title_and_tagline",
            &title_control,
            &[],
        ),
        customize::add(CustomizeKind::Section, "excerpt_settings", &section, &[]),
        customize::add(
            CustomizeKind::Setting,
            "display_excerpt_or_full_post",
            &json::object(&[("capability", &capability), ("default", "\"excerpt\"")]),
            &[("sanitize_callback", Cb::SanitizeExcerpt.into())],
        ),
        customize::add(
            CustomizeKind::Control,
            "display_excerpt_or_full_post",
            &excerpt_control,
            &[],
        ),
    ])
    .map(|()| Value::Null)
}

/// `Twenty_Twenty_One_Customize::sanitize_checkbox()`.
pub(crate) fn sanitize_checkbox(args: Vec<Value>) -> Answer {
    Ok(Value::Bool(first(args) == Value::Bool(true)))
}

/// The display_excerpt_or_full_post setting's sanitizer.
pub(crate) fn sanitize_excerpt(args: Vec<Value>) -> Answer {
    let value = first(args);
    Ok(match value == text("excerpt") || value == text("full") {
        true => value,
        false => text("excerpt"),
    })
}

/// `partial_blogname()`: `bloginfo( 'name' )`.
pub(crate) fn partial_blogname(_: Vec<Value>) -> Answer {
    bytes("bloginfo", &[text("name")]).map(|name| bytes_value(&name))
}

/// `partial_blogdescription()`: `bloginfo( 'description' )`.
pub(crate) fn partial_blogdescription(_: Vec<Value>) -> Answer {
    bytes("bloginfo", &[text("description")]).map(|name| bytes_value(&name))
}

/// `twentytwentyone_customize_preview_init()`, on `customize_preview_init`.
pub(crate) fn preview_scripts(_: Vec<Value>) -> Answer {
    let helpers = asset(
        AssetKind::Script,
        "twentytwentyone-customize-helpers",
        "assets/js/customize-helpers.js",
        &[],
        "true",
    );
    let deps = [
        "customize-preview",
        "customize-selective-refresh",
        "jquery",
        "twentytwentyone-customize-helpers",
    ];
    let preview = asset(
        AssetKind::Script,
        "twentytwentyone-customize-preview",
        "assets/js/customize-preview.js",
        &deps,
        "true",
    );
    all([enqueue(&helpers), enqueue(&preview)]).map(|()| Value::Null)
}

/// `twentytwentyone_customize_controls_enqueue_scripts()`, on
/// `customize_controls_enqueue_scripts`.
pub(crate) fn controls_helpers(_: Vec<Value>) -> Answer {
    let helpers = asset(
        AssetKind::Script,
        "twentytwentyone-customize-helpers",
        "assets/js/customize-helpers.js",
        &[],
        "true",
    );
    all([enqueue(&helpers)]).map(|()| Value::Null)
}
