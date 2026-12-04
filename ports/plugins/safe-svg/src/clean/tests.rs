// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn script_and_data_urls_are_found_after_commas_in_lists() {
    assert!(unsafe_scheme(" \u{1}JavaScript:x", false));
    assert!(unsafe_scheme("vbscript:x", false));
    assert!(unsafe_scheme("data:text/html,x", false) && !unsafe_scheme("DATA:IMAGE/png", false));
    assert!(
        !unsafe_scheme("a.png 1x, javascript:x", false)
            && unsafe_scheme("a.png 1x, javascript:x", true)
    );
    assert!(unsafe_scheme("data:", false));
    assert!(!unsafe_scheme("xjavascript:x", true) && !unsafe_scheme("java script:x", false));
}

#[test]
fn hrefs_are_safe_as_php_judges_them() {
    for safe in [
        "",
        "0",
        "#a",
        "/a",
        "https://a",
        "http://a",
        "data:image/png;base64,x",
        "data:img/gif,x",
    ] {
        assert!(href_safe(safe), "{safe}");
    }
    for unsafe_ in [
        "javascript:x",
        " #a",
        "HTTPS://a",
        "data:image/svg+xml,x",
        "ftp://a",
    ] {
        assert!(!href_safe(unsafe_), "{unsafe_}");
    }
    assert_eq!(collapse(" a \t\n b\u{B}\u{C}c "), " a b c ");
}

#[test]
fn css_that_could_run_script_is_found_past_comments_space_and_case() {
    for risky in [
        "a{b:EXPRESSION (x)}",
        "a{b:ex/* */pression(x)}",
        "a{b:url(Java\tScript:x)}",
        "a{b:url(vbscript:x)}",
        "a{-moz-binding:url(x)}",
        "a{behavior : url(x)}",
        "@import url(data:text/css,x)",
        "a{b:\\65 xpression(x)}",
        "a{b:url(data:)}",
    ] {
        assert!(risky_css(risky), "{risky}");
    }
    for benign in [
        "a{fill:url(#g)}",
        "a{b:url(data:image/png;base64,AAAA)}",
        "a{b:c} /* unclosed",
        "a{/*/ expression(x) */}",
        "",
    ] {
        assert!(!risky_css(benign), "{benign}");
    }
}

#[test]
fn a_document_without_its_root_is_rejected() {
    let mut doc = crate::xml::parse(b"<svg/>", crate::xml::Blanks::Drop).unwrap();
    let root = doc.root().unwrap();
    doc.unlink(root);
    assert_eq!(clean(&mut doc), Err(Refusal::Rejected));
}
