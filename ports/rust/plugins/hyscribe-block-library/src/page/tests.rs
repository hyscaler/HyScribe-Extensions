// SPDX-License-Identifier: AGPL-3.0-or-later

//! The stylesheet of each page PHP rendered with Spectra active.

use super::*;
use crate::tests::{golden, pages, site_of};

fn of(content: &str) -> Result<Page, Refused> {
    super::of(content, &Site::default())
}

/// What the golden head says of a page: the frontend style's text, whether
/// the conditional style and the blocks' stylesheet link are there.
pub(crate) struct Printed {
    pub stylesheet: String,
    pub conditional: bool,
    pub link: bool,
}

pub(crate) fn printed(name: &str, id: u64) -> Printed {
    let head = golden(&format!("{name}.head"));
    let open = format!("<style id=\"uagb-style-frontend-{id}\">");
    let stylesheet = head
        .split_once(&open)
        .map(|(_, rest)| rest.split_once("</style>").unwrap().0.to_string())
        .unwrap_or_default();
    Printed {
        stylesheet,
        conditional: head.contains("<style id=\"uagb-style-conditional-extension\">"),
        link: head.contains("id='uagb-block-css-css'"),
    }
}

#[test]
fn every_page_gets_the_stylesheet_php_printed() {
    let mut differ = Vec::new();
    let mut count = 0;
    for (name, id, content) in pages() {
        let expected = printed(&name, id);
        let page = super::of(&content, &site_of(&name)).unwrap();
        if page.stylesheet != expected.stylesheet {
            differ.push(format!(
                "{name}\n{}\n{}",
                page.stylesheet, expected.stylesheet
            ));
        }
        assert_eq!(page.has_blocks, expected.conditional, "{name}");
        assert_eq!(page.spectra, expected.link, "{name}");
        count += 1;
    }
    assert!(differ.is_empty(), "{}", differ.join("\n\n"));
    assert_eq!(count, 302);
}

#[test]
fn a_page_without_blocks_has_nothing() {
    assert_eq!(of("<p>x</p>").unwrap(), Page::default());
    assert_eq!(of("").unwrap(), Page::default());
}

#[test]
fn the_devices_are_joined_with_their_media_queries() {
    let content = "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\",\"classMigrate\":true,\
        \"headingAlignTablet\":\"left\",\"headingAlignMobile\":\"right\"} /-->";
    let sheet = of(content).unwrap().stylesheet;
    assert!(
        sheet.contains("@media only screen and (max-width: 976px) {"),
        "{sheet}"
    );
    assert!(sheet.ends_with("text-align: right;}}"), "{sheet}");
    assert!(sheet.find("976px").unwrap() < sheet.find("767px").unwrap());
}

#[test]
fn a_block_that_is_not_styled_adds_nothing_but_its_flag() {
    let page = of("<!-- wp:uagb/container {\"block_id\":\"c\"} /-->").unwrap();
    assert!(page.has_blocks && page.spectra && page.stylesheet.is_empty());
}

#[test]
fn what_the_port_cannot_follow_is_refused() {
    for content in [
        "<!-- wp:block {\"ref\":5} /-->",
        "<!-- wp:template-part {\"slug\":\"x\"} /-->",
        "<!-- wp:pattern {\"slug\":\"x\"} /-->",
        "<!-- wp:gallery {\"masonry\":true} /-->",
        "<!-- wp:group --><!-- wp:block {\"ref\":5} /--><!-- /wp:group -->",
        "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\",\"headingColor\":\"#CONTENT_WIDTH#\"} /-->",
        "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\",\"headLoadGoogleFonts\":true} /-->",
    ] {
        assert!(of(content).is_err(), "{content}");
    }
    assert!(of("<!-- wp:gallery {\"masonry\":false} /-->").is_ok());
    assert!(of("<!-- wp:gallery /-->").is_ok());
    assert!(of("<!-- wp:gallery {\"masonry\":} /-->").is_ok());
}

#[test]
fn nesting_past_the_depth_is_refused() {
    assert!(of(&"<!-- wp:a -->".repeat(65)).is_err());
}

#[test]
fn a_page_mixing_ported_and_unported_blocks_gets_the_ported_ones_styles() {
    let heading = "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\",\"classMigrate\":true} /-->";
    let only = of(heading).unwrap();
    let mixed = of(&format!(
        "<!-- wp:paragraph --><p>x</p><!-- /wp:paragraph -->\
         <!-- wp:uagb/container {{\"block_id\":\"i\"}} /-->{heading}\
         <!-- wp:uagb/table-of-contents {{\"block_id\":\"t\"}} /-->"
    ))
    .unwrap();
    assert!(!only.stylesheet.is_empty());
    assert_eq!(mixed, only);
    assert!(mixed.spectra);
}
