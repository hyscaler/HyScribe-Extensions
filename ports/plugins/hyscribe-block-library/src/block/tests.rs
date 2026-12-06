// SPDX-License-Identifier: AGPL-3.0-or-later

//! Attributes over defaults, the block id and the blocks the port styles.

use serde_json::json;

use super::*;

fn css(slug: &str, attrs: &Value) -> Result<Option<DeviceCss>, Refused> {
    super::css(slug, attrs, &Site::default())
}

#[test]
fn a_block_the_port_does_not_style_gives_nothing() {
    assert_eq!(
        css("spectra-unported", &json!({"block_id": "x"})).unwrap(),
        None
    );
    assert_eq!(css("nonsense", &json!({})).unwrap(), None);
}

#[test]
fn attributes_that_are_not_an_object_are_empty() {
    let css = css("advanced-heading", &json!([1, 2])).unwrap().unwrap();
    assert!(
        css.desktop
            .starts_with("#uagb-adv-heading-.wp-block-uagb-advanced-heading")
    );
}

#[test]
fn a_null_attribute_takes_its_default() {
    let a = css(
        "advanced-heading",
        &json!({"block_id": "i", "separatorColor": null, "seperatorStyle": "solid"}),
    )
    .unwrap()
    .unwrap();
    assert!(
        a.desktop.contains("border-color: #0170b9;"),
        "{}",
        a.desktop
    );
}

#[test]
fn the_global_style_placeholder_is_an_empty_string() {
    let with = css(
        "advanced-heading",
        &json!({"block_id": "i", "headingColor": 0.001020304}),
    )
    .unwrap();
    let without = css(
        "advanced-heading",
        &json!({"block_id": "i", "headingColor": ""}),
    )
    .unwrap();
    assert_eq!(with, without);
    let other = css(
        "advanced-heading",
        &json!({"block_id": "i", "headingColor": 0.5}),
    )
    .unwrap()
    .unwrap();
    assert!(other.desktop.contains("color: 0.5;"));
}

#[test]
fn a_block_id_esc_attr_would_change_is_refused() {
    for id in ["a&b", "a<b", "a>b", "a\"b", "a'b"] {
        assert!(
            css("advanced-heading", &json!({"block_id": id})).is_err(),
            "{id}"
        );
    }
    assert!(css("advanced-heading", &json!({"block_id": [1]})).is_err());
    let numeric = css(
        "advanced-heading",
        &json!({"block_id": 77, "classMigrate": true}),
    )
    .unwrap()
    .unwrap();
    assert!(
        numeric
            .desktop
            .starts_with(".wp-block-uagb-advanced-heading.uagb-block-77.")
    );
}

#[test]
fn the_defaults_are_the_recorded_ones() {
    for block in &BLOCKS {
        let defaults: Attr = serde_json::from_str(block.defaults).unwrap();
        assert!(!defaults.is_empty(), "{}", block.slug);
    }
}

#[test]
fn a_value_with_a_unit_that_is_not_safe_is_refused_at_every_width() {
    let cases = [
        ("blockTopMargin", "blockMarginUnit"),
        ("blockTopPadding", "blockPaddingUnit"),
        ("highLightTopPadding", "highLightPaddingUnit"),
        ("blockTopPaddingTablet", "blockPaddingUnitTablet"),
        ("blockTopMarginTablet", "blockMarginUnitTablet"),
        ("highLightTopPaddingTablet", "highLightPaddingUnitTablet"),
        ("blockTopPaddingMobile", "blockPaddingUnitMobile"),
        ("blockTopMarginMobile", "blockMarginUnitMobile"),
        ("highLightTopPaddingMobile", "highLightPaddingUnitMobile"),
        ("separatorWidthTablet", "separatorWidthType"),
        ("separatorSpaceTablet", "separatorSpaceType"),
        ("separatorWidthMobile", "separatorWidthType"),
        ("separatorSpaceMobile", "separatorSpaceType"),
    ];
    for (value, unit) in cases {
        let attrs = json!({
            "block_id": "x", "seperatorStyle": "solid",
            "separatorWidth": "", "separatorSpace": "", value: 5, unit: "a;b",
        });
        assert!(css("advanced-heading", &attrs).is_err(), "{value}");
    }
}

