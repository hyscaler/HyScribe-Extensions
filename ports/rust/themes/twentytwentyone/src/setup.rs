// SPDX-License-Identifier: AGPL-3.0-or-later

//! `functions.php`'s setup: theme features, menu locations, the widget
//! area, block styles, styles and scripts, and the custom colours' styles.

use alloc::format;
use alloc::string::String;
use alloc::string::ToString;
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, AssetKind};
use hyscribe_sdk::{SdkError, Value, hooks, json, options, theme};

use crate::{
    Answer, TwentyTwentyOne, all, asset, background_luminance, bytes, colors, enqueue, esc_html__,
    esc_html_x, fonts, is, mod_or, older, php_string, text, truthy, why,
};

/// `twenty_twenty_one_content_width()`, on `after_setup_theme` at 0.
pub(crate) fn content_width(_: Vec<Value>) -> Answer {
    let width =
        hooks::filter::<TwentyTwentyOne>("twenty_twenty_one_content_width", Value::Int(750), &[]);
    let width = width.int().and_then(|n| u32::try_from(n).ok()).unwrap_or(0);
    theme::set_content_width(width)
        .map(|()| Value::Null)
        .map_err(why)
}

/// A JSON object of `entries`, each value a JSON string.
fn strings(entries: &[(&str, &str)]) -> String {
    let quoted: Vec<(&str, String)> = entries
        .iter()
        .map(|(key, value)| (*key, json::string(value)))
        .collect();
    let entries: Vec<(&str, &str)> = quoted.iter().map(|(k, v)| (*k, v.as_str())).collect();
    json::object(&entries)
}

/// A JSON list of the JSON values `items`.
fn list(items: &[String]) -> String {
    format!("[{}]", items.join(","))
}

const FONT_SIZES: [(&str, &str, &str, u32, &str); 7] = [
    ("Extra small", "XS", "Font size", 16, "extra-small"),
    ("Small", "S", "Font size", 18, "small"),
    ("Normal", "M", "Font size", 20, "normal"),
    ("Large", "L", "Font size", 24, "large"),
    ("Extra large", "XL", "Font size", 40, "extra-large"),
    ("Huge", "XXL", "Font size", 96, "huge"),
    ("Gigantic", "XXXL", "Font size", 144, "gigantic"),
];

const PALETTE: [(&str, &str, &str); 10] = [
    ("Black", "black", "#000000"),
    ("Dark gray", "dark-gray", "#28303D"),
    ("Gray", "gray", "#39414D"),
    ("Green", "green", "#D1E4DD"),
    ("Blue", "blue", "#D1DFE4"),
    ("Purple", "purple", "#D1D1E4"),
    ("Red", "red", "#E4D1D1"),
    ("Orange", "orange", "#E4DAD1"),
    ("Yellow", "yellow", "#EEEADD"),
    ("White", "white", "#FFFFFF"),
];

/// The gradients: name, slug, and the palette colours from and to.
const GRADIENTS: [(&str, &str, &str, &str); 8] = [
    ("Purple to yellow", "purple-to-yellow", "#D1D1E4", "#EEEADD"),
    ("Yellow to purple", "yellow-to-purple", "#EEEADD", "#D1D1E4"),
    ("Green to yellow", "green-to-yellow", "#D1E4DD", "#EEEADD"),
    ("Yellow to green", "yellow-to-green", "#EEEADD", "#D1E4DD"),
    ("Red to yellow", "red-to-yellow", "#E4D1D1", "#EEEADD"),
    ("Yellow to red", "yellow-to-red", "#EEEADD", "#E4D1D1"),
    ("Purple to red", "purple-to-red", "#D1D1E4", "#E4D1D1"),
    ("Red to purple", "red-to-purple", "#E4D1D1", "#D1D1E4"),
];

fn font_sizes() -> String {
    let sizes: Vec<String> = FONT_SIZES
        .iter()
        .map(|(name, short, context, size, slug)| {
            let name = json::string(&esc_html__(name));
            let short = json::string(&esc_html_x(short, context));
            let size = size.to_string();
            let slug = json::string(slug);
            json::object(&[
                ("name", &name),
                ("shortName", &short),
                ("size", &size),
                ("slug", &slug),
            ])
        })
        .collect();
    list(&sizes)
}

fn palette() -> String {
    let colors: Vec<String> = PALETTE
        .iter()
        .map(|(name, slug, color)| {
            strings(&[
                ("name", &esc_html__(name)),
                ("slug", slug),
                ("color", color),
            ])
        })
        .collect();
    list(&colors)
}

fn gradients() -> String {
    let gradients: Vec<String> = GRADIENTS
        .iter()
        .map(|(name, slug, from, to)| {
            let gradient = format!("linear-gradient(160deg, {from} 0%, {to} 100%)");
            strings(&[
                ("name", &esc_html__(name)),
                ("gradient", &gradient),
                ("slug", slug),
            ])
        })
        .collect();
    list(&gradients)
}

