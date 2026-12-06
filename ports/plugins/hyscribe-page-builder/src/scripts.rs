// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Frontend::register_scripts()` for the files the package ships (`public.sha256`), `.min` as without `SCRIPT_DEBUG`.
//! None is enqueued: `elementor-frontend` needs its config through `wp_add_inline_script()`, not served yet.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;
use hyscribe_sdk::assets::{self, Asset, AssetKind};

/// `ELEMENTOR_VERSION`.
pub const VERSION: &str = "4.4.2";

/// Each script's handle, file, dependencies and version, in Elementor's order.
pub const SCRIPTS: [(&str, &str, &[&str], &str); 7] = [
    (
        "elementor-webpack-runtime",
        "assets/js/webpack.runtime.min.js",
        &[],
        VERSION,
    ),
    (
        "elementor-frontend-modules",
        "assets/js/frontend-modules.min.js",
        &["elementor-webpack-runtime", "jquery"],
        VERSION,
    ),
    ("swiper", "assets/lib/swiper/v8/swiper.min.js", &[], "8.4.5"),
    (
        "jquery-numerator",
        "assets/lib/jquery-numerator/jquery-numerator.min.js",
        &["jquery"],
        "0.2.1",
    ),
    (
        "elementor-dialog",
        "assets/lib/dialog/dialog.min.js",
        &["jquery-ui-position"],
        "4.9.4",
    ),
    (
        "share-link",
        "assets/lib/share-link/share-link.min.js",
        &["jquery"],
        VERSION,
    ),
    (
        "elementor-frontend",
        "assets/js/frontend.min.js",
        &["elementor-frontend-modules", "jquery-ui-position"],
        VERSION,
    ),
];

/// The callback on `wp_enqueue_scripts`: every script in the footer.
pub(crate) fn register(_: Vec<Value>) -> Result<Value, String> {
    for (handle, src, deps, version) in SCRIPTS {
        let asset = Asset {
            kind: AssetKind::Script,
            handle: handle.into(),
            src: src.into(),
            deps: deps.iter().map(|dep| String::from(*dep)).collect(),
            version: Some(version.into()),
            placement: "true".into(),
        };
        assets::register(&asset).map_err(|error| format!("{error:?}"))?;
    }
    Ok(Value::Null)
}

#[cfg(test)]
mod tests;
