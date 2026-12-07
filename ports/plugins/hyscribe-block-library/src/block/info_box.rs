// SPDX-License-Identifier: AGPL-3.0-or-later

//! `includes/blocks/info-box/frontend.css.php`: the Info Box block, with the
//! right to left rules it prints after its own.

use alloc::format;
use alloc::string::String;

use serde_json::Value;

use super::Site;
use crate::css::{self, Attr, Combined, Decls, DeviceCss, Selectors, css_of, css_value, get, s};
use crate::php::{self, Refused, truthy};

const WRAP: &str = ".uagb-infobox__content-wrap";
const ICON_WRAP_SVG: &str = ".uagb-infobox__content-wrap .uagb-ifb-icon-wrap > svg";
const CONTENT_ICON_WRAP_SVG: &str =
    ".uagb-infobox__content-wrap .uagb-ifb-content .uagb-ifb-icon-wrap > svg";
const WRAP_IMG: &str = ".uagb-infobox__content-wrap img";
const RIGHT_IMG: &str =
    ".uagb-infobox__content-wrap .uagb-ifb-content .uagb-ifb-right-title-image > img";
const LEFT_IMG: &str =
    ".uagb-infobox__content-wrap .uagb-ifb-content .uagb-ifb-left-title-image > img";
const CONTENT_IMG: &str = ".uagb-infobox__content-wrap .uagb-ifb-content > img";
const RIGHT_IMG_ANY: &str =
    ".uagb-infobox__content-wrap .uagb-ifb-content .uagb-ifb-right-title-image img";
const LEFT_IMG_ANY: &str =
    ".uagb-infobox__content-wrap .uagb-ifb-content .uagb-ifb-left-title-image img";
const WRAP_SVG: &str = ".uagb-infobox__content-wrap > svg";
const CONTENT_SVG: &str = " .uagb-ifb-content > svg";
const LEFT_SVG: &str = " .uagb-ifb-content .uagb-ifb-left-title-image > svg";
const RIGHT_SVG: &str = " .uagb-ifb-content .uagb-ifb-right-title-image > svg";
const ICON_RIGHT_HOVER: &str = " .uagb-infobox-icon-right:hover > svg";
const ICON_LEFT_HOVER: &str = " .uagb-infobox-icon-left:hover > svg";
const ICON_WRAP: &str = " .uagb-iconbox-icon-wrap";
const SEPARATOR: &str = " .uagb-ifb-separator";
const WRAP_SEPARATOR: &str = ".uagb-infobox__content-wrap .uagb-ifb-separator";
const CTA_SVG: &str = " .uagb-infobox-cta-link svg";
const CTA_LINK: &str = " .uagb-infobox-cta-link";
const CTA_ARROW: &str = ".uagb-infobox__content-wrap .uagb-infobox-cta-link > svg";
const NOT_MARGIN: &str = ".uagb-infobox__content-wrap:not(.wp-block-uagb-info-box--has-margin)";
const HAS_MARGIN: &str =
    ".uagb-infobox__content-wrap.wp-block-uagb-info-box--has-margin .uagb-infobox-margin-wrapper";
const BUTTON: &str = ".uagb-infobox__content-wrap .wp-block-button.uagb-ifb-button-wrapper .uagb-infobox-cta-link.wp-block-button__link";
const MARGIN_WRAPPER: &str = " .uagb-infobox-margin-wrapper";
const ABOVE: &str = ".uagb-infobox-icon-above-title";
const BELOW: &str = ".uagb-infobox-icon-below-title";

/// `UAGB_Block_JS::blocks_info_box_gfont()`: a Google font is not ported.
fn no_google_font(attr: &Attr) -> Result<(), Refused> {
    for key in [
        "headLoadGoogleFonts",
        "prefixLoadGoogleFonts",
        "subHeadLoadGoogleFonts",
        "ctaLoadGoogleFonts",
    ] {
        if get(attr, key) == &Value::Bool(true) {
            return Err(Refused::new("a Google font"));
        }
    }
    Ok(())
}

/// The icon's paddings on a device: left, right, top and bottom, and the
/// left and right ones swapped for a right to left page.
struct Paddings {
    plain: Decls,
    swapped: Decls,
}