#[test]
fn a_number_php_writes_in_exponent_form_is_refused_wherever_it_is_a_length() {
    let huge = json!(1e20);
    let cases = [
        json!({"highLightBorderStyle": "solid", "highLightBorderTopWidth": huge}),
        json!({"highLightBorderStyle": "solid", "highLightBorderTopWidthTablet": huge}),
        json!({"highLightBorderStyle": "solid", "highLightBorderTopWidthMobile": huge}),
        json!({"subHeadSpace": huge}),
        json!({"highLightFontSize": huge}),
        json!({"highLightLineHeight": huge}),
        json!({"headShadowColor": "red", "headShadowHOffset": huge}),
        json!({"headShadowColor": "red", "headShadowVOffset": huge}),
        json!({"headShadowColor": "red", "headShadowBlur": huge}),
        json!({"headShadowColor": [1]}),
        json!({"seperatorStyle": "solid", "separatorHeight": huge}),
        json!({"seperatorStyle": "solid", "separatorWidth": huge}),
        json!({"seperatorStyle": "solid", "separatorSpace": huge}),
        json!({"subHeadSpaceTablet": huge}),
        json!({"headingDescToggle": true, "headSpace": huge}),
        json!({"headingDescToggle": true, "headSpaceMobile": huge}),
        json!({"headLineHeight": huge}),
        json!({"headLetterSpacing": huge}),
        json!({"headFontSizeTablet": huge}),
        json!({"headFontSizeMobile": huge}),
        json!({"headLineHeightTablet": huge}),
        json!({"headLetterSpacingTablet": huge}),
        json!({"headLineHeightMobile": huge}),
        json!({"headLetterSpacingMobile": huge}),
        json!({"subHeadLineHeight": huge}),
        json!({"highLightLineHeightMobile": huge}),
        json!({"blockTopMargin": 5, "blockMarginUnit": huge}),
        json!({"headFontFamily": [1]}),
        json!({"headingAlignTablet": [[1]]}),
        json!({"headingAlignMobile": [[1]]}),
    ];
    for mut attrs in cases {
        attrs["block_id"] = json!("x");
        assert!(css("advanced-heading", &attrs).is_err(), "{attrs}");
    }
}

fn every_block(blocks: &[crate::blocks::Block], into: &mut Vec<(String, Value)>) {
    for block in blocks {
        if let Some(slug) = block.name.strip_prefix("uagb/") {
            into.push((slug.to_string(), block.attrs.clone().unwrap_or(Value::Null)));
        }
        every_block(&block.inner, into);
    }
}

#[test]
fn a_value_of_the_wrong_kind_in_any_attribute_never_panics() {
    let bad = [json!([1]), json!(1e20), json!("abc")];
    let mut blocks = Vec::new();
    let mut seen = std::collections::HashSet::new();
    for (name, _, content) in crate::tests::pages() {
        let site = crate::tests::site_of(&name);
        every_block(&crate::blocks::parse(&content).unwrap(), &mut blocks);
        for (slug, attrs) in blocks.drain(..) {
            if !seen.insert(format!("{slug}{attrs}{}", site.rtl)) {
                continue;
            }
            let mut keys: Vec<String> = attrs
                .as_object()
                .map(|map| map.keys().cloned().collect())
                .unwrap_or_default();
            keys.extend(
                super::BLOCKS
                    .iter()
                    .find(|block| block.slug == slug)
                    .map(|block| {
                        super::defaults_of(block, &site)
                            .keys()
                            .cloned()
                            .collect::<Vec<_>>()
                    })
                    .unwrap_or_default(),
            );
            for key in keys.iter().filter(|key| *key != "block_id") {
                for value in &bad {
                    let mut changed = attrs.as_object().cloned().unwrap_or_default();
                    changed.insert(key.clone(), value.clone());
                    let _ = super::css(&slug, &Value::Object(changed), &site);
                }
            }
        }
    }
}
