// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site. A block's assets are enqueued when it renders, on
//! `render_block_{$name}`, where `WP_Block::render()` enqueues its `style`
//! and `viewScript`; `wp_enqueue_scripts` stands in for Getwid's
//! `enqueue_block_assets` callbacks, which register the vendor files and
//! enqueue the common stylesheet.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{SdkError, Value, auth, context, format, hooks, i18n, options, urls};

use crate::blocks::{
    BANNER, Block, SLIDER, SLIDER_STYLES, SLIDER_VIEW, TESTIMONIAL, VENDOR_STYLES,
};
use crate::{BlockKit, Callback, VERSION, settings};

/// The handle of `assets/common-styles/style.css`.
const COMMON: &str = "getwid-blocks-common";

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The callbacks.
pub(crate) fn init() -> Result<(), String> {
    let action = hooks::on_action("wp_enqueue_scripts", Callback::Enqueue, 10, 0);
    let blocks = [
        (SLIDER, Callback::Slider),
        (TESTIMONIAL, Callback::Testimonial),
        (BANNER, Callback::Banner),
    ];
    let filters = blocks.into_iter().try_for_each(|(block, callback)| {
        hooks::on_filter(&format!("render_block_{}", block.name), callback, 10, 1)
    });
    action.and(filters).map_err(why)
}

/// `wp_register_style()` or `wp_register_script()` once, with what the
/// registration adds after it.
fn register(asset: Asset, then: impl FnOnce() -> Result<(), SdkError>) -> Result<(), String> {
    if !assets::is(asset.kind, &asset.handle, "registered").map_err(why)? {
        assets::register(&asset).map_err(why)?;
        then().map_err(why)?;
    }
    Ok(())
}

fn style(handle: &str, src: &str, version: Option<&str>) -> Asset {
    Asset {
        kind: AssetKind::Style,
        handle: handle.into(),
        src: src.into(),
        deps: Vec::new(),
        version: version.map(Into::into),
        placement: String::new(),
    }
}

/// `wp_enqueue_style()` or `wp_enqueue_script()`. Outside a page view (a
/// REST answer renders blocks too) the host refuses it, where PHP queues it
/// for nothing.
fn queue(kind: AssetKind, handle: &str) {
    let _ = assets::enqueue(kind, handle);
}

/// A vendor stylesheet, registered and enqueued.
fn vendor((handle, src, version): (&str, &str, &str)) -> Result<(), String> {
    register(style(handle, src, Some(version)), || Ok(()))?;
    queue(AssetKind::Style, handle);
    Ok(())
}

/// `wp_enqueue_scripts`: the slider's vendor stylesheets when a slider
/// rendered before they were registered (a block theme's template renders
/// before the head), which PHP enqueues as it registers them, then the
/// common stylesheet with its settings' rules.
pub(crate) fn enqueue(_: Vec<Value>) -> Result<Value, String> {
    if assets::is(AssetKind::Style, SLIDER.style, "enqueued").map_err(why)? {
        VENDOR_STYLES.into_iter().try_for_each(vendor)?;
    }
    let width = options::get("getwid_section_content_width");
    let smooth = options::get("getwid_smooth_animation");
    let (width, smooth) = width
        .and_then(|width| smooth.map(|smooth| (width, smooth)))
        .map_err(why)?;
    let section = settings::section_css(width.as_ref());
    let animation = settings::animation_css(smooth.as_ref());
    register(
        style(COMMON, "assets/common-styles/style.css", Some(VERSION)),
        || {
            assets::add_data(AssetKind::Style, COMMON, "rtl", "replace")?;
            // The host prints the inline rules a style has when it is enqueued.
            for css in [section.as_str(), animation]
                .into_iter()
                .filter(|css| !css.is_empty())
            {
                assets::add_inline(AssetKind::Style, COMMON, css, false)?;
            }
            Ok(())
        },
    )?;
    assets::enqueue(AssetKind::Style, COMMON).map_err(why)?;
    Ok(Value::Null)
}

/// `AbstractBlock::is_disabled()` of the block `name`: what the filter
/// answers.
pub(crate) fn is_disabled(name: &str) -> Result<Value, String> {
    let stored = options::get(&format!("{name}::disabled")).map_err(why)?;
    let disabled = Value::Bool(settings::sanitize_boolean(stored.as_ref()));
    let name = [Value::from(name)];
    Ok(hooks::filter::<BlockKit>(
        "getwid/blocks/is_disabled",
        disabled,
        &name,
    ))
}

/// Whether the block is disabled, as `if ( $this->is_disabled() )` reads it.
fn disabled(block: Block) -> Result<bool, String> {
    is_disabled(block.name).map(|filtered| settings::truthy(Some(&filtered)))
}

