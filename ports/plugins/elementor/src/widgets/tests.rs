// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::elements::Printer;
use crate::tests::{TestWp, site};
use crate::{Globals, json};

fn print(widget: &str, settings: &str, globals: &Globals) -> Result<String, Refused> {
    print_at(widget, settings, &site(5, globals))
}

fn print_at(widget: &str, settings: &str, site: &crate::Site<'_>) -> Result<String, Refused> {
    let data = json::decode(&format!(
        r#"[{{"id":"w","elType":"widget","widgetType":"{widget}","settings":{settings}}}]"#
    ))
    .unwrap();
    let nodes = crate::elements::tree(&data).unwrap();
    Printer::new(site, &TestWp).element(&nodes[0])
}

#[test]
fn lightbox_attributes_follow_the_kit_and_the_setting() {
    let off = Globals {
        lightbox: false,
        ..Globals::default_kit()
    };
    let image = |open: &str, globals: &Globals| {
        let settings = format!(
            r#"{{"image":{{"url":"http://x.test/a.png","id":""}},"link_to":"file","open_lightbox":"{open}"}}"#
        );
        print("image", &settings, globals).unwrap()
    };
    assert!(image("default", &off).contains(r#"<a href="http://x.test/a.png">"#));
    assert!(image("no", &off).contains(r#"<a href="http://x.test/a.png">"#));
    assert!(
        image("yes", &off).contains(r#"data-elementor-open-lightbox="yes" data-e-action-hash"#)
    );
    assert!(
        image("default", &Globals::default_kit()).contains(r#"data-elementor-open-lightbox="yes""#)
    );
}

#[test]
fn widgets_the_port_does_not_print_are_refused() {
    let globals = Globals::default_kit();
    for (widget, settings, reason) in [
        (
            "image",
            r#"{"image":{"url":"u","id":5}}"#,
            "an image from the media library",
        ),
        (
            "image",
            r#"{"image":{"url":"u","id":"","alt":"a<b>"}}"#,
            "an image alt text with tags",
        ),
        (
            "image",
            r#"{"image":{"url":"u","id":""},"link_to":"custom","link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "button",
            r#"{"text":"t","icon":"fa fa-star"}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "button",
            r#"{"text":"t","link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "button",
            r#"{"selected_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        ("icon", r#"{"icon":"fa fa-star"}"#, "a Font Awesome 4 icon"),
        (
            "icon",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "heading",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "divider",
            r#"{"look":"line_icon","icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "icon-list",
            r#"{"icon_list":[{"text":"a","link":{"url":"x","custom_attributes":[1]}}]}"#,
            "custom link attributes that are not text",
        ),
        (
            "icon-list",
            r#"{"icon_list":[{"text":"a","icon":"fa fa-star","selected_icon":{"value":"x","library":"fa-solid"}}]}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "icon-list",
            r#"{"icon_list":[{"text":"a","selected_icon":{"value":"x","library":"svg"}}]}"#,
            "icons of the svg library",
        ),
        (
            "icon-list",
            r#"{"icon_list":"x"}"#,
            "a repeater that is not an array",
        ),
        (
            "icon-list",
            r#"{"icon_list":["x"]}"#,
            "a repeater item that is not an array",
        ),
        (
            "icon-list",
            r#"{"icon_list":[{"__dynamic__":{"text":"t"}}]}"#,
            "dynamic tags",
        ),
        (
            "icon-box",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "icon-box",
            r#"{"icon":"fa fa-star"}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "icon-box",
            r#"{"selected_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "image-box",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "image-box",
            r#"{"image":{"url":"u","id":3}}"#,
            "an image from the media library",
        ),
        (
            "testimonial",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "testimonial",
            r#"{"testimonial_image":{"url":"u","id":3}}"#,
            "an image from the media library",
        ),
        (
            "alert",
            r#"{"dismiss_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "star-rating",
            r#"{"rating_scale":"1000"}"#,
            "a rating scale past 100",
        ),
        (
            "rating",
            r#"{"rating_scale":{"size":1000}}"#,
            "a rating scale past 100",
        ),
        (
            "rating",
            r#"{"rating_value":"1.005"}"#,
            "a rating value of more than two decimals",
        ),
        (
            "rating",
            r#"{"rating_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "social-icons",
            r#"{"social_icon_list":""}"#,
            "social icons that are not a list",
        ),
        (
            "social-icons",
            r#"{"social_icon_list":[{"social":"fa fa-x"}]}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "social-icons",
            r#"{"social_icon_list":[{"social_icon":{"value":{"id":1},"library":"svg"}}]}"#,
            "icons of the svg library",
        ),
        (
            "social-icons",
            r#"{"social_icon_list":[{"link":{"url":"x","custom_attributes":[1]}}]}"#,
            "custom link attributes that are not text",
        ),
        ("tabs", r#"{"tabs":""}"#, "tabs that are not a list"),
        (
            "tabs",
            r#"{"tabs":{"a":{"tab_title":"t"}}}"#,
            "a tab with a name for an index",
        ),
        ("accordion", r#"{"tabs":""}"#, "tabs that are not a list"),
        (
            "accordion",
            r#"{"tabs":{"a":{"tab_title":"t"}}}"#,
            "a tab with a name for an index",
        ),
        (
            "accordion",
            r#"{"icon":"fa fa-plus"}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "accordion",
            r#"{"selected_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "toggle",
            r#"{"selected_active_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "video",
            r#"{"lightbox":"yes","show_image_overlay":"yes","image_overlay":{"url":"u","id":3}}"#,
            "an image from the media library",
        ),
        (
            "video",
            r#"{"show_image_overlay":"yes","image_overlay":{"url":"u","id":"x"}}"#,
            "an attachment id that is not a number",
        ),
        (
            "video",
            r#"{"video_type":"videopress","videopress_url":"https://videopress.com/v/abcdefgh"}"#,
            "a VideoPress video",
        ),
        (
            "video",
            r#"{"video_type":"vimeo","vimeo_url":"https://videopress.com/v/abcdefgh"}"#,
            "a video address the port does not match",
        ),
        (
            "video",
            r#"{"youtube_url":"https://videopress.com/v/abcdefgh","show_image_overlay":"yes","image_overlay":{"url":"u"},"lightbox":"yes"}"#,
            "a video address the port does not match",
        ),
        (
            "video",
            r#"{"show_image_overlay":"yes","image_overlay":{"url":"u","id":900},"image_overlay_size":"custom","image_overlay_custom_dimension":{"width":"5"}}"#,
            "an image of a custom size",
        ),
        (
            "video",
            r#"{"show_image_overlay":"yes","image_overlay":{"url":"u"},"play_icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
        (
            "google_maps",
            r#"{"zoom":{"size":1e16}}"#,
            "a map zoom past the port's integers",
        ),
        (
            "text-path",
            r#"{"path":"custom"}"#,
            "a custom text path from the media library",
        ),
        (
            "text-path",
            r#"{"text":"é"}"#,
            "text path text that is not ASCII",
        ),
    ] {
        assert_eq!(
            print(widget, settings, &globals).map_err(|e| e.0),
            Err(String::from(reason)),
            "{widget} {settings}"
        );
    }
}

#[test]
fn a_line_style_has_no_pattern_even_typed_as_one() {
    let found = print(
        "divider",
        r#"{"separator_type":"pattern","style":"solid"}"#,
        &Globals::default_kit(),
    )
    .unwrap();
    assert!(found.contains("<div class=\"elementor-divider\">"));
}

#[test]
fn widgets_print_as_php_prints_their_less_common_settings() {
    let globals = Globals::default_kit();
    let found = |widget: &str, settings: &str| print(widget, settings, &globals).unwrap();
    // A video address no provider matches is printed as it is.
    assert!(
        found(
            "video",
            r#"{"video_type":"dailymotion","dailymotion_url":"https://x.test/a"}"#
        )
        .contains("\t\t\t\t\thttps://x.test/a\t\t\t\t</div>")
    );
    let vimeo = found(
        "video",
        r##"{"video_type":"vimeo","vimeo_url":"https://vimeo.com/123456?h=ab","start":"","color":"#f00","lazy_load":""}"##,
    );
    assert!(vimeo.contains(
        r#"src="https://player.vimeo.com/video/123456?color=f00&amp;autopause=0&amp;loop=0&amp;muted=0&amp;title=1&amp;portrait=1&amp;byline=1&amp;h=ab#t=""#
    ));
    let unknown = found("video", r#"{"video_type":"facebook"}"#);
    assert_eq!(unknown, "");
    let hosted = found(
        "video",
        r#"{"video_type":"hosted","insert_url":"","hosted_url":{"url":"https://x.test/v.mp4"},"start":"","end":"","preload":"","download_button":"yes"}"#,
    );
    assert!(hosted.contains(
        r#"<video class="elementor-video" src="https://x.test/v.mp4" controls=""></video>"#
    ));
    // A map's zoom is read as absint() reads it.
    for (zoom, printed) in [("-3", "z=3"), ("\"x\"", "z=10"), ("1e999", "z=10")] {
        let map = found("google_maps", &format!(r#"{{"zoom":{{"size":{zoom}}}}}"#));
        assert!(map.contains(printed), "{zoom}");
    }
    let keyed = crate::Site {
        maps_key: "k",
        ..site(5, &globals)
    };
    assert_eq!(
        print_at("google_maps", "{}", &keyed).unwrap_err().0,
        "a Google Maps API key"
    );
    // A testimonial's job alone, without a link, and an image box of text only.
    assert!(found(
        "testimonial",
        r#"{"testimonial_content":"","testimonial_name":"","testimonial_job":"J","testimonial_image":{"url":""},"testimonial_image_position":""}"#
    )
    .contains("<div class=\"elementor-testimonial-meta\">"));
    assert_eq!(
        found(
            "testimonial",
            r#"{"testimonial_content":"","testimonial_name":"","testimonial_job":"","testimonial_image":{"url":""}}"#
        ),
        ""
    );
    assert_eq!(
        found(
            "image-box",
            r#"{"image":{"url":""},"title_text":"","description_text":""}"#
        ),
        ""
    );
    assert_eq!(
        found(
            "icon-box",
            r#"{"selected_icon":{"value":""},"title_text":"","description_text":""}"#
        ),
        ""
    );
    assert!(
        found("icon-box", r#"{"icon":"","title_text":"t"}"#)
            .contains("<span  class=\"elementor-icon\">\n\t\t\t\t\t\t\t\t</span>")
    );
    assert!(
        found("icon-box", r#"{"title_text":"","description_text":"d"}"#)
            .contains("content\">\n\n\t\t\t\t\n\t\t\t\t\t\t\t\t\t<p")
    );
    assert!(found("image-box", r#"{"title_text":"","description_text":"d"}"#)
        .ends_with("<div class=\"elementor-image-box-content\"><p class=\"elementor-image-box-description\">d</p></div></div>\t\t\t\t</div>\n\t\t"));
    assert!(
        found("image-box", r#"{"title_text":"t","description_text":""}"#)
            .contains("<h3 class=\"elementor-image-box-title\">t</h3></div></div>")
    );
    assert!(
        found(
            "testimonial",
            r#"{"testimonial_content":"","testimonial_name":"","testimonial_job":""}"#
        )
        .contains("</div>\n\t\t\t\t\t\n\t\t\t\t\t\t\t\t\t</div>\n\t\t\t</div>")
    );
    let bar = found("progress", r#"{"title":"","percent":{"size":50}}"#);
    assert!(!bar.contains("aria-label") && bar.contains("aria-valuenow=\"50\""));
    assert!(
        found("progress", r#"{"title":"T","percent":{"size":""}}"#).contains("aria-valuenow=\"0\"")
    );
    assert!(
        found(
            "social-icons",
            r#"{"social_icon_list":[{"social_icon":{"value":"fab 0","library":"fa-brands"}}]}"#
        )
        .contains("elementor-social-icon- ")
    );
    assert!(
        found(
            "video",
            r#"{"video_type":"facebook","facebook_url":"https://vimeo.com/123456"}"#
        )
        .contains("src=\"https://player.vimeo.com/video/123456?#t=\"")
    );
    assert!(
        !found(
            "video",
            r#"{"show_image_overlay":"yes","image_overlay":{"url":""}}"#
        )
        .contains("embed-image-overlay")
    );
    // An empty repeater shows as it is saved.
    assert!(found("tabs", r#"{"tabs":[]}"#).contains("role=\"tablist\" >\n\t\t\t\t\t\t\t</div>"));
    assert_eq!(found("shortcode", r#"{"shortcode":""}"#), "");
    assert!(
        found(
            "star-rating",
            r#"{"star_style":"star_unicode","unmarked_star_style":"solid","rating":1}"#
        )
        .contains("&#9733;")
    );
    assert!(
        found("rating", r#"{"rating_value":"","rating_scale":{"size":2}}"#)
            .contains("content=\"2\"")
    );
    assert!(
        found(
            "accordion",
            r#"{"icon":"fa fa-plus","__fa4_migrated":{"selected_icon":true}}"#
        )
        .contains("elementor-accordion-icon-closed")
    );
    assert!(found("social-icons", r#"{"social_icon_list":[{"social":"fa fa-x","__fa4_migrated":{"social_icon":true},"social_icon":{"value":"fab fa-github","library":"fa-brands"}}]}"#)
        .contains("elementor-social-icon-github"));
}