impl Paddings {
    /// The paddings of `iconMargin...` on a device (`""`, `Tablet` or
    /// `Mobile`). The desktop ones are the integers of `iconTopMargin` and
    /// the like, and `0` for anything else.
    fn of(attr: &Attr, device: &str) -> Result<Paddings, Refused> {
        let sides = ["Left", "Right", "Top", "Bottom"];
        let (values, unit) = if device.is_empty() {
            let int = |side: &str| {
                let value = get(attr, &format!("icon{side}Margin"));
                if php::is_int(value) {
                    value.clone()
                } else {
                    Value::from(0)
                }
            };
            (sides.map(int), get(attr, "iconMarginUnit").clone())
        } else {
            let own = |side: &str| get(attr, &format!("iconMargin{side}{device}")).clone();
            (
                sides.map(own),
                get(attr, &format!("icon{device}MarginUnit")).clone(),
            )
        };
        let [left, right, top, bottom] = values.map(|value| css_value(&value, &unit));
        let (left, right) = (left?, right?);
        Ok(Paddings {
            plain: Decls::of([
                ("padding-left", left.clone()),
                ("padding-right", right.clone()),
                ("padding-top", top?),
                ("padding-bottom", bottom?),
            ]),
            swapped: Decls::of([("padding-right", left), ("padding-left", right)]),
        })
    }
}

/// The same value for each of the properties.
fn all(properties: &[&str], value: &Value) -> Decls {
    let mut decls = Decls::default();
    for property in properties {
        decls.set(property, value.clone());
    }
    decls
}

/// A size's rules over the padding of the icon on a device.
fn sized_padding(properties: &[&str], size: &Value, padding: &Decls) -> Decls {
    let mut decls = all(properties, size);
    decls.merge(padding);
    decls
}

/// The margins of a title part (`head`, `subHead`, `prefix`, `separator`) on
/// a device, from its space, margin and unit attributes, bottom first.
fn margins(attr: &Attr, space: &str, margin: &str, device: &str) -> Result<Decls, Refused> {
    let (bottom, top, left, right, unit) = if device.is_empty() {
        (
            format!("{space}Space"),
            format!("{margin}TopMargin"),
            format!("{margin}LeftMargin"),
            format!("{margin}RightMargin"),
            format!("{space}SpaceUnit"),
        )
    } else {
        (
            format!("{space}{device}Space"),
            format!("{margin}MarginTop{device}"),
            format!("{margin}MarginLeft{device}"),
            format!("{margin}MarginRight{device}"),
            format!("{margin}{device}MarginUnit"),
        )
    };
    Ok(Decls::of([
        ("margin-bottom", css_of(attr, &bottom, &unit)?),
        ("margin-top", css_of(attr, &top, &unit)?),
        ("margin-left", css_of(attr, &left, &unit)?),
        ("margin-right", css_of(attr, &right, &unit)?),
    ]))
}

/// The block's padding, or its margin where `kind` is `Margin`, on a device.
fn block_box(attr: &Attr, kind: &str, device: &str) -> Result<Decls, Refused> {
    let property = kind.to_ascii_lowercase();
    let unit = format!("block{kind}Unit{device}");
    let mut decls = Decls::default();
    for side in ["Top", "Right", "Bottom", "Left"] {
        decls.set(
            &format!("{property}-{}", side.to_ascii_lowercase()),
            css_of(attr, &format!("block{side}{kind}{device}"), &unit)?,
        );
    }
    Ok(decls)
}

/// The call to action button's padding on a device.
fn button_padding(attr: &Attr, device: &str, unit: &str) -> Result<Decls, Refused> {
    let mut decls = Decls::default();
    for side in ["Top", "Bottom", "Left", "Right"] {
        decls.set(
            &format!("padding-{}", side.to_ascii_lowercase()),
            css_of(attr, &format!("paddingBtn{side}{device}"), unit)?,
        );
    }
    Ok(decls)
}

/// The separator's width, thickness, colour and style.
fn separator_line(attr: &Attr) -> Result<Decls, Refused> {
    Ok(Decls::of([
        (
            "width",
            css_of(attr, "seperatorWidth", "separatorWidthType")?,
        ),
        (
            "border-top-width",
            css_of(attr, "seperatorThickness", "thicknessUnit")?,
        ),
        ("border-top-color", get(attr, "seperatorColor").clone()),
        ("border-top-style", get(attr, "seperatorStyle").clone()),
    ]))
}

/// A title part's colour and margins.
fn text_rules(attr: &Attr, color: &str, space: &str, margin: &str) -> Result<Decls, Refused> {
    let mut decls = Decls::of([("color", get(attr, color).clone())]);
    decls.merge(&margins(attr, space, margin, "")?);
    Ok(decls)
}

