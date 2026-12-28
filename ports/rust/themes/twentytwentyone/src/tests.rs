// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against the SDK's test host: what each callback does and what
//! each template prints in the cases the PHP pages of tests/pages.rs do
//! not reach, and that every failing host call fails the template or
//! callback that made it.

use hyscribe_sdk::customize::CustomizeKind;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::{Host, State};

use super::*;
use crate::tags::Made;

mod filters;
mod roots;
mod unserved;

/// The tags the port prints, each answering its own name in brackets.
const PRINTED: [&str; 54] = [
    "admin_url",
    "bloginfo",
    "body_class",
    "comment_form",
    "dynamic_sidebar",
    "edit_post_link",
    "esc_url",
    "esc_url_raw",
    "get_author_posts_url",
    "get_avatar",
    "get_bloginfo",
    "get_edit_post_link",
    "get_permalink",
    "get_search_query",
    "get_template_directory_uri",
    "get_the_archive_description",
    "get_the_author",
    "get_the_author_meta",
    "get_the_category_list",
    "get_the_content",
    "get_the_date",
    "get_the_permalink",
    "get_the_tag_list",
    "get_the_title",
    "home_url",
    "language_attributes",
    "post_class",
    "single_post_title",
    "the_archive_title",
    "the_author_meta",
    "the_comments_pagination",
    "the_content",
    "the_custom_logo",
    "the_excerpt",
    "the_permalink",
    "the_post_navigation",
    "the_posts_pagination",
    "the_post_thumbnail",
    "the_privacy_policy_link",
    "the_title",
    "wpautop",
    "wp_body_open",
    "wp_footer",
    "wp_get_attachment_caption",
    "wp_get_attachment_image",
    "wp_get_list_item_separator",
    "wp_head",
    "wp_kses",
    "wp_kses_post",
    "wp_link_pages",
    "wp_list_comments",
    "wp_nav_menu",
    "wp_print_inline_script_tag",
    "wp_unique_id",
];

/// The tags the port reads a value of.
const VALUES: [&str; 13] = [
    "comments_template",
    "found_posts",
    "get_comments_number",
    "get_post_format",
    "get_post_thumbnail_id",
    "get_post_type",
    "get_query_var",
    "get_search_form",
    "get_the_author_meta",
    "get_the_ID",
    "single_post_title",
    "wp_get_attachment_metadata",
    "wp_get_post_parent_id",
];

/// The conditional tags the port asks.
const CONDITIONALS: [&str; 23] = [
    "$is_IE",
    "comments_open",
    "has_category",
    "has_custom_logo",
    "has_nav_menu",
    "has_post_thumbnail",
    "has_tag",
    "have_comments",
    "is_active_sidebar",
    "is_admin",
    "is_attachment",
    "is_front_page",
    "is_home",
    "is_paged",
    "is_rtl",
    "is_search",
    "is_single",
    "is_singular",
    "is_sticky",
    "pings_open",
    "post_password_required",
    "post_type_supports",
    "wp_is_json_request",
];

fn text(s: &str) -> Value {
    Value::Text(s.into())
}

/// The key the test host holds a tag's answer under for `args`.
fn key(name: &str, args: &[Value]) -> String {
    format!("{name}{args:?}")
}

/// A host with the theme registered, a post in the loop and every tag
/// answering `[name]`.
fn fresh() -> Host<TwentyTwentyOne> {
    let host = Host::<TwentyTwentyOne>::new();
    host.init().unwrap();
    host.state(|state| {
        // Block styles, which a later host serves.
        state.unserved.clear();
        for name in PRINTED {
            state
                .printed
                .insert(name.into(), format!("[{name}]").into_bytes());
        }
        for name in VALUES {
            state.values.insert(name.into(), text(&format!("[{name}]")));
        }
        state
            .values
            .insert("comments_template".into(), text("comments.php"));
        state.posts = vec![Post::default()];
    });
    host
}

fn set(host: &Host<TwentyTwentyOne>, change: impl FnOnce(&mut State)) {
    host.state(change);
}

fn on(host: &Host<TwentyTwentyOne>, conditionals: &[&str]) {
    set(host, |state| {
        state
            .conditionals
            .extend(conditionals.iter().map(|c| String::from(*c)));
    });
}

/// What `file` prints, the loop from its first post.
fn page(host: &Host<TwentyTwentyOne>, file: &str) -> String {
    host.state(|state| state.looped = 0);
    String::from_utf8(host.render(file).unwrap()).unwrap()
}

fn invoke(callback: Cb, args: Vec<Value>) -> Answer {
    TwentyTwentyOne::invoke(callback.into(), args)
}

#[test]
fn init_registers_its_hooks_and_files() {
    let host = Host::<TwentyTwentyOne>::new();
    host.init().unwrap();
    let hooks = host.state(|state| state.hooks());
    assert_eq!(hooks.len(), 34);
    assert_eq!(
        (hooks[0].hook.as_str(), hooks[2].priority),
        ("after_setup_theme", 0)
    );
    assert_eq!(host.state(|state| state.templates.len()), 33);
    let host = Host::<TwentyTwentyOne>::new();
    host.state(|state| state.fails.insert("theme-setup.templates"));
    assert!(host.init().is_err());
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
    assert!(TwentyTwentyOne::invoke(999, Vec::new()).is_err());
}

#[test]
fn setup_adds_the_theme_s_features() {
    let host = fresh();
    host.action("after_setup_theme", &[]);
    host.state(|state| {
        let features: Vec<&str> = state.supports.iter().map(|(f, _)| f.as_str()).collect();
        assert_eq!(
            features,
            [
                "automatic-feed-links",
                "title-tag",
                "post-formats",
                "post-thumbnails",
                "html5",
                "custom-logo",
                "customize-selective-refresh-widgets",
                "wp-block-styles",
                "align-wide",
                "editor-styles",
                "editor-font-sizes",
                "custom-background",
                "editor-color-palette",
                "editor-gradient-presets",
                "responsive-embeds",
                "custom-line-height",
                "link-color",
                "custom-spacing",
                "custom-units",
            ]
        );
        let json = |at: usize| match &state.supports[at].1[..] {
            [Value::Json(json)] => json.clone(),
            other => panic!("{other:?}"),
        };
        assert!(json(5).contains("\"unlink-homepage-logo\":true"));
        assert!(json(10).starts_with(
            r#"[{"name":"Extra small","shortName":"XS","size":16,"slug":"extra-small"},"#
        ));
        assert!(json(12).ends_with(r##"{"name":"White","slug":"white","color":"#FFFFFF"}]"##));
        assert!(
            json(13)
                .contains(r##""gradient":"linear-gradient(160deg, #D1D1E4 0%, #EEEADD 100%)""##)
        );
        assert_eq!(state.thumbnail, Some((1568, 9999, Value::Bool(false))));
        let menus = [
            ("primary".into(), "Primary menu".into()),
            ("footer".into(), "Secondary menu".into()),
        ];
        assert_eq!(state.nav_menus, menus);
        assert_eq!(state.editor_styles, ["./assets/css/style-editor.css"]);
        assert_eq!(state.content_width, Some(750));
    });
    // A dark background adds the dark editor style; a width not an integer
    // is none.
    let host = fresh();
    host.add("twenty_twenty_one_content_width", 10, |_| text("wide"));
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("000000"));
    });
    host.action("after_setup_theme", &[]);
    host.state(|state| {
        assert_eq!(state.supports[10].0, "dark-editor-style");
        assert_eq!(state.content_width, Some(0));
    });
    // A luminance of 127 is not dark.
    let host = fresh();
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("7f7f7f"));
    });
    host.action("after_setup_theme", &[]);
    host.state(|state| assert_eq!(state.supports[10].0, "editor-font-sizes"));
    // A failed call says why.
    host.state(|state| state.fails.insert("theme-setup.add-support"));
    let failed = invoke(Cb::Setup, Vec::new()).unwrap_err();
    assert!(failed.contains("theme-setup.add-support"), "{failed}");
}

#[test]
fn setup_fails_with_its_calls() {
    for call in [
        "theme-setup.add-support",
        "theme-setup.get-mod",
        "theme-setup.set-content-width",
        "theme-setup.register-sidebar",
        "theme-setup.add-editor-style",
        "theme-setup.set-post-thumbnail-size",
        "theme-setup.register-block-style",
    ] {
        let _host = fresh();
        _host.state(|state| state.fails.insert(call));
        let failed = [
            invoke(Cb::Setup, Vec::new()),
            invoke(Cb::ContentWidth, Vec::new()),
            invoke(Cb::WidgetsInit, Vec::new()),
            invoke(Cb::BlockStyles, Vec::new()),
        ];
        assert_eq!(
            failed.iter().filter(|done| done.is_err()).count(),
            1,
            "{call}"
        );
    }
}

