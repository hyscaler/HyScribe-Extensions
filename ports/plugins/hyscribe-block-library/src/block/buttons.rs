// SPDX-License-Identifier: AGPL-3.0-or-later

//! `includes/blocks/buttons/frontend.css.php` and
//! `includes/blocks/buttons-child/frontend.css.php`, with
//! `UAGB_Block_Helper::get_buttons_child_selectors()`: the Buttons block
//! and the button inside it.

use alloc::format;
use alloc::string::{String, ToString};

use serde_json::Value;

use super::Site;
use crate::css::{
    self, Attr, Combined, Decls, DeviceCss, Gradient, Selectors, css_of, css_value, first_set, get,
    px, s,
};
use crate::php::{self, Refused, truthy};

/// `UAGB_Block_JS::blocks_buttons_gfont()`: a Google font is not ported.
fn no_google_font(attr: &Attr) -> Result<(), Refused> {
    if get(attr, "loadGoogleFonts") == &Value::Bool(true) {
        return Err(Refused::new("a Google font"));
    }
    Ok(())
}

/// The four sides of a box in this block's order (top, bottom, left, right),
/// each from the attribute `key` names for the side, with the one `unit`.
fn box_sides(
    attr: &Attr,
    property: &str,
    key: impl Fn(&str) -> String,
    unit: &str,
) -> Result<Decls, Refused> {
    let mut decls = Decls::default();
    for side in ["top", "bottom", "left", "right"] {
        decls.set(
            &format!("{property}-{side}"),
            css_of(attr, &key(side), unit)?,
        );
    }
    Ok(decls)
}

/// The margin of a device, `""` for desktop.
fn margins(attr: &Attr, device: &str) -> Result<Decls, Refused> {
    box_sides(
        attr,
        "margin",
        |side| format!("{side}Margin{device}"),
        "marginType",
    )
}

/// `get_fallback_number( $attr[ $key ], $key, 'buttons-child' )` as a length
/// in pixels.
fn fallback_px(attr: &Attr, key: &str, site: &Site) -> Result<Value, Refused> {
    let value = get(attr, key);
    let chosen = if php::is_numeric(value) {
        value.clone()
    } else {
        super::defaults_for("buttons-child", site)
            .get(key)
            .cloned()
            .unwrap_or(Value::Null)
    };
    css_value(&chosen, &s("px"))
}

/// The places and angle of a gradient on one device.
struct Stops(Value, Value, Value);

/// The gradient `prefix` names (`""` or `hover`) as `get_buttons_child_selectors()`
/// builds it for each device, a device taking the wider one's value where its
/// own is not numeric.
fn gradients(attr: &Attr, prefix: &str) -> Result<[Decls; 3], Refused> {
    let own = |device: &str, wider: &Stops| {
        let pick = |name: String, fallback: &Value| {
            let value = get(attr, &name);
            if php::is_numeric(value) {
                value.clone()
            } else {
                fallback.clone()
            }
        };
        Stops(
            pick(format!("{prefix}gradientLocation{device}1"), &wider.0),
            pick(format!("{prefix}gradientLocation{device}2"), &wider.1),
            pick(format!("{prefix}gradientAngle{device}"), &wider.2),
        )
    };
    let desktop = Stops(
        get(attr, &format!("{prefix}gradientLocation1")).clone(),
        get(attr, &format!("{prefix}gradientLocation2")).clone(),
        get(attr, &format!("{prefix}gradientAngle")).clone(),
    );
    let tablet = own("Tablet", &desktop);
    let mobile = own("Mobile", &tablet);
    let select = get(attr, &format!("{prefix}selectGradient"));
    let one = |stops: &Stops| {
        css::gradient_background(&Gradient {
            value: get(attr, &format!("{prefix}gradientValue")),
            colors: (
                get(attr, &format!("{prefix}gradientColor1")),
                get(attr, &format!("{prefix}gradientColor2")),
            ),
            kind: get(attr, &format!("{prefix}gradientType")),
            place: (&stops.0, &stops.1, &stops.2),
            select,
        })
    };
    Ok([one(&desktop)?, one(&tablet)?, one(&mobile)?])
}

/// `generate_shadow_css()` of the shadow whose attributes `suffix` names.
fn shadow(attr: &Attr, suffix: &str, alt: &str) -> Result<Value, Refused> {
    let at = |name: &str| get(attr, &format!("boxShadow{name}{suffix}"));
    css::shadow(
        (at("HOffset"), at("VOffset"), at("Blur"), at("Spread")),
        at("Color"),
        at("Position"),
        get(attr, alt),
    )
    .map(Value::String)
}

