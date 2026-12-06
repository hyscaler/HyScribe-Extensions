// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn vimeo_and_dailymotion_addresses_give_their_ids() {
    for (url, found) in [
        ("https://vimeo.com/235215203", Some(("vimeo", "235215203"))),
        (
            "https://vimeo.com/channels/staff/123456789012345",
            Some(("vimeo", "12345678901")),
        ),
        ("https://vimeo.com//123456", Some(("vimeo", "123456"))),
        ("https://vimeo.com/12345", None),
        ("https://vimeo.com/abc/x123456", None),
        (
            "vimeo.com/111111 vimeo.com/222222",
            Some(("vimeo", "222222")),
        ),
        (
            "https://www.dailymotion.com/video/x6tqhqb",
            Some(("dailymotion", "x6tqhqb")),
        ),
        (
            "https://dailymotion.com/hub/x1_y",
            Some(("dailymotion", "x1")),
        ),
        (
            "https://dailymotionXcom/video/ab#video=c",
            Some(("dailymotion", "ab#video=c")),
        ),
        ("https://dailymotion.com/video/_", None),
        ("https://dailymotion.com/other/x", None),
        ("https://dailymotion.org/video/x", None),
        ("https://abcdefghijkXcom/video/x", None),
        ("https://example.com/v", None),
    ] {
        assert_eq!(properties(url), Ok(found), "{url}");
    }
    for url in [
        "https://videopress.com/v/abcdefgh",
        "https://video.wordpress.com/v/abcdefgh",
        "https://videos.files.wordpress.com/abcdefgh/v.mp4",
        "https://vimeo.com/123456\n",
        "https://vimeo.com/1234567é",
    ] {
        assert!(properties(url).is_err(), "{url}");
    }
}

#[test]
fn start_times_print_as_php_s_date() {
    assert_eq!(time_text(&Value::Int(75)), "00h01m15s");
    assert_eq!(time_text(&Value::from("3725.9")), "01h02m05s");
    assert_eq!(time_text(&Value::Int(-1)), "23h59m59s");
    assert_eq!(time_text(&Value::Int(90_061)), "01h01m01s");
}

#[test]
fn a_private_vimeo_hash_is_found_where_php_finds_it() {
    assert_eq!(vimeo_hash("https://vimeo.com/123456/abc_9"), Some("abc_9"));
    assert_eq!(vimeo_hash("https://vimeo.com/v?x=1&h=f00d"), Some("f00d"));
    assert_eq!(vimeo_hash("https://vimeo.com/v|h=ab"), Some("ab"));
    assert_eq!(vimeo_hash("https://vimeo.com/123456"), None);
    assert_eq!(vimeo_hash("https://vimeo.com/1/?h="), None);
    assert_eq!(word("_x-y"), Some("_x"));
    assert_eq!(word("-"), None);
}

#[test]
fn query_args_join_before_the_fragment_and_empty_values_lose_their_sign() {
    let params = [
        (String::from("a"), Value::from("1")),
        (String::from("b"), Value::from("")),
        (String::from("c"), Value::Null),
        (String::from("d"), Value::Int(0)),
    ];
    assert_eq!(
        add_query_arg(&params, "https://x.test/v#t="),
        "https://x.test/v?a=1&b&d=0#t="
    );
    assert_eq!(add_query_arg(&[], "https://x.test/v"), "https://x.test/v");
}

#[test]
fn raw_url_encoding_keeps_only_unreserved_characters() {
    use super::super::rawurlencode;
    assert_eq!(
        rawurlencode("Café & Co, a-b_c.d~e"),
        "Caf%C3%A9%20%26%20Co%2C%20a-b_c.d~e"
    );
}

#[test]
fn youtube_addresses_give_their_ids_where_the_pattern_finds_them() {
    for (url, found) in [
        ("https://youtu.be/abc_DEF-123?t=1", Some("abc_DEF-123")),
        ("https://www.youtube.com/watch?v=xyz&list=a", Some("xyz")),
        (
            "https://www.youtube.com/watch?list=a&v=xyz&vi=uvw",
            Some("uvw"),
        ),
        (
            "https://www.youtube.com/watch?list=a&v=xyz&b=1",
            Some("xyz"),
        ),
        ("https://www.youtube.com/?v=q", Some("q")),
        ("https://www.youtube-nocookie.com/embed/e1>", Some("e1")),
        ("https://youtube.com/vi/v2", Some("v2")),
        ("https://youtube.com/shorts/s3", Some("s3")),
        ("https://youtube.com/user/u4", Some("u4")),
        ("https://youtube.com/watch?v=", None),
        ("https://youtube.com/channel/c", None),
        ("https://youtube.org/v/x", None),
        ("https://youtu.be/1 then https://youtu.be/2", Some("2")),
        ("https://youtu.be/", None),
    ] {
        assert_eq!(youtube_id(url), found, "{url}");
    }
    assert_eq!(properties("https://youtu.be/k"), Ok(Some(("youtube", "k"))));
}

#[test]
fn only_youtube_and_its_cookieless_domain_are_youtube() {
    assert_eq!(youtube_id("https://youtuX.com/v/a"), None);
}
