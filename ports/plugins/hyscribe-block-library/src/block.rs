// SPDX-License-Identifier: AGPL-3.0-or-later

//! A block's stylesheet: its saved attributes over the defaults of its
//! `attributes.php` (recorded from PHP into `defaults/`), then the rules of
//! its `frontend.css.php`, one module per block.

use alloc::string::String;

use serde_json::Value;

use crate::css::{Attr, DeviceCss};
use crate::php::{self, Refused};

mod advanced_heading;
mod buttons;
mod icon_list;
mod image;
mod info_box;

/// What a site decides that the blocks' rules and defaults depend on.
#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct Site {
    /// `is_rtl()`.
    pub rtl: bool,
    /// The `uag_btn_inherit_from_theme` setting is `enabled`.
    pub buttons_inherit_theme: bool,
}

/// A block ported: its slug, the recorded defaults of its `attributes.php`
/// and the rules of its `frontend.css.php`.
struct Block {
    slug: &'static str,
    defaults: &'static str,
    css: fn(&Attr, &str, &Site) -> Result<DeviceCss, Refused>,
}

/// The blocks ported.
const BLOCKS: [Block; 7] = [
    Block {
        slug: "advanced-heading",
        defaults: include_str!("defaults/advanced-heading.json"),
        css: advanced_heading::css,
    },
    Block {
        slug: "buttons",
        defaults: include_str!("defaults/buttons.json"),
        css: buttons::css,
    },
    Block {
        slug: "buttons-child",
        defaults: include_str!("defaults/buttons-child.json"),
        css: buttons::child_css,
    },
    Block {
        slug: "image",
        defaults: include_str!("defaults/image.json"),
        css: image::css,
    },
    Block {
        slug: "icon-list",
        defaults: include_str!("defaults/icon-list.json"),
        css: icon_list::css,
    },
    Block {
        slug: "info-box",
        defaults: include_str!("defaults/info-box.json"),
        css: info_box::css,
    },
    Block {
        slug: "icon-list-child",
        defaults: include_str!("defaults/icon-list-child.json"),
        css: icon_list::child_css,
    },
];

/// The defaults of a block's `attributes.php` on this site.
fn defaults_of(block: &Block, site: &Site) -> Attr {
    let mut defaults: Attr = serde_json::from_str(block.defaults).unwrap_or_default();
    if defaults.contains_key("inheritFromTheme") {
        defaults.insert(
            String::from("inheritFromTheme"),
            Value::Bool(site.buttons_inherit_theme),
        );
    }
    defaults
}

/// The defaults of the block `slug`, which is one of the blocks ported.
fn defaults_for(slug: &str, site: &Site) -> Attr {
    BLOCKS
        .iter()
        .find(|block| block.slug == slug)
        .map(|block| defaults_of(block, site))
        .unwrap_or_default()
}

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
pub fn css(slug: &str, attrs: &Value, site: &Site) -> Result<Option<DeviceCss>, Refused> {
    let Some(block) = BLOCKS.iter().find(|block| block.slug == slug) else {
        return Ok(None);
    };
    let defaults = defaults_of(block, site);
    let saved = attrs.as_object().cloned().unwrap_or_default();
    let id = block_id(&saved)?;
    let attrs = with_defaults(&defaults, without_placeholders(&saved));
    (block.css)(&attrs, &id, site).map(Some)
}

#[cfg(test)]
mod tests;