/// `$attr[ $key ] . 'px solid ' . $attr[ $color ]`.
fn solid(attr: &Attr, color: &str) -> Result<Value, Refused> {
    Ok(Value::String(format!(
        "{}px solid {}",
        php::text(get(attr, "iconBorderWidth"))?,
        php::text(get(attr, color))?
    )))
}

/// The icon's background or frame by its view.
fn icon_view(attr: &Attr, d: &mut Selectors) -> Result<(), Refused> {
    let circle = " .uagb-iconbox-icon-wrap.uagb-infobox-shape-circle";
    let square = " .uagb-iconbox-icon-wrap.uagb-infobox-shape-squre";
    let hover = " .uagb-iconbox-icon-wrap:hover";
    let color = get(attr, "iconBackgroundColor");
    match get(attr, "iconView").as_str() {
        Some("Stacked") => {
            d.set(
                circle,
                Decls::of([
                    ("background-color", color.clone()),
                    ("border-radius", s("50%")),
                ]),
            );
            d.set(square, Decls::of([("background-color", color.clone())]));
            d.set(
                hover,
                Decls::of([(
                    "background-color",
                    Value::String(
                        php::text(get(attr, "iconBackgroundHoverColor"))? + " !important",
                    ),
                )]),
            );
        }
        Some("Framed") => {
            let frame = solid(attr, "iconBackgroundColor")?;
            d.set(
                circle,
                Decls::of([("border", frame.clone()), ("border-radius", s("50%"))]),
            );
            d.set(square, Decls::of([("border", frame)]));
            d.set(
                hover,
                Decls::of([("border", solid(attr, "iconBackgroundHoverColor")?)]),
            );
        }
        _ => {}
    }
    Ok(())
}

/// What the three widths share: the icon and call to action sizes.
struct Sizes {
    icon: Value,
    icon_tablet: Value,
    icon_mobile: Value,
    cta: Value,
    cta_tablet: Value,
    cta_mobile: Value,
}

