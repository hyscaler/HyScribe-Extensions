// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::elements::{Printer, tree};
use crate::tests::{TestWp, site};
use crate::{Globals, json};

fn print_with(
    widget: &str,
    settings: &str,
    globals: &Globals,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    let site = site(5, globals);
    let data = json::decode(&format!(
        r#"[{{"id":"g","elType":"widget","widgetType":"{widget}","settings":{settings}}}]"#
    ))
    .unwrap();
    let nodes = tree(&data).unwrap();
    Printer::new(&site, wp).element(&nodes[0])
}

fn print(widget: &str, settings: &str) -> Result<String, Refused> {
    print_with(widget, settings, &Globals::default_kit(), &TestWp)
}

#[test]
fn an_alt_text_comes_from_the_attachment_or_the_inserted_image() {
    let image = json::decode(r#"{"alt":" A \"b\" "}"#).unwrap();
    assert_eq!(
        image_alt(&image, None, &TestWp),
        Ok(String::from("A &quot;b&quot;"))
    );
    assert_eq!(image_alt(&image, Some(999), &TestWp), Ok(String::new()));
    assert_eq!(
        image_alt(&image, Some(901), &TestWp),
        Ok(String::from("Two"))
    );
    assert_eq!(
        image_alt(&image, Some(903), &TestWp),
        Ok(String::from("Four alt"))
    );
    let tagged = json::decode(r#"{"alt":"<b>"}"#).unwrap();
    assert!(image_alt(&tagged, None, &TestWp).is_err());
}

#[test]
fn carousels_and_galleries_refuse_what_the_port_does_not_print() {
    for (widget, settings, reason) in [
        (
            "image-gallery",
            r#"{"wp_gallery":"x"}"#,
            "images that are not a list",
        ),
        (
            "image-carousel",
            r#"{"carousel":"x"}"#,
            "images that are not a list",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":"x"}]}"#,
            "an attachment id that is not a number",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":1.5}]}"#,
            "an attachment id that is not a number",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":900.0}]}"#,
            "an attachment id that is not a number",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":true}]}"#,
            "an attachment id that is not a number",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"url":"u","alt":"<i>"}]}"#,
            "an image alt text with tags",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":900}],"thumbnail_size":"custom","thumbnail_custom_dimension":{"width":"10","height":""}}"#,
            "an image of a custom size",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":900}],"link_to":"custom","link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":903}],"caption_type":"caption"}"#,
            "an attachment that is not an image",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"id":903}],"thumbnail_size":"medium","caption_type":"caption"}"#,
            "an attachment that is not an image",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"url":"a"},{"url":"b"}],"navigation_previous_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "image-carousel",
            r#"{"carousel":[{"url":"a"},{"url":"b"}],"navigation_next_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "sidebar",
            "{}",
            "a sidebar widget without its sidebar chosen",
        ),
    ] {
        assert_eq!(
            print(widget, settings).map_err(|e| e.0),
            Err(String::from(reason)),
            "{widget} {settings}"
        );
    }
}