/// `get_buttons_child_selectors( $attr, $id, $child_migrate )`.
fn child_selectors(
    attr: &Attr,
    id: &str,
    migrated: bool,
    site: &Site,
) -> Result<Combined, Refused> {
    let mut attr = attr.clone();
    let wrapper = if migrated {
        String::from(" .uagb-buttons-repeater")
    } else {
        format!(" .uagb-buttons-repeater-{id}")
    };
    let border = css::border(&attr, "btn", "")?;
    let border = css::deprecated_border(
        &border,
        (
            get(&attr, "borderWidth"),
            get(&attr, "borderRadius"),
            get(&attr, "borderColor"),
            get(&attr, "borderStyle"),
        ),
    )?;
    let border_tablet = css::border(&attr, "btn", "Tablet")?;
    let border_mobile = css::border(&attr, "btn", "Mobile")?;
    for (key, default) in [("sizeType", "px"), ("lineHeightType", "em")] {
        if get(&attr, key).is_null() {
            attr.insert(String::from(key), s(default));
        }
    }
    let attr = &attr;
    let shadow_css = shadow(attr, "", "unset")?;
    let shadow_hover = shadow(attr, "Hover", "boxShadowColor")?;

    let mut d = Selectors::default();
    let mut t = Selectors::default();
    let mut m = Selectors::default();
    let link = " .wp-block-button__link";
    let wrapped = format!(" .uagb-button__wrapper {wrapper}.wp-block-button__link");
    let rule = format!("{wrapper}.wp-block-button__link");
    let text = format!("{wrapper} .uagb-button__link");
    let icon = format!("{wrapper} .uagb-button__icon > svg");

    if !truthy(get(attr, "inheritFromTheme")) {
        match get(attr, "backgroundType").as_str() {
            Some("transparent") => d.put(link, "background", s("transparent")),
            Some("color") => {
                d.put(
                    ".wp-block-uagb-buttons-child .uagb-buttons-repeater",
                    "background",
                    get(attr, "background").clone(),
                );
                d.put(link, "background", get(attr, "background").clone());
            }
            Some("gradient") => {
                let [desktop, tablet, mobile] = gradients(attr, "")?;
                d.set(link, desktop);
                t.set(link, tablet);
                m.set(link, mobile);
            }
            _ => {}
        }
        let hover = " .wp-block-button__link:hover";
        let focus = " .wp-block-button__link:focus";
        match get(attr, "hoverbackgroundType").as_str() {
            Some("transparent") => {
                d.set(hover, Decls::of([("background", s("transparent"))]));
                d.set(focus, Decls::of([("background", s("transparent"))]));
            }
            Some("color") => {
                let color = Decls::of([("background", get(attr, "hBackground").clone())]);
                d.set(hover, color.clone());
                d.set(focus, color);
            }
            Some("gradient") => {
                let [desktop, tablet, mobile] = gradients(attr, "hover")?;
                for (selectors, decls) in [(&mut d, desktop), (&mut t, tablet), (&mut m, mobile)] {
                    selectors.set(hover, decls.clone());
                    selectors.set(focus, decls);
                }
            }
            _ => {}
        }

        let size = css_of(attr, "size", "sizeType")?;
        let line = css_of(attr, "lineHeight", "lineHeightType")?;
        let mut repeater = Decls::of([
            ("font-family", get(attr, "fontFamily").clone()),
            ("font-weight", get(attr, "fontWeight").clone()),
            ("font-style", get(attr, "fontStyle").clone()),
            ("text-transform", get(attr, "transform").clone()),
            ("text-decoration", get(attr, "decoration").clone()),
            ("font-size", size.clone()),
            ("line-height", line.clone()),
        ]);
        repeater.merge(&box_sides(
            attr,
            "padding",
            |side| format!("{side}Padding"),
            "paddingUnit",
        )?);
        repeater.set("color", get(attr, "color").clone());
        repeater.merge(&margins(attr, "")?);
        d.set(" .uagb-button__wrapper .uagb-buttons-repeater", repeater);
        for state in ["hover", "focus"] {
            d.set(
                &format!(" .wp-block-button__link.has-text-color:{state} .uagb-button__link"),
                Decls::of([("color", get(attr, "hColor").clone())]),
            );
        }
        d.set(&wrapped, Decls::of([("box-shadow", shadow_css.clone())]));
        if truthy(get(attr, "useSeparateBoxShadows")) {
            d.set(
                &format!("{wrapped}:hover"),
                Decls::of([("box-shadow", shadow_hover)]),
            );
        }
        d.set(&rule, border.clone());
        let border_hover = first_set(get(attr, "btnBorderHColor"), get(attr, "borderHColor"));
        for state in ["hover", "focus"] {
            d.set(
                &format!("{rule}:{state}"),
                Decls::of([("border-color", border_hover.clone())]),
            );
        }
        let outline = ".wp-block-button.is-style-outline .uagb-button__wrapper .wp-block-button__link.uagb-buttons-repeater";
        d.set(outline, border.clone());
        m.set(outline, border_mobile.clone());
        t.set(outline, border_tablet.clone());
        d.set(
            &format!("{outline}:hover"),
            Decls::of([("border-color", border_hover)]),
        );
        d.set(
            &text,
            Decls::of([
                ("color", get(attr, "color").clone()),
                ("font-family", get(attr, "fontFamily").clone()),
                ("font-weight", get(attr, "fontWeight").clone()),
                ("font-style", get(attr, "fontStyle").clone()),
                ("text-transform", get(attr, "transform").clone()),
                ("text-decoration", get(attr, "decoration").clone()),
                ("font-size", size),
                ("line-height", line),
            ]),
        );
        for state in ["hover", "focus"] {
            d.set(
                &format!("{wrapper}:{state} .uagb-button__link"),
                Decls::of([("color", get(attr, "hColor").clone())]),
            );
        }
        for (selectors, device, border) in [
            (&mut m, "Mobile", &border_mobile),
            (&mut t, "Tablet", &border_tablet),
        ] {
            selectors.set(
                &text,
                Decls::of([
                    (
                        "font-size",
                        css_of(attr, &format!("size{device}"), "sizeType")?,
                    ),
                    (
                        "line-height",
                        css_of(attr, &format!("lineHeight{device}"), "lineHeightType")?,
                    ),
                ]),
            );
            let mut rules = box_sides(
                attr,
                "padding",
                |side| format!("{side}{device}Padding"),
                &format!("{}PaddingUnit", device.to_lowercase()),
            )?;
            rules.merge(&margins(attr, device)?);
            rules.merge(border);
            selectors.set(&rule, rules);
        }
    }

    let mut wrapped_rules = margins(attr, "")?;
    wrapped_rules.set("box-shadow", shadow_css);
    d.set(&wrapped, wrapped_rules);
    for (selectors, device) in [(&mut m, "Mobile"), (&mut t, "Tablet")] {
        selectors.set(&wrapped, margins(attr, device)?);
    }
    let icon_size = fallback_px(attr, "iconSize", site)?;
    d.set(
        &icon,
        Decls::of([
            ("width", icon_size.clone()),
            ("height", icon_size),
            (
                "fill",
                first_set(get(attr, "iconColor"), get(attr, "color")),
            ),
        ]),
    );
    for (selectors, device) in [(&mut t, "Tablet"), (&mut m, "Mobile")] {
        let size = px(attr, &format!("iconSize{device}"))?;
        selectors.set(
            &icon,
            Decls::of([
                ("width", size.clone()),
                ("height", size),
                ("fill", get(attr, "iconColor").clone()),
            ]),
        );
    }
    for state in ["hover", "focus"] {
        d.set(
            &format!("{wrapper}:{state} .uagb-button__icon > svg"),
            Decls::of([(
                "fill",
                first_set(get(attr, "iconHColor"), get(attr, "hColor")),
            )]),
        );
    }
    if !truthy(get(attr, "removeText")) {
        let spacing = [
            (&mut d, fallback_px(attr, "iconSpace", site)?),
            (&mut t, px(attr, "iconSpaceTablet")?),
            (&mut m, px(attr, "iconSpaceMobile")?),
        ];
        let (after, before) = if site.rtl {
            ("margin-right", "margin-left")
        } else {
            ("margin-left", "margin-right")
        };
        for (selectors, space) in spacing {
            selectors.set(
                &format!("{wrapper} .uagb-button__icon-position-after"),
                Decls::of([(after, space.clone())]),
            );
            selectors.set(
                &format!("{wrapper} .uagb-button__icon-position-before"),
                Decls::of([(before, space)]),
            );
        }
    }
    Ok(Combined {
        desktop: d,
        tablet: t,
        mobile: m,
    })
}