/// The desktop rules before the branches.
fn desktop(attr: &Attr, sizes: &Sizes, paddings: &Paddings) -> Result<Selectors, Refused> {
    let size = &sizes.icon;
    let color = get(attr, "iconColor");
    let hover = get(attr, "iconHover");
    let padding = &paddings.plain;
    let radius = css_of(attr, "iconimgBorderRadius", "iconimgBorderRadiusUnit")?;
    let with_radius = |mut decls: Decls| {
        decls.set("border-radius", radius.clone());
        decls
    };
    let tinted = |properties: &[&str]| {
        let mut decls = all(properties, size);
        decls.set("color", color.clone());
        decls.set("fill", color.clone());
        decls
    };
    let fill = |value: &Value| Decls::of([("fill", value.clone())]);
    let hovered = Decls::of([("fill", hover.clone()), ("color", hover.clone())]);
    let mut d = Selectors::default();

    d.set(" .uagb-ifb-icon", all(&["width", "line-height"], size));
    let mut span = all(&["font-size", "width", "line-height"], size);
    span.set("color", color.clone());
    d.set(" .uagb-ifb-icon > span", span);
    d.set(" .uagb-ifb-icon svg", fill(color));
    d.set(
        ".uagb-infobox__content-wrap .uagb-ifb-icon-wrap svg",
        tinted(&["width", "height", "line-height", "font-size"]),
    );
    d.set(
        " .uagb-ifb-content .uagb-ifb-icon-wrap svg",
        tinted(&["line-height", "font-size"]),
    );
    let mut wrap = Decls::of([
        ("margin", s("auto")),
        ("display", s("inline-flex")),
        ("align-items", s("center")),
        ("justify-content", s("center")),
        ("box-sizing", s("content-box")),
    ]);
    wrap.merge(&all(&["width", "height", "line-height"], size));
    wrap.merge(padding);
    d.set(ICON_WRAP, wrap);
    d.set(ICON_WRAP_SVG, padding.clone());
    d.set(CONTENT_ICON_WRAP_SVG, padding.clone());
    d.set(
        " .uagb-ifb-content .uagb-ifb-left-title-image svg",
        tinted(&["width", "line-height", "font-size"]),
    );
    d.set(
        " .uagb-ifb-content .uagb-ifb-right-title-image svg",
        tinted(&["width", "line-height", "font-size"]),
    );
    for selector in [
        " .uagb-ifb-content .uagb-ifb-icon-wrap svg:hover",
        ".uagb-infobox-icon-right .uagb-ifb-icon-wrap > svg:hover",
        ".uagb-infobox-icon-left .uagb-ifb-icon-wrap > svg:hover",
    ] {
        d.set(selector, hovered.clone());
    }
    for selector in [
        " .uagb-infbox__link-to-all:hover ~.uagb-ifb-content .uagb-ifb-icon-wrap svg",
        ".uagb-infbox__link-to-all:hover ~.uagb-infobox__content-wrap svg",
        " .uagb-infbox__link-to-all:focus ~.uagb-ifb-content .uagb-ifb-icon-wrap svg",
        ".uagb-infbox__link-to-all:focus ~.uagb-infobox__content-wrap svg",
    ] {
        d.set(selector, fill(hover));
    }
    d.set(
        " .uagb-infobox__content-wrap .uagb-ifb-imgicon-wrap",
        padding.clone(),
    );
    d.set(
        " .uagb-infobox .uagb-ifb-image-content img",
        Decls::of([("border-radius", radius.clone())]),
    );
    for selector in [WRAP_IMG, RIGHT_IMG, LEFT_IMG, CONTENT_IMG] {
        d.set(selector, with_radius(padding.clone()));
    }
    d.set(
        " .uagb-ifb-title-wrap .uagb-ifb-title-prefix",
        text_rules(attr, "prefixColor", "prefix", "prefix")?,
    );
    d.set(
        " .uagb-ifb-title",
        text_rules(attr, "headingColor", "head", "head")?,
    );
    d.set(
        " .uagb-ifb-desc",
        text_rules(attr, "subHeadingColor", "subHead", "subHead")?,
    );
    let line = separator_line(attr)?;
    let mut spaced = line.clone();
    spaced.merge(&margins(attr, "seperator", "separator", "")?);
    d.set(SEPARATOR, spaced);
    d.set(" .uagb-infobox__content-wrap .uagb-ifb-separator", line);
    let space = css::px(attr, "ctaIconSpace")?;
    d.set(
        " .uagb-ifb-align-icon-after",
        Decls::of([("margin-left", space.clone())]),
    );
    d.set(
        " .uagb-ifb-align-icon-before",
        Decls::of([("margin-right", space)]),
    );
    let box_sizing = |unit: &str| {
        s(if get(attr, unit).as_str() == Some("%") {
            "border-box"
        } else {
            "content-box"
        })
    };
    d.set(
        ".uagb-infobox__content-wrap .uagb-ifb-content svg",
        Decls::of([("box-sizing", box_sizing("iconSizeType"))]),
    );
    d.set(
        ".uagb-infobox__content-wrap .uagb-ifb-content img",
        Decls::of([("box-sizing", box_sizing("imageWidthUnit"))]),
    );
    d.set(WRAP, css::border(attr, "infobox", "")?);
    d.set(
        ".uagb-infobox__content-wrap:hover",
        Decls::of([("border-color", get(attr, "infoboxBorderHColor").clone())]),
    );
    icon_view(attr, &mut d)?;
    Ok(d)
}

