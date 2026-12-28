// SPDX-License-Identifier: AGPL-3.0-or-later

//! Twenty Twenty-One 2.9 ported to HyScribe (MVP 10.6, ADR 0023): its
//! `functions.php` (theme features, menu locations, the widget area, its
//! styles and scripts, block styles), the filters and actions of
//! `inc/template-functions.php`, its custom colours, the dark mode switch,
//! its Customizer settings and partials, its template tags and its
//! templates, file for file. What the host does not carry yet is left out
//! and listed in the port's README section.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::theme::{self, TemplateFile};
use hyscribe_sdk::{Plugin, SdkError, Theme, Value, attachments, hooks, json, template, urls};

use crate::members::{member, number, with_member};

pub mod colors;
mod customize;
mod dark_mode;
mod fonts;
mod icons;
mod members;
mod menus;
mod older;
mod setup;
mod tags;
mod templates;

/// `wp_get_theme()->get( 'Version' )`.
pub const VERSION: &str = "2.9";

hyscribe_sdk::callbacks! {
    enum Cb {
        ContentWidth => setup::content_width,
        Setup => setup::setup,
        WidgetsInit => setup::widgets_init,
        BlockStyles => setup::block_styles,
        Scripts => setup::scripts,
        EditorScript => setup::editor_script,
        NonLatin => setup::non_latin,
        ColorVariables => setup::color_variables,
        EditorColors => setup::editor_colors,
        ColorClasses => color_classes,
        BodyClasses => body_classes,
        PostClasses => post_classes,
        Pingback => pingback,
        SupportsJs => supports_js,
        ExcerptMore => excerpt_more,
        ContentMoreLink => content_more_link,
        PostTitle => post_title,
        CommentForm => comment_form_defaults,
        PasswordForm => password_form,
        ImageAttributes => image_attributes,
        SubMenuToggle => menus::sub_menu_toggle,
        SocialIcons => menus::social_icons,
        MenuDescription => menus::description_args,
        CalendarArrows => calendar_arrows,
        EmptyString => empty_string,
        Customize => customize::register,
        SanitizeCheckbox => customize::sanitize_checkbox,
        SanitizeExcerpt => customize::sanitize_excerpt,
        PartialBlogname => customize::partial_blogname,
        PartialBlogdescription => customize::partial_blogdescription,
        DarkModeEditor => dark_mode::editor,
        DarkModeStyle => dark_mode::style,
        DarkModeControlsScript => dark_mode::controls_script,
        DarkModeControls => dark_mode::controls,
        SanitizeBool => dark_mode::sanitize_bool,
        DarkModeActive => dark_mode::control_active,
        PartialSwitch => dark_mode::partial,
        HtmlClasses => dark_mode::html_classes,
        Switch => dark_mode::switch,
        PreviewScripts => customize::preview_scripts,
        ControlsHelpers => customize::controls_helpers,
    }
}

/// The PHP files the theme's templates are, which the host's hierarchy and
/// part lookups pick from.
const FILES: [&str; 33] = [
    "404.php",
    "archive.php",
    "comments.php",
    "footer.php",
    "header.php",
    "image.php",
    "index.php",
    "page.php",
    "search.php",
    "searchform.php",
    "single.php",
    "template-parts/content/content-excerpt.php",
    "template-parts/content/content-none.php",
    "template-parts/content/content-page.php",
    "template-parts/content/content-single.php",
    "template-parts/content/content.php",
    "template-parts/excerpt/excerpt-aside.php",
    "template-parts/excerpt/excerpt-audio.php",
    "template-parts/excerpt/excerpt-chat.php",
    "template-parts/excerpt/excerpt-gallery.php",
    "template-parts/excerpt/excerpt-image.php",
    "template-parts/excerpt/excerpt-link.php",
    "template-parts/excerpt/excerpt-quote.php",
    "template-parts/excerpt/excerpt-status.php",
    "template-parts/excerpt/excerpt-video.php",
    "template-parts/excerpt/excerpt.php",
    "template-parts/footer/footer-widgets.php",
    "template-parts/header/entry-header.php",
    "template-parts/header/excerpt-header.php",
    "template-parts/header/site-branding.php",
    "template-parts/header/site-header.php",
    "template-parts/header/site-nav.php",
    "template-parts/post/author-bio.php",
];

/// The theme.
pub struct TwentyTwentyOne;

type Answer = Result<Value, String>;

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// PHP's truthiness of a value.
pub(crate) fn truthy(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Int(n) => *n != 0,
        Value::Float(f) => *f != 0.0,
        Value::Text(text) => !text.is_empty() && text != "0",
        Value::Json(json) => json != "[]",
    }
}

