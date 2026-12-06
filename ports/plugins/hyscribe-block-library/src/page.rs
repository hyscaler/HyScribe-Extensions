// SPDX-License-Identifier: AGPL-3.0-or-later

//! `UAGB_Post_Assets`: the stylesheet a post's blocks make, the three
//! devices joined as `get_static_and_dynamic_assets()` joins them, for a
//! site that does not write stylesheet files (file generation disabled).

use alloc::format;
use alloc::string::String;

use crate::block::{self, Site};
use crate::blocks::{self, Block};
use crate::css::DeviceCss;
use crate::php::Refused;

/// `UAGB_TABLET_BREAKPOINT`.
const TABLET: &str = "976";
/// `UAGB_MOBILE_BREAKPOINT`.
const MOBILE: &str = "767";

/// What a post's content asks of the front end.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Page {
    /// `has_blocks()`: the content holds a block comment.
    pub has_blocks: bool,
    /// `uag_flag`: a Spectra block is among them.
    pub spectra: bool,
    /// The stylesheet, empty for none.
    pub stylesheet: String,
}

/// The CSS of a block and of its inner blocks, `get_block_css_and_js()`.
fn walk(block: &Block, site: &Site, page: &mut Page) -> Result<DeviceCss, Refused> {
    if block.name == "core/gallery"
        && block
            .attrs
            .as_ref()
            .and_then(|attrs| attrs.get("masonry"))
            .is_some_and(|masonry| masonry == &serde_json::Value::Bool(true))
    {
        return Err(Refused::new("a masonry gallery"));
    }
    if matches!(
        block.name.as_str(),
        "core/block" | "core/template-part" | "core/pattern"
    ) {
        return Err(Refused::new("a reusable block, template part or pattern"));
    }
    let mut css = DeviceCss::default();
    if let Some(slug) = block.name.strip_prefix("uagb/") {
        page.spectra = true;
        let attrs = block.attrs.clone().unwrap_or_default();
        if let Some(own) = block::css(slug, &attrs, site)? {
            css = own;
        }
    }
    for inner in &block.inner {
        let more = walk(inner, site, page)?;
        css.desktop.push_str(&more.desktop);
        css.tablet.push_str(&more.tablet);
        css.mobile.push_str(&more.mobile);
    }
    Ok(css)
}

/// The assets of a post's content.
pub fn of(content: &str, site: &Site) -> Result<Page, Refused> {
    let mut page = Page {
        has_blocks: content.contains("<!-- wp:"),
        ..Page::default()
    };
    if !page.has_blocks {
        return Ok(page);
    }
    let (mut desktop, mut tablet, mut mobile) = (String::new(), String::new(), String::new());
    for block in blocks::parse(content)? {
        if block.attrs.is_none() {
            continue;
        }
        let css = walk(&block, site, &mut page)?;
        desktop.push_str(&css.desktop);
        tablet.push_str(&css.tablet);
        mobile.push_str(&css.mobile);
    }
    let mut sheet = desktop;
    for (css, width) in [(tablet, TABLET), (mobile, MOBILE)] {
        if !css.is_empty() {
            sheet.push_str(&format!(
                "@media only screen and (max-width: {width}px) {{{css}}}"
            ));
        }
    }
    if sheet.contains("#CONTENT_WIDTH#") {
        return Err(Refused::new(
            "a stylesheet naming the theme's content width",
        ));
    }
    page.stylesheet = sheet;
    Ok(page)
}

#[cfg(test)]
mod tests;
