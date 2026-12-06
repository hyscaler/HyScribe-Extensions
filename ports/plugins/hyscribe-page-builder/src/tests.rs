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

    fn esc_html(&self, text: &str) -> String {
        self.esc_attr(text)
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
        kept.replace("&amp;", "&")
            .replace('&', "&#038;")
            .replace('\'', "&#039;")
    }

    /// `wp_kses_post()` of the pages' texts: their tags are allowed, a bare
    /// `&` is written `&amp;`.
    fn kses_post(&self, text: &str) -> String {
        let mut parts = text.split('&');
        let mut out = parts.next().unwrap().to_string();
        for part in parts {
            let entity = part.split_once(';').is_some_and(|(name, _)| {
                !name.is_empty() && name.chars().all(|c| c.is_ascii_alphanumeric() || c == '#')
            });
            out.push_str(if entity { "&" } else { "&amp;" });
            out.push_str(part);
        }
        out
    }

    fn parse_text_editor(&self, text: &str) -> String {
        text.to_string()
    }

    fn do_shortcode(&self, text: &str) -> String {
        text.to_string()
    }

    fn shortcode(&self, text: &str) -> String {
        text.to_string()
    }

    fn strip_all_tags(&self, text: &str) -> String {
        let mut out = String::new();
        let mut tag = false;
        for c in text.chars() {
            match c {
                '<' => tag = true,
                '>' if tag => tag = false,
                _ if !tag => out.push(c),
                _ => {}
            }
        }
        out.trim().to_string()
    }

    fn wp_get_attachment_url(&self, id: u64) -> Option<String> {
        attachment(id).get("url").as_str().map(String::from)
    }

    fn wp_get_attachment_image_src(&self, id: u64, size: &str) -> Option<String> {
        attachment(id)
            .get("src")
            .get(size)
            .as_str()
            .map(String::from)
    }

    fn get_post_field(&self, field: &str, id: u64) -> Option<String> {
        attachment(id)
            .get("fields")
            .get(field)
            .as_str()
            .map(String::from)
    }

    fn get_post_meta(&self, id: u64, key: &str) -> String {
        assert_eq!(key, "_wp_attachment_image_alt");
        attachment(id).get("alt").to_php_string()
    }

    fn dynamic_sidebar(&self, index: &str) -> String {
        call("dynamic_sidebar", "index", index)
            .map(|line| line.get("output").to_php_string())
            .unwrap_or_default()
    }

    /// The recorded `[gallery]` output, each link Elementor's filter
    /// changed given back to the port's filter as it was before.
    fn do_shortcode_linked(
        &self,
        text: &str,
        filter: &mut dyn FnMut(&str, u64) -> String,
    ) -> String {
        let Some(line) = call("gallery", "shortcode", text) else {
            return text.to_string();
        };
        let output = line.get("output").to_php_string();
        let mut out = String::new();
        let mut rest = output.as_str();
        for (_, link) in line.get("links").entries() {
            let filtered = link.get("filtered").to_php_string();
            let (before, after) = rest.split_once(filtered.as_str()).unwrap();
            out.push_str(before);
            let id = link.get("id").to_php_string().parse().unwrap();
            out.push_str(&filter(&link.get("raw").to_php_string(), id));
            rest = after;
        }
        out.push_str(rest);
        out
    }

    fn do_blocks(&self, text: &str) -> String {
        format!("blocks({text})")
    }
}

/// The line of `attachments.jsonl` of an attachment PHP was asked about.
fn attachment(id: u64) -> php::Value {
    let text = golden("attachments.jsonl").unwrap();
    text.lines()
        .map(|line| json::decode(line).unwrap())
        .find(|line| line.get("id").to_php_string() == id.to_string())
        .unwrap()
}

/// The line of `calls.jsonl` of a call with that argument.
fn call(kind: &str, key: &str, argument: &str) -> Option<php::Value> {
    let text = golden("calls.jsonl").unwrap();
    text.lines()
        .map(|line| json::decode(line).unwrap())
        .find(|line| {
            line.get("call").as_str() == Some(kind) && line.get(key).as_str() == Some(argument)
        })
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
        maps_key: "",
        singular: true,
    }
}

fn golden(name: &str) -> Option<String> {
    let path = format!("{}/tests/golden/{name}", env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(path).ok()
}

/// Where two texts part, shown; `None` when they are equal.
fn parting(found: &str, expected: &str, what: &str) -> Option<String> {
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
    (found != expected).then(|| {
        format!(
            "{what} parts at {at}:\n port: {:?}\n  php: {:?}",
            window(found),
            window(expected)
        )
    })
}

#[test]
fn every_recorded_page_matches_php_byte_for_byte() {
    let globals = Globals::default_kit();
    let ids = golden("ids.tsv").unwrap();
    let mut pages = 0;
    let mut differ = Vec::new();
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
        let html = golden(&format!("{name}.html")).unwrap();
        differ.extend(parting(&page.content, &html, name));
        let css = page.css.map(|c| c.text).unwrap_or_default();
        let expected = golden(&format!("{name}.css")).unwrap_or_default();
        differ.extend(parting(&css, &expected, &format!("{name}.css")));
        pages += 1;
    }
    assert!(differ.is_empty(), "{}", differ.join("\n"));
    assert_eq!(pages, 18);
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
    let more = r#"[{"id":"a","elType":"widget","widgetType":"heading","settings":{"title":"&lt;!--more--&gt;"}}]"#;
    let elsewhere = Site {
        singular: false,
        ..plain.clone()
    };
    assert_eq!(
        refused(more, &elsewhere),
        "a more tag outside a page shown alone"
    );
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
    let list =
        r#"[{"elType":"widget","widgetType":"social-icons","settings":{"social_icon_list":"x"}}]"#;
    assert_eq!(refused(list, &plain), "a repeater that is not an array");
    for widget in ["tabs", "accordion"] {
        let data =
            format!(r#"[{{"id":"fffffffffffffffff","elType":"widget","widgetType":"{widget}"}}]"#);
        assert_eq!(refused(&data, &plain), "an element id past PHP's integers");
    }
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
fn a_more_tag_splits_the_content_as_get_extended_splits_it() {
    let globals = Globals::default_kit();
    let site = site(7, &globals);
    let split = |content: &str| more_tag(content, &site).unwrap();
    assert_eq!(split("a<!--more-->b"), "a<div id=\"more-7\"></div>b");
    assert_eq!(
        split(" \ta<!--more x--> b \n\t"),
        "a<div id=\"more-7\"></div>b "
    );
    assert_eq!(
        split("a\nb<!--more-->\nc\nd"),
        "a\nb<div id=\"more-7\"></div>\nc\nd"
    );
    assert_eq!(
        split("a<!--more\n--> b<!--more-->0"),
        "a<!--more\n--> b<!--more-->0"
    );
    assert_eq!(split("a<!--more-->\n \n"), "a<!--more-->\n \n");
    assert_eq!(split("a<!--more"), "a<!--more");
    assert_eq!(
        split("a<!--more-->c<!--more-->d"),
        "a<div id=\"more-7\"></div>c<!--more-->d"
    );
    let elsewhere = Site {
        singular: false,
        ..site.clone()
    };
    assert_eq!(
        more_tag("a<!--more-->", &elsewhere),
        Ok(String::from("a<!--more-->"))
    );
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
