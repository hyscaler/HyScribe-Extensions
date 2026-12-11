// SPDX-License-Identifier: AGPL-3.0-or-later

//! `includes/blocks/advanced-heading/frontend.css.php`: the Heading block.

use alloc::format;
use alloc::string::String;

use serde_json::Value;

use super::Site;
use crate::css::{
    self, Attr, Combined, Decls, DeviceCss, Selectors, css_of, css_value, get, s, typography,
};
use crate::php::{self, Refused};

const BLOCK: &str = ".wp-block-uagb-advanced-heading";

/// The four sides of a box in CSS order, each
/// `get_css_value( $attr[ <prefix><Side><kind><suffix> ], $attr[ <unit> ] )`.
fn sides(
    property: &str,
    attr: &Attr,
    (prefix, kind, suffix): (&str, &str, &str),
    unit: &str,
) -> Result<Decls, Refused> {
    let mut decls = Decls::default();
    for (side, name) in [
        ("Top", "top"),
        ("Right", "right"),
        ("Bottom", "bottom"),
        ("Left", "left"),
    ] {
        decls.set(
            &format!("{property}-{name}"),
            css_of(attr, &format!("{prefix}{side}{kind}{suffix}"), unit)?,
        );
    }
    Ok(decls)
}

/// The CSS of a Heading block.
pub fn css(attr: &Attr, id: &str, _: &Site) -> Result<DeviceCss, Refused> {
    for font in [
        "headLoadGoogleFonts",
        "subHeadLoadGoogleFonts",
        "highLightLoadGoogleFonts",
    ] {
        if get(attr, font) == &Value::Bool(true) {
            return Err(Refused::new("a Google font"));
        }
    }
    let border = css::border(attr, "highLight", "")?;
    let border_tablet = css::border(attr, "highLight", "Tablet")?;
    let border_mobile = css::border(attr, "highLight", "Mobile")?;
    let px = s("px");
    let text_node = format!("{BLOCK} .uagb-heading-text");
    let block_node = format!("{BLOCK} ");
    let link = format!("{BLOCK} a");
    let link_hover = format!("{BLOCK} a:hover");
    let desc = format!("{BLOCK} .uagb-desc-text");
    let highlight = format!("{BLOCK} .uagb-highlight");
    let selection_moz = format!("{BLOCK} .uagb-highlight::-moz-selection");
    let selection = format!("{BLOCK} .uagb-highlight::selection");

    let mut d = Selectors::default();
    let mut t = Selectors::default();
    let mut m = Selectors::default();

    d.set(
        &text_node,
        Decls::of([("color", get(attr, "headingColor").clone())]),
    );
    let mut block = Decls::of([
        (
            "background",
            if get(attr, "blockBackgroundType").as_str() == Some("classic") {
                get(attr, "blockBackground").clone()
            } else {
                get(attr, "blockGradientBackground").clone()
            },
        ),
        ("text-align", get(attr, "headingAlign").clone()),
    ]);
    block.merge(&sides(
        "margin",
        attr,
        ("block", "Margin", ""),
        "blockMarginUnit",
    )?);
    block.merge(&sides(
        "padding",
        attr,
        ("block", "Padding", ""),
        "blockPaddingUnit",
    )?);
    d.set(&block_node, block);
    d.set(
        &link,
        Decls::of([("color", get(attr, "linkColor").clone())]),
    );
    d.set(
        &link_hover,
        Decls::of([("color", get(attr, "linkHColor").clone())]),
    );
    d.set(
        &desc,
        Decls::of([
            ("color", get(attr, "subHeadingColor").clone()),
            ("margin-bottom", css_value(get(attr, "subHeadSpace"), &px)?),
        ]),
    );
    let mut highlight_decls = Decls::of([
        ("background", get(attr, "highLightBackground").clone()),
        ("color", get(attr, "highLightColor").clone()),
        (
            "-webkit-text-fill-color",
            get(attr, "highLightColor").clone(),
        ),
        ("font-family", get(attr, "highLightFontFamily").clone()),
        ("font-style", get(attr, "highLightFontStyle").clone()),
        ("text-decoration", get(attr, "highLightDecoration").clone()),
        ("text-transform", get(attr, "highLightTransform").clone()),
        ("font-weight", get(attr, "highLightFontWeight").clone()),
        (
            "font-size",
            css_of(attr, "highLightFontSize", "highLightFontSizeType")?,
        ),
        (
            "line-height",
            css_of(attr, "highLightLineHeight", "highLightLineHeightType")?,
        ),
    ]);
    highlight_decls.merge(&sides(
        "padding",
        attr,
        ("highLight", "Padding", ""),
        "highLightPaddingUnit",
    )?);
    highlight_decls.merge(&border);
    d.set(&highlight, highlight_decls);
    d.set(
        &format!("{highlight}:hover"),
        Decls::of([("border-color", get(attr, "highLightBorderHColor").clone())]),
    );

    let shadow = if php::empty(get(attr, "headShadowColor")) {
        String::new()
    } else {
        let part =
            |key: &str| -> Result<String, Refused> { php::text(&css_value(get(attr, key), &px)?) };
        format!(
            "{} {} {} {}",
            part("headShadowHOffset")?,
            part("headShadowVOffset")?,
            part("headShadowBlur")?,
            php::text(get(attr, "headShadowColor"))?
        )
    };
    if get(attr, "headingColorType").as_str() == Some("gradient") {
        let gradient = Decls::of([
            ("background", get(attr, "headingGradientColor").clone()),
            ("-webkit-background-clip", s("text")),
            ("-webkit-text-fill-color", s("transparent")),
            ("filter", Value::String(format!("drop-shadow( {shadow} )"))),
        ]);
        d.merge_into(&text_node, &gradient);
        for (selector, key) in [(&link, "linkColor"), (&link_hover, "linkHColor")] {
            d.merge_into(
                selector,
                &Decls::of([("-webkit-text-fill-color", get(attr, key).clone())]),
            );
        }
    } else {
        d.merge_into(
            &text_node,
            &Decls::of([("text-shadow", Value::String(shadow))]),
        );
    }

    let selection_decls = Decls::of([
        ("color", get(attr, "highLightColor").clone()),
        ("background", get(attr, "highLightBackground").clone()),
        (
            "-webkit-text-fill-color",
            get(attr, "highLightColor").clone(),
        ),
    ]);
    d.set(&selection_moz, selection_decls.clone());
    d.set(&selection, selection_decls);

    if get(attr, "seperatorStyle").as_str() != Some("none") {
        let separator = format!("{BLOCK} .uagb-separator");
        d.set(
            &separator,
            Decls::of([
                ("border-top-style", get(attr, "seperatorStyle").clone()),
                (
                    "border-top-width",
                    css_of(attr, "separatorHeight", "separatorHeightType")?,
                ),
                (
                    "width",
                    css_of(attr, "separatorWidth", "separatorWidthType")?,
                ),
                ("border-color", get(attr, "separatorColor").clone()),
                (
                    "margin-bottom",
                    css_of(attr, "separatorSpace", "separatorSpaceType")?,
                ),
            ]),
        );
        for (selectors, suffix) in [(&mut t, "Tablet"), (&mut m, "Mobile")] {
            selectors.set(
                &separator,
                Decls::of([
                    (
                        "width",
                        css_of(
                            attr,
                            &format!("separatorWidth{suffix}"),
                            "separatorWidthType",
                        )?,
                    ),
                    (
                        "margin-bottom",
                        css_of(
                            attr,
                            &format!("separatorSpace{suffix}"),
                            "separatorSpaceType",
                        )?,
                    ),
                ]),
            );
        }
    }

    for (selectors, suffix, align, highlight_border) in [
        (&mut t, "Tablet", "headingAlignTablet", &border_tablet),
        (&mut m, "Mobile", "headingAlignMobile", &border_mobile),
    ] {
        let mut block = Decls::of([("text-align", get(attr, align).clone())]);
        block.merge(&sides(
            "padding",
            attr,
            ("block", "Padding", suffix),
            &format!("blockPaddingUnit{suffix}"),
        )?);
        block.merge(&sides(
            "margin",
            attr,
            ("block", "Margin", suffix),
            &format!("blockMarginUnit{suffix}"),
        )?);
        selectors.set(&block_node, block);
        let mut marked = sides(
            "padding",
            attr,
            ("highLight", "Padding", suffix),
            &format!("highLightPaddingUnit{suffix}"),
        )?;
        marked.merge(highlight_border);
        selectors.set(&highlight, marked);
        selectors.set(
            &desc,
            Decls::of([(
                "margin-bottom",
                css_of(attr, &format!("subHeadSpace{suffix}"), "subHeadSpaceType")?,
            )]),
        );
    }
    if !php::empty(get(attr, "headingDescToggle"))
        || get(attr, "seperatorStyle").as_str() != Some("none")
    {
        d.set(
            " .uagb-heading-text",
            Decls::of([("margin-bottom", css_value(get(attr, "headSpace"), &px)?)]),
        );
        for (selectors, suffix) in [(&mut t, "Tablet"), (&mut m, "Mobile")] {
            selectors.set(
                " .uagb-heading-text",
                Decls::of([(
                    "margin-bottom",
                    css_of(attr, &format!("headSpace{suffix}"), "headSpaceType")?,
                )]),
            );
        }
    }
    let mut combined = Combined {
        desktop: d,
        tablet: t,
        mobile: m,
    };
    typography(attr, "head", " .uagb-heading-text", &mut combined)?;
    typography(attr, "subHead", " .uagb-desc-text", &mut combined)?;
    typography(attr, "highLight", &highlight, &mut combined)?;
    let base = if php::empty(get(attr, "classMigrate")) {
        "#uagb-adv-heading-"
    } else {
        ".wp-block-uagb-advanced-heading.uagb-block-"
    };
    css::generate_all_css(&combined, &format!("{base}{id}"))
}