/// The tablet or mobile rules (`device` is `Tablet` or `Mobile`) before the
/// branches.
fn narrow(
    attr: &Attr,
    sizes: &Sizes,
    device: &str,
    paddings: &Paddings,
) -> Result<Selectors, Refused> {
    let tablet = device == "Tablet";
    let (size, cta) = if tablet {
        (&sizes.icon_tablet, &sizes.cta_tablet)
    } else {
        (&sizes.icon_mobile, &sizes.cta_mobile)
    };
    let padding = &paddings.plain;
    let mut d = Selectors::default();
    d.set(
        " .uagb-ifb-title-wrap .uagb-ifb-title-prefix",
        margins(attr, "prefix", "prefix", device)?,
    );
    d.set(" .uagb-ifb-title", margins(attr, "head", "head", device)?);
    d.set(
        " .uagb-ifb-desc",
        margins(attr, "subHead", "subHead", device)?,
    );
    d.set(
        WRAP_SEPARATOR,
        margins(attr, "seperator", "separator", device)?,
    );
    d.set(
        CTA_SVG,
        all(&["font-size", "height", "width", "line-height"], cta),
    );
    d.set(
        ICON_WRAP_SVG,
        sized_padding(
            &["width", "height", "line-height", "font-size"],
            size,
            padding,
        ),
    );
    d.set(
        CONTENT_ICON_WRAP_SVG,
        sized_padding(&["line-height", "font-size"], size, padding),
    );
    for selector in [RIGHT_IMG_ANY, LEFT_IMG_ANY, WRAP_SVG, CONTENT_SVG] {
        d.set(selector, padding.clone());
    }
    let icon = ["width", "line-height", "font-size"];
    if tablet {
        d.set(ICON_RIGHT_HOVER, padding.clone());
        d.set(ICON_LEFT_HOVER, padding.clone());
    } else {
        d.set(LEFT_SVG, sized_padding(&icon, size, padding));
        d.set(RIGHT_SVG, sized_padding(&icon, size, padding));
    }
    d.set(WRAP_IMG, padding.clone());
    d.set(
        SEPARATOR,
        Decls::of([(
            "width",
            css_of(
                attr,
                &format!("seperatorWidth{device}"),
                "separatorWidthType",
            )?,
        )]),
    );
    let border_box = get(attr, &format!("imageWidthUnit{device}")).as_str() == Some("%");
    d.set(
        ".uagb-infobox__content-wrap .uagb-ifb-content img",
        Decls::of([(
            "box-sizing",
            s(if border_box {
                "border-box"
            } else {
                "content-box"
            }),
        )]),
    );
    d.set(" .uagb-ifb-icon", all(&["width", "line-height"], size));
    d.set(
        " .uagb-ifb-icon > span",
        all(&["font-size", "width", "line-height"], size),
    );
    let mut wrap = all(&["width", "height", "line-height"], size);
    wrap.merge(padding);
    d.set(ICON_WRAP, wrap);
    if tablet {
        d.set(LEFT_SVG, all(&icon, size));
        d.set(RIGHT_SVG, all(&icon, size));
    }
    d.set(WRAP, css::border(attr, "infobox", device)?);
    Ok(d)
}

/// The right to left rules of the desktop, tablet or mobile width
/// (`device` is `""`, `Tablet` or `Mobile`): the icon's side paddings swapped.
fn mirrored(device: &str, paddings: &Paddings) -> Selectors {
    let swapped = &paddings.swapped;
    let list: &[&str] = match device {
        "" => &[
            ICON_WRAP,
            ICON_WRAP_SVG,
            CONTENT_ICON_WRAP_SVG,
            WRAP_IMG,
            RIGHT_IMG,
            LEFT_IMG,
            CONTENT_IMG,
        ],
        "Tablet" => &[
            ICON_WRAP_SVG,
            CONTENT_ICON_WRAP_SVG,
            RIGHT_IMG_ANY,
            LEFT_IMG_ANY,
            WRAP_SVG,
            CONTENT_SVG,
            ICON_RIGHT_HOVER,
            ICON_LEFT_HOVER,
            WRAP_IMG,
        ],
        _ => &[
            ICON_WRAP_SVG,
            CONTENT_ICON_WRAP_SVG,
            RIGHT_IMG_ANY,
            LEFT_IMG_ANY,
            WRAP_SVG,
            CONTENT_SVG,
            LEFT_SVG,
            RIGHT_SVG,
            WRAP_IMG,
        ],
    };
    let mut d = Selectors::default();
    for selector in list {
        d.set(selector, swapped.clone());
    }
    d
}

/// `'left'` and `'right'` swapped, anything else kept.
fn flipped(align: &Value) -> Value {
    match align.as_str() {
        Some("left") => s("right"),
        Some("right") => s("left"),
        _ => align.clone(),
    }
}

/// The text alignment rules of the icon positions, in the three widths and
/// for a right to left page.
fn alignment(attr: &Attr, normal: &mut Combined, rtl: &mut Combined) {
    let position = get(attr, "iconimgPosition").as_str();
    let stacked = matches!(position, Some("above-title" | "below-title"));
    let [align, tablet, mobile] =
        ["headingAlign", "headingAlignTablet", "headingAlignMobile"].map(|key| get(attr, key));
    let text = |value: &Value| Decls::of([("text-align", value.clone())]);
    if stacked {
        normal
            .desktop
            .set(" .uagb-infobox__content-wrap", text(align));
        rtl.desktop.set(WRAP, text(&flipped(align)));
    } else {
        rtl.desktop.set(
            ".uagb-infobox-left",
            Decls::of([("text-align", s("right"))]),
        );
        rtl.desktop.set(
            ".uagb-infobox-right",
            Decls::of([("text-align", s("left"))]),
        );
    }
    let own = match position {
        Some("above-title") => ABOVE,
        Some("below-title") => BELOW,
        _ => return,
    };
    normal.desktop.set(own, text(align));
    normal.tablet.set(own, text(tablet));
    normal.mobile.set(own, text(mobile));
    rtl.desktop.set(own, text(&flipped(align)));
    rtl.tablet.set(own, text(&flipped(tablet)));
    rtl.mobile.set(own, text(&flipped(mobile)));
}

