// SPDX-License-Identifier: AGPL-3.0-or-later

//! The three callbacks over the SDK's test host, against the front pages PHP
//! printed for each scene of `reference/requests.list`.

use hyscribe_sdk::test::Host;

use super::*;
use crate::tests::{Native, golden};

type Rows = Result<
    (
        String,
        Vec<String>,
        Vec<Vec<Option<Vec<u8>>>>,
        u64,
        u64,
        Option<String>,
    ),
    SdkError,
>;

/// A recorded scene: what the tables and options held, and what the page printed.
struct Scene {
    state: Json,
    config: String,
    head: String,
    template: String,
    script: String,
}

fn scene(name: &str) -> Scene {
    let read = |file: &str| golden(&format!("scenes/{name}/{file}"));
    Scene {
        state: parse(&read("state.json")).expect("state"),
        config: read("config.js"),
        head: read("head.html"),
        template: read("template.html"),
        script: read("script.txt"),
    }
}

/// The rows of a table as `SELECT *` answers them.
fn rows(table: &Json) -> Rows {
    let list = table.entries();
    let columns: Vec<String> = list
        .first()
        .map(|(_, row)| row.entries().into_iter().map(|(name, _)| name).collect())
        .unwrap_or_default();
    let data = list
        .iter()
        .map(|(_, row)| {
            row.entries()
                .into_iter()
                .map(|(_, field)| field.scalar_text().map(String::into_bytes))
                .collect()
        })
        .collect();
    Ok((String::new(), columns, data, 0, 0, None))
}

fn site(scene: &Scene) -> Host<CookieConsent> {
    let host = Host::<CookieConsent>::new();
    host.init().unwrap();
    host.state(|state| {
        let options = scene.state.get("options").unwrap();
        for name in ["cky_settings", "cky_banner_template"] {
            match options.get(name) {
                Some(value) if value.is_set() => {
                    let text = value.encode(false, true);
                    state.options.insert(name.into(), Value::Json(text));
                }
                _ => {}
            }
        }
        let siteurl = options.get("siteurl").and_then(Json::str).unwrap();
        state.options.insert("siteurl".into(), Value::from(siteurl));
    });
    host
}

fn queue(host: &Host<CookieConsent>, scene: &Scene, tables: &[&str]) {
    host.state(|state| {
        for table in tables {
            state
                .answers
                .push_back(rows(scene.state.get(table).unwrap()));
        }
    });
}

