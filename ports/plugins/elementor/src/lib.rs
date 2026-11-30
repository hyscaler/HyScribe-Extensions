// SPDX-License-Identifier: AGPL-3.0-or-later

//! Elementor 4.4.2 ported to HyScribe (ADR 0022): its front end as pure
//! functions, checked against PHP's pages. [`render`] reads a page's
//! `_elementor_data` and gives the content Elementor puts in place of the
//! post content and its post CSS file, for the basic elements (container,
//! section, column, heading, text editor, image, button, spacer, divider,
//! icon) as a new site of 4.4.2 has them: containers, optimized markup and
//! inline font icons on. What it does not print is refused, not guessed.
//! The component registers Elementor's front end scripts ([`scripts`]), and
//! refuses activation: Elementor's activation inserts its default kit.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value as SdkValue, hooks};

pub mod attributes;
pub mod css;
pub mod elements;
pub mod icons;
pub mod json;
pub mod php;
pub mod registry;
pub mod scripts;
pub mod settings;
pub mod widgets;

pub use css::{Css, Globals};

hyscribe_sdk::callbacks! {
    enum Cb {
        RegisterScripts => scripts::register,
    }
}

/// Why a page is not rendered: a part of Elementor the port leaves out.
#[derive(Clone, Debug, PartialEq)]
pub struct Refused(pub String);

impl Refused {
    /// A refusal for what is named.
    pub fn new(what: &str) -> Refused {
        Refused(String::from(what))
    }
}

/// The WordPress calls the port's markup goes through.
pub trait Wp {
    /// `esc_attr()`.
    fn esc_attr(&self, text: &str) -> String;
    /// `esc_url()`; for a link, with `skype` and `viber` allowed besides
    /// WordPress's protocols.
    fn esc_url(&self, url: &str, link: bool) -> String;
    /// `wp_kses_post()`.
    fn kses_post(&self, text: &str) -> String;
    /// A text editor's content through `widget_text`, `shortcode_unautop()`,
    /// `do_shortcode()`, `wptexturize()` and `$wp_embed->autoembed()`.
    fn parse_text_editor(&self, text: &str) -> String;
    /// `do_shortcode()`.
    fn do_shortcode(&self, text: &str) -> String;
    /// `do_blocks()`.
    fn do_blocks(&self, text: &str) -> String;
}

/// The page and site a render is for.
#[derive(Clone, Debug)]
pub struct Site<'a> {
    /// The post's id.
    pub post_id: u64,
    /// Its `_elementor_template_type` (`wp-page`, `wp-post`).
    pub template_type: &'a str,
    /// Its `_elementor_version`.
    pub version: &'a str,
    /// Whether it has page settings (`_elementor_page_settings`), which
    /// the port does not read.
    pub page_settings: bool,
    /// `ELEMENTOR_ASSETS_URL`: the URL of the plugin's `assets/` folder,
    /// with its slash.
    pub assets_url: &'a str,
    /// The active kit's globals.
    pub globals: &'a Globals,
}

/// What Elementor prints for a page.
#[derive(Clone, Debug, PartialEq)]
pub struct Page {
    /// The content in place of the post content (`get_builder_content()`).
    pub content: String,
    /// The post CSS file, `None` when Elementor writes none.
    pub css: Option<Css>,
}

/// Whether a version is older than 2.5.0, read as numbers between dots.
fn before_2_5(version: &str) -> Result<bool, Refused> {
    let number = |p: &str| {
        p.bytes()
            .all(|b| b.is_ascii_digit())
            .then(|| p.parse::<u64>().ok())
            .flatten()
    };
    let parts: Option<Vec<u64>> = version.split('.').map(number).collect();
    let parts = parts.ok_or_else(|| Refused::new("an Elementor version not of numbers"))?;
    Ok(parts.as_slice() < [2, 5, 0].as_slice())
}

/// A page's `_elementor_data` rendered: `None` when Elementor prints
/// nothing for it (no elements, or data PHP cannot decode), so the post
/// content stays.
pub fn render(data: &str, site: &Site<'_>, wp: &dyn Wp) -> Result<Option<Page>, Refused> {
    if site.page_settings {
        return Err(Refused::new("page settings"));
    }
    let data = match json::decode(data) {
        Ok(data) => data,
        Err(json::Error::Syntax) => return Ok(None),
        Err(_) => return Err(Refused::new("data past the port's size or depth")),
    };
    if data.is_empty() {
        return Ok(None);
    }
    if !matches!(data, php::Value::Arr(_)) {
        return Err(Refused::new("data that is not a list of elements"));
    }
    let nodes = elements::tree(&data)?;
    let css = css::post_css(site, &nodes)?;
    let mut printer = elements::Printer::new(site, wp);
    let mut printed = String::new();
    for node in &nodes {
        printed.push_str(&printer.element(node)?);
    }
    let mut printed = wp.do_shortcode(&printed);
    if printed.contains("<!-- wp:") {
        printed = wp.do_blocks(&printed);
    }
    let id = site.post_id;
    let mut class = alloc::format!("elementor elementor-{id}");
    if before_2_5(site.version)? {
        class.push_str(" elementor-bc-flex-widget");
    }
    let mut wrapper = attributes::Attributes::default();
    wrapper.add("data-elementor-type", [site.template_type]);
    wrapper.add("data-elementor-id", [alloc::format!("{id}")]);
    wrapper.add("class", [class]);
    let content = alloc::format!(
        "\t\t<div {}>\n\t\t\t\t{printed}\t\t</div>\n\t\t",
        wrapper.render(wp)
    );
    if content.contains("<!--more") || content.contains("&lt;!--more--&gt;") {
        return Err(Refused::new("a more tag"));
    }
    Ok(Some(Page { content, css }))
}

/// The plugin.
pub struct Elementor;

impl Plugin for Elementor {
    fn init() -> Result<(), String> {
        hooks::on_action("wp_enqueue_scripts", Cb::RegisterScripts, 5, 0)
            .map_err(|error| alloc::format!("{error:?}"))
    }

    fn activate() -> Result<(), String> {
        Err(String::from(
            "Elementor's activation inserts its default kit, which the SDK cannot",
        ))
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<SdkValue>) -> Result<SdkValue, String> {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::Elementor);
}

#[cfg(test)]
mod tests;
