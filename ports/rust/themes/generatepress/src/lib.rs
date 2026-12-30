// SPDX-License-Identifier: AGPL-3.0-or-later

//! GeneratePress 3.6.1 ported to HyScribe (ADR 0023): its theme setup, its
//! widget areas, scripts and styles, its dynamic CSS, its body, post and
//! element classes, its structure functions and their hooks, and its
//! templates, file for file, for the flexbox structure. What the host does
//! not carry yet is left out and listed in the port's README.
//!
//! A child theme's port builds on this crate (ADR 0023, "Child classic
//! themes"): it depends on it with `default-features = false`, so this
//! theme's own exports are left out, and exports a theme of its own whose
//! `init` runs [`GeneratePress`]'s first, whose `invoke` goes through
//! [`GeneratePress::invoke_with`], numbering its own callbacks with
//! [`GeneratePress::child_callback`], and whose `render` renders the files
//! it overrides and hands the rest of [`FILES`] to [`GeneratePress`]. The
//! crate's README lists what a child cannot change yet.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Theme, Value, hooks, options, template, theme};

mod css;
mod defaults;
pub mod dynamic_css;
mod entities;
mod fonts;
mod icons;
mod json;
pub mod php;
pub mod settings;
mod setup;
mod site;
mod structure;
mod templates;

/// `GENERATE_VERSION`.
pub const VERSION: &str = "3.6.1";

hyscribe_sdk::callbacks! {
    enum Cb {
        Setup => setup::setup,
        WidgetsInit => setup::widgets_init,
        Scripts => setup::scripts,
        DynamicCss => setup::dynamic_css,
        BodyClasses => setup::body_classes,
        PostClasses => setup::post_classes,
        Viewport => setup::viewport,
        Pingback => setup::pingback,
        SearchModal => setup::search_modal,
        A11y => setup::a11y,
        SidebarNav => setup::sidebar_nav,
        ExcerptMore => setup::excerpt_more,
        ContentMore => setup::content_more,
        MenuItemTitle => setup::menu_item_title,
        MenuLinkAttributes => setup::menu_link_attributes,
        ArchiveTitle => setup::archive_title,
        PaginationTemplate => setup::pagination_template,
        CaptionWidth => setup::caption_width,
    }
}

/// The theme's PHP templates, which the host's hierarchy and part lookups
/// pick from.
pub const FILES: [&str; 17] = [
    "404.php",
    "archive.php",
    "comments.php",
    "content-404.php",
    "content-page.php",
    "content-single.php",
    "content.php",
    "footer.php",
    "header.php",
    "index.php",
    "no-results.php",
    "page.php",
    "search.php",
    "searchform.php",
    "sidebar-left.php",
    "sidebar.php",
    "single.php",
];

/// The theme.
pub struct GeneratePress;

/// The first callback number of a child theme's own callbacks: the
/// parent's are numbered below it.
pub const CHILD_CALLBACKS: u32 = 1 << 16;

impl GeneratePress {
    /// The number a child theme adds its own callback `own` under, past the
    /// parent's.
    pub fn child_callback(own: impl Into<u32>) -> u32 {
        CHILD_CALLBACKS.saturating_add(own.into())
    }

    /// Runs callback `callback` of a child theme's component: the parent's
    /// below [`CHILD_CALLBACKS`], and from it the child's own, by `child`
    /// with the number it was given to [`GeneratePress::child_callback`].
    pub fn invoke_with(
        callback: u32,
        args: Vec<Value>,
        child: impl FnOnce(u32, Vec<Value>) -> Result<Value, String>,
    ) -> Result<Value, String> {
        match callback.checked_sub(CHILD_CALLBACKS) {
            Some(own) => child(own, args),
            None => Self::invoke(callback, args),
        }
    }
}

/// What a template or a structure function prints.
pub(crate) type Made = Result<Vec<u8>, String>;

