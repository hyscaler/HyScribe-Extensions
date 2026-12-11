// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the Info Box block refuses; its rules are tested against PHP's pages.

use serde_json::{Value, json};

use crate::block::{self, Site};

fn css(mut attrs: Value) -> Result<(), crate::php::Refused> {
    attrs["block_id"] = json!("x");
    block::css("info-box", &attrs, &Site::default()).map(|css| assert!(css.is_some()))
}

#[test]
fn a_google_font_is_refused() {
    for key in [
        "headLoadGoogleFonts",
        "prefixLoadGoogleFonts",
        "subHeadLoadGoogleFonts",
        "ctaLoadGoogleFonts",
    ] {
        assert!(css(json!({key: true})).is_err(), "{key}");
        assert!(css(json!({key: false})).is_ok(), "{key}");
    }
}

#[test]
fn a_value_php_cannot_write_is_refused_wherever_the_box_takes_one() {
    let huge = json!(1e20);
    let cases = [
        json!({"iconSize": huge}),
        json!({"iconSizeTablet": huge}),
        json!({"iconSizeMobile": huge}),
        json!({"iconSize": 1, "iconSizeType": "a;b"}),
        json!({"iconTopMargin": 1, "iconMarginUnit": "a;b"}),
        json!({"iconMarginTopTablet": 1, "iconTabletMarginUnit": "a;b"}),
        json!({"iconMarginTopMobile": 1, "iconMobileMarginUnit": "a;b"}),
        json!({"iconimgBorderRadius": 1, "iconimgBorderRadiusUnit": "a;b"}),
        json!({"prefixSpace": 1, "prefixSpaceUnit": "a;b"}),
        json!({"prefixTabletSpace": 1, "prefixTabletMarginUnit": "a;b"}),
        json!({"headMobileSpace": 1, "headMobileMarginUnit": "a;b"}),
        json!({"subHeadSpace": 1, "subHeadSpaceUnit": "a;b"}),
        json!({"seperatorWidth": 1, "separatorWidthType": "a;b"}),
        json!({"seperatorThickness": huge}),
        json!({"seperatorSpace": 1, "seperatorSpaceUnit": "a;b"}),
        json!({"seperatorTabletSpace": 1, "separatorTabletMarginUnit": "a;b"}),
        json!({"ctaIconSpace": huge}),
        json!({"ctaIconSpaceTablet": huge}),
        json!({"ctaIconSpaceMobile": huge}),
        json!({"ctaIconSpace": 1, "ctaIconSpaceType": "a;b"}),
        json!({"ctaFontSize": 1, "ctaFontSizeType": "a;b"}),
        json!({"ctaFontSizeTablet": 1, "ctaFontSizeTypeTablet": "a;b"}),
        json!({"imageWidth": 1, "imageWidthUnit": "a;b"}),
        json!({"imageWidthTablet": 1, "imageWidthUnitTablet": "a;b"}),
        json!({"imageWidthMobile": 1, "imageWidthUnitMobile": "a;b"}),
        json!({"blockTopPadding": 1, "blockPaddingUnit": "a;b"}),
        json!({"blockTopMarginTablet": 1, "blockMarginUnitTablet": "a;b"}),
        json!({"iconView": "Framed", "iconBorderWidth": [1]}),
        json!({"iconView": "Framed", "iconBackgroundHoverColor": [1]}),
        json!({"iconView": "Stacked", "iconBackgroundHoverColor": [1]}),
        json!({"infoboxBorderStyle": "solid", "infoboxBorderTopWidth": huge}),
        json!({"infoboxBorderStyle": "solid", "infoboxBorderTopWidthTablet": huge}),
        json!({"infoboxBorderStyle": "solid", "infoboxBorderTopWidthMobile": huge}),
        json!({"ctaType": "button", "btnBorderStyle": "solid", "btnBorderTopWidth": huge}),
        json!({"ctaType": "button", "btnBorderStyle": "solid", "btnBorderTopWidthTablet": huge}),
        json!({"ctaType": "button", "btnBorderStyle": "solid", "btnBorderTopWidthMobile": huge}),
        json!({"ctaType": "button", "paddingBtnTop": 1, "paddingBtnUnit": "a;b"}),
        json!({"ctaType": "button", "paddingBtnTopTablet": 1, "tabletPaddingBtnUnit": "a;b"}),
        json!({"ctaType": "button", "paddingBtnTopMobile": 1, "mobilePaddingBtnUnit": "a;b"}),
        json!({"headFontSize": huge}),
        json!({"ctaFontSize": huge, "ctaType": "text"}),
    ];
    for attrs in cases {
        assert!(css(attrs.clone()).is_err(), "{attrs}");
    }
}

#[test]
fn what_the_theme_styles_is_not_asked_of_the_button() {
    let inherit = json!({"inheritFromTheme": true, "ctaType": "button", "btnBorderStyle": "solid"});
    assert!(css(inherit).is_ok());
    let borders =
        json!({"inheritFromTheme": true, "btnBorderTopWidth": 1e20, "btnBorderStyle": "solid"});
    assert!(css(borders).is_ok());
    let own = json!({"inheritFromTheme": false, "ctaType": "button", "btnBorderTopWidth": 1e20, "btnBorderStyle": "solid"});
    assert!(css(own).is_err());
}
