// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the port prints on a host that does not serve a tag: each answer as
//! WordPress prints it, and an error for each read it takes that fails.

use hyscribe_sdk::test::Attachment;

use super::*;
use crate::older::visible;

/// A host with the options, posts and images the answers are made of.
fn host() -> Host<TwentyTwentyOne> {
    let host = fresh();
    set(&host, |state| {
        state.printed.insert("post_class".into(), CLASSES.to_vec());
        for (name, answer) in [
            ("get_the_ID", Value::Int(9)),
            ("the_title_attribute", text("Title")),
            ("get_permalink", text("http://s.test/p")),
            ("get_post_field", text("field")),
            ("wp_kses", text("kept")),
            ("admin_url", text("http://s.test/hs-admin/x")),
            ("get_avatar_url", text("http://s.test/a.png")),
            ("max_num_pages", Value::Int(1)),
            ("get_queried_object_id", Value::Int(4)),
            ("get_queried_object", Value::Json(QUERIED.into())),
            ("get_term", Value::Json(TERM.into())),
        ] {
            state.values.insert(name.into(), answer);
        }
        state.options.insert(POLICY.into(), text("3"));
        state
            .options
            .insert("sticky_posts".into(), Value::Json("[9]".into()));
        let mut picture = Attachment {
            metadata: "{\"width\":1}".into(),
            image: IMAGE.into(),
            ..Attachment::default()
        };
        let source = |width, height| ("u".into(), width, height, false);
        picture.sizes.insert("full".into(), source(250, 200));
        picture.sizes.insert("small".into(), source(249, 200));
        state.attachments.insert(9, picture);
        state.thumbnails.insert(9, 12);
        state.posts[0].id = 9;
        state.posts[0].parent = 2;
    });
    host
}

const CLASSES: &[u8] = b"class=\"post-9 format-gallery post-password-required entry\"";
const POLICY: &str = "wp_page_for_privacy_policy";
const QUERIED: &str = r#"{"term_id":5,"taxonomy":"category"}"#;
const TERM: &str = r#"{"description":"One\ntwo\n\nThree"}"#;
const IMAGE: &str = "<img loading=\"lazy\" sizes=\"auto, 100vw\" />";

fn printed(name: &str, args: &[Value]) -> String {
    String::from_utf8(older::printed(name, args).unwrap().unwrap()).unwrap()
}

#[test]
fn a_call_the_host_does_not_serve_takes_the_older_answer() {
    let refused = || SdkError::Failed("not served by this host yet".into());
    let asked = |error: SdkError| served(Err(error), || Some(Ok(1)));
    assert_eq!(asked(refused()), Ok(1));
    assert_eq!(
        asked(SdkError::Invalid("not served by this host".into())),
        Ok(1)
    );
    for error in [
        SdkError::Failed("broken".into()),
        SdkError::Denied("not served by this host".into()),
    ] {
        assert_eq!(asked(error.clone()), Err(why(error)));
    }
    assert_eq!(served(Ok(2), || Some(Ok(1))), Ok(2));
    assert_eq!(served::<u8>(Err(refused()), || None), Err(why(refused())));
    for (call, tag) in [
        ("template.print", "wp_kses"),
        ("template.conditional", "is_sticky"),
        ("template.get", "get_post_thumbnail_id"),
    ] {
        let host = host();
        set(&host, |state| {
            state.unserved.insert(call);
        });
        let made = match call {
            "template.print" => bytes(tag, &[]) == Ok(b"kept".to_vec()),
            "template.conditional" => is(tag, &[]) == Ok(true),
            _ => get(tag, &[]).is_err(),
        };
        assert!(made, "{tag}");
    }
    assert!(older::printed("nothing", &[]).is_none());
    assert!(older::value("nothing", &[]).is_none());
    assert!(older::conditional("nothing").is_none());
    // One without its arguments is the host's to answer.
    for name in ["the_content", "wp_link_pages", "get_the_title"] {
        assert!(older::printed(name, &[]).is_none(), "{name}");
    }
}

