// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the Image block refuses; its rules are tested against PHP's pages.

use serde_json::{Value, json};

use crate::block::{self, Site};

fn css(mut attrs: Value) -> Result<(), crate::php::Refused> {
    attrs["block_id"] = json!("x");
    block::css("image", &attrs, &Site::default()).map(|css| assert!(css.is_some()))
}

#[test]
fn a_google_font_or_a_mask_is_refused() {
    assert!(css(json!({"headingLoadGoogleFonts": true})).is_err());
    assert!(css(json!({"captionLoadGoogleFonts": true})).is_err());
    assert!(css(json!({"maskShape": "circle"})).is_err());
    assert!(css(json!({"maskShape": "custom", "maskCustomShape": {"url": "x"}})).is_err());
    assert!(css(json!({"maskShape": "none"})).is_ok());
}

#[test]
fn a_value_php_cannot_write_is_refused_wherever_the_image_takes_one() {
    let huge = json!(1e20);
    let cases = [
        json!({"width": [1]}),
        json!({"height": [1]}),
        json!({"widthTablet": [1]}),
        json!({"heightMobile": [1]}),
        json!({"imageTopMargin": 1, "imageMarginUnit": "a;b"}),
        json!({"imageTopMarginTablet": 1, "imageMarginUnitTablet": "a;b"}),
        json!({"overlayPositionFromEdge": 1, "overlayPositionFromEdgeUnit": "a;b"}),
        json!({"seperatorWidth": huge}),
        json!({"seperatorThickness": huge}),
        json!({"seperatorTopMargin": huge, "seperatorMarginUnit": "px"}),
        json!({"imageBoxShadowColor": "red", "imageBoxShadowHOffset": huge}),
        json!({"imageBoxShadowColorHover": "red", "imageBoxShadowHOffsetHover": huge}),
        json!({"imageBorderStyle": "solid", "imageBorderTopWidth": huge}),
        json!({"imageBorderStyle": "solid", "imageBorderTopWidthTablet": huge}),
        json!({"imageBorderStyle": "solid", "imageBorderTopWidthMobile": huge}),
        json!({"overlayBorderStyle": "solid", "overlayBorderTopWidth": huge}),
        json!({"overlayBorderStyle": "solid", "overlayBorderTopWidthTablet": huge}),
        json!({"overlayBorderStyle": "solid", "overlayBorderTopWidthMobile": huge}),
        json!({"captionTopMargin": 1, "captionMarginUnit": "a;b"}),
        json!({"captionTopMarginTablet": 1, "captionMarginUnitTablet": "a;b"}),
        json!({"headingTopMargin": 1, "headingMarginUnit": "a;b"}),
        json!({"headingTopMarginMobile": 1, "headingMarginUnitMobile": "a;b"}),
        json!({"seperatorTopMarginMobile": 1, "seperatorMarginUnitMobile": "a;b"}),
        json!({"widthTablet": 1, "widthMobile": huge}),
        json!({"captionFontSize": huge}),
        json!({"headingFontSize": huge}),
    ];
    for attrs in cases {
        assert!(css(attrs.clone()).is_err(), "{attrs}");
    }
}
