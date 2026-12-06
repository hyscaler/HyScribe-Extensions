// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn entities_are_disarmed_then_valid_ones_put_back() {
    for (input, expected) in [
        ("plain", "plain"),
        ("a & b", "a &amp; b"),
        ("a &amp; b &lt; c", "a &amp; b &lt; c"),
        (
            "&copy; &nbsp; &bogus; &frac12; &a; &toolongentity;",
            "&copy; &nbsp; &amp;bogus; &frac12; &amp;a; &amp;toolongentity;",
        ),
        (
            "&#65; &#0065; &#1234567; &#8; &#0; &#00;",
            "&#065; &#065; &amp;#1234567; &amp;#8; &amp;#0; &amp;#00;",
        ),
        (
            "&#x41; &#X41; &#x0041; &#xD800; &#x110000; &#x0; &#x",
            "&#x41; &#x41; &#x41; &amp;#xD800; &amp;#x110000; &amp;#x0; &amp;#x",
        ),
        (
            "&#1114112; &#9; &#55296;",
            "&amp;#1114112; &#009; &amp;#55296;",
        ),
        (
            "&#65 &#; &#x; &# &",
            "&amp;#65 &amp;#; &amp;#x; &amp;# &amp;",
        ),
        ("&frac12 &copy", "&amp;frac12 &amp;copy"),
        ("&sup123;", "&amp;sup123;"),
        ("&sup1;&sup12;", "&sup1;&amp;sup12;"),
    ] {
        assert_eq!(normalize(input), expected, "{input:?}");
    }
}

#[test]
fn a_named_entity_may_end_in_up_to_two_digits() {
    assert_eq!(normalize("&frac12;"), "&frac12;");
    assert_eq!(normalize("&frac1;"), "&amp;frac1;");
    assert_eq!(normalize("&abcdefgh12;"), "&amp;abcdefgh12;");
    assert_eq!(normalize("&abcdefghi;"), "&amp;abcdefghi;");
    assert_eq!(normalize("&sup2;"), "&sup2;");
}

#[test]
fn leading_zeros_are_kept_by_hex_references_only_as_php_does() {
    assert_eq!(normalize("&#x00041;"), "&#x41;");
    assert_eq!(normalize("&#0000009;"), "&#009;");
}