#[test]
fn the_conditional_tags_are_read_from_the_post() {
    let host = host();
    let is = |name: &str| older::conditional(name).unwrap();
    assert_eq!(is("is_sticky"), Ok(true));
    assert_eq!(is("post_password_required"), Ok(true));
    assert_eq!(
        (is("$is_IE"), is("wp_is_json_request")),
        (Ok(false), Ok(false))
    );
    set(&host, |state| {
        state
            .options
            .insert("sticky_posts".into(), Value::Json("[8]".into()));
        state
            .printed
            .insert("post_class".into(), b"class=\"post-9\"".to_vec());
    });
    assert_eq!(
        (is("is_sticky"), is("post_password_required")),
        (Ok(false), Ok(false))
    );
    set(&host, |state| state.options.clear());
    assert_eq!(is("is_sticky"), Ok(false));
    set(&host, |state| {
        state.fails.insert("options.get");
        state.printed.clear();
    });
    assert!(is("is_sticky").is_err() && is("post_password_required").is_err());
}

#[test]
fn the_values_are_read_from_the_post_and_the_request() {
    let host = host();
    let value = |name: &str, args: &[Value]| older::value(name, args).unwrap();
    assert_eq!(value("get_post_format", &[]), Ok(text("gallery")));
    assert_eq!(value("get_post_thumbnail_id", &[]), Ok(Value::Int(12)));
    assert_eq!(value("wp_get_post_parent_id", &[]), Ok(Value::Int(2)));
    assert_eq!(value("single_post_title", &[]), Ok(text("Title")));
    assert_eq!(
        value("wp_get_attachment_metadata", &[]),
        Ok(Value::Json("{\"width\":1}".into()))
    );
    let order = [text("order"), text("DESC")];
    for (uri, asked) in [
        ("/?s=a&order=asc", "ASC"),
        ("/?order=ASC&s=a", "ASC"),
        ("/?s=order=asc", "DESC"),
        ("/?order=desc", "DESC"),
        ("/", "DESC"),
    ] {
        set(&host, |state| {
            state.values.insert("REQUEST_URI".into(), text(uri));
        });
        assert_eq!(value("get_query_var", &order), Ok(text(asked)), "{uri}");
    }
    assert_eq!(value("get_query_var", &order[..1]), Ok(text("")));
    // A search on one page counts its posts.
    assert_eq!(value("found_posts", &[]), Ok(Value::Int(1)));
    assert!(template::have_posts());
    set(&host, |state| {
        state.values.insert("max_num_pages".into(), Value::Int(2));
    });
    assert_eq!(value("found_posts", &[]), Ok(Value::Null));
    for classes in ["class=\"format-standard\"", "class=\"x\""] {
        set(&host, |state| {
            state
                .printed
                .insert("post_class".into(), classes.as_bytes().to_vec());
            state.posts.clear();
            state.attachments.clear();
        });
        assert_eq!(value("get_post_format", &[]), Ok(Value::Bool(false)));
    }
    assert_eq!(value("wp_get_post_parent_id", &[]), Ok(Value::Int(0)));
    assert_eq!(
        value("wp_get_attachment_metadata", &[]),
        Ok(Value::Bool(false))
    );
    set(&host, |state| {
        state.fails.extend([
            "query.get-post",
            "attachments.metadata",
            "attachments.thumbnail-id",
        ]);
        state.values.remove("REQUEST_URI");
        state.values.remove("the_title_attribute");
        state.printed.remove("post_class");
    });
    for name in [
        "get_post_format",
        "get_query_var",
        "get_post_thumbnail_id",
        "wp_get_post_parent_id",
        "single_post_title",
        "wp_get_attachment_metadata",
    ] {
        assert!(value(name, &[]).is_err(), "{name}");
    }
    set(&host, |state| state.values.clear());
    assert!(value("found_posts", &[]).is_err() && value("get_post_thumbnail_id", &[]).is_err());
}