/// The CSS of a button of a Buttons block.
pub fn child_css(attr: &Attr, id: &str, site: &Site) -> Result<DeviceCss, Refused> {
    no_google_font(attr)?;
    let mut combined = child_selectors(attr, id, true, site)?;
    if !truthy(get(attr, "inheritFromTheme")) {
        css::typography(attr, "", " .uagb-button__link", &mut combined)?;
    }
    css::generate_all_css(
        &combined,
        &format!(".wp-block-uagb-buttons .uagb-block-{id}"),
    )
}

/// The wrapper of the buttons, as the stack rules name it.
const WRAP: &str = ".wp-block-uagb-buttons.uagb-buttons__outer-wrap .uagb-buttons__wrap";

/// The `gap` and `flex-direction` rules of the stack settings.
fn stack(
    attr: &Attr,
    (d, t, m): (&mut Selectors, &mut Selectors, &mut Selectors),
) -> Result<(), Refused> {
    let column = ("flex-direction", s("column"));
    let stacked = get(attr, "stack").as_str();
    let trailing = format!("{WRAP} ");
    if truthy(get(attr, "inheritGap")) {
        match stacked {
            Some("desktop") => d.set(" .uagb-buttons__wrap ", Decls::of([column])),
            Some("tablet") => {
                t.set(" .uagb-buttons__wrap", Decls::of([column.clone()]));
                m.set(" .uagb-buttons__wrap", Decls::of([column]));
            }
            Some("mobile") => {
                d.set(&trailing, Decls::of([("flex-direction", s("row"))]));
                m.set(WRAP, Decls::of([column]));
            }
            _ => {}
        }
        return Ok(());
    }
    let (gap, gap_tablet, gap_mobile) = (
        px(attr, "gap")?,
        px(attr, "gapTablet")?,
        px(attr, "gapMobile")?,
    );
    match stacked {
        Some("desktop") => {
            d.set(&trailing, Decls::of([column, ("gap", gap)]));
            t.set(&trailing, Decls::of([("gap", gap_tablet)]));
            m.set(&trailing, Decls::of([("gap", gap_mobile)]));
        }
        Some("tablet") => {
            d.set(
                ".wp-block-uagb-buttons.uagb-buttons__outer-wrap  .uagb-buttons__wrap ",
                Decls::of([("gap", gap)]),
            );
            t.set(WRAP, Decls::of([column.clone(), ("gap", gap_tablet)]));
            m.set(WRAP, Decls::of([column, ("gap", gap_mobile)]));
        }
        Some("mobile") => {
            d.set(
                &trailing,
                Decls::of([("flex-direction", s("row")), ("gap", gap)]),
            );
            t.set(WRAP, Decls::of([("gap", gap_tablet)]));
            m.set(WRAP, Decls::of([column, ("gap", gap_mobile)]));
        }
        Some("none") => {
            d.set(&trailing, Decls::of([("gap", gap)]));
            t.set(WRAP, Decls::of([("gap", gap_tablet)]));
            m.set(WRAP, Decls::of([("gap", gap_mobile)]));
        }
        _ => {}
    }
    Ok(())
}