/// The call to action's arrow spacing, before or after its text.
fn arrow(attr: &Attr, normal: &mut Combined, rtl: &mut Combined) -> Result<(), Refused> {
    let after = get(attr, "ctaIconPosition").as_str() == Some("after");
    let (near, far) = if after {
        ("margin-left", "margin-right")
    } else {
        ("margin-right", "margin-left")
    };
    let selector = if after {
        ".uagb-infobox__content-wrap .uagb-infobox-cta-link > svg "
    } else {
        CTA_ARROW
    };
    for (own, mirror, space) in [
        (&mut normal.desktop, &mut rtl.desktop, "ctaIconSpace"),
        (&mut normal.tablet, &mut rtl.tablet, "ctaIconSpaceTablet"),
        (&mut normal.mobile, &mut rtl.mobile, "ctaIconSpaceMobile"),
    ] {
        let spacing = css_of(attr, space, "ctaIconSpaceType")?;
        own.set(selector, Decls::of([(near, spacing.clone())]));
        mirror.set(CTA_ARROW, Decls::of([(far, spacing), (near, s("0px"))]));
    }
    Ok(())
}

/// The icon's side by side layout on tablet and mobile.
fn stack(attr: &Attr, normal: &mut Combined) {
    if !matches!(
        get(attr, "iconimgPosition").as_str(),
        Some("left" | "right")
    ) {
        return;
    }
    let display = |value: &str| Decls::of([("display", s(value))]);
    match get(attr, "stack").as_str() {
        Some("none") => {
            normal.tablet.set(MARGIN_WRAPPER, display("flex"));
            normal.mobile.set(MARGIN_WRAPPER, display("flex"));
        }
        Some("mobile") => {
            normal.tablet.set(MARGIN_WRAPPER, display("flex"));
            normal.mobile.set(MARGIN_WRAPPER, display("block"));
        }
        _ => {}
    }
}

/// The block's padding and margin in the three widths.
fn spacing(attr: &Attr, normal: &mut Combined) -> Result<(), Refused> {
    for (selectors, device) in [
        (&mut normal.desktop, ""),
        (&mut normal.tablet, "Tablet"),
        (&mut normal.mobile, "Mobile"),
    ] {
        let padding = block_box(attr, "Padding", device)?;
        let mut margin = padding.clone();
        margin.merge(&block_box(attr, "Margin", device)?);
        selectors.set(NOT_MARGIN, padding);
        selectors.set(HAS_MARGIN, margin);
    }
    Ok(())
}

/// The image's width, where its width type asks for one.
fn image_width(attr: &Attr, normal: &mut Combined) -> Result<(), Refused> {
    if truthy(get(attr, "imageWidthType")) {
        for (selectors, device, any) in [
            (&mut normal.desktop, "", false),
            (&mut normal.mobile, "Mobile", true),
            (&mut normal.tablet, "Tablet", true),
        ] {
            let width = Decls::of([(
                "width",
                css_of(
                    attr,
                    &format!("imageWidth{device}"),
                    &format!("imageWidthUnit{device}"),
                )?,
            )]);
            let tag = if any { " img" } else { " > img" };
            for selector in [
                format!(" .uagb-ifb-content .uagb-ifb-image-content{tag}"),
                format!(".uagb-infobox__content-wrap .uagb-ifb-image-content{tag}"),
                format!(" .uagb-ifb-content .uagb-ifb-left-title-image{tag}"),
                format!(" .uagb-ifb-content .uagb-ifb-right-title-image{tag}"),
            ] {
                selectors.set(&selector, width.clone());
            }
        }
    }
    Ok(())
}

