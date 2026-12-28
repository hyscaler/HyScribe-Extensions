// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Frontend::assets_css()`: the stylesheet of the form's render engine.
//! The scripts are not enqueued, as `wpforms_settings`, the page's
//! conditional libraries and the form's data need more of the host than a
//! plugin reaches yet.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::SdkError;
use hyscribe_sdk::assets::{self, Asset, AssetKind};

use crate::VERSION;

/// The handle and the file, in the package's `public/`, of a setting.
pub(crate) fn stylesheet(disable_css: i64, modern: bool) -> (String, String) {
    if disable_css == 3 {
        return (
            "wpforms-no-styles".into(),
            "assets/css/frontend/wpforms-no-styles.min.css".into(),
        );
    }
    let engine = if modern { "modern" } else { "classic" };
    let name = if disable_css == 1 { "full" } else { "base" };
    (
        format!("wpforms-{engine}-{name}"),
        format!("assets/css/frontend/{engine}/wpforms-{name}.min.css"),
    )
}

/// Registers and enqueues the form's stylesheet, which the host fails where
/// no page prints it, as in a post's REST content.
pub(crate) fn enqueue(disable_css: i64, modern: bool) -> Result<(), SdkError> {
    let (handle, src) = stylesheet(disable_css, modern);
    assets::register(&Asset {
        kind: AssetKind::Style,
        handle: handle.clone(),
        src,
        deps: alloc::vec::Vec::new(),
        version: Some(VERSION.into()),
        placement: "all".into(),
    })?;
    match assets::enqueue(AssetKind::Style, &handle) {
        Err(SdkError::Failed(_)) => Ok(()),
        answer => answer,
    }
}

#[cfg(test)]
mod tests;