/// A value as PHP casts it to a string.
pub(crate) fn php_string(value: &Value) -> String {
    match value {
        Value::Text(text) => text.clone(),
        Value::Int(n) => n.to_string(),
        Value::Float(f) => format!("{f}"),
        Value::Bool(true) => "1".into(),
        _ => String::new(),
    }
}

/// `esc_html__( $text, 'twentytwentyone' )`.
pub(crate) fn esc_html__(text: &str) -> String {
    escaped(&hyscribe_sdk::i18n::translate(text))
}

/// `esc_html_x( $text, $context, 'twentytwentyone' )`.
pub(crate) fn esc_html_x(text: &str, context: &str) -> String {
    escaped(&hyscribe_sdk::i18n::translate_with_context(text, context))
}

/// `esc_html( $text )`.
pub(crate) fn escaped(text: &str) -> String {
    String::from_utf8_lossy(&hyscribe_sdk::page::esc_html(text.as_bytes())).to_string()
}

/// Bytes as a value that crosses: text, lossy where they are not UTF-8.
pub(crate) fn bytes_value(bytes: &[u8]) -> Value {
    Value::Text(String::from_utf8_lossy(bytes).to_string())
}

/// The host's `answer`, or `older`'s where the host does not serve the call.
fn served<T>(
    answer: Result<T, SdkError>,
    older: impl FnOnce() -> Option<Result<T, String>>,
) -> Result<T, String> {
    answer.or_else(|error| {
        let made = older::unserved(&error).then(older).flatten();
        made.unwrap_or_else(|| Err(why(error)))
    })
}

/// A tag that answers bytes.
pub(crate) fn bytes(name: &str, args: &[Value]) -> Result<Vec<u8>, String> {
    served(template::print(name, args), || older::printed(name, args))
}

/// `get_the_title()` of the global post. A title is only empty where the
/// host ran no filter of the theme's over it, so [`post_title`] answers.
pub(crate) fn get_the_title() -> Result<Vec<u8>, String> {
    let title = bytes("get_the_title", &[])?;
    match title.is_empty() {
        true => post_title(vec![text("")]).map(|title| php_string(&title).into_bytes()),
        false => Ok(title),
    }
}

/// `the_title( $before, $after )`, its title as [`get_the_title`]'s.
pub(crate) fn the_title(before: &str, after: &str) -> Result<Vec<u8>, String> {
    let printed = bytes("the_title", &[text(before), text(after)])?;
    if !printed.is_empty() {
        return Ok(printed);
    }
    let title = get_the_title()?;
    let around = [before.as_bytes(), &title, after.as_bytes()];
    Ok(match title.is_empty() {
        true => title,
        false => around.concat(),
    })
}

/// A conditional tag.
pub(crate) fn is(name: &str, args: &[Value]) -> Result<bool, String> {
    served(template::is(name, args), || older::conditional(name))
}

/// A tag that answers a value.
pub(crate) fn get(name: &str, args: &[Value]) -> Answer {
    served(template::get(name, args), || older::value(name, args))
}

pub(crate) fn text(text: &str) -> Value {
    Value::Text(text.into())
}

/// `get_theme_mod( $name, $default )`, `None` read as the default.
pub(crate) fn mod_or(name: &str, default: Value) -> Answer {
    let held = theme::get_mod(name, Some(&default)).map_err(why)?;
    Ok(held.unwrap_or(default))
}

/// `get_theme_mod( 'background_color', 'D1E4DD' )`'s luminance.
pub(crate) fn background_luminance() -> Result<i64, String> {
    let background = mod_or("background_color", text(colors::DEFAULT_BACKGROUND))?;
    Ok(colors::luminance(&php_string(&background)))
}

/// The first error of calls that were all made, as PHP makes them all.
pub(crate) fn all(results: impl IntoIterator<Item = Result<(), SdkError>>) -> Result<(), String> {
    let results: Vec<Result<(), SdkError>> = results.into_iter().collect();
    results
        .into_iter()
        .find_map(Result::err)
        .map_or(Ok(()), |error| Err(why(error)))
}

/// A script or style of the package's `public/`, at the theme's version.
pub(crate) fn asset(
    kind: AssetKind,
    handle: &str,
    src: &str,
    deps: &[&str],
    placement: &str,
) -> Asset {
    Asset {
        kind,
        handle: handle.into(),
        src: src.into(),
        deps: deps.iter().map(|dep| (*dep).into()).collect(),
        version: Some(VERSION.into()),
        placement: placement.into(),
    }
}

