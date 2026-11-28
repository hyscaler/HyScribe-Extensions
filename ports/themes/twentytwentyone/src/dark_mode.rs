// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Twenty_Twenty_One_Dark_Mode`: the switch, its styles and scripts, its
//! Customizer setting, control and partial, and the `<html>` class. The
//! Colors section's new title, the notice control (a custom control),
//! the block editor's body class and the privacy policy text wait for the
//! SDK.

use alloc::string::String;
use alloc::vec::Vec;

use askama::Template;
use hyscribe_sdk::assets::{self, AssetKind};
use hyscribe_sdk::customize::{self, CustomizeKind};
use hyscribe_sdk::{Value, json, page};

use crate::{
    Answer, Cb, all, asset, background_luminance, bytes, bytes_value, colors, enqueue, esc_html__,
    first, is, mod_or, php_string, text, truthy, why,
};

pub(crate) mod toggler;

/// The switch's theme mods, read together: whether the visitor's
/// preference is respected, and the background colour's luminance.
fn mods() -> Result<(bool, i64), String> {
    let read: Result<Vec<Value>, String> = [
        mod_or("respect_user_color_preference", Value::Bool(false)),
        mod_or("background_color", text(colors::DEFAULT_BACKGROUND)),
    ]
    .into_iter()
    .collect();
    let mut read = read?.into_iter();
    let respect = truthy(&read.next().unwrap_or(Value::Null));
    let background = php_string(&read.next().unwrap_or(Value::Null));
    Ok((respect, colors::luminance(&background)))
}

/// `switch_should_render()`, the global `$is_IE` asked of the host as a
/// conditional of that name: the background's luminance when it renders.
fn rendering() -> Result<Option<i64>, String> {
    let (respect, luminance) = mods()?;
    Ok((respect && !is("$is_IE", &[])? && 127 <= luminance).then_some(luminance))
}

fn should_render() -> Result<bool, String> {
    rendering().map(|luminance| luminance.is_some())
}

const EDITOR_COLORS: &str = ".is-dark-theme.is-dark-theme .editor-styles-wrapper { --global--color-background: var(--global--color-dark-gray); --global--color-primary: var(--global--color-light-gray); --global--color-secondary: var(--global--color-light-gray); --button--color-text: var(--global--color-background); --button--color-text-hover: var(--global--color-secondary); --button--color-text-active: var(--global--color-secondary); --button--color-background: var(--global--color-secondary); --button--color-background-active: var(--global--color-background); --global--color-border: #9ea1a7; --table--stripes-border-color: rgba(240, 240, 240, 0.15); --table--stripes-background-color: rgba(240, 240, 240, 0.15); }";

/// `editor_custom_color_variables()`, on `enqueue_block_assets` in the
/// admin only, where PHP adds it.
pub(crate) fn editor(_: Vec<Value>) -> Answer {
    if !is("is_admin", &[])? {
        return Ok(Value::Null);
    }
    let Some(luminance) = rendering()? else {
        return Ok(Value::Null);
    };
    let mut done = Vec::new();
    // A switch that renders respects the preference already.
    if luminance > 127 {
        let handle = "twenty-twenty-one-custom-color-overrides";
        done.push(assets::add_inline(
            AssetKind::Style,
            handle,
            EDITOR_COLORS,
            false,
        ));
    }
    let toggle = "twentytwentyone-dark-mode-support-toggle";
    done.push(enqueue(&asset(
        AssetKind::Script,
        toggle,
        "assets/js/dark-mode-toggler.js",
        &[],
        "true",
    )));
    let support = "twentytwentyone-editor-dark-mode-support";
    let src = "assets/js/editor-dark-mode-support.js";
    done.push(enqueue(&asset(
        AssetKind::Script,
        support,
        src,
        &[toggle],
        "true",
    )));
    all(done).map(|()| Value::Null)
}

/// `enqueue_scripts()`, on `wp_enqueue_scripts`.
pub(crate) fn style(_: Vec<Value>) -> Answer {
    if !should_render()? {
        return Ok(Value::Null);
    }
    let src = match is("is_rtl", &[])? {
        true => "assets/css/style-dark-mode-rtl.css",
        false => "assets/css/style-dark-mode.css",
    };
    let style = asset(
        AssetKind::Style,
        "tt1-dark-mode",
        src,
        &["twenty-twenty-one-style"],
        "all",
    );
    enqueue(&style).map(|()| Value::Null).map_err(why)
}

/// `customize_controls_enqueue_scripts()`.
pub(crate) fn controls_script(_: Vec<Value>) -> Answer {
    if !should_render()? {
        return Ok(Value::Null);
    }
    let deps = [
        "customize-base",
        "customize-controls",
        "underscore",
        "jquery",
        "twentytwentyone-customize-helpers",
    ];
    let script = asset(
        AssetKind::Script,
        "twentytwentyone-customize-controls",
        "assets/js/customize.js",
        &deps,
        "true",
    );
    enqueue(&script).map(|()| Value::Null).map_err(why)
}