/// The call to action link as text, where the theme does not style it.
fn text_link(attr: &Attr, sizes: &Sizes, d: &mut Selectors) {
    let hover = Decls::of([("color", get(attr, "ctaLinkHoverColor").clone())]);
    let fill = Decls::of([("fill", get(attr, "ctaLinkHoverColor").clone())]);
    let link = " div.uagb-ifb-button-wrapper a.uagb-infobox-cta-link";
    d.set(
        link,
        Decls::of([
            ("text-decoration", get(attr, "ctaDecoration").clone()),
            ("color", get(attr, "ctaLinkColor").clone()),
        ]),
    );
    d.set(&format!("{link}:hover"), hover.clone());
    d.set(&format!("{link}:focus"), hover);
    d.set(" .uagb-infobox-cta-link:hover svg", fill.clone());
    d.set(" .uagb-infobox-cta-link:focus svg", fill);
    let mut svg = all(&["font-size", "height", "width", "line-height"], &sizes.cta);
    svg.set("fill", get(attr, "ctaLinkColor").clone());
    d.set(CTA_SVG, svg);
}

/// The call to action link as a button, where the theme does not style it.
fn button(attr: &Attr, sizes: &Sizes, normal: &mut Combined) -> Result<(), Refused> {
    let border = css::border(attr, "btn", "")?;
    let border = css::deprecated_border(
        &border,
        (
            get(attr, "ctaBorderWidth"),
            get(attr, "ctaBorderRadius"),
            get(attr, "ctaBorderColor"),
            get(attr, "ctaBorderStyle"),
        ),
    )?;
    let border_tablet = css::border(attr, "btn", "Tablet")?;
    let border_mobile = css::border(attr, "btn", "Mobile")?;
    let d = &mut normal.desktop;
    let link_color = get(attr, "ctaBtnLinkColor");
    let hover_color = get(attr, "ctaLinkHoverColor");
    let hover_border = css::first_set(
        get(attr, "btnBorderHColor"),
        get(attr, "ctaBorderhoverColor"),
    );
    let background = |kind: &str, color: &str| {
        if get(attr, kind).as_str() == Some("color") {
            get(attr, color).clone()
        } else {
            s("transparent")
        }
    };
    let padding = button_padding(attr, "", "paddingBtnUnit")?;
    d.set(
        " div.uagb-ifb-button-wrapper a.uagb-infobox-cta-link",
        Decls::of([("text-decoration", get(attr, "ctaDecoration").clone())]),
    );
    d.set(
        CTA_SVG,
        all(&["font-size", "height", "width", "line-height"], &sizes.cta),
    );
    let mut plain = Decls::of([
        ("color", link_color.clone()),
        ("background-color", get(attr, "ctaBgColor").clone()),
    ]);
    plain.merge(&padding);
    d.set(
        " .wp-block-button.uagb-ifb-button-wrapper .uagb-infobox-cta-link",
        plain,
    );
    let mut styled = Decls::of([
        ("color", link_color.clone()),
        ("background-color", background("ctaBgType", "ctaBgColor")),
    ]);
    styled.merge(&padding);
    styled.merge(&border);
    d.set(BUTTON, styled);
    d.set(
        " .uagb-ifb-button-wrapper .uagb-infobox-cta-link svg",
        Decls::of([("fill", link_color.clone())]),
    );
    let state = Decls::of([
        ("color", hover_color.clone()),
        (
            "background-color",
            background("ctaBgHoverType", "ctaBgHoverColor"),
        ),
        ("border-color", hover_border.clone()),
    ]);
    let edge = Decls::of([("border-color", hover_border)]);
    d.set(&format!("{BUTTON}:hover"), state.clone());
    d.set(" .uagb-infobox-cta-link:hover", edge.clone());
    d.set(
        " .wp-block-button.uagb-ifb-button-wrapper .uagb-infobox-cta-link:hover > svg",
        Decls::of([("fill", hover_color.clone())]),
    );
    d.set(&format!("{BUTTON}:focus"), state);
    d.set(" .uagb-infobox-cta-link:focus", edge);
    d.set(CTA_LINK, border);
    normal.tablet.set(CTA_LINK, border_tablet);
    normal.mobile.set(CTA_LINK, border_mobile);
    for (selectors, device, unit) in [
        (&mut normal.tablet, "Tablet", "tabletPaddingBtnUnit"),
        (&mut normal.mobile, "Mobile", "mobilePaddingBtnUnit"),
    ] {
        selectors.set(BUTTON, button_padding(attr, device, unit)?);
    }
    Ok(())
}