#[test]
fn the_widget_area_and_block_styles_are_php_s() {
    let host = fresh();
    host.action("widgets_init", &[]);
    host.action("init", &[]);
    host.state(|state| {
        assert_eq!(
            state.sidebars,
            [r#"{"name":"Footer","id":"sidebar-1","description":"Add widgets here to appear in your footer.","before_widget":"<section id=\"%1$s\" class=\"widget %2$s\">","after_widget":"</section>","before_title":"<h2 class=\"widget-title\">","after_title":"</h2>"}"#]
        );
        assert_eq!(state.block_styles.len(), 10);
        assert_eq!(
            state.block_styles[9],
            (
                "core/social-links".into(),
                r#"{"name":"twentytwentyone-social-icons-color","label":"Dark gray"}"#.into()
            )
        );
    });
}

#[test]
fn the_scripts_and_styles_are_enqueued_as_php_enqueues_them() {
    let host = fresh();
    host.action("wp_enqueue_scripts", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
        assert_eq!(
            handles,
            [
                "twenty-twenty-one-style",
                "twenty-twenty-one-print-style",
                "twenty-twenty-one-responsive-embeds-script"
            ]
        );
        assert_eq!(state.assets[1].placement, "print");
        assert_eq!(
            (
                state.assets[2].src.as_str(),
                state.assets[2].placement.as_str()
            ),
            ("", "true")
        );
        assert_eq!(state.assets[4].version.as_deref(), Some("2.9"));
        assert!(
            state.inline.is_empty(),
            "the default background and English"
        );
    });
    let host = fresh();
    on(&host, &["is_singular", "comments_open", "has_nav_menu"]);
    set(&host, |state| {
        state.options.insert("thread_comments".into(), text("1"));
        state
            .printed
            .insert(key("get_bloginfo", &[text("language")]), b"ja".to_vec());
        state.mods.insert("background_color".into(), text("000000"));
    });
    host.action("wp_enqueue_scripts", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
        assert_eq!(handles[2], "comment-reply");
        assert_eq!(handles[3], "twenty-twenty-one-primary-navigation-script");
        assert_eq!(state.assets[4].placement, "false");
        let inline: Vec<&str> = state
            .inline
            .iter()
            .map(|(_, _, css, _)| css.as_str())
            .collect();
        assert!(inline[0].starts_with("body,input,textarea,"), "{inline:?}");
        assert!(inline[0].ends_with(" { font-family: sans-serif; }"));
        assert!(inline[1].starts_with(":root{--global--color-background: #000000;"));
    });
    // Comments open but not threaded, or threaded but closed, enqueue no
    // reply script.
    let host = fresh();
    on(&host, &["is_singular", "comments_open"]);
    host.action("wp_enqueue_scripts", &[]);
    assert_eq!(host.state(|state| state.enqueued.len()), 3);
    let host = fresh();
    on(&host, &["is_singular"]);
    set(&host, |state| {
        state.options.insert("thread_comments".into(), text("1"));
    });
    host.action("wp_enqueue_scripts", &[]);
    assert_eq!(host.state(|state| state.enqueued.len()), 3);
}

#[test]
fn the_enqueues_fail_with_their_calls() {
    for call in [
        "assets.register",
        "assets.add-inline",
        "options.get",
        "theme-setup.get-mod",
    ] {
        let host = fresh();
        on(&host, &["is_singular", "comments_open", "is_admin"]);
        set(&host, |state| {
            state.fails.insert(call);
            state
                .printed
                .insert(key("get_bloginfo", &[text("language")]), b"ja".to_vec());
            state.mods.insert("background_color".into(), text("000000"));
        });
        let failed = [
            invoke(Cb::Scripts, Vec::new()),
            invoke(Cb::NonLatin, Vec::new()),
            invoke(Cb::ColorVariables, Vec::new()),
            invoke(Cb::EditorColors, Vec::new()),
            invoke(Cb::EditorScript, Vec::new()),
        ];
        assert!(failed.iter().any(Result::is_err), "{call}");
    }
}

#[test]
fn the_editor_gets_its_colours_and_script() {
    let host = fresh();
    host.action("enqueue_block_assets", &[]);
    host.action("enqueue_block_editor_assets", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
        assert_eq!(
            handles,
            ["twentytwentyone-editor"],
            "only the admin gets the colours"
        );
        assert_eq!(state.assets[0].deps, ["wp-blocks", "wp-dom"]);
    });
    let host = fresh();
    on(&host, &["is_admin"]);
    host.action("enqueue_block_assets", &[]);
    assert!(host.state(|state| state.inline.is_empty()));
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("ffffff"));
    });
    host.action("enqueue_block_assets", &[]);
    host.state(|state| {
        assert_eq!(
            state.enqueued[1].1,
            "twenty-twenty-one-custom-color-overrides"
        );
        assert!(
            state.inline[0]
                .2
                .starts_with(":root .editor-styles-wrapper{--global--color-background: #ffffff;")
        );
    });
}

fn classes(host: &Host<TwentyTwentyOne>, given: &str) -> Value {
    host.filter("body_class", Value::Json(given.into()), &[])
}

#[test]
fn the_body_and_post_get_the_theme_s_classes() {
    let host = fresh();
    assert_eq!(
        classes(&host, "[\"home\"]"),
        Value::Json(r#"["home","is-light-theme","no-js","hfeed","no-widgets"]"#.into())
    );
    on(&host, &["is_singular", "has_nav_menu", "is_active_sidebar"]);
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("fff"));
    });
    assert_eq!(
        classes(&host, "[]"),
        Value::Json(
            r#"["is-light-theme","has-background-white","no-js","singular","has-main-navigation"]"#
                .into()
        )
    );
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("000"));
    });
    assert_eq!(
        invoke(Cb::ColorClasses, vec![Value::Json("[]".into())]),
        Ok(Value::Json("[\"is-dark-theme\"]".into()))
    );
    assert_eq!(invoke(Cb::PostClasses, vec![text("x")]), Ok(text("x")));
    assert_eq!(invoke(Cb::PostClasses, Vec::new()), Ok(Value::Null));
    assert_eq!(
        invoke(Cb::PostClasses, vec![Value::Json("{".into())]),
        Ok(Value::Json("{".into()))
    );
    for refused in ["is_singular", "has_nav_menu", "is_active_sidebar"] {
        let _host = fresh();
        _host.state(|state| state.refused.insert(refused.into()));
        assert!(invoke(Cb::BodyClasses, Vec::new()).is_err(), "{refused}");
    }
    let _host = fresh();
    _host.state(|state| state.fails.insert("theme-setup.get-mod"));
    assert!(invoke(Cb::ColorClasses, Vec::new()).is_err());
}

#[test]
fn the_head_gets_the_pingback_link_on_singular_pages() {
    let host = fresh();
    assert_eq!(host.action("wp_head", &[]), "");
    on(&host, &["is_singular"]);
    assert_eq!(host.action("wp_head", &[]), "");
    on(&host, &["pings_open"]);
    assert_eq!(
        host.action("wp_head", &[]),
        "<link rel=\"pingback\" href=\"[esc_url]\">"
    );
    for refused in ["is_singular", "pings_open"] {
        set(&host, |state| state.refused = [refused.into()].into());
        assert!(invoke(Cb::Pingback, Vec::new()).is_err());
    }
    set(&host, |state| {
        state.refused.clear();
        state.printed.remove("esc_url");
    });
    assert!(invoke(Cb::Pingback, Vec::new()).is_err());
    set(&host, |state| {
        state.printed.remove("get_bloginfo");
        state.printed.remove("wp_print_inline_script_tag");
    });
    assert!(invoke(Cb::Pingback, Vec::new()).is_err());
    assert!(invoke(Cb::SupportsJs, Vec::new()).is_err());
}

#[test]
fn the_more_links_continue_reading() {
    let host = fresh();
    let more = "&hellip; <a class=\"more-link\" href=\"[esc_url]\">Continue reading <span class=\"screen-reader-text\">[get_the_title]</span></a>";
    assert_eq!(
        host.filter("excerpt_more", text(" [&hellip;]"), &[]),
        text(more)
    );
    let link = "<div class=\"more-link-container\"><a class=\"more-link\" href=\"[esc_url]#more-[get_the_ID]\">Continue reading <span class=\"screen-reader-text\">[get_the_title]</span></a></div>";
    assert_eq!(
        host.filter("the_content_more_link", text("x"), &[]),
        text(link)
    );
    set(&host, |state| {
        state.printed.insert("get_the_title".into(), Vec::new());
    });
    // An empty title takes the theme's own filter's.
    let more = "&hellip; <a class=\"more-link\" href=\"[esc_url]\">Continue reading <span class=\"screen-reader-text\">Untitled</span></a>";
    assert_eq!(invoke(Cb::ExcerptMore, Vec::new()), Ok(text(more)));
    on(&host, &["is_admin"]);
    assert_eq!(invoke(Cb::ExcerptMore, Vec::new()), Ok(Value::Null));
    assert_eq!(invoke(Cb::ContentMoreLink, Vec::new()), Ok(Value::Null));
    for (missing, map) in [
        ("is_admin", 0),
        ("get_the_title", 1),
        ("esc_url", 1),
        ("get_permalink", 1),
        ("get_the_ID", 2),
    ] {
        let host = fresh();
        set(&host, |state| match map {
            0 => {
                state.refused.insert(missing.into());
            }
            1 => {
                state.printed.remove(missing);
            }
            _ => {
                state.values.remove(missing);
            }
        });
        assert!(
            invoke(Cb::ContentMoreLink, Vec::new()).is_err(),
            "{missing}"
        );
        if map < 2 {
            assert!(invoke(Cb::ExcerptMore, Vec::new()).is_err(), "{missing}");
        }
    }
}