/// `set_post_thumbnail_size( 1568, 9999 )`. A host that takes no side past
/// 4096 pixels gets a height of 0, which bounds an uncropped size no more.
fn thumbnail_size() -> Result<(), SdkError> {
    let crop = Value::Bool(false);
    theme::set_post_thumbnail_size(1568, 9999, &crop)
        .or_else(|_| theme::set_post_thumbnail_size(1568, 0, &crop))
}

/// `add_editor_style( './assets/css/style-editor.css' )`, without the `./`
/// for a host that takes none.
fn editor_style() -> Result<(), SdkError> {
    theme::add_editor_style(&["./assets/css/style-editor.css"])
        .or_else(|_| theme::add_editor_style(&["assets/css/style-editor.css"]))
}

/// `twenty_twenty_one_setup()`, on `after_setup_theme`; its starter content
/// for the Customizer's preview is not ported.
pub(crate) fn setup(_: Vec<Value>) -> Answer {
    let json = |json: &str| [Value::Json(json.into())];
    let formats = r#"["link","aside","gallery","image","quote","status","video","audio","chat"]"#;
    let html5 = r#"["comment-form","comment-list","gallery","caption","style","script","navigation-widgets"]"#;
    let logo = r#"{"height":100,"width":300,"flex-width":true,"flex-height":true,"unlink-homepage-logo":true}"#;
    let mut done = Vec::new();
    for feature in ["automatic-feed-links", "title-tag"] {
        done.push(theme::add_support(feature, &[]));
    }
    done.push(theme::add_support("post-formats", &json(formats)));
    done.push(theme::add_support("post-thumbnails", &[]));
    done.push(thumbnail_size());
    let primary = esc_html__("Primary menu");
    let footer = esc_html__("Secondary menu");
    done.push(theme::register_nav_menus(&[
        ("primary", &primary),
        ("footer", &footer),
    ]));
    done.push(theme::add_support("html5", &json(html5)));
    done.push(theme::add_support("custom-logo", &json(logo)));
    for feature in [
        "customize-selective-refresh-widgets",
        "wp-block-styles",
        "align-wide",
        "editor-styles",
    ] {
        done.push(theme::add_support(feature, &[]));
    }
    if 127 > background_luminance()? {
        done.push(theme::add_support("dark-editor-style", &[]));
    }
    done.push(editor_style());
    done.push(theme::add_support(
        "editor-font-sizes",
        &json(&font_sizes()),
    ));
    let background = r#"{"default-color":"d1e4dd"}"#;
    done.push(theme::add_support("custom-background", &json(background)));
    done.push(theme::add_support(
        "editor-color-palette",
        &json(&palette()),
    ));
    done.push(theme::add_support(
        "editor-gradient-presets",
        &json(&gradients()),
    ));
    for feature in [
        "responsive-embeds",
        "custom-line-height",
        "link-color",
        "custom-spacing",
        "custom-units",
    ] {
        done.push(theme::add_support(feature, &[]));
    }
    all(done).map(|()| Value::Null)
}

/// `twenty_twenty_one_widgets_init()`, on `widgets_init`.
pub(crate) fn widgets_init(_: Vec<Value>) -> Answer {
    let args = strings(&[
        ("name", &esc_html__("Footer")),
        ("id", "sidebar-1"),
        (
            "description",
            &esc_html__("Add widgets here to appear in your footer."),
        ),
        (
            "before_widget",
            "<section id=\"%1$s\" class=\"widget %2$s\">",
        ),
        ("after_widget", "</section>"),
        ("before_title", "<h2 class=\"widget-title\">"),
        ("after_title", "</h2>"),
    ]);
    theme::register_sidebar(&args)
        .map(|_| Value::Null)
        .map_err(why)
}

/// `twenty_twenty_one_register_block_styles()`, on `init`: none on a host
/// that does not serve block styles yet, whose editor lacks them.
pub(crate) fn block_styles(_: Vec<Value>) -> Answer {
    let styles = [
        ("core/columns", "twentytwentyone-columns-overlap", "Overlap"),
        ("core/cover", "twentytwentyone-border", "Borders"),
        ("core/group", "twentytwentyone-border", "Borders"),
        ("core/image", "twentytwentyone-border", "Borders"),
        ("core/image", "twentytwentyone-image-frame", "Frame"),
        (
            "core/latest-posts",
            "twentytwentyone-latest-posts-dividers",
            "Dividers",
        ),
        (
            "core/latest-posts",
            "twentytwentyone-latest-posts-borders",
            "Borders",
        ),
        ("core/media-text", "twentytwentyone-border", "Borders"),
        ("core/separator", "twentytwentyone-separator-thick", "Thick"),
        (
            "core/social-links",
            "twentytwentyone-social-icons-color",
            "Dark gray",
        ),
    ];
    all(styles.map(|(block, name, label)| {
        theme::register_block_style(
            block,
            &strings(&[("name", name), ("label", &esc_html__(label))]),
        )
        .or_else(|error| older::unserved(&error).then_some(()).ok_or(error))
    }))
    .map(|()| Value::Null)
}