/// `customizer_controls()`, on `customize_register`.
pub(crate) fn controls(_: Vec<Value>) -> Answer {
    let capability = json::string("edit_theme_options");
    let link = hyscribe_sdk::i18n::translate(
        "https://wordpress.org/documentation/article/twenty-twenty-one/#dark-mode-support",
    );
    let link = bytes("esc_url", &[text(&link)])?;
    let learn = hyscribe_sdk::i18n::translate(
        "Dark Mode is a device setting. If a visitor to your site requests it, your site will be shown with a dark background and light text. <a href=\"%s\">Learn more about Dark Mode.</a>",
    );
    let button = hyscribe_sdk::i18n::translate(
        "Dark Mode can also be turned on and off with a button that you can find in the bottom corner of the page.",
    );
    let description = [
        "<p>",
        &learn.replacen("%s", &String::from_utf8_lossy(&link), 1),
        "</p><p>",
        &button,
        "</p>",
    ]
    .concat();
    let control = json::object(&[
        ("type", "\"checkbox\""),
        ("section", "\"colors\""),
        ("label", &json::string(&esc_html__("Dark Mode support"))),
        ("priority", "110"),
        ("description", &json::string(&description)),
    ]);
    let partial = json::object(&[
        ("selector", "\"#dark-mode-toggler\""),
        ("container_inclusive", "true"),
    ]);
    all([
        customize::add(
            CustomizeKind::Setting,
            "respect_user_color_preference_notice",
            &json::object(&[("capability", &capability), ("default", "\"\"")]),
            &[("sanitize_callback", Cb::EmptyString.into())],
        ),
        customize::add(
            CustomizeKind::Setting,
            "respect_user_color_preference",
            &json::object(&[("capability", &capability), ("default", "false")]),
            &[("sanitize_callback", Cb::SanitizeBool.into())],
        ),
        customize::add(
            CustomizeKind::Control,
            "respect_user_color_preference",
            &control,
            &[("active_callback", Cb::DarkModeActive.into())],
        ),
        customize::add(
            CustomizeKind::Partial,
            "background_color",
            &partial,
            &[("render_callback", Cb::PartialSwitch.into())],
        ),
    ])
    .map(|()| Value::Null)
}

/// The respect_user_color_preference setting's sanitizer: `(bool) $value`.
pub(crate) fn sanitize_bool(args: Vec<Value>) -> Answer {
    Ok(Value::Bool(truthy(&first(args))))
}

/// The dark mode control's `active_callback`: a light background.
pub(crate) fn control_active(_: Vec<Value>) -> Answer {
    background_luminance().map(|luminance| Value::Bool(127 < luminance))
}

/// The background colour partial's `render_callback`: the switch, hidden
/// where it should not render.
pub(crate) fn partial(_: Vec<Value>) -> Answer {
    let hidden = !should_render()?;
    the_html(hidden).map(|html| bytes_value(&html))
}

/// `html_classes()`, on `twentytwentyone_html_classes`: which, as PHP's,
/// answers its class in place of the classes it was given.
pub(crate) fn html_classes(args: Vec<Value>) -> Answer {
    let classes = first(args);
    // A switch that renders respects the preference over a light background.
    if !should_render()? {
        return Ok(classes);
    }
    let class = match truthy(&classes) {
        true => " respect-color-scheme-preference",
        false => "respect-color-scheme-preference",
    };
    Ok(text(class))
}

/// `the_switch()`, on `wp_footer`.
pub(crate) fn switch(_: Vec<Value>) -> Answer {
    if !should_render()? {
        return Ok(Value::Null);
    }
    let html = the_html(false)?;
    let uri = bytes("get_template_directory_uri", &[])?;
    let uri = String::from_utf8_lossy(&uri);
    let path = "assets/js/dark-mode-toggler.js";
    let src = [uri.trim_end_matches(['/', '\\']), "/", path].concat();
    let src = bytes("esc_url_raw", &[text(&src)])?;
    let js = [
        toggler::TOGGLER,
        "\n//# sourceURL=",
        &String::from_utf8_lossy(&src),
    ]
    .concat();
    let script = bytes("wp_print_inline_script_tag", &[text(&js)])?;
    Ok(bytes_value(&[html, script].concat()))
}

#[derive(Template)]
#[template(path = "dark-mode.html")]
struct Switch {
    attrs: Vec<(&'static str, &'static str)>,
    label_before: String,
    label_after: String,
    side: &'static str,
    off: String,
    on: String,
    editor: bool,
}

/// `the_html( $attrs )`, `hidden` adding `style="display:none;"`.
fn the_html(hidden: bool) -> Result<Vec<u8>, String> {
    let mut attrs = Vec::from([
        ("id", "dark-mode-toggler"),
        ("class", "fixed-bottom"),
        ("aria-pressed", "false"),
        ("onClick", "toggleDarkMode()"),
    ]);
    if hidden {
        attrs.push(("style", "display:none;"));
    }
    let label = hyscribe_sdk::i18n::translate("Dark Mode: %s");
    let (before, after) = label.split_once("%s").unwrap_or((&label, ""));
    let side = match is("is_rtl", &[])? {
        true => "right",
        false => "left",
    };
    let switch = Switch {
        attrs,
        label_before: before.into(),
        label_after: after.into(),
        side,
        off: hyscribe_sdk::i18n::translate("Off"),
        on: hyscribe_sdk::i18n::translate("On"),
        editor: is("is_admin", &[])? || is("wp_is_json_request", &[])?,
    };
    page::render(&switch)
}
