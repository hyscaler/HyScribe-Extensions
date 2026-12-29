// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::unhex;

/// PHP's `wpcf7_kses_allowed_html()` for the screens, `$allowedentitynames`
/// and `wp_kses_bad_protocol()`, `reference/kses-golden.php`.
const GOLDEN: &str = include_str!("../../../tests/golden/kses.tsv");

fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    let prefix = format!("{kind}\t");
    let lines = GOLDEN.lines().filter(|line| line.starts_with(&prefix));
    lines
        .map(|line| line.split('\t').skip(1).collect())
        .collect()
}

#[test]
fn allowed_elements_are_wpcf7_kses_allowed_html_s() {
    let php = rows("tag");
    assert_eq!(php.len(), 131);
    let form: serde_json::Value = serde_json::from_str(&form_html()).unwrap();
    assert_eq!(form.as_object().unwrap().len(), php.len() - 1);
    assert_eq!(form.get("form"), None);
    let sorted = |atts: &mut Vec<&str>| atts.sort_unstable();
    for row in php {
        let mut php: Vec<&str> = row[1].split(',').collect();
        let (global, own) = allowed(row[0]).unwrap();
        let mut port: Vec<&str> = own.split_whitespace().collect();
        if global {
            port.extend(GLOBAL);
        }
        sorted(&mut php);
        sorted(&mut port);
        assert_eq!(port, php, "{}", row[0]);
        if !["form", "dialog"].contains(&row[0]) {
            let kept = form[row[0]].as_object().unwrap();
            assert!(kept.values().all(|value| value == true), "{}", row[0]);
            let mut kept: Vec<&str> = kept.keys().map(String::as_str).collect();
            sorted(&mut kept);
            assert_eq!(kept, php, "{}", row[0]);
        }
    }
    let dialog = form["dialog"].as_object().unwrap();
    assert_eq!(dialog.len(), GLOBAL.len() + 3);
    assert!(dialog.contains_key("closedby"));
}

#[test]
fn entities_are_the_html_api_s() {
    let php = rows("entity");
    assert_eq!(php.len(), ENTITIES.len());
    for row in php {
        let decoded = decode(&format!("&{};", row[0]));
        assert_eq!(decoded, unhex(row[1]), "{}", row[0]);
    }
}

#[test]
fn bad_protocols_are_taken_off_as_php_does() {
    for row in rows("url") {
        let url = decode(&unhex(row[0]));
        assert_eq!(bad_protocol(&url), unhex(row[1]), "{url}");
    }
    let seven = "a:a:a:a:a:a:a:x";
    assert_eq!(bad_protocol(seven), "a:x");
    assert_eq!(bad_protocol("http\0:x"), "http:x");
}

#[test]
fn numeric_references_are_read_as_html_reads_them() {
    let refs = "&#0;&#x80;&#x81;&#xD800;&#1114112;&#99999999999;&#65&#x41;&#x;&#;&#x9f;";
    assert_eq!(
        decode(refs),
        "\u{fffd}\u{20ac}\u{81}\u{fffd}\u{fffd}\u{fffd}AA&#x;&#;\u{178}"
    );
    assert_eq!(decode("&nope; &amp &amp;"), "&nope; &amp &");
}

#[test]
fn attributes_are_rewritten_as_wp_kses_hair_writes_them() {
    let html = "<a  href='javascript:x?a=1&#038;b=&quot;2&quot;' aria-sort=\"x\" title=\"&#8220;q&#8221; &amp; &#039;s&#039; &copy;\">t &raquo;</a >";
    assert_eq!(
        kses(html),
        "<a href=\"x?a=1&amp;b=&quot;2&quot;\" title=\"\u{201c}q\u{201d} &amp; &apos;s&apos; \u{a9}\">t &raquo;</a>"
    );
    assert_eq!(
        kses("<input readonly checked=checked value=a&b&c= type=\"x\" type=\"y\"/><br/><hr\t/>"),
        "<input readonly checked=\"checked\" value=\"a&amp;b&amp;c=\" type=\"x\"/><br/><hr\t/>"
    );
    assert_eq!(
        kses(
            "<form data-id=\"1\" data-x-=\"2\" data--y=\"3\" data-Z=\"4\" action=\"/x:y\"><span data-q=\"5\"></span></form>"
        ),
        "<form data-id=\"1\" data-z=\"4\" action=\"y\"><span data-q=\"5\"></span></form>"
    );
    assert_eq!(
        kses("<dialog id=\"d\" data-id=\"1\"></dialog>"),
        "<dialog id=\"d\"></dialog>"
    );
    assert_eq!(kses("<script>x</script><b>y</b><p a="), "x<b>y</b><p>");
    for uri in ["cite", "data", "longdesc", "poster", "src", "usemap"] {
        let tag = ALLOWED
            .iter()
            .find(|(_, own)| own.split(' ').any(|att| att == uri));
        let tag = tag.unwrap().0;
        let kept = kses(&format!("<{tag} {uri}=\"javascript:x\">"));
        assert_eq!(kept, format!("<{tag} {uri}=\"x\">"));
    }
    assert_eq!(kses("<p title=\"unclosed>"), "<p title=\"unclosed\">");
    assert_eq!(
        kses("<p data-a_1=\"x\" title='a\"b'class=c id=d/>"),
        "<p data-a_1=\"x\" title=\"a&quot;b\" class=\"c\" id=\"d\"/>"
    );
    assert_eq!(
        kses("<dialog id=\"d\" title=\"t\"></dialog>"),
        "<dialog id=\"d\"></dialog>"
    );
}

#[test]
fn styles_are_kept_as_safecss_filter_attr_keeps_them() {
    let php = rows("style");
    assert_eq!(php.len(), 30);
    for row in php {
        let style = unhex(row[0]);
        let html = format!(
            "<span style=\"{}\">x</span>",
            hyscribe_sdk::format::esc_attr(&style)
        );
        assert_eq!(kses(&html), unhex(row[1]), "{style:?}");
    }
}

#[test]
fn control_characters_go_before_the_markup_is_read() {
    assert_eq!(kses("a\0b\x01<b\x1f>c\tz\n</b>"), "ab<b>c\tz\n</b>");
    assert_eq!(without_calls("calc(1px", &CSS_FUNCTIONS), "calc(1px");
}