#[test]
fn the_reads_stand_in_for_the_tags_that_print_them() {
    let host = host();
    let html = [text("<b>x</b>"), Value::Json("{\"b\":[]}".into())];
    set(&host, |state| {
        let allowed = r#"wp_kses[Text("<b>x</b>"), Text("{\"b\":[]}")]"#;
        state.values.insert(allowed.into(), text("<b>x</b>"));
    });
    assert_eq!(printed("wp_kses", &html), "<b>x</b>");
    assert_eq!(printed("wp_kses", &[text("x"), text("post")]), "kept");
    assert_eq!(printed("wp_kses", &[text("x")]), "kept");
    assert_eq!(
        printed("admin_url", &[text("x")]),
        "http://s.test/hs-admin/x"
    );
    set(&host, |state| {
        let escaped = b"http://s.test/?a=1&#038;b=&#039;".to_vec();
        state.printed.insert("esc_url".into(), escaped);
    });
    assert_eq!(
        printed("esc_url_raw", &[text("x")]),
        "http://s.test/?a=1&b='"
    );
    set(&host, |state| {
        for (id, caption) in [(9, "Its own"), (7, "Another")] {
            let key = format!("get_post_field[Text(\"post_excerpt\"), Int({id})]");
            state.values.insert(key, text(caption));
        }
    });
    assert_eq!(printed("wp_get_attachment_caption", &[]), "Its own");
    assert_eq!(
        printed("wp_get_attachment_caption", &[Value::Int(7)]),
        "Another"
    );
    assert_eq!(printed("get_the_content", &[]), "field");
    assert_eq!(
        printed("get_the_permalink", &[Value::Int(2)]),
        "http://s.test/p"
    );
    assert_eq!(printed("get_the_title", &[Value::Int(2)]), "Title");
    assert_eq!(printed("single_post_title", &[]), "Title");
    assert_eq!(
        printed("the_author_meta", &[text("description")]),
        "[get_the_author_meta]"
    );
    set(&host, |state| {
        let links = b"[older and newer]".to_vec();
        state
            .printed
            .insert("the_comments_navigation".into(), links);
        state
            .values
            .insert("get_queried_object_id".into(), Value::Int(0));
    });
    assert_eq!(printed("the_comments_pagination", &[]), "[older and newer]");
    assert_eq!(printed("single_post_title", &[]), "");
}

#[test]
fn a_page_s_first_image_loads_at_once() {
    let host = host();
    let image = |size: &str| printed("wp_get_attachment_image", &[Value::Int(9), text(size)]);
    assert_eq!(
        image("full"),
        "<img fetchpriority=\"high\" sizes=\"100vw\" />"
    );
    assert_eq!(image("small"), "<img sizes=\"100vw\" />");
    assert_eq!(
        printed("wp_get_attachment_image", &[Value::Int(9)]),
        image("small")
    );
    for call in ["attachments.image", "attachments.image-src"] {
        set(&host, |state| {
            state.fails = [call].into();
        });
        let made = older::printed("wp_get_attachment_image", &[Value::Int(9), text("full")]);
        assert!(made.unwrap().is_err(), "{call}");
    }
}

#[test]
fn text_becomes_paragraphs_and_blocks_stay() {
    let autop = |given: &str| printed("wpautop", &[text(given)]);
    let _host = host();
    assert_eq!(
        autop(" a\r\nb\n\n\n\nc \n"),
        "<p>a<br />\nb</p>\n<p>c</p>\n"
    );
    assert_eq!(autop("a\rb"), "<p>a<br />\nb</p>\n");
    assert_eq!(autop(" \n"), "");
    assert_eq!(autop("<p>a</p>\r\n\n<p>b</p>"), "<p>a</p>\n<p>b</p>\n");
    assert_eq!(autop("<figure>a\n\nb</figure>"), "<figure>a\nb</figure>\n");
}