/// The alignment rules of the buttons on one device (`""`, `Tablet` or
/// `Mobile`): where the width is full, or the justification.
fn alignment(selectors: &mut Selectors, device: &str, align: &Value, v_align: &Value) {
    let outer = ".uagb-buttons__outer-wrap .uagb-buttons__wrap";
    let full = align.as_str() == Some("full");
    if !full {
        selectors.set(
            &format!("{outer} "),
            Decls::of([
                ("justify-content", align.clone()),
                ("align-items", v_align.clone()),
            ]),
        );
        if !device.is_empty() {
            selectors.set(
                &format!("{outer} .wp-block-button"),
                Decls::of([("width", s("auto"))]),
            );
        }
        return;
    }
    let mut width = Decls::of([("width", s("100%"))]);
    if device.is_empty() {
        width.set("align-items", v_align.clone());
    }
    selectors.set(outer, width);
    selectors.set(
        &format!("{outer} .wp-block-button "),
        Decls::of([("width", s("100%"))]),
    );
}

/// The CSS of a Buttons block.
pub fn css(attr: &Attr, id: &str, site: &Site) -> Result<DeviceCss, Refused> {
    no_google_font(attr)?;
    let mut d = Selectors::default();
    let mut t = Selectors::default();
    let mut m = Selectors::default();
    stack(attr, (&mut d, &mut t, &mut m))?;
    if truthy(get(attr, "flexWrap")) {
        d.put(" .uagb-buttons__wrap ", "flex-wrap", s("wrap"));
    }
    let v_align = s(match get(attr, "verticalAlignment").as_str() {
        Some("top") => "flex-start",
        Some("bottom") => "flex-end",
        _ => "center",
    });
    alignment(&mut d, "", get(attr, "align"), &v_align);
    alignment(&mut t, "Tablet", get(attr, "alignTablet"), &v_align);
    alignment(&mut m, "Mobile", get(attr, "alignMobile"), &v_align);

    if truthy(get(attr, "childMigrate")) {
        let mut desktop = Decls::of([
            ("font-family", get(attr, "fontFamily").clone()),
            ("text-transform", get(attr, "fontTransform").clone()),
            ("text-decoration", get(attr, "fontDecoration").clone()),
            ("font-style", get(attr, "fontStyle").clone()),
            ("font-weight", get(attr, "fontWeight").clone()),
            ("font-size", css_of(attr, "fontSize", "fontSizeType")?),
            ("line-height", css_of(attr, "lineHeight", "lineHeightType")?),
            (
                "letter-spacing",
                css_of(attr, "fontLetterSpacing", "fontLetterSpacingType")?,
            ),
        ]);
        let mut tablet = Decls::of([
            (
                "font-size",
                css_of(attr, "fontSizeTablet", "fontSizeTypeTablet")?,
            ),
            (
                "line-height",
                css_of(attr, "lineHeightTablet", "lineHeightType")?,
            ),
            (
                "letter-spacing",
                css_of(attr, "fontLetterSpacingTablet", "fontLetterSpacingType")?,
            ),
        ]);
        let mut mobile = Decls::of([
            (
                "font-size",
                css_of(attr, "fontSizeMobile", "fontSizeTypeMobile")?,
            ),
            (
                "line-height",
                css_of(attr, "lineHeightMobile", "lineHeightType")?,
            ),
            (
                "letter-spacing",
                css_of(attr, "fontLetterSpacingMobile", "fontLetterSpacingType")?,
            ),
        ]);
        if get(attr, "buttonSize").as_str() == Some("default") {
            desktop.merge(&box_sides(
                attr,
                "padding",
                |side| format!("{side}Padding"),
                "paddingUnit",
            )?);
            for (decls, device) in [(&mut tablet, "Tablet"), (&mut mobile, "Mobile")] {
                decls.merge(&box_sides(
                    attr,
                    "padding",
                    |side| format!("{side}{device}Padding"),
                    &format!("{}PaddingUnit", device.to_lowercase()),
                )?);
            }
        }
        for selector in [
            " .uagb-buttons-repeater:not(.wp-block-button__link)",
            " .uagb-button__wrapper .uagb-buttons-repeater.wp-block-button__link",
            " .uagb-button__wrapper .uagb-buttons-repeater.ast-outline-button",
        ] {
            d.set(selector, desktop.clone());
        }
        for (selectors, decls) in [(&mut t, &tablet), (&mut m, &mobile)] {
            selectors.set(
                " .uagb-buttons-repeater:not(.wp-block-button__link)",
                decls.clone(),
            );
            selectors.set(
                " .uagb-buttons-repeater.wp-block-button__link",
                decls.clone(),
            );
        }
        d.set(" .uagb-button__wrapper", margins(attr, "")?);
        t.set(" .uagb-button__wrapper", margins(attr, "Tablet")?);
        m.set(" .uagb-button__wrapper", margins(attr, "Mobile")?);
    } else {
        let Value::Array(buttons) = get(attr, "buttons") else {
            return Err(Refused::new("buttons that are not a list"));
        };
        let Some(count) = php::number(get(attr, "btn_count")) else {
            return Err(Refused::new("a button count PHP compares as text"));
        };
        let defaults = super::defaults_for("buttons-child", site);
        for (key, button) in buttons.iter().enumerate() {
            if count <= key as f64 {
                break;
            }
            let Value::Object(button) = button else {
                return Err(Refused::new("a button that is not an object"));
            };
            let mut merged = defaults.clone();
            merged.extend(button.clone());
            let wrapper = format!(" .uagb-buttons-repeater-{key}.uagb-button__wrapper");
            d.set(
                &wrapper,
                Decls::of([
                    ("font-family", get(attr, "fontFamily").clone()),
                    ("text-transform", get(attr, "fontTransform").clone()),
                    ("text-decoration", get(attr, "fontDecoration").clone()),
                    ("font-style", get(attr, "fontStyle").clone()),
                    ("font-weight", get(attr, "fontWeight").clone()),
                ]),
            );
            let child = child_selectors(&merged, &key.to_string(), false, site)?;
            d.merge(&child.desktop);
            t.merge(&child.tablet);
            m.merge(&child.mobile);
        }
    }
    let base = if truthy(get(attr, "classMigrate")) {
        ".uagb-block-"
    } else {
        "#uagb-buttons-"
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