/// `wp_enqueue_script()` or `wp_enqueue_style()` with a source: registered,
/// then enqueued.
pub(crate) fn enqueue(asset: &Asset) -> Result<(), SdkError> {
    assets::register(asset).and_then(|()| assets::enqueue(asset.kind, &asset.handle))
}

/// `$classes[] = ...` on a filter's list of classes, as JSON.
fn appended(classes: Value, added: &[&str]) -> Value {
    match classes {
        Value::Json(list) if list.ends_with(']') => {
            let mut list = list;
            list.pop();
            for class in added {
                if !list.ends_with('[') {
                    list.push(',');
                }
                list.push_str(&json::string(class));
            }
            list.push(']');
            Value::Json(list)
        }
        other => other,
    }
}

pub(crate) fn first(args: Vec<Value>) -> Value {
    args.into_iter().next().unwrap_or(Value::Null)
}

/// `Twenty_Twenty_One_Custom_Colors::body_class()`.
fn color_classes(args: Vec<Value>) -> Answer {
    let classes = colors::body_classes(background_luminance()?);
    Ok(appended(first(args), &classes))
}

/// `twenty_twenty_one_body_classes()`.
fn body_classes(args: Vec<Value>) -> Answer {
    let mut classes = vec!["no-js"];
    classes.push(if is("is_singular", &[])? {
        "singular"
    } else {
        "hfeed"
    });
    if is("has_nav_menu", &[text("primary")])? {
        classes.push("has-main-navigation");
    }
    if !is("is_active_sidebar", &[text("sidebar-1")])? {
        classes.push("no-widgets");
    }
    Ok(appended(first(args), &classes))
}

/// `twenty_twenty_one_post_classes()`.
fn post_classes(args: Vec<Value>) -> Answer {
    Ok(appended(first(args), &["entry"]))
}

/// `twenty_twenty_one_pingback_header()`, on `wp_head`.
fn pingback(_: Vec<Value>) -> Answer {
    if !(is("is_singular", &[])? && is("pings_open", &[])?) {
        return Ok(Value::Null);
    }
    let url = bytes("get_bloginfo", &[text("pingback_url")])?;
    let url = bytes("esc_url", &[bytes_value(&url)])?;
    let link = [&b"<link rel=\"pingback\" href=\""[..], &url, b"\">"].concat();
    Ok(bytes_value(&link))
}

/// `twenty_twenty_one_supports_js()`, on `wp_footer`.
fn supports_js(_: Vec<Value>) -> Answer {
    let js =
        "document.body.classList.remove('no-js');\n//# sourceURL=twenty_twenty_one_supports_js";
    bytes("wp_print_inline_script_tag", &[text(js)]).map(|tag| bytes_value(&tag))
}

/// `twenty_twenty_one_continue_reading_text()`.
pub(crate) fn continue_reading_text() -> Result<String, String> {
    let title = get_the_title()?;
    let title = match title.is_empty() {
        true => String::new(),
        false => format!(
            "<span class=\"screen-reader-text\">{}</span>",
            String::from_utf8_lossy(&title)
        ),
    };
    Ok(esc_html__("Continue reading %s").replacen("%s", &title, 1))
}

/// `esc_url( get_permalink() )`, as text.
pub(crate) fn permalink() -> Result<String, String> {
    let link = bytes("get_permalink", &[])?;
    let url = bytes("esc_url", &[bytes_value(&link)])?;
    Ok(String::from_utf8_lossy(&url).to_string())
}

/// `twenty_twenty_one_continue_reading_link_excerpt()`, on `excerpt_more`.
fn excerpt_more(_: Vec<Value>) -> Answer {
    if is("is_admin", &[])? {
        return Ok(Value::Null);
    }
    let link = format!(
        "&hellip; <a class=\"more-link\" href=\"{}\">{}</a>",
        permalink()?,
        continue_reading_text()?
    );
    Ok(Value::Text(link))
}

/// `the_excerpt()`. One ending in WordPress's own mark was made by a host
/// that does not run `excerpt_more`, whose link goes there.
pub(crate) fn the_excerpt() -> Result<Vec<u8>, String> {
    let printed = bytes("the_excerpt", &[])?;
    let Some(cut) = printed.strip_suffix(b" [&hellip;]</p>\n".as_slice()) else {
        return Ok(printed);
    };
    let more = php_string(&excerpt_more(Vec::new())?);
    Ok([cut, more.as_bytes(), b"</p>\n"].concat())
}

