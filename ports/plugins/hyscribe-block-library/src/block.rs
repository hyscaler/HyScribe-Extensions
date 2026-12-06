// SPDX-License-Identifier: AGPL-3.0-or-later

//! A block's stylesheet: its saved attributes over the defaults of its
//! `attributes.php` (recorded from PHP into `defaults/`), then the rules of
//! its `frontend.css.php`, one module per block.

use alloc::string::String;

use serde_json::Value;

use crate::css::{Attr, DeviceCss};
use crate::php::{self, Refused};

mod advanced_heading;

/// A block ported: its slug, the recorded defaults of its `attributes.php`
/// and the rules of its `frontend.css.php`.
struct Block {
    slug: &'static str,
    defaults: &'static str,
    css: fn(&Attr, &str) -> Result<DeviceCss, Refused>,
}

/// The blocks ported.
const BLOCKS: [Block; 1] = [Block {
    slug: "advanced-heading",
    defaults: include_str!("defaults/advanced-heading.json"),
    css: advanced_heading::css,
}];

/// `gbs_filter_placeholder_attributes()`: the placeholder float of a global
/// block style is taken as an empty string.
fn without_placeholders(attrs: &Attr) -> Attr {
    attrs
        .iter()
        .map(|(key, value)| {
            let placeholder = value.as_f64() == Some(0.001_020_304);
            let value = if placeholder {
                Value::String(String::new())
            } else {
                value.clone()
            };
            (key.clone(), value)
        })
        .collect()
}

/// `get_fallback_values()`: a default where the key is missing or `null`.
fn with_defaults(defaults: &Attr, mut attrs: Attr) -> Attr {
    for (key, value) in defaults {
        if attrs.get(key).is_none_or(Value::is_null) {
            attrs.insert(key.clone(), value.clone());
        }
    }
    attrs
}

/// The id a block's rules are for: `esc_attr( $block_id )`, refused where
/// the escape would change it.
fn block_id(attrs: &Attr) -> Result<String, Refused> {
    let id = php::text(attrs.get("block_id").unwrap_or(&Value::Null))?;
    if id.contains(['&', '<', '>', '"', '\'']) {
        return Err(Refused::new("a block id that esc_attr() would change"));
    }
    Ok(id)
}

/// The CSS of a block of `uagb/<slug>`, `None` for a block the port does not
/// style: its saved attributes are `attrs`.
pub fn css(slug: &str, attrs: &Value) -> Result<Option<DeviceCss>, Refused> {
    let Some(block) = BLOCKS.iter().find(|block| block.slug == slug) else {
        return Ok(None);
    };
    let defaults: Attr = serde_json::from_str(block.defaults).unwrap_or_default();
    let saved = attrs.as_object().cloned().unwrap_or_default();
    let id = block_id(&saved)?;
    let attrs = with_defaults(&defaults, without_placeholders(&saved));
    (block.css)(&attrs, &id).map(Some)
}

#[cfg(test)]
mod tests;
