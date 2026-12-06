// SPDX-License-Identifier: AGPL-3.0-or-later

//! The form's markup against PHP's, `reference/form-golden.php`.

use super::*;
use crate::crypto::{base64_decode, hex};
use crate::rng::Mt;

const GOLDEN: &str = include_str!("../../tests/golden/form.tsv");

/// A golden's hex field as text.
pub(crate) fn unhex(hex: &str) -> String {
    let bytes: Vec<u8> = (0..hex.len() / 2)
        .map(|at| u8::from_str_radix(hex.get(at * 2..at * 2 + 2).unwrap(), 16).unwrap())
        .collect();
    String::from_utf8(bytes).unwrap()
}

fn page(singular: u64) -> Page {
    Page {
        request_uri: "/sample-page/?a=1&b=2".into(),
        origin: "http://127.0.0.1:18080".into(),
        singular: (singular != 0).then_some(singular),
        title: Some(
            if singular == 0 {
                "HyScribe Default Install"
            } else {
                "Sample Page"
            }
            .into(),
        ),
        referer: String::new(),
        nonce: None,
        host: singular,
    }
}

#[test]
fn forms_are_php_s() {
    let key = base64_decode("a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=").unwrap();
    assert_eq!(key, [b'k'; 32]);
    let mut cases = 0;
    for line in GOLDEN.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let content = unhex(f[1]);
        let atts = Json::parse(&unhex(f[2])).unwrap();
        let options = Json::parse(&unhex(f[3])).unwrap();
        let options = Options(options);
        let flag = |name: &str| atts.get(name).is_some_and(|v| boolean(&v.string()));
        let post: u64 = f[0].parse().unwrap();
        let form = Form {
            data: Json::parse(&content).unwrap(),
        };
        let page_id: u64 = f[4].parse().unwrap();
        let tokens = Tokens {
            time: f[7].parse().unwrap(),
            key: &key,
            plugin_url: "http://127.0.0.1:18080/wp-content/plugins/wpforms-lite/",
        };
        let page = page(page_id);
        let env = Env {
            post,
            title: flag("title"),
            description: flag("description"),
            options: &options,
            page: &page,
            tokens: &tokens,
        };
        let html = output(&form, &env, &mut Mt::new(f[6].parse().unwrap()));
        assert_eq!(html, unhex(f[8]), "case {cases}: {}", f[5]);
        cases += 1;
    }
    assert_eq!(cases, 31);
    assert_eq!(hex(&[1, 255]), "01ff");
}

#[test]
fn the_query_loses_wpforms_as_add_query_arg_leaves_it() {
    let cases = [
        ("/p/?a=1&wpforms=2#f", Some("/p/?a=1#f")),
        ("/p/", Some("/p/")),
        ("/p/#x", Some("/p/#x")),
        ("/p/?wpforms=1", Some("/p/")),
        ("/p/?a=&b=x+y&a=2", Some("/p/?a=2&b=x+y")),
        ("/p/?a=%C3%A9&c=a-b_c.d~", Some("/p/?a=%C3%A9&c=a-b_c.d%7E")),
        ("/p/?a=1&&b", Some("/p/?a=1&b")),
        ("/p/?k=41&m=%41%2b+", Some("/p/?k=41&m=A%2B+")),
        ("/p/?a=%zz&b=%4", Some("/p/?a=%25zz&b=%254")),
        ("/p/?a[]=1", None),
        ("/p/?a.b=1", None),
    ];
    for (uri, expected) in cases {
        assert_eq!(remove_wpforms_arg(uri).as_deref(), expected, "{uri}");
    }
}

#[test]
fn settings_are_read_as_wpforms_setting_reads_them() {
    let options = Options(Json::parse(r#"{"a":"x\\y","b":"7","c":"","d":"-3","e":"zz"}"#).unwrap());
    assert_eq!(options.setting("a").as_deref(), Some("xy"));
    assert_eq!(options.setting("c"), None);
    assert_eq!(options.setting("missing"), None);
    assert_eq!(
        (
            options.int("b", 1),
            options.int("c", 1),
            options.int("d", 1)
        ),
        (7, 1, 3)
    );
    assert_eq!(options.int("e", 9), 0);
    assert!(!options.modern());
    assert!(!boolean("0") && !boolean("") && !boolean("no") && boolean(" TRUE ") && boolean("on"));
}

#[test]
fn what_the_port_cannot_print_is_left_out() {
    let data = Json::parse(
        r#"{"id":"3","fields":{"1":{"id":"1","type":"payment-single","label":"P"}},"settings":{}}"#,
    )
    .unwrap();
    let page = page(0);
    let options = Options(Json::Null);
    let tokens = Tokens {
        time: 0,
        key: b"k",
        plugin_url: "u/",
    };
    let env = Env {
        post: 3,
        title: false,
        description: false,
        options: &options,
        page: &page,
        tokens: &tokens,
    };
    let html = output(&Form { data }, &env, &mut Mt::new(1));
    assert!(html.contains("wpforms-field-container\"></div>"));
    assert!(!html.contains("wpforms-submit-container"));
}