/// A callback's answer.
pub(crate) type Answer = Result<Value, String>;

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// Whether the running host has no port of a call yet.
fn unserved(error: &SdkError) -> bool {
    matches!(error, SdkError::Failed(why) | SdkError::Invalid(why) if why.contains("not served"))
}

/// A call's answer, `default` where the host does not serve it yet.
pub(crate) fn served<T>(answer: Result<T, SdkError>, default: T) -> Result<T, String> {
    match answer {
        Err(error) if unserved(&error) => Ok(default),
        answer => answer.map_err(why),
    }
}

/// A value as PHP casts it to a string.
pub(crate) fn php_string(value: &Value) -> String {
    match value {
        Value::Text(text) => text.clone(),
        Value::Int(n) => n.to_string(),
        Value::Float(_) | Value::Json(_) => php::Php::from_value(value).to_php_string(),
        Value::Bool(true) => "1".into(),
        Value::Bool(false) | Value::Null => String::new(),
    }
}

pub(crate) fn text(text: &str) -> Value {
    Value::Text(text.into())
}

/// A conditional tag; false where the host does not serve it.
pub(crate) fn is(name: &str, args: &[Value]) -> Result<bool, String> {
    served(template::is(name, args), false)
}

/// Options read together: none where one is unset.
pub(crate) fn options<const N: usize>(names: [&str; N]) -> Result<[Option<Value>; N], String> {
    let mut held = [const { None }; N];
    for (slot, name) in held.iter_mut().zip(names) {
        *slot = hyscribe_sdk::options::get(name).map_err(why)?;
    }
    Ok(held)
}

/// Conditional tags without arguments, read together.
pub(crate) fn tags<const N: usize>(names: [&str; N]) -> Result<[bool; N], String> {
    conditions(names.map(|name| (name, Vec::new())))
}

/// Conditional tags with their arguments, read together.
pub(crate) fn conditions<const N: usize>(
    calls: [(&str, Vec<Value>); N],
) -> Result<[bool; N], String> {
    let mut held = [false; N];
    for (slot, (name, args)) in held.iter_mut().zip(calls) {
        *slot = is(name, &args)?;
    }
    Ok(held)
}

/// A tag that answers a scalar; an array is an error, as none of these
/// tags answers one.
pub(crate) fn scalar(name: &str, args: &[Value]) -> Answer {
    match get(name, args)? {
        Value::Json(json) => Err(format!("{name} answered {json}, not a scalar")),
        value => Ok(value),
    }
}

/// A tag that prints markup; nothing where the host does not serve it.
pub(crate) fn bytes(name: &str, args: &[Value]) -> Made {
    served(template::print(name, args), Vec::new())
}

/// A tag that answers a value; null where the host does not serve it.
pub(crate) fn get(name: &str, args: &[Value]) -> Answer {
    served(template::get(name, args), Value::Null)
}

/// What a template tag answers outside a page, as PHP's tags answer with no
/// global post: false. The host refuses such a call, for example where
/// `post_class` runs in a REST answer or on an hs-admin screen.
pub(crate) fn off_page(answer: Result<Value, SdkError>) -> Answer {
    match answer {
        Err(SdkError::Failed(why)) if why == "no page is being rendered" => Ok(Value::Bool(false)),
        answer => served(answer, Value::Null),
    }
}

/// `get_theme_mod( $name )`: from the option PHP keeps the active
/// stylesheet's mods in, as hosts that do not serve theme mods yet leave
/// it to the port; a child theme's option is not in the manifest, so its
/// mods are the host's. None where it is unset.
pub(crate) fn theme_mod(name: &str) -> Result<Option<Value>, String> {
    let sheet = options::get("stylesheet").map_err(why)?;
    let sheet = sheet.as_ref().map(php_string).unwrap_or_default();
    let mods = options::get(&format!("theme_mods_{sheet}")).ok().flatten();
    let mods = mods.as_ref().map_or(php::Php::Null, php::Php::from_value);
    match mods.key(name) {
        php::Php::Null => served(theme::get_mod(name, None), None),
        found => Ok(Some(site::to_value(&found))),
    }
}