#[test]
fn carousels_read_their_images_as_elementor_reads_them() {
    assert_eq!(
        print("image-carousel", r#"{"carousel":[]}"#),
        Ok(String::new())
    );
    assert_eq!(
        print("image-gallery", r#"{"wp_gallery":[]}"#),
        Ok(String::new())
    );
    // A full size for a custom one without dimensions; a thumbnail where a size has no file.
    let custom = print(
        "image-carousel",
        r#"{"carousel":[{"id":900}],"thumbnail_size":"custom","thumbnail_custom_dimension":{"width":"","height":""}}"#,
    )
    .unwrap();
    assert!(custom.contains("src=\"http://127.0.0.1:8081/wp-content/uploads/2026/12/one.jpg\""));
    let document = print(
        "image-carousel",
        r#"{"carousel":[{"id":903,"url":"http://x.test/f.pdf"}],"thumbnail_size":"medium"}"#,
    )
    .unwrap();
    assert!(document.contains("src=\"http://x.test/f.pdf\" alt=\"Four alt\""));
    let gone = print(
        "image-carousel",
        r#"{"carousel":[{"id":999,"url":"http://x.test/g.jpg"}],"caption_type":"caption","link_to":"file"}"#,
    )
    .unwrap();
    assert!(gone.contains("<a data-elementor-open-lightbox=\"yes\" data-elementor-lightbox-slideshow=\"g\" data-e-action-hash"));
    assert!(gone.contains("src=\"http://x.test/g.jpg\" alt=\"\" /></figure>"));
    let icons = print(
        "image-carousel",
        r#"{"carousel":[{"url":"a"},{"url":"b"}],"navigation_previous_icon":{"value":"fas fa-star","library":"fa-solid"}}"#,
    )
    .unwrap();
    assert!(icons.contains("e-fas-star") && icons.contains("e-eicon-chevron-right"));
}

#[test]
fn a_lightbox_shows_the_fields_the_kit_names() {
    let kit = |title: &'static str, description: &'static str| Globals {
        lightbox_title_src: title,
        lightbox_description_src: description,
        ..Globals::default_kit()
    };
    let settings = r#"{"carousel":[{"id":900}],"link_to":"file"}"#;
    let found = print_with("image-carousel", settings, &kit("alt", "caption"), &TestWp).unwrap();
    assert!(found.contains(
        "data-elementor-lightbox-title=\"One &amp; alt\" data-elementor-lightbox-description=\"The one caption\""
    ));
    let found = print_with("image-carousel", settings, &kit("", "nothing"), &TestWp).unwrap();
    assert!(found.contains("data-elementor-lightbox-slideshow=\"g\" data-e-action-hash"));
}

/// The test host, its `[gallery]` giving a link and an image to the filter,
/// with no alt texts.
struct Links;

impl Wp for Links {
    fn esc_attr(&self, text: &str) -> String {
        TestWp.esc_attr(text)
    }
    fn esc_html(&self, text: &str) -> String {
        TestWp.esc_html(text)
    }
    fn esc_url(&self, url: &str, link: bool) -> String {
        TestWp.esc_url(url, link)
    }
    fn kses_post(&self, text: &str) -> String {
        TestWp.kses_post(text)
    }
    fn parse_text_editor(&self, text: &str) -> String {
        TestWp.parse_text_editor(text)
    }
    fn do_shortcode(&self, text: &str) -> String {
        TestWp.do_shortcode(text)
    }
    fn shortcode(&self, text: &str) -> String {
        TestWp.shortcode(text)
    }
    fn strip_all_tags(&self, text: &str) -> String {
        TestWp.strip_all_tags(text)
    }
    fn wp_get_attachment_url(&self, id: u64) -> Option<String> {
        TestWp.wp_get_attachment_url(id)
    }
    fn wp_get_attachment_image_src(&self, id: u64, size: &str) -> Option<String> {
        TestWp.wp_get_attachment_image_src(id, size)
    }
    fn get_post_field(&self, field: &str, id: u64) -> Option<String> {
        TestWp.get_post_field(field, id)
    }
    fn get_post_meta(&self, _: u64, _: &str) -> String {
        String::new()
    }
    fn dynamic_sidebar(&self, index: &str) -> String {
        TestWp.dynamic_sidebar(index)
    }
    fn do_shortcode_linked(
        &self,
        text: &str,
        filter: &mut dyn FnMut(&str, u64) -> String,
    ) -> String {
        format!(
            "{text}|{}|{}",
            filter("<img>", 902),
            filter("<a href=\"h\">", 902)
        )
    }
    fn do_blocks(&self, text: &str) -> String {
        TestWp.do_blocks(text)
    }
}

#[test]
fn the_link_filter_opens_links_and_keeps_the_last_link_s_data() {
    let found = print_with(
        "image-gallery",
        r#"{"wp_gallery":[{"id":902}],"gallery_columns":"","gallery_link":"","gallery_rand":"","open_lightbox":"yes"}"#,
        &Globals::default_kit(),
        &Links,
    )
    .unwrap();
    assert!(found.contains(
        "[gallery ids=\"902\" size=\"thumbnail\"]|<img>|<a data-elementor-open-lightbox=\"yes\""
    ));
}

#[test]
fn a_document_without_an_alt_text_is_refused() {
    let image = json::decode("{}").unwrap();
    assert_eq!(
        image_alt(&image, Some(903), &Links).unwrap_err().0,
        "an attachment that is not an image"
    );
}