#[test]
fn an_empty_title_shows_untitled_on_the_front_end() {
    let host = fresh();
    assert_eq!(host.filter("the_title", text(""), &[]), text("Untitled"));
    assert_eq!(host.filter("the_title", text("Hi"), &[]), text("Hi"));
    assert_eq!(host.filter("the_title", Value::Null, &[]), Value::Null);
    on(&host, &["is_admin"]);
    assert_eq!(host.filter("the_title", text(""), &[]), text(""));
    set(&host, |state| {
        state.refused.insert("is_admin".into());
    });
    assert!(invoke(Cb::PostTitle, vec![text("")]).is_err());
}

#[test]
fn a_title_the_host_did_not_filter_shows_untitled() {
    let host = fresh();
    let asked = || {
        let shown = [
            get_the_title(),
            the_title("<h1>", "</h1>"),
            continue_reading_text().map(String::into_bytes),
        ];
        shown.map(|title| title.map(|title| String::from_utf8(title).unwrap()))
    };
    let reading =
        |title: &str| format!("Continue reading <span class=\"screen-reader-text\">{title}</span>");
    let titles = |[one, two, three]: [&str; 3]| [one, two, three].map(|t| Ok(t.to_string()));
    let shown = reading("[get_the_title]");
    assert_eq!(asked(), titles(["[get_the_title]", "[the_title]", &shown]));
    set(&host, |state| {
        state.printed.insert("get_the_title".into(), Vec::new());
        state.printed.insert("the_title".into(), Vec::new());
    });
    let shown = reading("Untitled");
    assert_eq!(asked(), titles(["Untitled", "<h1>Untitled</h1>", &shown]));
    on(&host, &["is_admin"]);
    assert_eq!(asked(), titles(["", "", "Continue reading "]));
    set(&host, |state| {
        state.refused.insert("is_admin".into());
    });
    assert!(asked().iter().all(Result::is_err));
    set(&host, |state| {
        state.printed.remove("the_title");
    });
    assert!(the_title("", "").is_err());
}

#[test]
fn the_calendar_gets_the_theme_s_arrows() {
    let host = fresh();
    let calendar = text("<a>&laquo; Oct</a><a>Dec &raquo;</a>");
    let left = icons::ui("arrow_left", 24);
    let right = icons::ui("arrow_right", 24);
    let expected = format!("<a>{left}Oct</a><a>Dec{right}</a>");
    assert_eq!(
        host.filter("get_calendar", calendar.clone(), &[]),
        text(&expected)
    );
    on(&host, &["is_rtl"]);
    let expected = format!("<a>{right}Oct</a><a>Dec{left}</a>");
    assert_eq!(host.filter("get_calendar", calendar, &[]), text(&expected));
    set(&host, |state| {
        state.refused.insert("is_rtl".into());
    });
    assert!(invoke(Cb::CalendarArrows, Vec::new()).is_err());
    assert_eq!(
        host.filter("rss_widget_feed_link", text("<a>"), &[]),
        text("")
    );
}

#[test]
fn the_icons_are_the_theme_s() {
    assert_eq!(icons::ui("none", 24), "");
    assert!(icons::ui("plus", 18).starts_with("<svg class=\"svg-icon\" width=\"18\" height=\"18\" aria-hidden=\"true\" role=\"img\" focusable=\"false\" viewBox=\"0 0 24 24\""));
    assert_eq!(fonts::non_latin_css("en-US"), "");
    assert!(
        fonts::non_latin_css("el")
            .ends_with(" { font-family: 'Helvetica Neue', Helvetica, Arial, sans-serif; }")
    );
    assert_eq!(php_string(&Value::Float(1.5)), "1.5");
    assert_eq!(php_string(&Value::Int(-2)), "-2");
    assert!(!truthy(&Value::Float(0.0)) && truthy(&Value::Json("[1]".into())));
    assert!(!truthy(&Value::Json("[]".into())) && !truthy(&Value::Int(0)));
    assert!(!truthy(&text("0")) && !truthy(&text("")) && !truthy(&Value::Null));
    assert!(truthy(&text("00")) && truthy(&Value::Int(-1)) && truthy(&Value::Float(0.5)));
}

fn customized(host: &Host<TwentyTwentyOne>) -> Vec<(CustomizeKind, String, String)> {
    host.state(|state| {
        let added = state.customized.iter();
        added
            .map(|c| (c.kind, c.id.clone(), c.args.clone()))
            .collect()
    })
}

#[test]
fn the_customizer_gets_the_theme_s_settings() {
    let host = fresh();
    host.action("customize_register", &[]);
    let added = customized(&host);
    assert_eq!(added.len(), 11);
    assert_eq!(
        added[2],
        (
            CustomizeKind::Setting,
            "display_title_and_tagline".into(),
            r#"{"capability":"edit_theme_options","default":true}"#.into()
        )
    );
    assert_eq!(
        added[6].2,
        r#"{"type":"radio","section":"excerpt_settings","label":"On Archive Pages, posts show:","choices":{"excerpt":"Summary","full":"Full text"}}"#
    );
    assert_eq!(
        added[9].2,
        r#"{"type":"checkbox","section":"colors","label":"Dark Mode support","priority":110,"description":"<p>Dark Mode is a device setting. If a visitor to your site requests it, your site will be shown with a dark background and light text. <a href=\"[esc_url]\">Learn more about Dark Mode.</a></p><p>Dark Mode can also be turned on and off with a button that you can find in the bottom corner of the page.</p>"}"#
    );
    assert_eq!(
        added[10].2,
        r##"{"selector":"#dark-mode-toggler","container_inclusive":true}"##
    );
    let callbacks = host.state(|state| state.customized[0].callbacks.clone());
    assert_eq!(
        callbacks,
        [("render_callback".into(), u32::from(Cb::PartialBlogname))]
    );
    let host = fresh();
    host.state(|state| state.fails.insert("customize.add"));
    assert!(invoke(Cb::Customize, Vec::new()).is_err());
    assert!(invoke(Cb::DarkModeControls, Vec::new()).is_err());
    set(&host, |state| {
        state.fails.clear();
        state.printed.remove("esc_url");
    });
    assert!(invoke(Cb::DarkModeControls, Vec::new()).is_err());
}

#[test]
fn the_settings_sanitize_as_php_does() {
    let _host = fresh();
    assert_eq!(
        invoke(Cb::SanitizeCheckbox, vec![Value::Bool(true)]),
        Ok(Value::Bool(true))
    );
    assert_eq!(
        invoke(Cb::SanitizeCheckbox, vec![text("1")]),
        Ok(Value::Bool(false))
    );
    assert_eq!(
        invoke(Cb::SanitizeExcerpt, vec![text("full")]),
        Ok(text("full"))
    );
    assert_eq!(
        invoke(Cb::SanitizeExcerpt, vec![text("excerpt")]),
        Ok(text("excerpt"))
    );
    assert_eq!(
        invoke(Cb::SanitizeExcerpt, vec![text("x")]),
        Ok(text("excerpt"))
    );
    assert_eq!(
        invoke(Cb::SanitizeBool, vec![text("0")]),
        Ok(Value::Bool(false))
    );
    assert_eq!(
        invoke(Cb::SanitizeBool, vec![text("on")]),
        Ok(Value::Bool(true))
    );
    assert_eq!(invoke(Cb::EmptyString, vec![text("x")]), Ok(text("")));
    assert_eq!(
        invoke(Cb::PartialBlogname, Vec::new()),
        Ok(text("[bloginfo]"))
    );
    assert_eq!(
        invoke(Cb::PartialBlogdescription, Vec::new()),
        Ok(text("[bloginfo]"))
    );
    assert_eq!(
        invoke(Cb::DarkModeActive, Vec::new()),
        Ok(Value::Bool(true))
    );
    _host.state(|state| {
        state.mods.insert("background_color".into(), text("7f7f7f"));
    });
    assert_eq!(
        invoke(Cb::DarkModeActive, Vec::new()),
        Ok(Value::Bool(false))
    );
    _host.state(|state| {
        state.printed.remove("bloginfo");
    });
    assert!(invoke(Cb::PartialBlogname, Vec::new()).is_err());
    assert!(invoke(Cb::PartialBlogdescription, Vec::new()).is_err());
}