/// The CSS of an Info Box block.
pub fn css(attr: &Attr, id: &str, _: &Site) -> Result<DeviceCss, Refused> {
    no_google_font(attr)?;
    let mut attr = attr.clone();
    for (own, wider) in [
        ("iconSizeTablet", "iconSize"),
        ("iconSizeMobile", "iconSizeTablet"),
        ("ctaIconSpaceTablet", "ctaIconSpace"),
        ("ctaIconSpaceMobile", "ctaIconSpaceTablet"),
        ("imageWidthTablet", "imageWidth"),
        ("imageWidthMobile", "imageWidthTablet"),
    ] {
        let value = php::numeric_or(get(&attr, own), get(&attr, wider));
        attr.insert(String::from(own), value);
    }
    let attr = &attr;
    let cta = css_of(attr, "ctaFontSize", "ctaFontSizeType")?;
    let cta_of = |device: &str| -> Result<Value, Refused> {
        let value = attr.get(&format!("ctaFontSize{device}"));
        let unit = attr.get(&format!("ctaFontSizeType{device}"));
        match (value, unit) {
            (Some(value), Some(unit)) if !unit.is_null() => css_value(value, unit),
            _ => Ok(cta.clone()),
        }
    };
    let sizes = Sizes {
        icon: css_of(attr, "iconSize", "iconSizeType")?,
        icon_tablet: css_of(attr, "iconSizeTablet", "iconSizeType")?,
        icon_mobile: css_of(attr, "iconSizeMobile", "iconSizeType")?,
        cta_tablet: cta_of("Tablet")?,
        cta_mobile: cta_of("Mobile")?,
        cta: cta.clone(),
    };
    let paddings = [
        Paddings::of(attr, "")?,
        Paddings::of(attr, "Tablet")?,
        Paddings::of(attr, "Mobile")?,
    ];
    let mut normal = Combined {
        desktop: desktop(attr, &sizes, &paddings[0])?,
        tablet: narrow(attr, &sizes, "Tablet", &paddings[1])?,
        mobile: narrow(attr, &sizes, "Mobile", &paddings[2])?,
    };
    let mut rtl = Combined {
        desktop: mirrored("", &paddings[0]),
        tablet: mirrored("Tablet", &paddings[1]),
        mobile: mirrored("Mobile", &paddings[2]),
    };
    let themed = !truthy(get(attr, "inheritFromTheme"));
    let cta_type = get(attr, "ctaType").as_str();
    if cta_type == Some("text") && themed {
        text_link(attr, &sizes, &mut normal.desktop);
    }
    alignment(attr, &mut normal, &mut rtl);
    stack(attr, &mut normal);
    spacing(attr, &mut normal)?;
    image_width(attr, &mut normal)?;
    arrow(attr, &mut normal, &mut rtl)?;
    if get(attr, "imageWidthUnit").as_str() == Some("%") {
        normal.desktop.put(
            " .uagb-ifb-content .uagb-ifb-image-content > img",
            "box-sizing",
            s("border-box"),
        );
    }
    if themed && cta_type == Some("button") {
        button(attr, &sizes, &mut normal)?;
    }
    css::typography(attr, "head", " .uagb-ifb-title", &mut normal)?;
    let description = if truthy(get(attr, "enableMultilineParagraph")) {
        " .uagb-ifb-desc p"
    } else {
        " .uagb-ifb-desc"
    };
    css::typography(attr, "subHead", description, &mut normal)?;
    css::typography(attr, "prefix", " .uagb-ifb-title-prefix", &mut normal)?;
    if themed {
        css::typography(attr, "cta", " .uagb-infobox-cta-link", &mut normal)?;
    }
    let (base, base_rtl) = if truthy(get(attr, "classMigrate")) {
        (".uagb-block-", "[dir=rtl] .uagb-block-")
    } else {
        ("#uagb-infobox-", "[dir=rtl] #uagb-infobox-")
    };
    let mut joined = DeviceCss::default();
    for (selectors, base) in [(&normal, base), (&rtl, base_rtl)] {
        let css = css::generate_all_css(selectors, &format!("{base}{id}"))?;
        joined.desktop.push_str(&css.desktop);
        joined.tablet.push_str(&css.tablet);
        joined.mobile.push_str(&css.mobile);
    }
    Ok(joined)
}

#[cfg(test)]
mod tests;
