// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the Icon List block refuses; its rules are tested against PHP's pages.

use serde_json::{Value, json};

use crate::block::{self, Site};

fn css(slug: &str, mut attrs: Value) -> Result<(), crate::php::Refused> {
    attrs["block_id"] = json!("x");
    block::css(slug, &attrs, &Site::default()).map(|css| assert!(css.is_some()))
}

fn list(extra: Value) -> Result<(), crate::php::Refused> {
    let mut attrs = json!({"childMigrate": true});
    attrs
        .as_object_mut()
        .unwrap()
        .extend(extra.as_object().unwrap().clone());
    css("icon-list", attrs)
}

#[test]
fn a_google_font_or_older_items_are_refused() {
    assert!(list(json!({"loadGoogleFonts": true})).is_err());
    assert!(list(json!({"childMigrate": false})).is_err());
    assert!(css("icon-list", json!({})).is_err());
    assert!(list(json!({})).is_ok());
}

#[test]
fn what_makes_php_fail_is_refused() {
    for size in [json!("x"), json!([1])] {
        assert!(list(json!({"size": size.clone()})).is_err());
        assert!(list(json!({"sizeTablet": 1, "size": size})).is_err());
    }
    assert!(list(json!({"icon_layout": "horizontal", "gap": "wide"})).is_err());
    assert!(list(json!({"icon_layout": "horizontal", "gap": 4})).is_ok());
    assert!(list(json!({"icon_layout": "vertical", "gap": "wide"})).is_ok());
    assert!(list(json!({"iconLayoutTablet": "horizontal", "gapTablet": 3, "gap": "wide"})).is_ok());
    assert!(list(json!({"iconLayoutTablet": "horizontal", "gap": "wide"})).is_err());
    assert!(list(json!({"iconLayoutMobile": "horizontal", "gap": "wide"})).is_err());
    assert!(list(json!({"icon_layout": "horizontal", "gap": 4, "gapType": "a;b"})).is_err());
    assert!(list(json!({"border": "thick"})).is_err());
    assert!(list(json!({"border": [1]})).is_err());
}

#[test]
fn a_value_php_would_write_as_array_is_refused_in_an_item() {
    for key in ["icon_color", "icon_bg_color", "icon_border_hover_color"] {
        assert!(css("icon-list-child", json!({key: [1]})).is_err(), "{key}");
    }
    assert!(
        css(
            "icon-list-child",
            json!({"childTopMargin": 1, "childMarginUnit": "a;b"})
        )
        .is_err()
    );
    assert!(
        css(
            "icon-list-child",
            json!({"childTopPaddingTablet": 1, "childPaddingUnitTablet": "a;b"})
        )
        .is_err()
    );
}

#[test]
fn every_unit_is_checked_in_the_list() {
    let units = [
        ("blockTopMargin", "blockMarginUnit"),
        ("blockTopPadding", "blockPaddingUnit"),
        ("blockTopMarginTablet", "blockMarginUnitTablet"),
        ("blockTopMarginMobile", "blockMarginUnitMobile"),
        ("bgSize", "bgSizeType"),
        ("border", "borderType"),
        ("borderRadiusTablet", "borderRadiusType"),
        ("fontSizeTablet", "fontSizeType"),
        ("lineHeightMobile", "lineHeightType"),
        ("labelLetterSpacing", "labelLetterSpacingType"),
        ("labelLetterSpacingTablet", "labelLetterSpacingType"),
        ("size", "sizeType"),
    ];
    for (value, unit) in units {
        assert!(list(json!({value: 5, unit: "a;b"})).is_err(), "{value}");
    }
    assert!(list(json!({"hideLabel": false, "inner_gap": 5, "innerGapType": "a;b"})).is_err());
    assert!(
        list(json!({"iconPlacement": "after", "innerGapTablet": 5, "innerGapType": "a;b"}))
            .is_err()
    );
}