#[test]
fn the_customizer_gets_its_scripts() {
    let host = fresh();
    host.action("customize_preview_init", &[]);
    host.action("customize_controls_enqueue_scripts", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
        assert_eq!(
            handles,
            [
                "twentytwentyone-customize-helpers",
                "twentytwentyone-customize-preview",
                "twentytwentyone-customize-helpers"
            ]
        );
        assert_eq!(state.assets[1].deps.len(), 4);
    });
    host.state(|state| state.fails.insert("assets.register"));
    assert!(invoke(Cb::PreviewScripts, Vec::new()).is_err());
    assert!(invoke(Cb::ControlsHelpers, Vec::new()).is_err());
}

/// A host whose site respects the visitor's colour preference.
fn dark() -> Host<TwentyTwentyOne> {
    let host = fresh();
    set(&host, |state| {
        state
            .mods
            .insert("respect_user_color_preference".into(), Value::Bool(true));
    });
    host
}

#[test]
fn the_dark_mode_switch_renders_where_the_preference_is_respected() {
    let host = fresh();
    for hook in [
        "wp_enqueue_scripts",
        "customize_controls_enqueue_scripts",
        "wp_footer",
    ] {
        host.action(hook, &[]);
    }
    host.state(|state| {
        assert!(!state.enqueued.iter().any(|(_, h)| h == "tt1-dark-mode"));
        assert!(
            !state
                .enqueued
                .iter()
                .any(|(_, h)| h == "twentytwentyone-customize-controls")
        );
    });
    assert_eq!(
        host.filter("twentytwentyone_html_classes", text(""), &[]),
        text("")
    );
    let host = dark();
    host.action("wp_enqueue_scripts", &[]);
    host.action("customize_controls_enqueue_scripts", &[]);
    host.state(|state| {
        let dark = state
            .assets
            .iter()
            .find(|a| a.handle == "tt1-dark-mode")
            .unwrap();
        assert_eq!(
            (dark.src.as_str(), &dark.deps[..]),
            (
                "assets/css/style-dark-mode.css",
                &["twenty-twenty-one-style".to_string()][..]
            )
        );
        assert!(
            state
                .enqueued
                .iter()
                .any(|(_, h)| h == "twentytwentyone-customize-controls")
        );
    });
    assert_eq!(
        host.filter("twentytwentyone_html_classes", text(""), &[]),
        text("respect-color-scheme-preference")
    );
    assert_eq!(
        host.filter("twentytwentyone_html_classes", text("x"), &[]),
        text(" respect-color-scheme-preference")
    );
    let footer = host.action("wp_footer", &[]);
    assert!(footer.starts_with("[wp_print_inline_script_tag]<button id=\"dark-mode-toggler\" class=\"fixed-bottom\" aria-pressed=\"false\" onClick=\"toggleDarkMode()\">Dark Mode: <span aria-hidden=\"true\"></span></button>\t\t<style>"), "{footer}");
    assert!(footer.contains("margin-left: 5px;") && !footer.contains("z-index"));
    // In the editor and right to left.
    on(&host, &["is_rtl", "is_admin"]);
    host.action("wp_enqueue_scripts", &[]);
    let html = invoke(Cb::PartialSwitch, Vec::new()).unwrap();
    let html = php_string(&html);
    assert!(html.contains("margin-right: 5px;") && html.contains("z-index: 20;"));
    assert!(host.state(|state| {
        state
            .assets
            .iter()
            .any(|a| a.src == "assets/css/style-dark-mode-rtl.css")
    }));
    // A dark background, or Internet Explorer, hides it.
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("000"));
    });
    let html = php_string(&invoke(Cb::PartialSwitch, Vec::new()).unwrap());
    assert!(html.contains("onClick=\"toggleDarkMode()\" style=\"display:none;\">"));
    let host = dark();
    on(&host, &["$is_IE", "wp_is_json_request"]);
    assert_eq!(
        host.action("wp_footer", &[]),
        "[wp_print_inline_script_tag]"
    );
    assert!(php_string(&invoke(Cb::PartialSwitch, Vec::new()).unwrap()).contains("z-index"));
}

#[test]
fn the_switch_s_script_is_the_theme_s() {
    let host = dark();
    set(&host, |state| {
        state.printed.insert(
            "get_template_directory_uri".into(),
            b"http://x.test/t/".to_vec(),
        );
        state.printed.insert(
            key(
                "esc_url_raw",
                &[text("http://x.test/t/assets/js/dark-mode-toggler.js")],
            ),
            b"raw".to_vec(),
        );
        let js = format!("{}\n//# sourceURL=raw", dark_mode::toggler::TOGGLER);
        state.printed.insert(
            key("wp_print_inline_script_tag", &[text(&js)]),
            b"<script>".to_vec(),
        );
    });
    assert!(
        host.action("wp_footer", &[])
            .ends_with("</style>\n\n\t\t<script>")
    );
}

#[test]
fn the_editor_gets_the_dark_mode_scripts_and_colours() {
    let host = dark();
    host.action("enqueue_block_assets", &[]);
    assert!(
        host.state(|state| state.enqueued.is_empty()),
        "only in the admin"
    );
    on(&host, &["is_admin"]);
    host.action("enqueue_block_assets", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
        assert_eq!(
            &handles[1..],
            [
                "twentytwentyone-dark-mode-support-toggle",
                "twentytwentyone-editor-dark-mode-support"
            ]
        );
        assert_eq!(state.inline.len(), 1);
        assert!(
            state.inline[0]
                .2
                .starts_with(".is-dark-theme.is-dark-theme .editor-styles-wrapper {")
        );
    });
    // A luminance of 127 renders the switch but adds no colours.
    let host = dark();
    on(&host, &["is_admin"]);
    set(&host, |state| {
        state.mods.insert("background_color".into(), text("7f7f7f"));
    });
    host.action("enqueue_block_assets", &[]);
    host.state(|state| {
        assert_eq!((state.enqueued.len(), state.inline.len()), (3, 1));
        assert!(
            state.inline[0]
                .2
                .starts_with(":root .editor-styles-wrapper{")
        );
    });
    // Not rendering, it enqueues nothing.
    let host = fresh();
    on(&host, &["is_admin"]);
    assert_eq!(invoke(Cb::DarkModeEditor, Vec::new()), Ok(Value::Null));
}

#[test]
fn the_dark_mode_fails_with_its_calls() {
    let callbacks = [
        Cb::DarkModeEditor,
        Cb::DarkModeStyle,
        Cb::DarkModeControlsScript,
        Cb::PartialSwitch,
        Cb::HtmlClasses,
        Cb::Switch,
        Cb::DarkModeActive,
    ];
    let failures: [&dyn Fn(&mut State); 9] = [
        &|state| {
            state.fails.insert("theme-setup.get-mod");
        },
        &|state| {
            state.refused.insert("$is_IE".into());
        },
        &|state| {
            state.refused.insert("is_admin".into());
        },
        &|state| {
            state.refused.insert("is_rtl".into());
        },
        &|state| {
            state.refused.insert("wp_is_json_request".into());
        },
        &|state| {
            state.fails.insert("assets.register");
        },
        &|state| {
            state.printed.remove("get_template_directory_uri");
        },
        &|state| {
            state.printed.remove("esc_url_raw");
        },
        &|state| {
            state.printed.remove("wp_print_inline_script_tag");
        },
    ];
    for (n, failure) in failures.iter().enumerate() {
        let host = dark();
        set(&host, |state| failure(state));
        let failed = callbacks.map(|callback| invoke(callback, Vec::new()).is_err());
        assert!(failed.iter().any(|f| *f), "failure {n}");
    }
}

