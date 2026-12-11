// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: Spectra's stylesheets on a post or page, printed in
//! `wp_head` at priority 80 as `UAGB_Post_Assets::enqueue_scripts()` hooks
//! them, and the stylesheet of its blocks enqueued as it enqueues it.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{ObjectKind, SdkError, Value, context, hooks, meta, options, query};

use crate::block::Site;
use crate::page::{self, Page};
use crate::{Callback, VERSION};

/// `UAGB_Block_Helper::get_condition_block_css()`.
const CONDITIONAL: &str = "@media (min-width: 1025px){body .uag-hide-desktop.uagb-google-map__wrap,body .uag-hide-desktop{display:none !important}}@media (min-width: 768px) and (max-width: 1024px){body .uag-hide-tab.uagb-google-map__wrap,body .uag-hide-tab{display:none !important}}@media (max-width: 767px){body .uag-hide-mob.uagb-google-map__wrap,body .uag-hide-mob{display:none !important}}";

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The callbacks.
pub(crate) fn init() -> Result<(), String> {
    hooks::on_action("wp_enqueue_scripts", Callback::Enqueue, 10, 0).map_err(why)?;
    hooks::on_action("wp_head", Callback::Head, 80, 0).map_err(why)
}

/// `empty( $value )` of a meta value.
fn unset(value: &Value) -> bool {
    match value {
        Value::Null | Value::Bool(false) | Value::Int(0) => true,
        Value::Float(f) => *f == 0.0,
        Value::Text(text) => text.is_empty() || text == "0",
        Value::Json(json) => json == "[]" || json == "{}",
        _ => false,
    }
}

/// The assets of the post or page being shown, `None` on any other page.
fn shown() -> Result<Option<(u64, Page)>, String> {
    let (single, rtl) = context::is_single()
        .and_then(|single| if single { Ok(true) } else { context::is_page() })
        .and_then(|single| context::is_rtl().map(|rtl| (single, rtl)))
        .map_err(why)?;
    if !single {
        return Ok(None);
    }
    let id = context::get_queried_object_id().map_err(why)?;
    let Some(post) = query::get_post(id).map_err(why)? else {
        return Ok(None);
    };
    let custom = meta::get(ObjectKind::Post, id, "_uag_custom_page_level_css").map_err(why)?;
    if custom.iter().any(|value| !unset(value)) {
        return Err(String::from("a page level stylesheet is not ported"));
    }
    let site = Site {
        rtl,
        buttons_inherit_theme: matches!(
            options::get("uag_btn_inherit_from_theme").map_err(why)?,
            Some(Value::Text(text)) if text == "enabled"
        ),
    };
    let page = page::of(&post.content, &site).map_err(|refused| refused.0)?;
    Ok(Some((id, page)))
}

/// `wp_enqueue_scripts`: the blocks' stylesheet, for a page with a block of
/// Spectra's.
pub(crate) fn enqueue(_: Vec<Value>) -> Result<Value, String> {
    if let Some((_, page)) = shown()?
        && page.spectra
    {
        let asset = Asset {
            kind: AssetKind::Style,
            handle: "uagb-block-css".into(),
            src: "dist/style-blocks.css".into(),
            deps: Vec::new(),
            version: Some(VERSION.into()),
            placement: String::new(),
        };
        assets::register(&asset).map_err(why)?;
        assets::enqueue(AssetKind::Style, "uagb-block-css").map_err(why)?;
    }
    Ok(Value::Null)
}

/// `wp_head`: the conditional rules of a page with blocks, then the
/// stylesheet of its blocks.
pub(crate) fn head(_: Vec<Value>) -> Result<Value, String> {
    let Some((id, page)) = shown()? else {
        return Ok(Value::Null);
    };
    let mut out = String::new();
    if page.has_blocks {
        out.push_str(&format!(
            "<style id=\"uagb-style-conditional-extension\">{CONDITIONAL}</style>"
        ));
    }
    if !page.stylesheet.is_empty() {
        out.push_str(&format!(
            "<style id=\"uagb-style-frontend-{id}\">{}</style>",
            page.stylesheet
        ));
    }
    Ok(Value::from(out))
}

#[cfg(test)]
mod tests;
