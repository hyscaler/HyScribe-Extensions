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
    for (tag, global, own) in ALLOWED {
        let row = php.iter().find(|row| row[0] == tag).unwrap();
        let mut php: Vec<&str> = row[1].split(',').collect();
        let mut port: Vec<&str> = own.to_vec();
        if global {
            port.extend(GLOBAL);
        }
        php.sort_unstable();
        port.sort_unstable();
        assert_eq!(port, php, "{tag}");
    }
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
    assert_eq!(kses("<script>x</script><b>y</b><p a="), "xy<p>");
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
