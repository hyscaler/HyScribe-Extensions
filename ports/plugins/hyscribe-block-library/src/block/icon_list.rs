// SPDX-License-Identifier: AGPL-3.0-or-later

//! `includes/blocks/icon-list/frontend.css.php` and
//! `includes/blocks/icon-list-child/frontend.css.php` with
//! `UAGB_Block_Helper::get_icon_list_child_selectors()`: the Icon List
//! block and its items.

use alloc::format;

use serde_json::Value;

use super::Site;
use crate::css::{self, Attr, Combined, Decls, DeviceCss, Selectors, css_of, css_value, get, s};
use crate::php::{self, Refused, truthy};

/// `$attr[ $key ] . ' !important'`.
fn important(attr: &Attr, key: &str) -> Result<Value, Refused> {
    Ok(Value::String(format!(
        "{} !important",
        php::text(get(attr, key))?
    )))
}

/// The margin and padding of an item (`child`) or of the list (`block`) on
/// one device (`""`, `Tablet` or `Mobile`).
fn spacing(attr: &Attr, prefix: &str, device: &str) -> Result<Decls, Refused> {
    let mut decls = Decls::default();
    for (property, kind) in [("margin", "Margin"), ("padding", "Padding")] {
        for (side, name) in [
            ("top", "Top"),
            ("right", "Right"),
            ("bottom", "Bottom"),
            ("left", "Left"),
        ] {
            decls.set(
                &format!("{property}-{side}"),
                css_of(
                    attr,
                    &format!("{prefix}{name}{kind}{device}"),
                    &format!("{prefix}{kind}Unit{device}"),
                )?,
            );
        }
    }
    Ok(decls)
}

/// The CSS of an item of an Icon List block.
pub fn child_css(attr: &Attr, id: &str, _: &Site) -> Result<DeviceCss, Refused> {
    let wrapper = ".wp-block-uagb-icon-list-child";
    let mut d = Selectors::default();
    let colors = [
        ("icon_color", " .uagb-icon-list__source-wrap svg", true),
        (
            "icon_hover_color",
            ":hover .uagb-icon-list__source-wrap svg",
            true,
        ),
        ("label_color", " .uagb-icon-list__label", false),
        ("label_hover_color", ":hover .uagb-icon-list__label", false),
    ];
    for (key, selector, both) in colors {
        if truthy(get(attr, key)) {
            let mut decls = Decls::default();
            if both {
                decls.set("fill", important(attr, key)?);
            }
            decls.set("color", important(attr, key)?);
            d.set(&format!("{wrapper}{selector}"), decls);
        }
    }
    d.set(
        &format!("{wrapper} .uagb-icon-list__source-wrap"),
        Decls::of([
            ("background", important(attr, "icon_bg_color")?),
            ("border-color", important(attr, "icon_border_color")?),
        ]),
    );
    d.set(
        &format!("{wrapper}:hover .uagb-icon-list__source-wrap"),
        Decls::of([
            ("background", important(attr, "icon_bg_hover_color")?),
            ("border-color", important(attr, "icon_border_hover_color")?),
        ]),
    );
    let item = format!("{wrapper}.wp-block-uagb-icon-list-child.wp-block-uagb-icon-list-child");
    d.set(&item, spacing(attr, "child", "")?);
    let mut t = Selectors::default();
    t.set(&item, spacing(attr, "child", "Tablet")?);
    let mut m = Selectors::default();
    m.set(&item, spacing(attr, "child", "Mobile")?);
    let base = format!(".uagb-block-{id}");
    css::generate_all_css(
        &Combined {
            desktop: d,
            tablet: t,
            mobile: m,
        },
        &base,
    )
}

/// `is_numeric( $value ) ? $value : $fallback`.
fn numeric_or(value: &Value, fallback: &Value) -> Value {
    if php::is_numeric(value) {
        value.clone()
    } else {
        fallback.clone()
    }
}

/// `$attr[ $key ]` text followed by `$attr[ $unit ]` text, as PHP concatenates them.
fn joined(attr: &Attr, first: &str, then: &str) -> Result<Value, Refused> {
    Ok(Value::String(
        php::text(get(attr, first))? + &php::text(get(attr, then))?,
    ))
}

/// `$attr[ $key ] . '!important'`.
fn decoration(attr: &Attr) -> Result<Value, Refused> {
    Ok(Value::String(
        php::text(get(attr, "fontDecoration"))? + "!important",
    ))
}

/// `flex-start`, `flex-end` or `center` for left, right and centre.
fn flex_side(align: &Value, otherwise: &Value) -> Value {
    match align.as_str() {
        Some("left") => s("flex-start"),
        Some("right") => s("flex-end"),
        Some("center") => s("center"),
        _ => otherwise.clone(),
    }
}

