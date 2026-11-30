// SPDX-License-Identifier: AGPL-3.0-or-later

//! The pages PHP rendered with Elementor active, rendered again by the
//! port; the plugin's exports; and the WordPress calls the tests answer.

use super::*;

/// What the host answers: `esc_attr()` the SDK's, `esc_url()` keeping the
/// characters WordPress keeps and writing `&` as `&#038;`, the text calls
/// as given (the pages' texts are ones WordPress leaves as they are).
pub(crate) struct TestWp;

impl Wp for TestWp {
    fn esc_attr(&self, text: &str) -> String {
        String::from_utf8(hyscribe_sdk::page::esc_html(text.as_bytes())).unwrap()
    }

    fn esc_url(&self, url: &str, _: bool) -> String {
        let kept: String = url
            .chars()
            .filter(|c| {
                c.is_ascii_alphanumeric()
                    || "-~+_.?#=!&;,/:%@$|*'()[]".contains(*c)
                    || !c.is_ascii()
            })
            .collect();
        kept.replace('&', "&#038;").replace('\'', "&#039;")
    }

    fn kses_post(&self, text: &str) -> String {
        text.to_string()
    }

    fn parse_text_editor(&self, text: &str) -> String {
        text.to_string()
    }

    fn do_shortcode(&self, text: &str) -> String {
        text.to_string()
    }

    fn do_blocks(&self, text: &str) -> String {
        format!("blocks({text})")
    }
}

pub(crate) const ASSETS: &str = "http://127.0.0.1:8081/wp-content/plugins/elementor/assets/";

pub(crate) fn site(post_id: u64, globals: &Globals) -> Site<'_> {
    Site {
        post_id,
        template_type: "wp-page",
        version: "4.4.2",
        page_settings: false,
        assets_url: ASSETS,
        globals,
    }
}