#[test]
fn the_policy_page_is_linked_when_it_is_shown() {
    let _host = host();
    let args = [text("<div>"), text("</div>")];
    let link =
        "<a class=\"privacy-policy-link\" href=\"[esc_url]\" rel=\"privacy-policy\">Title</a>";
    assert_eq!(
        printed("the_privacy_policy_link", &args),
        format!("<div>{link}</div>")
    );
    assert_eq!(printed("the_privacy_policy_link", &[]), link);
    let changes: [&dyn Fn(&mut State); 5] = [
        &|state| {
            state
                .values
                .insert("get_permalink".into(), Value::Bool(false));
        },
        &|state| {
            state
                .values
                .insert("the_title_attribute".into(), Value::Null);
        },
        &|state| {
            state.options.insert(POLICY.into(), text("0"));
        },
        &|state| {
            state.options.insert(POLICY.into(), text("x"));
        },
        &|state| {
            state.options.remove(POLICY);
        },
    ];
    for (n, change) in changes.iter().enumerate() {
        let host = self::host();
        set(&host, |state| change(state));
        assert_eq!(printed("the_privacy_policy_link", &args), "", "{n}");
    }
    let failures: [&dyn Fn(&mut State); 4] = [
        &|state| {
            state.fails.insert("options.get");
        },
        &|state| {
            state.values.remove("the_title_attribute");
        },
        &|state| {
            state.values.remove("get_permalink");
        },
        &unprint("esc_url"),
    ];
    for (n, failure) in failures.iter().enumerate() {
        let host = self::host();
        set(&host, |state| failure(state));
        let link = older::printed("the_privacy_policy_link", &args).unwrap();
        assert!(link.is_err(), "failure {n}");
    }
}

#[test]
fn the_page_links_and_the_more_link_are_the_theme_s() {
    let host = host();
    let args = [Value::Json("{}".into())];
    set(&host, |state| {
        let list = b"<p class=\"post-nav-links\">Pages: <span class=\"post-page-numbers current\" aria-current=\"page\">1</span> <a href=\"u\" class=\"post-page-numbers\">2</a></p>";
        state.printed.insert("wp_link_pages".into(), list.to_vec());
    });
    assert_eq!(
        printed("wp_link_pages", &args),
        "<nav class=\"page-links\" aria-label=\"Page\"> <span class=\"post-page-numbers current\" aria-current=\"page\">Page 1</span> <a href=\"u\" class=\"post-page-numbers\">Page 2</a></nav>"
    );
    let link = php_string(&content_more_link(Vec::new()).unwrap());
    let host_s = "<a href=\"u#more-9\" class=\"more-link\"><span>(more)</span></a>";
    let content = |given: &str| {
        set(&host, |state| {
            state
                .printed
                .insert("the_content".into(), given.as_bytes().to_vec());
        });
        printed("the_content", &[text("Continue")])
    };
    for (given, made) in [
        ("<p>a</p>".to_string(), "<p>a</p>".to_string()),
        (
            format!("<p>a  {host_s}</p>\n<p>b</p>"),
            format!("<p>a </p>\n{link}\n<p>b</p>"),
        ),
        (
            format!("<p>a</p>\n<p> {host_s}</p>\nx"),
            format!("<p>a</p>\n{link}\nx"),
        ),
        (format!("a {host_s} b"), format!("a{link} b")),
        (
            "x#more-9\" class=\"more-link\">y".into(),
            "x#more-9\" class=\"more-link\">y".into(),
        ),
    ] {
        assert_eq!(content(&given), made, "{given}");
    }
    let cut = "<a href=\"u#more-9\" class=\"more-link\">y";
    assert_eq!(content(cut), cut);
    set(&host, |state| {
        state.printed.insert("wp_link_pages".into(), Vec::new());
        state
            .printed
            .insert("the_content".into(), host_s.as_bytes().to_vec());
        state.printed.remove("esc_url");
    });
    assert_eq!(printed("wp_link_pages", &args), "");
    assert!(older::printed("the_content", &args).unwrap().is_err());
    set(&host, |state| {
        state.values.remove("get_the_ID");
    });
    assert!(older::printed("the_content", &args).unwrap().is_err());
    set(&host, |state| state.printed.clear());
    assert!(older::printed("the_content", &args).unwrap().is_err());
    assert!(older::printed("wp_link_pages", &args).unwrap().is_err());
}