fn scenes() -> Vec<String> {
    let list = format!("{}/reference/requests.list", env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(list)
        .unwrap()
        .lines()
        .filter(|line| !line.starts_with('#'))
        .map(|line| line.split('\t').next().unwrap().into())
        .collect()
}

/// The scene's request: its query vars and posted fields.
fn request(host: &Host<CookieConsent>, name: &str) {
    host.state(|state| match name {
        "et-fb" => {
            state.vars.insert("et_fb".into(), "1".into());
        }
        "elementor-preview" => {
            state.vars.insert("elementor-preview".into(), "1".into());
        }
        "preview-state" => state.post = String::from("{\"cs_preview_state\":\"1\"}"),
        _ => {}
    });
}

fn assert_same(name: &str, what: &str, got: &str, expected: &str) {
    let at = got
        .bytes()
        .zip(expected.bytes())
        .take_while(|(a, b)| a == b)
        .count();
    let around = |text: &str| {
        String::from_utf8_lossy(&text.as_bytes()[at.saturating_sub(60)..text.len().min(at + 100)])
            .into_owned()
    };
    assert!(
        got == expected,
        "{name} {what} differs at {at}:\nexpected {}\n     got {}",
        around(expected),
        around(got)
    );
}

/// What a callback printed: its text, or nothing for `null`.
fn printed(value: Result<Value, String>) -> String {
    match value.unwrap() {
        Value::Text(text) => text,
        Value::Null => String::new(),
        other => panic!("{other:?}"),
    }
}

/// The scripts of the page: the script's address, and the code before it.
fn enqueued(host: &Host<CookieConsent>) -> (String, String) {
    host.state(|state| {
        let script = state
            .assets
            .iter()
            .find(|asset| asset.handle == "cookie-law-info")
            .map(|asset| {
                assert_eq!(asset.kind, AssetKind::Script);
                assert!(asset.deps.is_empty() && asset.placement.is_empty());
                format!("{}?ver={}", asset.src, asset.version.clone().unwrap())
            })
            .unwrap_or_default();
        let code = state
            .inline
            .iter()
            .map(|(kind, handle, code, before)| {
                assert_eq!(*kind, AssetKind::Script);
                assert!(*before && handle == "cookie-law-info");
                code.clone()
            })
            .collect::<Vec<_>>()
            .join("\n");
        let enqueued = state.enqueued.iter().map(|(_, handle)| handle.as_str());
        assert_eq!(
            enqueued.collect::<Vec<_>>(),
            if script.is_empty() {
                vec![]
            } else {
                vec!["cookie-law-info"]
            }
        );
        (script, code)
    })
}

#[test]
fn the_pages_print_what_php_printed() {
    let names = scenes();
    assert_eq!(names.len(), 21);
    for name in names {
        let scene = scene(&name);

        let host = site(&scene);
        request(&host, &name);
        let head = printed(head_with(&Native));
        assert_same(&name, "head", &head, &scene.head);

        let host = site(&scene);
        request(&host, &name);
        queue(&host, &scene, &["banners"]);
        let footer = printed(footer_with(&Native));
        assert_same(&name, "template", &footer, &scene.template);

        let host = site(&scene);
        request(&host, &name);
        queue(&host, &scene, &["banners", "categories", "cookies"]);
        enqueue_with(&Native).unwrap();
        let (script, code) = enqueued(&host);
        assert_eq!(script.is_empty(), scene.script.is_empty(), "{name}");
        assert_same(&name, "config", &code, &scene.config);
    }
}

fn default_site() -> (Scene, Host<CookieConsent>) {
    let scene = scene("default");
    let host = site(&scene);
    (scene, host)
}

#[test]
fn the_host_s_own_functions_answer_what_the_host_answers() {
    let host = Host::<CookieConsent>::new();
    host.state(|state| {
        state.values.insert(
            "wp_strip_all_tags[Text(\"<b>x</b>\"), Bool(false)]".into(),
            Value::from("x"),
        );
        state
            .values
            .insert("esc_url[Text(\"a b\")]".into(), Value::from("http://a%20b"));
    });
    assert_eq!(Live.strip_tags("<b>x</b>"), "x");
    assert_eq!(Live.strip_tags("<i>y</i>"), "");
    assert_eq!(Live.esc_url("a b"), "http://a%20b");
    assert_eq!(Live.esc_url("c d"), "");
}

#[test]
fn the_hooks_print_what_the_callbacks_answer() {
    let (scene, host) = default_site();
    assert_eq!(host.action("wp_head", &[]), scene.head);
    queue(&host, &scene, &["banners"]);
    assert_eq!(host.action("wp_footer", &[]), scene.template);
    queue(&host, &scene, &["banners", "categories", "cookies"]);
    assert_eq!(host.action("wp_enqueue_scripts", &[]), "");
    let (script, code) = enqueued(&host);
    assert_eq!(script, "lite/frontend/js/script.js?ver=3.5.10");
    assert_eq!(code, scene.config);
}

#[test]
fn a_registration_the_host_refuses_fails_the_callback() {
    for call in ["assets.register", "assets.enqueue", "assets.add-inline"] {
        let (scene, host) = default_site();
        host.state(|state| state.fails.insert(call));
        queue(&host, &scene, &["banners", "categories", "cookies"]);
        assert!(
            enqueue(Vec::new()).unwrap_err().contains("Failed"),
            "{call}"
        );
    }
}

#[test]
fn the_options_are_read_as_they_are_stored() {
    let host = Host::<CookieConsent>::new();
    assert_eq!(array_option("cky_settings"), None);
    assert_eq!(text_option("siteurl"), "");
    host.state(|state| {
        state
            .options
            .insert("cky_settings".into(), Value::from("text"));
        state
            .options
            .insert("cky_banner_template".into(), Value::Json("[1]".into()));
        state
            .options
            .insert("siteurl".into(), Value::Json("[1]".into()));
        state.options.insert("home".into(), Value::from("http://x"));
    });
    assert_eq!(array_option("cky_settings"), None);
    assert_eq!(array_option("cky_banner_template"), parse("[1]"));
    assert_eq!(text_option("siteurl"), "");
    assert_eq!(text_option("home"), "http://x");
}

#[test]
fn a_filter_may_answer_a_language_and_a_cookie_domain() {
    let (scene, host) = default_site();
    host.add("cky_cookie_domain", 10, |_| Value::from(".example.org"));
    host.add("cky_current_language", 10, |_| Value::from("xx"));
    queue(&host, &scene, &["banners", "categories", "cookies"]);
    assert_eq!(filtered("cky_cookie_domain", ""), ".example.org");
    assert_eq!(language(&Native, &Settings(None)), "xx");
    host.add("other", 10, |_| Value::Int(5));
    assert_eq!(filtered("other", "kept"), "kept");
    assert_eq!(filtered("nobody", "same"), "same");
}

#[test]
fn the_template_with_a_script_is_not_printed() {
    for html in ["<SCRIPT>x</script>", "a</script >b", "<script src=x>"] {
        let (scene, host) = default_site();
        let template = format!(r#"{{"en":{{"html":{html:?},"styles":"s"}}}}"#);
        host.state(|state| {
            state
                .options
                .insert("cky_banner_template".into(), Value::Json(template.clone()))
        });
        queue(&host, &scene, &["banners"]);
        assert_eq!(footer_with(&Native), Ok(Value::Null), "{html}");
    }
    let (scene, host) = default_site();
    host.state(|state| state.options.remove("cky_banner_template"));
    assert_eq!(template("en"), None);
    host.state(|state| {
        state.options.insert(
            "cky_banner_template".into(),
            Value::Json(r#"{"en":{"html":"<p>ok</p>"}}"#.into()),
        )
    });
    assert_eq!(
        template("en"),
        Some((String::from("<p>ok</p>"), String::new()))
    );
    assert_eq!(template("fr"), None);
    queue(&host, &scene, &["banners"]);
    assert!(printed(footer_with(&Native)).contains("<p>ok</p></script>"));
}

#[test]
fn the_page_builders_previews_hide_the_banner() {
    for (name, expected) in [
        ("default", false),
        ("et-fb", true),
        ("elementor-preview", true),
        ("preview-state", true),
    ] {
        let scene = scene("default");
        let host = site(&scene);
        request(&host, name);
        assert_eq!(disabled(), expected, "{name}");
    }
    let host = Host::<CookieConsent>::new();
    host.state(|state| state.post = String::from("{\"cs_preview_state\":null}"));
    assert!(!disabled());
    host.state(|state| state.post = String::from("junk"));
    assert!(!disabled());
}

#[test]
fn the_template_images_follow_the_plugin_s_folder() {
    let from = "x /plugins/cookie-law-info/lite/frontend/images/a.svg y";
    assert_eq!(
        retarget(from),
        "x /plugins/hyscribe-cookie-consent/lite/frontend/images/a.svg y"
    );
    assert_eq!(
        retarget("/plugins/cookie-law-info/other"),
        "/plugins/cookie-law-info/other"
    );
}

#[test]
fn the_hooks_print_nothing_where_the_banner_is_not_shown() {
    let (scene, host) = default_site();
    request(&host, "et-fb");
    assert_eq!(host.action("wp_head", &[]), "");
    queue(&host, &scene, &["banners"]);
    assert_eq!(host.action("wp_footer", &[]), "");
    assert_eq!(host.action("wp_enqueue_scripts", &[]), "");
    assert_eq!(enqueued(&host), (String::new(), String::new()));
}