/// The rules of `.uagb-icon-list__wrap` on one device.
fn wrap(attr: &Attr, device: &str, justify: &Value) -> Result<Decls, Refused> {
    let mut decls = Decls::of([
        ("display", s("flex")),
        ("flex-direction", s("row")),
        ("justify-content", justify.clone()),
        ("-webkit-box-pack", justify.clone()),
        ("-ms-flex-pack", justify.clone()),
        ("-webkit-box-align", s("center")),
        ("-ms-flex-align", s("center")),
        ("align-items", s("center")),
    ]);
    decls.merge(&spacing(attr, "block", device)?);
    Ok(decls)
}

/// The `vertical` layout on one device: the wrap turns into a column.
fn column(selectors: &mut Selectors, align: &Value) {
    let wrap = " .uagb-icon-list__wrap";
    selectors.put(wrap, "flex-direction", s("column"));
    for property in ["align-items", "-webkit-box-align", "-ms-flex-align"] {
        selectors.put(wrap, property, align.clone());
    }
    for property in ["justify-content", "-webkit-box-pack", "-ms-flex-pack"] {
        selectors.put(wrap, property, s("center"));
    }
}

/// The `horizontal` and `vertical` layouts of the items on one device, `gap`
/// being what the device divides and `last` whether the last item loses its margin.
fn layout(
    selectors: &mut Selectors,
    (layout, gap, gap_type): (&Value, &Value, &Value),
    align: &Value,
    last: bool,
) -> Result<(), Refused> {
    let item = ".wp-block-uagb-icon-list .wp-block-uagb-icon-list-child";
    match layout.as_str() {
        Some("horizontal") => {
            let side = css_value(&php::half(gap)?, gap_type)?;
            selectors.set(
                item,
                Decls::of([
                    ("margin-left", side.clone()),
                    ("margin-right", side),
                    ("display", s("inline-flex")),
                ]),
            );
            selectors.set(
                &format!("{item}:first-child"),
                Decls::of([("margin-left", Value::from(0))]),
            );
            if last {
                selectors.set(
                    &format!("{item}:last-child"),
                    Decls::of([("margin-right", Value::from(0))]),
                );
            }
        }
        Some("vertical") => {
            column(selectors, align);
            selectors.set(
                item,
                Decls::of([
                    ("margin-left", Value::from(0)),
                    ("margin-right", Value::from(0)),
                    ("margin-bottom", css_value(gap, gap_type)?),
                ]),
            );
        }
        _ => {}
    }
    Ok(())
}

/// The label's rules on a smaller device.
fn label(attr: &Attr, device: &str) -> Result<Decls, Refused> {
    Ok(Decls::of([
        (
            "font-size",
            css_of(attr, &format!("fontSize{device}"), "fontSizeType")?,
        ),
        (
            "line-height",
            css_of(attr, &format!("lineHeight{device}"), "lineHeightType")?,
        ),
        (
            "letter-spacing",
            css_of(
                attr,
                &format!("labelLetterSpacing{device}"),
                "labelLetterSpacingType",
            )?,
        ),
    ]))
}