/// `twenty_twenty_one_continue_reading_link()`, on `the_content_more_link`.
fn content_more_link(_: Vec<Value>) -> Answer {
    if is("is_admin", &[])? {
        return Ok(Value::Null);
    }
    let href = permalink()?;
    let id = php_string(&get("get_the_ID", &[])?);
    let link = format!(
        "<div class=\"more-link-container\"><a class=\"more-link\" href=\"{href}#more-{}\">{}</a></div>",
        escaped(&id),
        continue_reading_text()?
    );
    Ok(Value::Text(link))
}

/// `twenty_twenty_one_post_title()`, on `the_title`.
fn post_title(args: Vec<Value>) -> Answer {
    let title = first(args);
    if is("is_admin", &[])? || title != text("") {
        return Ok(title);
    }
    let untitled = "Added on the front end to posts and pages that are missing titles";
    Ok(Value::Text(esc_html_x("Untitled", untitled)))
}

/// `twenty_twenty_one_change_calendar_nav_arrows()`, on `get_calendar`.
fn calendar_arrows(args: Vec<Value>) -> Answer {
    let calendar = php_string(&first(args));
    let (before, after) = match is("is_rtl", &[])? {
        true => ("arrow_right", "arrow_left"),
        false => ("arrow_left", "arrow_right"),
    };
    let calendar = calendar.replace("&laquo; ", &icons::ui(before, 24));
    Ok(Value::Text(
        calendar.replace(" &raquo;", &icons::ui(after, 24)),
    ))
}

/// `twenty_twenty_one_comment_form_defaults()`, on `comment_form_defaults`:
/// a comment field of five rows.
fn comment_form_defaults(args: Vec<Value>) -> Answer {
    let defaults = first(args);
    let Value::Json(json) = &defaults else {
        return Ok(defaults);
    };
    let field = member(json, "comment_field");
    let rows = field.split_once(" rows=\"").and_then(|(before, rest)| {
        let (_, after) = rest.split_once('"')?;
        Some(format!("{before} rows=\"5\"{after}"))
    });
    Ok(match rows {
        Some(field) => Value::Json(with_member(json, "comment_field", &field)),
        None => defaults,
    })
}

/// `twenty_twenty_one_password_form()`, on `the_password_form`.
fn password_form(args: Vec<Value>) -> Answer {
    let id = match args.get(1) {
        Some(Value::Json(post)) => number(post, "ID"),
        _ => 0,
    };
    let action = urls::site_url("wp-login.php?action=postpass", Some("login_post"));
    let action = bytes("esc_url", &[text(&action.map_err(why)?)])?;
    let context = "Post password form";
    Ok(Value::Text(format!(
        "<p class=\"post-password-message\">{}</p>\n\t<form action=\"{}\" class=\"post-password-form\" method=\"post\">\n\t<label class=\"post-password-form__label\" for=\"pwbox-{id}\">{}</label><input class=\"post-password-form__input\" name=\"post_password\" id=\"pwbox-{id}\" type=\"password\" spellcheck=\"false\" size=\"20\" /><input type=\"submit\" class=\"post-password-form__submit\" name=\"{}\" value=\"{}\" /></form>\n\t",
        esc_html__("This content is password protected. Please enter a password to view."),
        String::from_utf8_lossy(&action),
        esc_html_x("Password", context),
        esc_html_x("Submit", context),
        esc_html_x("Enter", context),
    )))
}

/// The width and height an image of `size` is styled for: the size's own
/// given as two numbers, else the image's, in the metadata of `id`.
fn image_sides(id: u64, size: Option<&Value>) -> Result<(u64, u64), String> {
    if let Some(Value::Json(sides)) = size {
        let mut sides = sides.trim_matches(['[', ']']).split(',');
        let mut side = || sides.next().and_then(|n| n.parse().ok()).unwrap_or(0);
        return Ok((side(), side()));
    }
    let metadata = attachments::metadata(id).map_err(why)?.unwrap_or_default();
    Ok((number(&metadata, "width"), number(&metadata, "height")))
}

/// `twenty_twenty_one_get_attachment_image_attributes()`, on
/// `wp_get_attachment_image_attributes`: the image's proportions as style.
fn image_attributes(args: Vec<Value>) -> Answer {
    let id = match args.get(1) {
        Some(Value::Json(attachment)) => number(attachment, "ID"),
        _ => 0,
    };
    let sides = args.get(2).cloned();
    let attr = first(args);
    let Value::Json(json) = &attr else {
        return Ok(attr);
    };
    if is("is_admin", &[])? || member(json, "class").contains("custom-logo") {
        return Ok(attr);
    }
    let (width, height) = image_sides(id, sides.as_ref())?;
    if width == 0 || height == 0 {
        return Ok(attr);
    }
    let style = format!(
        "width:100%;height:{}%;max-width:{width}px;{}",
        percent(height, width),
        member(json, "style")
    );
    Ok(Value::Json(with_member(json, "style", &style)))
}

