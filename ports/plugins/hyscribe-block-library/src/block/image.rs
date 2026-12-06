// SPDX-License-Identifier: AGPL-3.0-or-later

//! `includes/blocks/image/frontend.css.php`: the Image block.

use alloc::format;

use serde_json::Value;

use super::Site;
use crate::css::{self, Attr, Combined, Decls, DeviceCss, Selectors, css_of, get, px, s};
use crate::php::{self, Refused, truthy};

const BLOCK: &str = ".wp-block-uagb-image";
const FIGURE_IMG: &str = ".wp-block-uagb-image .wp-block-uagb-image__figure img";
const CAPTION: &str = ".wp-block-uagb-image .wp-block-uagb-image__figure figcaption";
const HEADING: &str = ".wp-block-uagb-image--layout-overlay .wp-block-uagb-image--layout-overlay__inner .uagb-image-heading";
const HEADING_ANY: &str =
    ".wp-block-uagb-image .wp-block-uagb-image--layout-overlay__inner .uagb-image-heading";
const SEPARATOR: &str =
    ".wp-block-uagb-image .wp-block-uagb-image--layout-overlay__inner .uagb-image-separator";
const OVERLAY_INNER: &str =
    ".wp-block-uagb-image--layout-overlay .wp-block-uagb-image--layout-overlay__inner";
const COLOR_WRAPPER: &str =
    ".wp-block-uagb-image--layout-overlay .wp-block-uagb-image--layout-overlay__color-wrapper";
const HOVER_INNER: &str = ".wp-block-uagb-image .wp-block-uagb-image__figure:hover .wp-block-uagb-image--layout-overlay__inner";

/// `flex-start`, `flex-end` or `center`, and `''` for any other alignment.
fn flex(align: &Value) -> Value {
    s(match align.as_str() {
        Some("left") => "flex-start",
        Some("right") => "flex-end",
        Some("center") => "center",
        _ => "",
    })
}

/// The four margins of `prefix` (`imageTopMargin`, `captionLeftMargin`...)
/// on a device, with the unit `unit` names, in the order `order` gives.
fn margins(
    attr: &Attr,
    prefix: &str,
    device: &str,
    unit: &str,
    order: [(&str, &str); 4],
) -> Result<Decls, Refused> {
    let mut decls = Decls::default();
    for (side, name) in order {
        decls.set(
            &format!("margin-{side}"),
            css_of(
                attr,
                &format!("{prefix}{name}Margin{device}"),
                &format!("{unit}{device}"),
            )?,
        );
    }
    Ok(decls)
}

const CLOCKWISE: [(&str, &str); 4] = [
    ("top", "Top"),
    ("right", "Right"),
    ("bottom", "Bottom"),
    ("left", "Left"),
];
const SEPARATOR_ORDER: [(&str, &str); 4] = [
    ("bottom", "Bottom"),
    ("top", "Top"),
    ("left", "Left"),
    ("right", "Right"),
];

/// `'always' === $attr[ $key ] ? 1 : 0`.
fn shown_always(attr: &Attr, key: &str) -> Value {
    Value::from(i32::from(get(attr, key).as_str() == Some("always")))
}

/// `$attr[ $key ] . 'px'`.
fn with_px(attr: &Attr, key: &str) -> Result<Value, Refused> {
    Ok(Value::String(php::text(get(attr, key))? + "px"))
}

/// `'' !== $own ? $own . 'px' : $fallback`.
fn own_or(attr: &Attr, own: &str, fallback: &Value) -> Result<Value, Refused> {
    if get(attr, own) == &s("") {
        Ok(fallback.clone())
    } else {
        with_px(attr, own)
    }
}

