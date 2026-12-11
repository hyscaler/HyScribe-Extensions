// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the Buttons block refuses; its rules are tested against PHP's pages.

use serde_json::json;

use crate::block::{self, Site};

fn css(
    slug: &str,
    attrs: serde_json::Value,
) -> Result<Option<crate::css::DeviceCss>, crate::php::Refused> {
    block::css(slug, &attrs, &Site::default())
}

#[test]
fn a_google_font_is_refused_for_the_block_and_for_its_button() {
    for slug in ["buttons", "buttons-child"] {
        assert!(css(slug, json!({"block_id": "x", "loadGoogleFonts": true})).is_err());
        assert!(
            css(slug, json!({"block_id": "x", "loadGoogleFonts": "1"}))
                .unwrap()
                .is_some()
        );
    }
}

#[test]
fn what_php_would_compare_as_text_or_fail_on_is_refused() {
    let legacy = |extra: serde_json::Value| {
        let mut attrs = json!({"block_id": "x"});
        attrs
            .as_object_mut()
            .unwrap()
            .extend(extra.as_object().unwrap().clone());
        css("buttons", attrs)
    };
    assert!(legacy(json!({"btn_count": "many"})).is_err());
    assert!(legacy(json!({"btn_count": [1]})).is_err());
    assert!(legacy(json!({"buttons": "none"})).is_err());
    assert!(legacy(json!({"buttons": {"a": 1}})).is_err());
    assert!(legacy(json!({"buttons": [1]})).is_err());
    assert!(legacy(json!({"buttons": [{"boxShadowHOffset": 1e20}]})).is_err());
    assert!(legacy(json!({"btn_count": 0, "buttons": [1]})).is_ok());
}

#[test]
fn the_site_decides_the_side_of_the_icon_space_and_the_inherited_style() {
    let attrs = json!({"block_id": "x", "iconSpace": 3});
    let ltr = block::css("buttons-child", &attrs, &Site::default())
        .unwrap()
        .unwrap();
    let rtl = block::css(
        "buttons-child",
        &attrs,
        &Site {
            rtl: true,
            ..Site::default()
        },
    )
    .unwrap()
    .unwrap();
    assert!(
        ltr.desktop
            .contains("icon-position-after{margin-left: 3px;}")
    );
    assert!(
        rtl.desktop
            .contains("icon-position-after{margin-right: 3px;}")
    );
    let inherit = Site {
        buttons_inherit_theme: true,
        ..Site::default()
    };
    let inherited = block::css("buttons-child", &attrs, &inherit)
        .unwrap()
        .unwrap();
    assert!(!inherited.desktop.contains("border-style"));
    let own = json!({"block_id": "x", "inheritFromTheme": false});
    assert!(
        block::css("buttons-child", &own, &inherit)
            .unwrap()
            .unwrap()
            .desktop
            .contains("border-style")
    );
}

#[test]
fn a_unit_that_is_not_safe_is_refused_wherever_a_button_takes_one() {
    let child = [
        json!({"borderStyle": "solid", "btnBorderStyle": "solid", "borderWidth": 1e20}),
        json!({"topPadding": 5, "paddingUnit": "a;b"}),
        json!({"topTabletPadding": 5, "tabletPaddingUnit": "a;b"}),
        json!({"topMobilePadding": 5, "mobilePaddingUnit": "a;b"}),
    ];
    for mut attrs in child {
        attrs["block_id"] = json!("x");
        assert!(css("buttons-child", attrs.clone()).is_err(), "{attrs}");
    }
    let parent = [
        json!({"topPadding": 5, "paddingUnit": "a;b"}),
        json!({"topTabletPadding": 5, "tabletPaddingUnit": "a;b"}),
        json!({"topMobilePadding": 5, "mobilePaddingUnit": "a;b"}),
    ];
    for mut attrs in parent {
        attrs["block_id"] = json!("x");
        attrs["childMigrate"] = json!(true);
        attrs["buttonSize"] = json!("default");
        assert!(css("buttons", attrs.clone()).is_err(), "{attrs}");
    }
}