/// `twenty_twenty_one_scripts()`, on `wp_enqueue_scripts`.
pub(crate) fn scripts(_: Vec<Value>) -> Answer {
    let style = asset(
        AssetKind::Style,
        "twenty-twenty-one-style",
        "style.css",
        &[],
        "all",
    );
    let print = asset(
        AssetKind::Style,
        "twenty-twenty-one-print-style",
        "assets/css/print.css",
        &[],
        "print",
    );
    let rtl = assets::add_data(AssetKind::Style, &style.handle, "rtl", "replace");
    let mut done = vec![enqueue(&style), rtl.map(drop), enqueue(&print)];
    if is("is_singular", &[])? && is("comments_open", &[])? {
        let threaded = options::get("thread_comments").map_err(why)?;
        if threaded.as_ref().is_some_and(truthy) {
            done.push(assets::enqueue(AssetKind::Script, "comment-reply"));
        }
    }
    for handle in [
        "twenty-twenty-one-ie11-polyfills-asset",
        "twenty-twenty-one-ie11-polyfills",
    ] {
        done.push(assets::register(&asset(
            AssetKind::Script,
            handle,
            "",
            &[],
            "true",
        )));
    }
    if is("has_nav_menu", &[text("primary")])? {
        let src = "assets/js/primary-navigation.js";
        let handle = "twenty-twenty-one-primary-navigation-script";
        done.push(enqueue(&asset(
            AssetKind::Script,
            handle,
            src,
            &[],
            "false",
        )));
        let deferred = assets::add_data(AssetKind::Script, handle, "strategy", "defer");
        done.push(deferred.map(drop));
    }
    let src = "assets/js/responsive-embeds.js";
    let handle = "twenty-twenty-one-responsive-embeds-script";
    done.push(enqueue(&asset(AssetKind::Script, handle, src, &[], "true")));
    all(done).map(|()| Value::Null)
}

/// `twentytwentyone_block_editor_script()`, on `enqueue_block_editor_assets`.
pub(crate) fn editor_script(_: Vec<Value>) -> Answer {
    let deps = ["wp-blocks", "wp-dom"];
    let script = asset(
        AssetKind::Script,
        "twentytwentyone-editor",
        "assets/js/editor.js",
        &deps,
        "true",
    );
    enqueue(&script).map(|()| Value::Null).map_err(why)
}

/// `twenty_twenty_one_non_latin_languages()`, on `wp_enqueue_scripts`; the
/// filters on its lists of fonts and elements, which are arrays, wait for
/// the SDK to read them.
pub(crate) fn non_latin(_: Vec<Value>) -> Answer {
    let locale = bytes("get_bloginfo", &[text("language")])?;
    let css = fonts::non_latin_css(&String::from_utf8_lossy(&locale));
    if !css.is_empty() {
        assets::add_inline(AssetKind::Style, "twenty-twenty-one-style", &css, false)
            .map_err(why)?;
    }
    Ok(Value::Null)
}

/// `Twenty_Twenty_One_Custom_Colors::custom_color_variables()`, on
/// `wp_enqueue_scripts`.
pub(crate) fn color_variables(_: Vec<Value>) -> Answer {
    let background = php_string(&mod_or(
        "background_color",
        text(colors::DEFAULT_BACKGROUND),
    )?);
    if !colors::is_default(&background) {
        let css = colors::variables(":root{", &background);
        assets::add_inline(AssetKind::Style, "twenty-twenty-one-style", &css, false)
            .map_err(why)?;
    }
    Ok(Value::Null)
}

/// `Twenty_Twenty_One_Custom_Colors::editor_custom_color_variables()`, on
/// `enqueue_block_assets` in the admin only, where PHP adds it.
pub(crate) fn editor_colors(_: Vec<Value>) -> Answer {
    if !is("is_admin", &[])? {
        return Ok(Value::Null);
    }
    let handle = "twenty-twenty-one-custom-color-overrides";
    let style = asset(
        AssetKind::Style,
        handle,
        "assets/css/custom-color-overrides.css",
        &[],
        "all",
    );
    enqueue(&style).map_err(why)?;
    let background = php_string(&mod_or(
        "background_color",
        text(colors::DEFAULT_BACKGROUND),
    )?);
    if !colors::is_default(&background) {
        let css = colors::variables(":root .editor-styles-wrapper{", &background);
        assets::add_inline(AssetKind::Style, handle, &css, false).map_err(why)?;
    }
    Ok(Value::Null)
}