/// The CSS of an Image block.
pub fn css(attr: &Attr, id: &str, _: &Site) -> Result<DeviceCss, Refused> {
    for key in ["headingLoadGoogleFonts", "captionLoadGoogleFonts"] {
        if get(attr, key) == &Value::Bool(true) {
            return Err(Refused::new("a Google font"));
        }
    }
    if get(attr, "maskShape").as_str() != Some("none") {
        return Err(Refused::new("a mask shape, whose image is the plugin's"));
    }
    let border = css::border(attr, "image", "")?;
    let border_tablet = css::border(attr, "image", "Tablet")?;
    let border_mobile = css::border(attr, "image", "Mobile")?;
    let overlay_border = css::border(attr, "overlay", "")?;
    let overlay_border_tablet = css::border(attr, "overlay", "Tablet")?;
    let overlay_border_mobile = css::border(attr, "overlay", "Mobile")?;
    let width_px = with_px(attr, "width")?;
    let height_px = with_px(attr, "height")?;
    let shown_tablet = px(attr, "widthTablet")?;
    let shown_mobile = px(attr, "widthMobile")?;
    let width_tablet = own_or(attr, "widthTablet", &width_px)?;
    let width_mobile = own_or(attr, "widthMobile", &width_tablet)?;
    let height_tablet = own_or(attr, "heightTablet", &height_px)?;
    let height_mobile = own_or(attr, "heightMobile", &height_tablet)?;
    let align = flex(get(attr, "align"));
    let align_tablet = flex(get(attr, "alignTablet"));
    let align_mobile = flex(get(attr, "alignMobile"));
    let shadow = |suffix: &str, alt: &str| -> Result<Value, Refused> {
        let at = |name: &str| get(attr, &format!("imageBoxShadow{name}{suffix}"));
        css::shadow(
            (at("HOffset"), at("VOffset"), at("Blur"), at("Spread")),
            at("Color"),
            at("Position"),
            get(attr, alt),
        )
        .map(Value::String)
    };
    let shadow_css = shadow("", "unset")?;
    let shadow_hover = shadow("Hover", "imageBoxShadowColor")?;
    let unit = "overlayPositionFromEdgeUnit";
    let edge = css_of(attr, "overlayPositionFromEdge", unit)?;

    let mut d = Selectors::default();
    let mut t = Selectors::default();
    let mut m = Selectors::default();

    let mut block = Decls::default();
    block.merge(&margins(attr, "image", "", "imageMarginUnit", CLOCKWISE)?);
    block.set("text-align", get(attr, "align").clone());
    block.set("justify-content", align.clone());
    block.set("align-self", align.clone());
    d.set(BLOCK, block);
    d.set(
        " .wp-block-uagb-image__figure",
        Decls::of([("align-items", align)]),
    );
    let mut image_rules = Decls::of([("box-shadow", shadow_css.clone())]);
    image_rules.merge(&border);
    d.set(
        ".wp-block-uagb-image--layout-default figure img",
        image_rules.clone(),
    );
    d.set(
        ".wp-block-uagb-image .wp-block-uagb-image__figure img:hover",
        Decls::of([("border-color", get(attr, "imageBorderHColor").clone())]),
    );
    let mut caption = Decls::of([("color", get(attr, "captionColor").clone())]);
    caption.merge(&margins(
        attr,
        "caption",
        "",
        "captionMarginUnit",
        CLOCKWISE,
    )?);
    caption.set(
        "align-self",
        if get(attr, "layout").as_str() == Some("overlay") {
            s("")
        } else {
            get(attr, "captionAlign").clone()
        },
    );
    d.set(CAPTION, caption);
    d.set(
        &format!("{CAPTION} a"),
        Decls::of([("color", get(attr, "captionColor").clone())]),
    );
    d.set(
        ".wp-block-uagb-image--layout-overlay figure img",
        image_rules.clone(),
    );
    let mut wrapper = Decls::of([
        ("background", get(attr, "overlayBackground").clone()),
        ("opacity", get(attr, "overlayOpacity").clone()),
    ]);
    wrapper.merge(&border);
    d.set(COLOR_WRAPPER, wrapper);
    d.set(
        &format!("{COLOR_WRAPPER}:hover"),
        Decls::of([("border-color", get(attr, "imageBorderHColor").clone())]),
    );
    let mut inner = overlay_border.clone();
    for side in ["left", "right", "top", "bottom"] {
        inner.set(side, edge.clone());
    }
    d.set(OVERLAY_INNER, inner);
    let mut heading = Decls::of([("color", get(attr, "headingColor").clone())]);
    heading.merge(&margins(
        attr,
        "heading",
        "",
        "headingMarginUnit",
        CLOCKWISE,
    )?);
    heading.set("opacity", shown_always(attr, "headingShowOn"));
    d.set(HEADING, heading);
    d.set(
        &format!("{HEADING} a"),
        Decls::of([("color", get(attr, "headingColor").clone())]),
    );
    d.set(
        &format!("{OVERLAY_INNER} .uagb-image-caption"),
        Decls::of([("opacity", shown_always(attr, "captionShowOn"))]),
    );
    d.set(
        ".wp-block-uagb-image--layout-overlay .wp-block-uagb-image__figure:hover .wp-block-uagb-image--layout-overlay__inner",
        Decls::of([("border-color", get(attr, "overlayBorderHColor").clone())]),
    );
    d.set(
        ".wp-block-uagb-image--layout-overlay .wp-block-uagb-image__figure:hover .wp-block-uagb-image--layout-overlay__color-wrapper",
        Decls::of([("opacity", get(attr, "overlayHoverOpacity").clone())]),
    );
    let mut separator = Decls::of([
        (
            "width",
            css_of(attr, "seperatorWidth", "separatorWidthType")?,
        ),
        (
            "border-top-width",
            css_of(attr, "seperatorThickness", "seperatorThicknessUnit")?,
        ),
        ("border-top-color", get(attr, "seperatorColor").clone()),
        ("border-top-style", get(attr, "seperatorStyle").clone()),
    ]);
    separator.merge(&margins(
        attr,
        "seperator",
        "",
        "seperatorMarginUnit",
        SEPARATOR_ORDER,
    )?);
    separator.set("opacity", shown_always(attr, "seperatorShowOn"));
    d.set(SEPARATOR, separator);

    d.set(
        FIGURE_IMG,
        Decls::of([
            ("object-fit", get(attr, "objectFit").clone()),
            ("width", width_px.clone()),
            ("height", s("auto")),
        ]),
    );
    if truthy(get(attr, "customHeightSetDesktop")) {
        d.put(FIGURE_IMG, "height", height_px);
    }
    for (key, selector) in [
        (
            "headingShowOn",
            format!("{HOVER_INNER} .uagb-image-heading"),
        ),
        (
            "captionShowOn",
            format!("{HOVER_INNER} .uagb-image-caption"),
        ),
        (
            "seperatorShowOn",
            format!("{HOVER_INNER} .uagb-image-separator"),
        ),
    ] {
        if get(attr, key).as_str() == Some("hover") {
            d.set(&selector, Decls::of([("opacity", Value::from(1))]));
        }
    }
    if truthy(get(attr, "useSeparateBoxShadows")) {
        for selector in [
            ".wp-block-uagb-image--layout-default figure:hover img",
            ".wp-block-uagb-image--layout-overlay figure:hover img",
        ] {
            d.set(selector, Decls::of([("box-shadow", shadow_hover.clone())]));
        }
    }

    for (selectors, device, border, overlay, align, width, height, shown, heading_first) in [
        (
            &mut t,
            "Tablet",
            &border_tablet,
            &overlay_border_tablet,
            &align_tablet,
            &width_tablet,
            &height_tablet,
            &shown_tablet,
            false,
        ),
        (
            &mut m,
            "Mobile",
            &border_mobile,
            &overlay_border_mobile,
            &align_mobile,
            &width_mobile,
            &height_mobile,
            &shown_mobile,
            true,
        ),
    ] {
        selectors.set(
            ".wp-block-uagb-image--layout-default figure img",
            border.clone(),
        );
        selectors.set(
            ".wp-block-uagb-image--layout-overlay figure img",
            border.clone(),
        );
        selectors.set(FIGURE_IMG, Decls::of([("width", shown.clone())]));
        let mut block = margins(attr, "image", device, "imageMarginUnit", CLOCKWISE)?;
        block.set("text-align", get(attr, &format!("align{device}")).clone());
        block.set("justify-content", align.clone());
        block.set("align-self", align.clone());
        selectors.set(BLOCK, block);
        selectors.set(
            " .wp-block-uagb-image__figure",
            Decls::of([("align-items", align.clone())]),
        );
        selectors.set(
            CAPTION,
            margins(attr, "caption", device, "captionMarginUnit", CLOCKWISE)?,
        );
        let heading = margins(attr, "heading", device, "headingMarginUnit", CLOCKWISE)?;
        let separator = margins(
            attr,
            "seperator",
            device,
            "seperatorMarginUnit",
            SEPARATOR_ORDER,
        )?;
        if heading_first {
            selectors.set(HEADING_ANY, heading);
            selectors.set(OVERLAY_INNER, overlay.clone());
        } else {
            selectors.set(OVERLAY_INNER, overlay.clone());
            selectors.set(HEADING_ANY, heading);
        }
        selectors.set(SEPARATOR, separator);
        selectors.set(
            FIGURE_IMG,
            Decls::of([
                (
                    "object-fit",
                    get(attr, &format!("objectFit{device}")).clone(),
                ),
                ("width", width.clone()),
                ("height", s("auto")),
            ]),
        );
        if truthy(get(attr, &format!("customHeightSet{device}"))) {
            selectors.put(FIGURE_IMG, "height", height.clone());
        }
    }

    let mut combined = Combined {
        desktop: d,
        tablet: t,
        mobile: m,
    };
    css::typography(attr, "heading", HEADING, &mut combined)?;
    css::typography(attr, "caption", CAPTION, &mut combined)?;
    css::generate_all_css(&combined, &format!(".uagb-block-{id}"))
}

#[cfg(test)]
mod tests;