#[test]
fn an_archive_is_described_by_its_term() {
    let host = host();
    let describe = || older::printed("get_the_archive_description", &[]).unwrap();
    set(&host, |state| {
        let own = b"<p>By the host</p>".to_vec();
        state.printed.insert("the_archive_description".into(), own);
    });
    assert_eq!(describe(), Ok(b"<p>By the host</p>".to_vec()));
    // A tag that fails for another reason fails the page.
    set(&host, |state| {
        state.printed.remove("the_archive_description");
    });
    assert!(describe().is_err());
    // The host prints no tag of its own there.
    set(&host, |state| {
        state.unserved.insert("template.print");
    });
    let term = b"<p>One<br />\ntwo</p>\n<p>Three</p>\n".to_vec();
    assert_eq!(describe(), Ok(term));
    set(&host, |state| {
        state.values.insert("get_term".into(), Value::Null);
    });
    assert_eq!(describe(), Ok(Vec::new()));
    set(&host, |state| {
        state.values.remove("get_term");
    });
    assert!(describe().is_err());
    set(&host, |state| {
        state
            .values
            .insert("get_queried_object".into(), Value::Null);
    });
    assert_eq!(describe(), Ok(Vec::new()));
    set(&host, |state| {
        state.values.remove("get_queried_object");
    });
    assert!(describe().is_err());
    set(&host, |state| {
        state.unserved.clear();
    });
    assert!(describe().is_err());
    let denied = SdkError::Denied("taxonomy brand is not in the manifest".into());
    assert_eq!(older::description(Err(denied)), Ok(Vec::new()));
}

#[test]
fn an_avatar_has_its_two_sizes() {
    let host = host();
    let args = [Value::Int(1), text("85")];
    let sized = |size: u32| format!("get_avatar_url[Int(1), Json(\"{{\\\"size\\\":{size}}}\")]");
    set(&host, |state| {
        state.printed.remove("esc_url");
        for (size, url) in [(85, "u1"), (170, "u2")] {
            state.values.insert(sized(size), text(url));
            state
                .printed
                .insert(key("esc_url", &[text(url)]), url.as_bytes().to_vec());
        }
    });
    assert_eq!(
        printed("get_avatar", &args),
        "<img alt='' src='u1' srcset='u2 2x' class='avatar avatar-85 photo' height='85' width='85' decoding='async'/>"
    );
    assert_eq!(printed("get_avatar", &args[..1]), "");
    set(&host, |state| {
        state.options.insert("show_avatars".into(), text("0"));
    });
    assert_eq!(printed("get_avatar", &args), "");
    set(&host, |state| {
        state.fails.insert("options.get");
    });
    assert!(older::printed("get_avatar", &args).unwrap().is_err());
    set(&host, |state| {
        state.fails.clear();
        state.options.clear();
    });
    set(&host, |state| {
        state.values.remove(&sized(170));
    });
    assert!(older::printed("get_avatar", &args).unwrap().is_err());
    // A size that is no number is WordPress's own, whose address fails here.
    let other = [Value::Int(1), text("x")];
    assert!(older::printed("get_avatar", &other).unwrap().is_err());
    set(&host, |state| {
        state
            .printed
            .insert(key("esc_url", &[text("u1")]), Vec::new());
    });
    assert_eq!(printed("get_avatar", &args), "");
    set(&host, |state| {
        state.values.clear();
    });
    assert!(older::printed("get_avatar", &args).unwrap().is_err());
}

#[test]
fn a_read_that_fails_fails_the_tag() {
    let host = host();
    set(&host, |state| {
        state.values.clear();
        state.printed.clear();
    });
    for name in [
        "wp_kses",
        "admin_url",
        "esc_url_raw",
        "wp_get_attachment_caption",
        "get_the_permalink",
        "get_the_title",
        "single_post_title",
        "get_the_content",
        "the_author_meta",
        "the_comments_pagination",
    ] {
        let made = older::printed(name, &[Value::Int(0)]).unwrap();
        assert!(made.is_err(), "{name}");
    }
}

#[test]
fn a_post_the_visitor_does_not_see_reads_as_empty() {
    let unseen = |what: &str| visible::<u8>(Err(SdkError::Failed(what.into())));
    assert_eq!(unseen("a visitor does not see the post"), Ok(0));
    let other = SdkError::Failed("broken".into());
    assert_eq!(unseen("broken"), Err(why(other)));
    let denied = SdkError::Denied("a visitor does not see the post".into());
    assert_eq!(visible::<u8>(Err(denied.clone())), Err(why(denied)));
    assert_eq!(visible(Ok(3)), Ok(3));
}