/// `round( 100 * $part / $whole, 2 )` as PHP prints it.
fn percent(part: u64, whole: u64) -> String {
    let hundredths = (20_000 * part + whole) / (2 * whole);
    let digits = format!("{}.{:02}", hundredths / 100, hundredths % 100);
    digits.trim_end_matches('0').trim_end_matches('.').into()
}

/// `__return_empty_string`, which `twenty_twenty_one_setup()` adds to
/// `rss_widget_feed_link`.
fn empty_string(_: Vec<Value>) -> Answer {
    Ok(text(""))
}

impl Plugin for TwentyTwentyOne {
    fn init() -> Result<(), String> {
        let mut added = vec![
            hooks::on_action("after_setup_theme", Cb::Setup, 10, 0),
            hooks::on_action("widgets_init", Cb::WidgetsInit, 10, 0),
            hooks::on_action("after_setup_theme", Cb::ContentWidth, 0, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::Scripts, 10, 0),
            hooks::on_action("enqueue_block_editor_assets", Cb::EditorScript, 10, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::NonLatin, 10, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::ColorVariables, 10, 0),
            hooks::on_action("enqueue_block_assets", Cb::EditorColors, 10, 0),
            hooks::on_filter("body_class", Cb::ColorClasses, 10, 1),
            hooks::on_filter("body_class", Cb::BodyClasses, 10, 1),
            hooks::on_filter("post_class", Cb::PostClasses, 10, 3),
            hooks::on_action("wp_head", Cb::Pingback, 10, 0),
            hooks::on_action("wp_footer", Cb::SupportsJs, 10, 0),
            hooks::on_filter("excerpt_more", Cb::ExcerptMore, 10, 1),
            hooks::on_filter("the_content_more_link", Cb::ContentMoreLink, 10, 1),
            hooks::on_filter("the_title", Cb::PostTitle, 10, 1),
            hooks::on_filter("get_calendar", Cb::CalendarArrows, 10, 1),
            hooks::on_filter("comment_form_defaults", Cb::CommentForm, 10, 1),
            hooks::on_filter("the_password_form", Cb::PasswordForm, 10, 2),
            hooks::on_filter(
                "wp_get_attachment_image_attributes",
                Cb::ImageAttributes,
                10,
                3,
            ),
            hooks::on_filter("walker_nav_menu_start_el", Cb::SubMenuToggle, 10, 4),
            hooks::on_filter("walker_nav_menu_start_el", Cb::SocialIcons, 10, 4),
            hooks::on_filter("nav_menu_item_args", Cb::MenuDescription, 10, 3),
            hooks::on_action("customize_register", Cb::Customize, 10, 0),
            hooks::on_action("init", Cb::BlockStyles, 10, 0),
            hooks::on_action("enqueue_block_assets", Cb::DarkModeEditor, 10, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::DarkModeStyle, 10, 0),
            hooks::on_action(
                "customize_controls_enqueue_scripts",
                Cb::DarkModeControlsScript,
                10,
                0,
            ),
            hooks::on_action("customize_register", Cb::DarkModeControls, 10, 0),
            hooks::on_filter("twentytwentyone_html_classes", Cb::HtmlClasses, 10, 1),
            hooks::on_action("wp_footer", Cb::Switch, 10, 0),
            hooks::on_action("customize_preview_init", Cb::PreviewScripts, 10, 0),
            hooks::on_action(
                "customize_controls_enqueue_scripts",
                Cb::ControlsHelpers,
                10,
                0,
            ),
            // Added by `twenty_twenty_one_setup()`, before any widget prints.
            hooks::on_filter("rss_widget_feed_link", Cb::EmptyString, 10, 1),
        ];
        let files: Vec<TemplateFile> = FILES
            .iter()
            .map(|file| TemplateFile {
                file: (*file).into(),
                name: None,
                post_types: Vec::new(),
            })
            .collect();
        added.push(theme::templates(&files));
        all(added)
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

impl Theme for TwentyTwentyOne {
    fn render(file: &str) -> Result<Vec<u8>, String> {
        templates::render(file)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::theme!(super::TwentyTwentyOne);
}

#[cfg(test)]
mod tests;