#[test]
fn the_templates_print_the_theme_s_markup() {
    let host = fresh();
    let index = page(&host, "index.php");
    assert!(index.starts_with("<!doctype html>\n<html [language_attributes] >\n<head>"));
    assert!(index.contains("<header id=\"masthead\" class=\"site-header has-title-and-tagline\">"));
    assert!(index.contains(
        "<p class=\"site-title\"><a href=\"[esc_url]\" rel=\"home\">[get_bloginfo]</a></p>"
    ));
    assert!(index.contains("<a href=\"[esc_url]\">[bloginfo]</a>\n"));
    assert!(index.ends_with("<!-- #page -->\n\n[wp_footer]\n</body>\n</html>\n"));
    assert!(index.contains("<article id=\"post-[get_the_ID]\" [post_class]>"));
    // The first post asks the content part named by the theme mod.
    on(
        &host,
        &[
            "is_home",
            "has_custom_logo",
            "has_nav_menu",
            "is_singular",
            "is_front_page",
        ],
    );
    let index = page(&host, "index.php");
    assert!(index.contains(
        "<div class=\"site-logo\">[the_custom_logo]</div>\n\n<div class=\"site-branding\">"
    ));
    assert!(index.contains("<h1 class=\"site-title\">[get_bloginfo]</h1>"));
    assert!(index.contains(
        "<nav id=\"site-navigation\" class=\"primary-navigation\" aria-label=\"Primary menu\">"
    ));
    assert!(index.contains(
        "<div class=\"site-logo\">[the_custom_logo]</div>\n\t\t\t\t\t\t\t</div><!-- .site-name -->"
    ));
    assert!(
        !index.contains("page-title"),
        "the front page shows no blog title"
    );
    set(&host, |state| {
        state.conditionals.remove("is_front_page");
        state
            .mods
            .insert("display_excerpt_or_full_post".into(), text("full"));
        let title = [
            text("<h1 class=\"entry-title default-max-width\">"),
            text("</h1>"),
        ];
        state
            .printed
            .insert(key("the_title", &title), b"H1".to_vec());
    });
    let index = page(&host, "index.php");
    assert!(index.contains("<h1 class=\"page-title\">[single_post_title]</h1>"));
    assert!(
        index.contains("<header class=\"entry-header\">\n\t\t\t\t\tH1\t\t\n\t\t"),
        "{index}"
    );
}

#[test]
fn the_branding_follows_the_title_setting() {
    let host = fresh();
    on(&host, &["has_custom_logo", "is_front_page", "is_paged"]);
    set(&host, |state| {
        state
            .mods
            .insert("display_title_and_tagline".into(), Value::Bool(false));
    });
    let header = page(&host, "header.php");
    assert!(header.contains("<div class=\"site-branding\">\n\n\t\t\t<div class=\"site-logo\">[the_custom_logo]</div>\n\t\n\t"));
    assert!(header.contains("<h1 class=\"screen-reader-text\"><a href=\"[esc_url]\" rel=\"home\">[get_bloginfo]</a></h1>"));
    assert!(!header.contains("site-description"));
    set(&host, |state| {
        state.conditionals.clear();
        state.mods.clear();
        state
            .printed
            .insert(key("get_bloginfo", &[text("name")]), b"0".to_vec());
    });
    let header = page(&host, "header.php");
    assert!(header.contains("<div class=\"site-branding\">\n\n\t\n\t\n\t\t\t<p class=\"site-description\">\n\t\t\t[get_bloginfo]\t\t</p>"));
    set(&host, |state| {
        state
            .mods
            .insert("display_title_and_tagline".into(), text("1"));
    });
    let footer = page(&host, "footer.php");
    let hidden = format!("<div class=\"site-name\">\n{}</div>", "\t".repeat(16));
    assert!(footer.contains(&hidden), "{footer}");
    set(&host, |state| {
        state.printed.remove(&key("get_bloginfo", &[text("name")]));
    });
    on(&host, &["is_front_page"]);
    let footer = page(&host, "footer.php");
    assert!(footer.contains("\t[bloginfo]\t"));
    on(&host, &["has_nav_menu"]);
    assert!(page(&host, "footer.php").contains(
        "<ul class=\"footer-navigation-wrapper\">\n\t\t\t\t\t[wp_nav_menu]\t\t\t\t</ul>"
    ));
}

#[test]
fn the_entry_meta_follows_the_post() {
    let host = fresh();
    set(&host, |state| {
        state.values.insert("get_post_type".into(), text("post"));
        state.values.insert("get_post_format".into(), text("aside"));
    });
    on(&host, &["is_sticky", "has_tag"]);
    let meta = tags::entry_meta_footer().unwrap();
    let meta = String::from_utf8(meta).unwrap();
    assert_eq!(
        meta,
        "<p>Featured post</p><p><a href=\"[esc_url]\">Continue reading <span class=\"screen-reader-text\">[get_the_title]</span></a></p><span class=\"posted-on\">Published <time class=\"entry-date published updated\" datetime=\"[get_the_date]\">[get_the_date]</time></span>[edit_post_link]<div class=\"post-taxonomies\"><span class=\"cat-links\">Categorized as [get_the_category_list] </span><span class=\"tags-links\">Tagged [get_the_tag_list]</span></div>"
    );
    set(&host, |state| {
        state
            .values
            .insert("get_post_format".into(), text("status"));
        state
            .printed
            .insert("get_the_category_list".into(), Vec::new());
        state
            .printed
            .insert("get_the_tag_list".into(), b"0".to_vec());
        state
            .printed
            .insert("get_the_author_meta".into(), Vec::new());
    });
    on(&host, &["is_single", "post_type_supports"]);
    let meta = String::from_utf8(tags::entry_meta_footer().unwrap()).unwrap();
    assert_eq!(
        meta,
        "<div class=\"posted-by\"><span class=\"posted-on\">Published <time class=\"entry-date published updated\" datetime=\"[get_the_date]\">[get_the_date]</time></span><span class=\"byline\">By <a href=\"[esc_url]\" rel=\"author\">[get_the_author]</a></span>[edit_post_link]</div><div class=\"post-taxonomies\"></div>"
    );
    set(&host, |state| {
        state.values.insert("get_post_type".into(), text("page"));
    });
    assert_eq!(tags::entry_meta_footer(), Ok(Vec::new()));
}