/// The CSS of an Icon List block with migrated items.
pub fn css(attr: &Attr, id: &str, _: &Site) -> Result<DeviceCss, Refused> {
    if get(attr, "loadGoogleFonts") == &Value::Bool(true) {
        return Err(Refused::new("a Google font"));
    }
    if !truthy(get(attr, "childMigrate")) {
        return Err(Refused::new("icon list items of the older format"));
    }
    let size = get(attr, "size");
    let size_tablet = numeric_or(get(attr, "sizeTablet"), size);
    let size_mobile = numeric_or(get(attr, "sizeMobile"), &size_tablet);
    let bg_tablet = numeric_or(get(attr, "bgSizeTablet"), get(attr, "bgSize"));
    let bg_mobile = numeric_or(get(attr, "bgSizeMobile"), &bg_tablet);
    let border_tablet = numeric_or(get(attr, "borderTablet"), get(attr, "border"));
    let border_mobile = numeric_or(get(attr, "borderMobile"), &border_tablet);
    let gap_tablet = numeric_or(get(attr, "gapTablet"), get(attr, "gap"));
    let gap_mobile = numeric_or(get(attr, "gapMobile"), &gap_tablet);
    for operand in [size, &size_tablet, &size_mobile] {
        php::operand(operand)?;
    }

    let align = get(attr, "align");
    let alignment = flex_side(align, &s("center"));
    let alignment_tablet = flex_side(get(attr, "alignTablet"), &alignment);
    let alignment_mobile = flex_side(get(attr, "alignMobile"), &alignment_tablet);
    let layout_tablet = if truthy(get(attr, "iconLayoutTablet")) {
        get(attr, "iconLayoutTablet")
    } else {
        get(attr, "icon_layout")
    };
    let layout_mobile = if truthy(get(attr, "iconLayoutMobile")) {
        get(attr, "iconLayoutMobile")
    } else {
        layout_tablet
    };

    let unit = get(attr, "sizeType");
    let icon_size = css_value(size, unit)?;
    let icon_size_tablet = css_value(&size_tablet, unit)?;
    let icon_size_mobile = css_value(&size_mobile, unit)?;
    let position = if get(attr, "iconPosition").as_str() == Some("top") {
        s("flex-start")
    } else {
        s("center")
    };
    let position_of = |own: &str, wider: &Value| match get(attr, own).as_str() {
        Some("top") => s("flex-start"),
        Some("middle") => s("center"),
        _ => wider.clone(),
    };
    let position_tablet = position_of("iconPositionTablet", &position);
    let position_mobile = position_of("iconPositionMobile", &position_tablet);
    // The tablet and mobile borders are numeric or the checked desktop one.
    php::above_zero(get(attr, "border"))?;
    let solid = |border: &Value| {
        s(if php::above_zero(border).unwrap_or(false) {
            "solid"
        } else {
            ""
        })
    };

    let mut d = Selectors::default();
    let mut t = Selectors::default();
    let mut m = Selectors::default();
    let image = " .uagb-icon-list__source-image";
    let svg = " .wp-block-uagb-icon-list-child .uagb-icon-list__source-wrap svg";
    let source = " .wp-block-uagb-icon-list-child .uagb-icon-list__source-wrap";
    let label_selector = " .wp-block-uagb-icon-list-child .uagb-icon-list__label";
    let wrap_selector = " .uagb-icon-list__wrap";
    let item = " .wp-block-uagb-icon-list-child";

    d.set(image, Decls::of([("width", icon_size.clone())]));
    d.set(
        svg,
        Decls::of([
            ("width", icon_size.clone()),
            ("height", icon_size.clone()),
            ("font-size", icon_size),
            ("color", get(attr, "iconColor").clone()),
            ("fill", get(attr, "iconColor").clone()),
        ]),
    );
    d.set(
        source,
        Decls::of([
            ("background", get(attr, "iconBgColor").clone()),
            ("border-color", get(attr, "iconBorderColor").clone()),
            ("padding", css_of(attr, "bgSize", "bgSizeType")?),
            (
                "border-radius",
                css_value(get(attr, "borderRadius"), &s("px"))?,
            ),
            ("border-style", solid(get(attr, "border"))),
            ("border-width", css_of(attr, "border", "borderType")?),
            ("align-self", position),
        ]),
    );
    let decoration = decoration(attr)?;
    let font_size = css_of(attr, "fontSize", "fontSizeType")?;
    let line_height = joined(attr, "lineHeight", "lineHeightType")?;
    d.set(
        label_selector,
        Decls::of([
            ("font-size", font_size.clone()),
            ("font-family", get(attr, "fontFamily").clone()),
            ("text-transform", get(attr, "fontTransform").clone()),
            ("text-decoration", decoration.clone()),
            ("font-style", get(attr, "fontStyle").clone()),
            ("font-weight", get(attr, "fontWeight").clone()),
            ("line-height", line_height.clone()),
            (
                "letter-spacing",
                css_of(attr, "labelLetterSpacing", "labelLetterSpacingType")?,
            ),
            ("color", get(attr, "labelColor").clone()),
        ]),
    );
    d.set(wrap_selector, wrap(attr, "", &alignment)?);
    d.set(
        " .wp-block-uagb-icon-list-child:hover .uagb-icon-list__source-wrap svg",
        Decls::of([
            ("color", get(attr, "iconHoverColor").clone()),
            ("fill", get(attr, "iconHoverColor").clone()),
        ]),
    );
    d.set(
        " .wp-block-uagb-icon-list-child:hover .uagb-icon-list__label",
        Decls::of([("color", get(attr, "labelHoverColor").clone())]),
    );
    d.set(
        " .wp-block-uagb-icon-list-child:hover .uagb-icon-list__source-wrap",
        Decls::of([
            ("background", get(attr, "iconBgHoverColor").clone()),
            ("border-color", get(attr, "iconBorderHoverColor").clone()),
        ]),
    );
    d.set(
        " .uagb-icon-list__label",
        Decls::of([("text-align", align.clone())]),
    );
    d.set(
        item,
        Decls::of([
            ("font-family", get(attr, "fontFamily").clone()),
            ("text-transform", get(attr, "fontTransform").clone()),
            ("text-decoration", decoration),
            ("font-style", get(attr, "fontStyle").clone()),
            ("font-weight", get(attr, "fontWeight").clone()),
            ("font-size", font_size),
            ("line-height", line_height),
        ]),
    );

    t.set(image, Decls::of([("width", icon_size_tablet.clone())]));
    t.set(
        svg,
        Decls::of([
            ("width", icon_size_tablet.clone()),
            ("height", icon_size_tablet.clone()),
            ("font-size", icon_size_tablet),
        ]),
    );
    t.set(
        &format!("{source} "),
        Decls::of([
            (
                "border-radius",
                css_of(attr, "borderRadiusTablet", "borderRadiusType")?,
            ),
            ("padding", css_value(&bg_tablet, &s("px"))?),
            ("border-style", solid(&border_tablet)),
            (
                "border-width",
                css_value(&border_tablet, get(attr, "borderType"))?,
            ),
            ("align-self", position_tablet),
        ]),
    );
    t.set(label_selector, label(attr, "Tablet")?);
    t.set(wrap_selector, wrap(attr, "Tablet", &alignment_tablet)?);
    t.set(
        " .uagb-icon-list__label",
        Decls::of([("text-align", get(attr, "alignTablet").clone())]),
    );

    m.set(image, Decls::of([("width", icon_size_mobile.clone())]));
    m.set(
        " .uagb-icon-list__label",
        Decls::of([("text-align", get(attr, "alignMobile").clone())]),
    );
    m.set(
        svg,
        Decls::of([
            ("width", icon_size_mobile.clone()),
            ("height", icon_size_mobile.clone()),
            ("font-size", icon_size_mobile),
        ]),
    );
    m.set(
        source,
        Decls::of([
            (
                "border-radius",
                css_of(attr, "borderRadiusMobile", "borderRadiusType")?,
            ),
            ("padding", css_value(&bg_mobile, &s("px"))?),
            ("border-style", solid(&border_mobile)),
            (
                "border-width",
                css_value(&border_mobile, get(attr, "borderType"))?,
            ),
            ("align-self", position_mobile),
        ]),
    );
    m.set(label_selector, label(attr, "Mobile")?);
    m.set(wrap_selector, wrap(attr, "Mobile", &alignment_mobile)?);

    layout(
        &mut d,
        (
            get(attr, "icon_layout"),
            get(attr, "gap"),
            get(attr, "gapType"),
        ),
        &alignment,
        true,
    )?;
    layout(
        &mut t,
        (layout_tablet, &gap_tablet, get(attr, "gapType")),
        &alignment_tablet,
        false,
    )?;
    layout(
        &mut m,
        (layout_mobile, &gap_mobile, get(attr, "gapType")),
        &alignment_mobile,
        false,
    )?;

    let source_wrap = " .uagb-icon-list__source-wrap";
    let hide_label = truthy(get(attr, "hideLabel"));
    if align.as_str() == Some("right") && hide_label {
        for selectors in [&mut d, &mut m, &mut t] {
            selectors.set(source_wrap, Decls::of([("margin-right", s("0px"))]));
        }
    } else {
        let placement = get(attr, "iconPlacement").as_str();
        let property = match placement {
            Some("before") if !hide_label => Some("margin-right"),
            Some("after") if !hide_label => Some("margin-left"),
            _ => None,
        };
        if let Some(property) = property {
            for (selectors, gap) in [
                (&mut d, "inner_gap"),
                (&mut m, "innerGapMobile"),
                (&mut t, "innerGapTablet"),
            ] {
                selectors.set(
                    source_wrap,
                    Decls::of([(property, css_of(attr, gap, "innerGapType")?)]),
                );
            }
            if placement == Some("after") {
                d.set(
                    " .wp-block-uagb-icon-list-child ",
                    Decls::of([("flex-direction", s("row-reverse"))]),
                );
            }
        }
        if align.as_str() == Some("center") {
            d.set(item, Decls::of([("text-align", s("center"))]));
        }
    }

    let base = if truthy(get(attr, "classMigrate")) {
        ".wp-block-uagb-icon-list.uagb-block-"
    } else {
        "#uagb-icon-list-"
    };
    css::generate_all_css(
        &Combined {
            desktop: d,
            tablet: t,
            mobile: m,
        },
        &format!("{base}{id}"),
    )
}

#[cfg(test)]
mod tests;