fn golden(name: &str) -> Option<String> {
    let path = format!("{}/tests/golden/{name}", env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(path).ok()
}

/// Equal texts, or a failure showing where they part.
fn same(found: &str, expected: &str, what: &str) {
    let at = found
        .bytes()
        .zip(expected.bytes())
        .take_while(|(a, b)| a == b)
        .count();
    let window = |text: &str| {
        text.get(at.saturating_sub(80)..(at + 120).min(text.len()))
            .unwrap_or_default()
            .to_string()
    };
    assert!(
        found == expected,
        "{what} parts at {at}:\n port: {:?}\n  php: {:?}",
        window(found),
        window(expected)
    );
}

#[test]
fn every_recorded_page_matches_php_byte_for_byte() {
    let globals = Globals::default_kit();
    let ids = golden("ids.tsv").unwrap();
    let mut pages = 0;
    for line in ids.lines() {
        let (name, id) = line.split_once('\t').unwrap();
        let data = std::fs::read_to_string(format!(
            "{}/reference/pages/{name}.json",
            env!("CARGO_MANIFEST_DIR")
        ))
        .unwrap();
        let page = render(&data, &site(id.parse().unwrap(), &globals), &TestWp)
            .unwrap()
            .unwrap();
        same(
            &page.content,
            &golden(&format!("{name}.html")).unwrap(),
            name,
        );
        let css = page.css.map(|c| c.text).unwrap_or_default();
        same(
            &css,
            &golden(&format!("{name}.css")).unwrap_or_default(),
            name,
        );
        pages += 1;
    }
    assert_eq!(pages, 8);
}

#[test]
fn the_fonts_the_rules_name_are_given() {
    let data = std::fs::read_to_string(format!(
        "{}/reference/pages/settings.json",
        env!("CARGO_MANIFEST_DIR")
    ))
    .unwrap();
    let globals = Globals::default_kit();
    let page = render(&data, &site(11, &globals), &TestWp)
        .unwrap()
        .unwrap();
    assert_eq!(page.css.unwrap().fonts, ["Open Sans"]);
}

#[test]
fn the_default_kit_is_the_one_php_reads() {
    let kit = golden("kit.jsonl").unwrap();
    let globals = Globals::default_kit();
    let lines: Vec<&str> = kit.lines().collect();
    for (n, (id, color)) in globals.colors.iter().enumerate() {
        let line = json::decode(lines[n]).unwrap();
        assert_eq!(
            (line.get("id").as_str(), line.get("value").as_str()),
            (Some(id.as_str()), Some(color.as_str()))
        );
    }
    for (n, (id, typography)) in globals.typography.iter().enumerate() {
        let line = json::decode(lines[n + 5]).unwrap();
        assert_eq!(line.get("id").as_str(), Some(id.as_str()));
        assert_eq!(line.get("value"), typography);
    }
    assert_eq!((lines[4], lines[9]), ("[]", "[]"));
}

#[test]
fn nothing_is_printed_for_empty_or_broken_data() {
    let globals = Globals::default_kit();
    let site = site(5, &globals);
    for data in ["", "[]", "{}", "[", "null", "\"\""] {
        assert_eq!(render(data, &site, &TestWp), Ok(None), "{data}");
    }
}

#[test]
fn what_the_port_leaves_out_is_refused() {
    let globals = Globals::default_kit();
    let refused = |data: &str, site: &Site<'_>| render(data, site, &TestWp).unwrap_err().0;
    let plain = site(5, &globals);
    assert_eq!(refused("5", &plain), "data that is not a list of elements");
    let deep = "[".repeat(json::MAX_DEPTH + 1);
    assert_eq!(refused(&deep, &plain), "data past the port's size or depth");
    let settings = Site {
        page_settings: true,
        ..plain.clone()
    };
    assert_eq!(refused("[]", &settings), "page settings");
    let heading = r#"[{"id":"a","elType":"widget","widgetType":"heading","settings":{"title":"<!--more-->"}}]"#;
    assert_eq!(refused(heading, &plain), "a more tag");
    let heading = r#"[{"id":"a","elType":"widget","widgetType":"heading","settings":{"title":"&lt;!--more--&gt;"}}]"#;
    assert_eq!(refused(heading, &plain), "a more tag");
    let version = Site {
        version: "4.x",
        ..plain.clone()
    };
    assert_eq!(
        refused(r#"[{"elType":"container"}]"#, &version),
        "an Elementor version not of numbers"
    );
    assert_eq!(
        refused(r#"[{"elType":"e-div-block"}]"#, &plain),
        "the element e-div-block"
    );
    let image = r#"[{"elType":"container","settings":{"background_background":"classic","background_image":{"url":"u","id":3}}}]"#;
    assert_eq!(
        refused(image, &plain),
        "a background image from the media library"
    );
    let video = r#"[{"elType":"container","settings":{"background_background":"video","background_video_link":"https://v.test/"}}]"#;
    assert_eq!(refused(video, &plain), "a video background");
}

#[test]
fn a_page_older_than_2_5_has_the_flex_widget_class_and_blocks_are_rendered() {
    let globals = Globals::default_kit();
    let old = Site {
        version: "2.4.9",
        ..site(5, &globals)
    };
    let data = r#"[{"id":"a","elType":"widget","widgetType":"heading","settings":{"title":"<!-- wp:x -->"}}]"#;
    let page = render(data, &old, &TestWp).unwrap().unwrap();
    assert!(page.content.starts_with(
        "\t\t<div data-elementor-type=\"wp-page\" data-elementor-id=\"5\" class=\"elementor elementor-5 elementor-bc-flex-widget\">\n\t\t\t\tblocks(\t\t<div class"
    ));
    for (version, old) in [
        ("2.5", true),
        ("2.4.9", true),
        ("2.5.0", false),
        ("2.5.0.1", false),
        ("10.0", false),
    ] {
        assert_eq!(before_2_5(version), Ok(old), "{version}");
    }
    for version in ["+2.4", "", "2..5"] {
        assert!(before_2_5(version).is_err(), "{version}");
    }
}

#[test]
fn the_plugin_registers_its_scripts_and_refuses_activation() {
    let host = hyscribe_sdk::test::Host::<Elementor>::new();
    host.init().unwrap();
    assert!(Elementor::init().unwrap_err().contains("init only"));
    assert!(Elementor::activate().unwrap_err().contains("default kit"));
    assert_eq!(Elementor::deactivate(), Ok(()));
    assert_eq!(Elementor::invoke(0, Vec::new()), Ok(SdkValue::Null));
    assert_eq!(
        Elementor::invoke(1, Vec::new()),
        Err("no such callback".into())
    );
}

#[test]
fn the_test_double_escapes_urls_as_wordpress_does() {
    assert_eq!(
        TestWp.esc_url("http://x.test/a\"b?c=1&d='e'", false),
        "http://x.test/ab?c=1&#038;d=&#039;e&#039;"
    );
    assert_eq!(TestWp.esc_attr("<\"&"), "&lt;&quot;&amp;");
}