/// `apply_filters( $hook, $value, ...$args )`.
pub(crate) fn filter(hook: &str, value: Value, args: &[Value]) -> Value {
    hooks::filter::<GeneratePress>(hook, value, args)
}

/// A string filter's answer.
pub(crate) fn filter_text(hook: &str, value: &str) -> String {
    php_string(&filter(hook, text(value), &[]))
}

/// `__( $text, 'generatepress' )`.
pub(crate) fn tr(text: &str) -> String {
    hyscribe_sdk::i18n::translate(text)
}

/// `_x( $text, $context, 'generatepress' )`.
pub(crate) fn tr_x(text: &str, context: &str) -> String {
    hyscribe_sdk::i18n::translate_with_context(text, context)
}

/// `esc_html()`.
pub(crate) fn esc_html(text: &str) -> String {
    hyscribe_sdk::format::esc_html(text)
}

/// `esc_attr()`.
pub(crate) fn esc_attr(text: &str) -> String {
    hyscribe_sdk::format::esc_attr(text)
}

/// `esc_url()`, as the host escapes it.
pub(crate) fn esc_url(url: &str) -> Result<String, String> {
    hyscribe_sdk::format::esc_url(url, None).map_err(why)
}

/// The first argument of a callback.
pub(crate) fn first(args: Vec<Value>) -> Value {
    args.into_iter().next().unwrap_or(Value::Null)
}

/// The first error of calls that were all made, as PHP makes them all.
pub(crate) fn all(results: impl IntoIterator<Item = Result<(), SdkError>>) -> Result<(), String> {
    let results: Vec<Result<(), SdkError>> = results.into_iter().collect();
    results
        .into_iter()
        .find_map(Result::err)
        .map_or(Ok(()), |error| Err(why(error)))
}

impl Plugin for GeneratePress {
    fn init() -> Result<(), String> {
        let mut added = alloc::vec![
            hooks::on_action("after_setup_theme", Cb::Setup, 10, 0),
            hooks::on_action("widgets_init", Cb::WidgetsInit, 10, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::Scripts, 10, 0),
            hooks::on_action("wp_enqueue_scripts", Cb::DynamicCss, 50, 0),
            hooks::on_filter("body_class", Cb::BodyClasses, 10, 1),
            hooks::on_filter("post_class", Cb::PostClasses, 10, 1),
            hooks::on_action("wp_head", Cb::Viewport, 1, 0),
            hooks::on_action("wp_head", Cb::Pingback, 10, 0),
            hooks::on_action("wp_footer", Cb::A11y, 10, 0),
            hooks::on_action("wp_footer", Cb::SidebarNav, 10, 0),
            hooks::on_action("wp_footer", Cb::SearchModal, 10, 0),
            hooks::on_filter("excerpt_more", Cb::ExcerptMore, 10, 1),
            hooks::on_filter("the_content_more_link", Cb::ContentMore, 10, 1),
            hooks::on_filter("nav_menu_item_title", Cb::MenuItemTitle, 10, 4),
            hooks::on_filter("nav_menu_link_attributes", Cb::MenuLinkAttributes, 10, 4),
            hooks::on_filter("get_the_archive_title", Cb::ArchiveTitle, 10, 1),
            hooks::on_filter("navigation_markup_template", Cb::PaginationTemplate, 10, 2),
            hooks::on_filter("img_caption_shortcode_width", Cb::CaptionWidth, 10, 1),
        ];
        let files: Vec<theme::TemplateFile> = FILES
            .iter()
            .map(|file| theme::TemplateFile {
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

impl Theme for GeneratePress {
    fn render(file: &str) -> Result<Vec<u8>, String> {
        templates::render(file)
    }
}

/// The component's exports, written by the SDK for wasm32 only, unless a
/// child theme's crate turns the `component` feature off to export itself.
#[cfg(all(target_arch = "wasm32", feature = "component"))]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::theme!(super::GeneratePress);
}

#[cfg(test)]
mod tests;
