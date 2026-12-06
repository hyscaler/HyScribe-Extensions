// SPDX-License-Identifier: AGPL-3.0-or-later

//! The image parser reads any markup and shortcode text and ends without
//! panicking: the img tags, the galleries' attributes and Yoast's images
//! of a post and a term over a host that answers everything.

#![no_main]

use hyscribe_plugin_wordpress_seo::images::{
    Gallery, Media, Parser, galleries, img_tags, shortcode_parse_atts,
};
use hyscribe_plugin_wordpress_seo::sitemap::Error;
use libfuzzer_sys::fuzz_target;

/// A host with every post, each its own attachment.
struct Every;

impl Media for Every {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.into())
    }

    fn has_status(&self, _: u64) -> Result<bool, Error> {
        Ok(true)
    }

    fn image_url(&self, id: u64) -> Result<String, Error> {
        Ok(format!("/wp-content/uploads/{id}.png"))
    }

    fn attachments(&self, gallery: &Gallery) -> Result<Vec<u64>, Error> {
        Ok(match gallery {
            Gallery::Parent { exclude, .. } => exclude.clone(),
            Gallery::Included(ids) => ids.clone(),
        })
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let _ = (img_tags(&text), galleries(&text), shortcode_parse_atts(&text));
    let parser = Parser::new("http://www.example.com/blog");
    let _ = parser.post_images(1, 2, &text, &Every);
    let _ = parser.term_images(&text, &Every);
});