/// `sprintf()` of `%1$s` and `%2$s`.
fn sprintf(template: &str, first: &str, second: &str) -> String {
    let mut out = String::new();
    let mut rest = template;
    while let Some(at) = rest.find('%') {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let (piece, skip) = match from.get(..4) {
            Some("%1$s") => (first, 4),
            Some("%2$s") => (second, 4),
            _ => ("%", 1),
        };
        out.push_str(piece);
        rest = from.get(skip..).unwrap_or_default();
    }
    out.push_str(rest);
    out
}

/// `AbstractBlock::pre_render_block()`: what a disabled block prints in
/// its place, with a link to the settings for a user who can change them.
fn disabled_notice(block: Block) -> Result<String, String> {
    let mut out = format!(
        "<!-- {} block is disabled -->\n",
        format::esc_html(block.name)
    );
    if auth::can("manage_options", &[]) {
        let page = urls::admin_url("options-general.php", None).map_err(why)?;
        let joint = if page.contains('?') { '&' } else { '?' };
        let tab = format!("{page}{joint}page=getwid&active_tab=blocks");
        let link = format::esc_url(&tab, None).map_err(why)?;
        let label = format::esc_html(&i18n::translate(block.label));
        let text = i18n::translate(
            "%1$s block is disabled in plugin settings. <a href=\"%2$s\">Manage Blocks</a>",
        );
        out.push_str(&format!("<p>{}</p>", sprintf(&text, &label, &link)));
    }
    Ok(out)
}

/// The block's stylesheet, registered as `register_block_style_handle()`
/// registers it (on a right to left site with its `-rtl` file) and enqueued.
fn block_style(block: Block) -> Result<(), String> {
    let rtl = context::is_rtl().map_err(why)?;
    register(style(block.style, block.src, None), || {
        if rtl {
            assets::add_data(AssetKind::Style, block.style, "rtl", "replace")
                .and_then(|_| assets::add_data(AssetKind::Style, block.style, "suffix", ".min"))?;
        }
        Ok(())
    })?;
    queue(AssetKind::Style, block.style);
    Ok(())
}

/// The slider's scripts: `jquery`, `slick` with Getwid's settings before
/// it, and its view script, deferred.
fn slider_scripts() -> Result<(), String> {
    let slick = Asset {
        kind: AssetKind::Script,
        handle: "slick".into(),
        src: "vendors/slick/slick/slick.min.js".into(),
        deps: Vec::from(["jquery".into()]),
        version: Some("1.9.0".into()),
        placement: "true".into(),
    };
    let rtl = context::is_rtl().map_err(why)?;
    register(slick, || {
        let settings = format!(
            "window.Getwid = window.Getwid || {{}}; window.Getwid = {{...window.Getwid, ...{{\"isRTL\":{rtl}}}}};"
        );
        assets::add_inline(AssetKind::Script, "slick", &settings, true)
    })?;
    let (handle, src, version) = SLIDER_VIEW;
    let view = Asset {
        kind: AssetKind::Script,
        handle: handle.into(),
        src: src.into(),
        deps: Vec::from(["jquery".into()]),
        version: Some(version.into()),
        placement: String::new(),
    };
    register(view, || {
        assets::add_data(AssetKind::Script, handle, "strategy", "defer").map(drop)
    })?;
    for script in ["jquery", "slick", handle] {
        queue(AssetKind::Script, script);
    }
    Ok(())
}

/// `render_block_{$name}`: the block, or its notice when it is disabled,
/// its assets enqueued as it renders.
fn render(block: Block, args: Vec<Value>) -> Result<Value, String> {
    if disabled(block)? {
        return disabled_notice(block).map(Value::from);
    }
    if block == SLIDER {
        // Once Getwid registered them, the vendor stylesheets come first, in
        // the order the block lists them; before that they wait for it.
        if hooks::did_action("wp_enqueue_scripts") > 0 {
            SLIDER_STYLES.into_iter().try_for_each(vendor)?;
        }
        slider_scripts()?;
    }
    block_style(block)?;
    Ok(args.into_iter().next().unwrap_or(Value::Null))
}

pub(crate) fn slider(args: Vec<Value>) -> Result<Value, String> {
    render(SLIDER, args)
}

pub(crate) fn testimonial(args: Vec<Value>) -> Result<Value, String> {
    render(TESTIMONIAL, args)
}

pub(crate) fn banner(args: Vec<Value>) -> Result<Value, String> {
    render(BANNER, args)
}

#[cfg(test)]
mod tests;