#[test]
fn the_thumbnail_and_navigation_are_the_theme_s() {
    let host = fresh();
    assert_eq!(tags::post_thumbnail(), Ok(Vec::new()));
    on(&host, &["has_post_thumbnail"]);
    let thumbnail = String::from_utf8(tags::post_thumbnail().unwrap()).unwrap();
    assert_eq!(
        thumbnail,
        "\n\t\t\n\t\t\t<figure class=\"post-thumbnail\">\n\t\t\t\t<a class=\"post-thumbnail-inner alignwide\" href=\"[the_permalink]\" aria-hidden=\"true\" tabindex=\"-1\">\n\t\t\t\t\t[the_post_thumbnail]\t\t\t\t</a>\n\t\t\t\t\t\t\t\t\t<figcaption class=\"wp-caption-text\">[wp_kses_post]</figcaption>\n\t\t\t\t\t\t\t</figure><!-- .post-thumbnail -->\n\n\t\t\t\t"
    );
    host.add("twenty_twenty_one_can_show_post_thumbnail", 10, |_| {
        Value::Bool(false)
    });
    assert_eq!(tags::post_thumbnail(), Ok(Vec::new()));
    let host = fresh();
    set(&host, |state| {
        state.values.insert("get_query_var".into(), text("ASC"));
        state.printed.insert(
            key(
                "wp_kses",
                &[
                    text("Older <span class=\"nav-short\">posts</span>"),
                    Value::Json(r#"{"span":{"class":[]}}"#.into()),
                ],
            ),
            b"older".to_vec(),
        );
    });
    let args = format!(
        r#"{{"before_page_number":"Page ","mid_size":0,"prev_text":"{} <span class=\"nav-prev-text\">older</span>","next_text":"<span class=\"nav-next-text\">[wp_kses]</span> {}"}}"#,
        icons::ui("arrow_left", 24).replace('"', "\\\""),
        icons::ui("arrow_right", 24).replace('"', "\\\"")
    );
    set(&host, |state| {
        state.printed.insert(
            key("the_posts_pagination", &[Value::Json(args)]),
            b"pagination".to_vec(),
        );
    });
    assert_eq!(tags::posts_navigation(), Ok(b"pagination".to_vec()));
}

#[test]
fn the_parts_print_their_markup() {
    let host = fresh();
    on(
        &host,
        &[
            "is_search",
            "is_active_sidebar",
            "has_post_thumbnail",
            "is_singular",
        ],
    );
    let none = page(&host, "template-parts/content/content-none.php");
    assert!(none.contains("Results for &quot;<span class=\"page-description search-term\">[get_search_query]</span>&quot;\t\t\t</h1>"));
    assert!(none.contains("<p>Sorry, but nothing matched your search terms."));
    set(&host, |state| {
        state.conditionals.insert("is_home".into());
        state.caps.insert("publish_posts".into());
    });
    let none = page(&host, "template-parts/content/content-none.php");
    assert!(none.contains("\n\t\t\t<p>[wp_kses]</p>\n\t\t\t</div>"));
    set(&host, |state| state.caps.clear());
    let none = page(&host, "template-parts/content/content-none.php");
    assert!(
        none.contains("<p>Sorry, but nothing matched"),
        "a visitor cannot publish"
    );
    set(&host, |state| {
        state.caps.insert("publish_posts".into());
    });
    set(&host, |state| state.conditionals.clear());
    let none = page(&host, "template-parts/content/content-none.php");
    assert!(
        none.contains("<h1 class=\"page-title\">Nothing here</h1>")
            && none.contains("Perhaps searching can help.")
    );
    on(&host, &["is_active_sidebar"]);
    let widgets = page(&host, "template-parts/footer/footer-widgets.php");
    assert_eq!(
        widgets,
        "\n\t<aside class=\"widget-area\">\n\t\t[dynamic_sidebar]\t</aside><!-- .widget-area -->\n\n\t"
    );
    let form = page(&host, "searchform.php");
    let labelled = templates::searchform(&Value::Json(r#"{"aria_label":"Site & shop"}"#.into()));
    let labelled = String::from_utf8(labelled.unwrap()).unwrap();
    assert!(labelled.starts_with("<form role=\"search\" aria-label=\"Site &amp; shop\" method="));
    assert!(form.starts_with("<form role=\"search\"  method=\"get\" class=\"search-form\" action=\"[esc_url]\">\n\t<label for=\"[wp_unique_id]\">Search&hellip;</label>"));
    assert_eq!(
        page(&host, "template-parts/header/entry-header.php"),
        "[the_title]"
    );
    set(&host, |state| {
        state.values.insert("get_post_format".into(), text("aside"));
    });
    assert_eq!(page(&host, "template-parts/header/excerpt-header.php"), "");
    set(&host, |state| {
        state
            .values
            .insert("get_post_format".into(), text("status"));
    });
    assert_eq!(page(&host, "template-parts/header/excerpt-header.php"), "");
    let excerpt = page(&host, "template-parts/content/content-excerpt.php");
    assert!(excerpt.ends_with("</article><!-- #post-${ID} -->\n"));
    assert!(
        excerpt.contains("<div class=\"entry-content\">\n\t\t[the_content]\t</div>"),
        "the status part"
    );
}

#[test]
fn the_page_shows_its_header_but_on_the_front_page() {
    let host = fresh();
    let page_part = page(&host, "template-parts/content/content-page.php");
    assert!(page_part.contains(
        "\t\t<header class=\"entry-header alignwide\">\n\t\t\t[the_title]\t\t\t\t\t</header>"
    ));
    on(&host, &["is_front_page"]);
    let page_part = page(&host, "template-parts/content/content-page.php");
    assert!(!page_part.contains("entry-header"));
    on(&host, &["has_post_thumbnail", "is_singular"]);
    set(&host, |state| {
        state
            .printed
            .insert("wp_get_attachment_caption".into(), Vec::new());
    });
    let page_part = page(&host, "template-parts/content/content-page.php");
    assert!(page_part.contains("<header class=\"entry-header alignwide\">\n\t\t\t\n\t\t\n\t\t\t<figure class=\"post-thumbnail\">\n\t\t\t\t[the_post_thumbnail]\t\t\t\t\t\t\t</figure>"));
    assert!(page_part.contains(
        "<footer class=\"entry-footer default-max-width\">\n\t\t\t[edit_post_link]\t\t</footer>"
    ));
}

#[test]
fn the_author_bio_shows_an_author_with_a_description() {
    let host = fresh();
    assert_eq!(page(&host, "template-parts/post/author-bio.php"), "");
    on(&host, &["post_type_supports"]);
    set(&host, |state| {
        state.options.insert("show_avatars".into(), text("1"));
    });
    assert_eq!(
        page(&host, "template-parts/post/author-bio.php"),
        "\t<div class=\"author-bio show-avatars\">\n\t\t[get_avatar]\t\t<div class=\"author-bio-content\">\n\t\t\t<h2 class=\"author-title\">\n\t\t\tBy [get_the_author]\t\t\t</h2><!-- .author-title -->\n\t\t\t<p class=\"author-description\"> [the_author_meta]</p><!-- .author-description -->\n\t\t\t<a class=\"author-link\" href=\"[esc_url]\" rel=\"author\">View all of [get_the_author]&#039;s posts.</a>\t\t</div><!-- .author-bio-content -->\n\t</div><!-- .author-bio -->\n\t"
    );
    let single = page(&host, "template-parts/content/content-single.php");
    assert!(single.contains("<!-- .entry-footer -->\n\n\t\t\t\t<div class=\"author-bio"));
    on(&host, &["is_attachment"]);
    let single = page(&host, "template-parts/content/content-single.php");
    assert!(single.contains("<!-- .entry-footer -->\n\n\t\n</article>"));
}

#[test]
fn the_comments_show_their_count_and_whether_they_are_closed() {
    let host = fresh();
    on(&host, &["have_comments"]);
    set(&host, |state| {
        state
            .values
            .insert("get_comments_number".into(), text("1234"));
    });
    let comments = page(&host, "comments.php");
    assert!(
        comments.starts_with("\n<div id=\"comments\" class=\"comments-area default-max-width \">")
    );
    assert!(comments.contains("\t1,234 comments\t"));
    set(&host, |state| {
        state
            .values
            .insert("get_comments_number".into(), text("123456"));
    });
    assert!(page(&host, "comments.php").contains("\t123,456 comments\t"));
    set(&host, |state| {
        state
            .values
            .insert("get_comments_number".into(), text("1234"));
    });
    assert!(comments.contains("<p class=\"no-comments\">Comments are closed.</p>"));
    on(&host, &["comments_open", "post_password_required"]);
    assert_eq!(page(&host, "comments.php"), "");
    set(&host, |state| {
        state.conditionals.remove("post_password_required");
    });
    assert!(!page(&host, "comments.php").contains("no-comments"));
    set(&host, |state| {
        state.values.insert("get_comments_number".into(), text("1"));
    });
    assert!(page(&host, "comments.php").contains("\t1 comment\t"));
}

#[test]
fn the_single_and_page_templates_show_comments_where_there_are_some() {
    let host = fresh();
    set(&host, |state| {
        state
            .values
            .insert("get_comments_number".into(), Value::Int(0));
    });
    assert!(!page(&host, "single.php").contains("id=\"comments\""));
    assert!(!page(&host, "page.php").contains("id=\"comments\""));
    on(&host, &["comments_open", "is_attachment"]);
    let single = page(&host, "single.php");
    assert!(single.contains("id=\"comments\""));
    assert_eq!(single.matches("[the_post_navigation]").count(), 2);
    set(&host, |state| {
        state.values.insert("comments_template".into(), Value::Null);
    });
    assert!(!page(&host, "page.php").contains("id=\"comments\""));
}

#[test]
fn the_archive_and_search_templates_print_their_headings() {
    let host = fresh();
    set(&host, |state| {
        state.values.insert("found_posts".into(), Value::Int(2));
    });
    let search = page(&host, "search.php");
    assert!(search.contains("\t\tWe found 2 results for your search.\t</div>"));
    set(&host, |state| {
        state.values.insert("found_posts".into(), Value::Null);
        state.looped = 0;
    });
    let uncounted = page(&host, "search.php");
    assert!(uncounted.contains("default-max-width\">\n\t\t\t</div><!-- .search-result-count -->"));
    let archive = page(&host, "archive.php");
    assert!(archive.contains("<div class=\"archive-description\">[wp_kses_post]</div>"));
    assert!(archive.contains("\t\t\t\t\n<article"));
    set(&host, |state| {
        state.posts.clear();
        state
            .printed
            .insert("get_the_archive_description".into(), Vec::new());
    });
    for file in ["archive.php", "search.php", "index.php"] {
        assert!(
            page(&host, file).contains("<section class=\"no-results not-found\">"),
            "{file}"
        );
    }
    let found = page(&host, "404.php");
    assert!(found.contains("<p>It looks like nothing was found at this location. Maybe try a search?</p>\n\t\t\t[get_search_form]\t\t</div>"));
}

#[test]
fn the_attachment_page_shows_its_parent() {
    let host = fresh();
    set(&host, |state| {
        state
            .values
            .insert("wp_get_post_parent_id".into(), Value::Int(0));
        state
            .values
            .insert("wp_get_attachment_metadata".into(), Value::Bool(false));
        state
            .values
            .insert("get_comments_number".into(), Value::Int(0));
        state
            .printed
            .insert("wp_get_attachment_caption".into(), Vec::new());
    });
    let image = page(&host, "image.php");
    assert!(image.contains("<figure class=\"wp-block-image\">\n\t\t\t\t[wp_get_attachment_image]\n\t\t\t\t\t\t\t</figure>"));
    assert!(image.contains("<footer class=\"entry-footer default-max-width\">\n\t\t\t[edit_post_link]\t\t</footer><!-- .entry-footer -->\n\t</article><!-- #post-[get_the_ID] -->\n\t"), "{image}");
    set(&host, |state| {
        state
            .values
            .insert("wp_get_post_parent_id".into(), Value::Int(5));
        state
            .printed
            .insert("wp_get_attachment_caption".into(), b"c".to_vec());
    });
    let image = page(&host, "image.php");
    assert!(image.contains("<figcaption class=\"wp-caption-text\">[wp_kses_post]</figcaption>"));
    assert!(image.contains("<span class=\"posted-on\">Published in <a href=\"[esc_url]\">[get_the_title]</a></span>[edit_post_link]\t\t</footer>"));
    // An image's sizes link to its file, before the edit link of one with a
    // parent.
    set(&host, |state| {
        state.values.insert("get_the_ID".into(), Value::Int(9));
        state.values.insert(
            "wp_get_attachment_metadata".into(),
            Value::Json(r#"{"width":640,"height":480}"#.into()),
        );
    });
    let image = page(&host, "image.php");
    let full = "<span class=\"full-size-link\"><span class=\"screen-reader-text\">Full size</span><a href=\"[esc_url]\">640 &times; 480</a></span>";
    assert!(
        image.contains(&format!(
            "[get_the_title]</a></span>{full}[edit_post_link]\t\t</footer>"
        )),
        "{image}"
    );
    set(&host, |state| {
        state.fails.insert("attachments.url");
        state.looped = 0;
    });
    assert!(host.render("image.php").is_err());
    let own = b"<p class=\"attachment\"><img></p>\n<p>Described</p>".to_vec();
    assert_eq!(templates::described(own), b"<p>Described</p>");
    let text = b"<p class=\"attachment\">".to_vec();
    assert_eq!(templates::described(text.clone()), text);
    for failure in ["attachments.url", "esc_url", "get_the_ID"] {
        let host = fresh();
        set(&host, |state| {
            state
                .fails
                .extend(["attachments.url"].iter().filter(|f| **f == failure));
            state.printed.remove(failure);
            state.values.remove(failure);
        });
        let made = templates::full_size_link("{}");
        assert!(made.is_err(), "{failure}");
    }
}

#[test]
fn the_excerpt_parts_print_or_need_the_first_block() {
    let host = fresh();
    for (file, printed) in [
        ("excerpt.php", "[the_excerpt]"),
        ("excerpt-aside.php", "[the_content]"),
        ("excerpt-status.php", "[the_content]"),
        ("excerpt-link.php", "[the_content]"),
        ("excerpt-chat.php", "[the_excerpt]"),
        ("excerpt-gallery.php", "[the_excerpt]"),
        ("excerpt-image.php", "[the_excerpt]"),
        ("excerpt-quote.php", "[the_excerpt]"),
    ] {
        assert_eq!(
            page(&host, &format!("template-parts/excerpt/{file}")),
            printed
        );
    }
    // A cut excerpt gets the theme's link where the host adds none.
    set(&host, |state| {
        let cut = b"<p>a [&hellip;]</p>\n".to_vec();
        state.printed.insert("the_excerpt".into(), cut);
    });
    let chat = page(&host, "template-parts/excerpt/excerpt-chat.php");
    assert!(chat.contains("class=\"more-link\""), "{chat}");
    set(&host, |state| {
        let whole = b"[the_excerpt]".to_vec();
        state.printed.insert("the_excerpt".into(), whole);
    });
    // With its block in the content, a part prints the first ones.
    let paragraph = |n: u32| format!("<p class=\"wp-block-paragraph\">{n}</p>");
    let block = |name: &str| format!("<figure class=\"wp-block-{name} x\"><p>in</p></figure>");
    let content = |blocks: &[&str]| {
        let stored: String = blocks.iter().map(|b| format!("<!-- wp:{b} -->")).collect();
        let shown = blocks.iter().zip(1..).map(|(name, n)| match *name {
            "paragraph" => paragraph(n),
            name => block(name),
        });
        let shown: String = shown.collect();
        set(&host, |state| {
            state
                .printed
                .insert("get_the_content".into(), stored.into_bytes());
            state
                .printed
                .insert("the_content".into(), shown.into_bytes());
        });
    };
    let printed = |file: &str, blocks: &str, tag: &str| {
        set(&host, |state| {
            state
                .printed
                .insert(key("wpautop", &[text(blocks)]), b"[first]".to_vec());
        });
        let made = page(&host, &format!("template-parts/excerpt/excerpt-{file}.php"));
        assert_eq!(made, format!("[first]{tag}"), "{file}");
    };
    content(&["paragraph", "image", "paragraph", "paragraph"]);
    printed("link", &paragraph(1), "");
    printed("chat", &format!("{}\n\n{}", paragraph(1), paragraph(3)), "");
    printed("image", &block("image"), "[the_excerpt]");
    content(&[
        "paragraph",
        "core/gallery",
        "quote",
        "pullquote",
        "audio",
        "video",
        "embed-x",
    ]);
    set(&host, |state| {
        let shown = ["gallery", "quote", "pullquote", "audio", "video", "embed-x"].map(block);
        state
            .printed
            .insert("the_content".into(), shown.concat().into_bytes());
    });
    printed("gallery", &block("gallery"), "[the_excerpt]");
    printed("quote", &block("quote"), "");
    printed("audio", &block("audio"), "[the_excerpt]");
    printed("video", &block("video"), "[the_excerpt]");
    set(&host, |state| {
        let stored = b"<!-- wp:pullquote --><!-- wp:embed {} -->".to_vec();
        state.printed.insert("get_the_content".into(), stored);
    });
    printed("quote", &block("pullquote"), "");
    printed("audio", &block("embed-x"), "[the_excerpt]");
    printed("video", &block("embed-x"), "[the_excerpt]");
    // A block inside another is not found, and prints nothing.
    content(&["image"]);
    set(&host, |state| {
        let nested = format!("<div class=\"wp-block-group\">{}</div>", block("image"));
        state
            .printed
            .insert("the_content".into(), nested.into_bytes());
    });
    let image = page(&host, "template-parts/excerpt/excerpt-image.php");
    assert_eq!(image, "[the_excerpt]");
    on(&host, &["has_post_thumbnail"]);
    content(&["image"]);
    assert_eq!(
        page(&host, "template-parts/excerpt/excerpt-image.php"),
        "[the_excerpt]"
    );
    set(&host, |state| {
        state.printed.remove("the_content");
        state.conditionals.clear();
    });
    for file in ["image", "gallery", "link", "chat", "quote", "audio"] {
        content(&["image", "gallery", "paragraph", "quote"]);
        set(&host, |state| {
            state.printed.remove("the_content");
        });
        let made = host.render(&format!("template-parts/excerpt/excerpt-{file}.php"));
        assert!(made.is_err(), "{file}");
    }
    set(&host, |state| {
        state.printed.remove("get_the_content");
    });
    for file in ["image", "gallery", "link", "quote", "video"] {
        let made = host.render(&format!("template-parts/excerpt/excerpt-{file}.php"));
        assert!(made.is_err(), "{file}");
    }
    assert!(host.render("nothing.php").is_err());
    assert!(host.render("template-parts/nothing.php").is_err());
}

/// Every file renders or fails without panicking with `change` made.
fn render_all(change: &dyn Fn(&mut State)) {
    for conditionals in [&[][..], &CONDITIONALS[..]] {
        let host = fresh();
        on(&host, conditionals);
        set(&host, |state| {
            state.values.insert("get_post_type".into(), text("post"));
            state
                .values
                .insert("wp_get_post_parent_id".into(), Value::Int(1));
            state.caps.insert("publish_posts".into());
            change(state);
        });
        for file in FILES {
            host.state(|state| state.looped = 0);
            let _ = host.render(file);
        }
        let _ = host.render("template-parts/content/content.php");
    }
}

#[test]
fn a_tag_that_fails_fails_the_template() {
    for name in PRINTED {
        render_all(&|state| {
            state.printed.remove(name);
        });
    }
    for name in VALUES {
        render_all(&|state| {
            state.values.remove(name);
        });
    }
    for name in CONDITIONALS {
        render_all(&|state| {
            state.refused.insert(name.into());
        });
    }
    for call in ["options.get", "theme-setup.get-mod"] {
        render_all(&|state| {
            state.fails.insert(call);
        });
    }
    let host = fresh();
    host.state(|state| state.printed.remove("the_title"));
    assert!(host.render("index.php").is_err());
}

#[test]
fn the_port_prints_no_markup_unescaped() {
    let root = std::path::Path::new(env!("CARGO_MANIFEST_DIR"));
    assert_eq!(hyscribe_sdk::page::check_port(root), Ok(()));
}

/// A change that makes a host call fail.
type Failure = Box<dyn Fn(&mut State)>;

/// What each failure takes away from a host.
fn failures() -> Vec<Failure> {
    let mut failures: Vec<Failure> = Vec::new();
    for name in CONDITIONALS {
        failures.push(Box::new(move |state| {
            state.refused.insert(name.into());
        }));
    }
    for name in PRINTED {
        failures.push(Box::new(move |state| {
            state.printed.remove(name);
        }));
    }
    for name in VALUES {
        failures.push(Box::new(move |state| {
            state.values.remove(name);
        }));
    }
    for call in [
        "options.get",
        "theme-setup.get-mod",
        "assets.register",
        "assets.enqueue",
        "assets.add-inline",
        "customize.add",
    ] {
        failures.push(Box::new(move |state| {
            state.fails.insert(call);
        }));
    }
    failures
}

/// The callbacks' numbers.
const CALLBACKS: u32 = 41;

#[test]
fn a_failing_call_fails_the_callback_that_made_it() {
    let busy = |state: &mut State| {
        let on = [
            "is_admin",
            "is_singular",
            "comments_open",
            "has_nav_menu",
            "pings_open",
        ];
        state.conditionals.extend(on.map(String::from));
        state.options.insert("thread_comments".into(), text("1"));
        state
            .printed
            .insert(key("get_bloginfo", &[text("language")]), b"ja".to_vec());
        state.mods.insert("background_color".into(), text("ffffff"));
        state
            .mods
            .insert("respect_user_color_preference".into(), Value::Bool(true));
    };
    let mut failed = 0;
    for failure in failures() {
        for config in [&|_: &mut State| {}, &busy as &dyn Fn(&mut State)] {
            let host = fresh();
            set(&host, |state| {
                config(state);
                failure(state);
            });
            for callback in 0..CALLBACKS {
                let args = vec![Value::Json("[]".into())];
                failed += usize::from(TwentyTwentyOne::invoke(callback, args).is_err());
            }
        }
    }
    assert!(failed > 100, "{failed}");
    assert!(TwentyTwentyOne::invoke(CALLBACKS, Vec::new()).is_err());
    assert_eq!(php_string(&Value::Bool(true)), "1");
}

/// Whether `run` fails on a fresh host changed by `setup`, then by each
/// of `failures`.
fn fails_each(
    setup: &dyn Fn(&mut State),
    failures: &[&dyn Fn(&mut State)],
    run: &dyn Fn() -> Made,
) {
    for (n, failure) in failures.iter().enumerate() {
        let host = fresh();
        set(&host, |state| {
            setup(state);
            failure(state);
        });
        assert!(run().is_err(), "failure {n}");
    }
}

fn refuse(name: &'static str) -> impl Fn(&mut State) {
    move |state| {
        state.refused.insert(name.into());
    }
}

fn unprint(name: &'static str) -> impl Fn(&mut State) {
    move |state| {
        state.printed.remove(name);
    }
}

fn unvalue(name: &'static str) -> impl Fn(&mut State) {
    move |state| {
        state.values.remove(name);
    }
}

#[test]
fn the_template_tags_fail_with_each_tag_they_ask() {
    let byline = |state: &mut State| {
        state
            .conditionals
            .extend(["is_single", "post_type_supports"].map(String::from));
        state.values.insert("get_post_type".into(), text("post"));
        state.printed.insert(
            key("get_the_author_meta", &[text("description")]),
            Vec::new(),
        );
        state.printed.insert(
            key("get_the_date", &[text("Y-m-d\\TH:i:sP")]),
            b"w3c".to_vec(),
        );
    };
    let meta = || tags::entry_meta_footer();
    let failures: [&dyn Fn(&mut State); 6] = [
        &refuse("post_type_supports"),
        &unvalue("get_the_author_meta"),
        &unprint("get_author_posts_url"),
        &unprint("esc_url"),
        &unprint("get_the_author"),
        &unprint("get_the_date"),
    ];
    fails_each(&byline, &failures, &meta);
    let aside = |state: &mut State| {
        state.values.insert("get_post_type".into(), text("post"));
        state.values.insert("get_post_format".into(), text("aside"));
    };
    fails_each(
        &aside,
        &[&unprint("get_permalink"), &unprint("get_the_title")],
        &meta,
    );
    let thumbnail = |state: &mut State| {
        state.conditionals.insert("has_post_thumbnail".into());
    };
    let singular = |state: &mut State| {
        state
            .conditionals
            .extend(["has_post_thumbnail", "is_singular"].map(String::from));
    };
    let failures: [&dyn Fn(&mut State); 6] = [
        &unvalue("get_post_thumbnail_id"),
        &unprint("wp_get_attachment_caption"),
        &unprint("wp_kses_post"),
        &refuse("is_singular"),
        &unprint("the_post_thumbnail"),
        &unprint("the_permalink"),
    ];
    fails_each(&thumbnail, &failures, &|| tags::post_thumbnail());
    fails_each(&singular, &[&unprint("the_post_thumbnail")], &|| {
        tags::post_thumbnail()
    });
    let newer = |state: &mut State| {
        let allowed = Value::Json(r#"{"span":{"class":[]}}"#.into());
        let text = text("Newer <span class=\"nav-short\">posts</span>");
        state
            .printed
            .insert(key("wp_kses", &[text, allowed]), b"newer".to_vec());
        state
            .values
            .insert("get_query_var".into(), Value::Text("DESC".into()));
    };
    fails_each(&newer, &[&unprint("wp_kses")], &|| tags::posts_navigation());
}

/// What `file` answers on a fresh host changed by `change`.
fn rendered(file: &str, change: &dyn Fn(&mut State)) -> Made {
    let host = fresh();
    set(&host, change);
    host.render(file)
}

/// Takes `files` out of the theme's templates, so the parts that ask
/// for them get none.
fn without(state: &mut State, files: &[&str]) {
    state
        .templates
        .retain(|t| !files.contains(&t.file.as_str()));
}

#[test]
fn the_templates_fail_with_each_tag_they_ask() {
    let unnamed = |state: &mut State| {
        state
            .printed
            .insert(key("get_bloginfo", &[text("name")]), Vec::new());
    };
    let front = |state: &mut State| {
        state.conditionals.insert("is_front_page".into());
        state.refused.insert("is_paged".into());
    };
    assert!(rendered("footer.php", &front).is_err());
    let home = |state: &mut State| {
        unnamed(state);
        state.conditionals.insert("is_home".into());
        state.refused.insert("is_front_page".into());
    };
    assert!(rendered("index.php", &home).is_err());
    let titled = |state: &mut State| {
        unnamed(state);
        state.conditionals.insert("is_home".into());
        state.printed.remove("single_post_title");
    };
    assert!(rendered("index.php", &titled).is_err());
    let untitled = |state: &mut State| {
        unnamed(state);
        state.conditionals.insert("is_home".into());
        state.values.remove("single_post_title");
    };
    assert!(rendered("index.php", &untitled).is_err());
    let attachment = |state: &mut State| {
        without(state, &["template-parts/content/content-single.php"]);
        state.refused.insert("is_attachment".into());
    };
    assert!(rendered("single.php", &attachment).is_err());
    let parented = |state: &mut State| {
        without(state, &["header.php", "footer.php"]);
        state
            .values
            .insert("wp_get_post_parent_id".into(), Value::Int(5));
        state
            .values
            .insert("wp_get_attachment_metadata".into(), Value::Bool(false));
    };
    assert!(
        rendered("image.php", &|state| {
            parented(state);
            state.printed.remove("esc_url");
        })
        .is_err()
    );
    assert!(
        rendered("image.php", &|state| {
            parented(state);
            state.printed.remove("edit_post_link");
        })
        .is_err()
    );
    assert!(
        rendered("image.php", &|state| {
            parented(state);
            state
                .values
                .insert("wp_get_post_parent_id".into(), Value::Int(0));
            state.printed.remove("edit_post_link");
        })
        .is_err()
    );
    let comments = |state: &mut State| {
        state.conditionals.insert("have_comments".into());
    };
    let failures: [&dyn Fn(&mut State); 4] = [
        &unprint("wp_list_comments"),
        &refuse("is_rtl"),
        &unprint("the_comments_pagination"),
        &refuse("comments_open"),
    ];
    fails_each(&comments, &failures, &|| templates::render("comments.php"));
    let search = |state: &mut State| {
        state.conditionals.insert("is_search".into());
        state.values.remove("get_search_form");
    };
    assert!(rendered("template-parts/content/content-none.php", &search).is_err());
    let tagline = |state: &mut State| {
        state
            .printed
            .insert(key("get_bloginfo", &[text("name")]), b"Site".to_vec());
        state.printed.remove("get_bloginfo");
    };
    assert!(rendered("template-parts/header/site-branding.php", &tagline).is_err());
}

#[test]
fn the_markup_leaves_out_what_is_empty() {
    let host = dark();
    assert!(
        page(&host, "header.php")
            .contains("<html [language_attributes] class=\"respect-color-scheme-preference\">")
    );
    set(&host, |state| {
        state
            .printed
            .insert("get_the_archive_description".into(), Vec::new());
        state
            .printed
            .insert("get_edit_post_link".into(), Vec::new());
    });
    let archive = page(&host, "archive.php");
    assert!(archive.contains("\t\t[the_archive_title]\t\t\t</header><!-- .page-header -->"));
    let page_part = page(&host, "template-parts/content/content-page.php");
    assert!(
        page_part.ends_with(
            "</div><!-- .entry-content -->\n\n\t</article><!-- #post-[get_the_ID] -->\n"
        )
    );
}
