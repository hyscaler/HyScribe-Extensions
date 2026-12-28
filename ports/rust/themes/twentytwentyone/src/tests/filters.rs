// SPDX-License-Identifier: AGPL-3.0-or-later

//! The filters of the menus, the comment form, the password form and the
//! attachments' images.

use hyscribe_sdk::test::Attachment;

use super::*;

fn json(json: &str) -> Value {
    Value::Json(json.into())
}

/// A menu item as `walker_nav_menu_start_el` prints it.
fn started(item: &str, depth: i64, args: &str) -> String {
    let args = [json(item), Value::Int(depth), json(args)];
    let _host = fresh();
    let printed = _host.filter("walker_nav_menu_start_el", text("<a><span>x</a>"), &args);
    php_string(&printed)
}

#[test]
fn a_parent_of_the_primary_menu_gets_its_button() {
    let parent = r#"{"ID":4,"classes":["","menu-item","menu-item-has-children"],"url":"/"}"#;
    let primary = r#"{"theme_location":"primary","link_before":""}"#;
    let printed = started(parent, 0, primary);
    let button = printed.strip_prefix("<a><span>x</a>").unwrap();
    assert!(button.starts_with("<button class=\"sub-menu-toggle\" aria-expanded=\"false\" onClick=\"twentytwentyoneExpandSubMenu(this)\"><span class=\"icon-plus\"><svg class=\"svg-icon\" width=\"18\""));
    assert!(button.contains("</svg></span><span class=\"icon-minus\"><svg "));
    assert!(
        button
            .ends_with("</svg></span><span class=\"screen-reader-text\">Open menu</span></button>")
    );
    let plain = r#"{"classes":["menu-item"],"title":"menu-item-has-children"}"#;
    for (item, depth, args) in [
        (parent, 1, primary),
        (parent, 0, r#"{"theme_location":"footer"}"#),
        (plain, 0, primary),
        ("{}", 0, primary),
    ] {
        assert_eq!(started(item, depth, args), "<a><span>x</a>", "{item}");
    }
    let given = vec![text("x"), Value::Null];
    assert_eq!(invoke(Cb::SubMenuToggle, given.clone()), Ok(text("x")));
    assert_eq!(invoke(Cb::SocialIcons, given), Ok(text("x")));
    assert_eq!(invoke(Cb::SubMenuToggle, Vec::new()), Ok(Value::Null));
}

#[test]
fn the_footer_menu_shows_the_icons_of_social_links() {
    let footer = r#"{"theme_location":"footer","link_before":"<span>"}"#;
    let link = |url: &str| format!("{{\"url\":\"{url}\"}}");
    let printed = started(&link(r"https:\/\/WWW.Facebook.com\/x"), 0, footer);
    assert!(printed.starts_with("<a><svg class=\"svg-icon\" width=\"24\" height=\"24\" aria-hidden=\"true\" role=\"img\" focusable=\"false\" viewBox="));
    assert!(printed.ends_with("</svg><span class=\"screen-reader-text\">x</a>"));
    // The first icon of the table whose text the address holds.
    let (mail, feed) = (
        icons::social("mailto:a@b.c", 24),
        icons::social("/feed/", 24),
    );
    assert!(mail.is_some() && feed.is_some() && mail != feed);
    assert_eq!(icons::social("https://example.test/", 24), None);
    let elsewhere = link("https://example.test/");
    assert_eq!(started(&elsewhere, 0, footer), "<a><span>x</a>");
    for args in [
        r#"{"theme_location":"primary","link_before":"<span>"}"#,
        r#"{"theme_location":"footer","link_before":""}"#,
    ] {
        let item = link("https://facebook.com");
        assert_eq!(started(&item, 0, args), "<a><span>x</a>", "{args}");
    }
}

#[test]
fn a_menu_item_s_description_follows_its_link() {
    let _host = fresh();
    let after = |args: &str, item: &str, depth: i64| {
        let args = vec![json(args), json(item), Value::Int(depth)];
        match invoke(Cb::MenuDescription, args).unwrap() {
            Value::Json(args) => crate::members::member(&args, "link_after"),
            other => panic!("{other:?}"),
        }
    };
    let described = r#"{"description":"Our news"}"#;
    let shown = "<p class=\"menu-item-description\"><span>Our news</span></p>";
    assert_eq!(after("{}", described, 0), shown);
    assert_eq!(after(r#"{"link_after":"</span>"}"#, described, 0), shown);
    assert_eq!(after(r#"{"link_after":"x"}"#, described, 1), "");
    for item in ["{}", r#"{"description":"0"}"#] {
        assert_eq!(after(r#"{"link_after":"x"}"#, item, 0), "");
        assert_eq!(after(r#"{"link_after":"</span>"}"#, item, 0), "</span>");
    }
    let given = vec![text("x"), json("{}")];
    assert_eq!(invoke(Cb::MenuDescription, given), Ok(text("x")));
}

#[test]
fn the_comment_field_has_five_rows() {
    let host = fresh();
    let filtered = |given: Value| host.filter("comment_form_defaults", given, &[]);
    assert_eq!(
        filtered(json(
            r#"{"a":"b","comment_field":"<textarea cols=\"45\" rows=\"8\" x>"}"#
        )),
        json(r#"{"a":"b","comment_field":"<textarea cols=\"45\" rows=\"5\" x>"}"#)
    );
    for other in [
        json("{}"),
        json(r#"{"comment_field":"<x rows=\""}"#),
        text("x"),
    ] {
        assert_eq!(filtered(other.clone()), other);
    }
}

#[test]
fn a_protected_post_shows_the_theme_s_password_form() {
    let host = fresh();
    let form = "<p class=\"post-password-message\">This content is password protected. Please enter a password to view.</p>\n\t<form action=\"[esc_url]\" class=\"post-password-form\" method=\"post\">\n\t<label class=\"post-password-form__label\" for=\"pwbox-7\">Password</label><input class=\"post-password-form__input\" name=\"post_password\" id=\"pwbox-7\" type=\"password\" spellcheck=\"false\" size=\"20\" /><input type=\"submit\" class=\"post-password-form__submit\" name=\"Submit\" value=\"Enter\" /></form>\n\t";
    set(&host, |state| {
        state
            .values
            .insert("site_url".into(), text("http://s.test"));
    });
    let printed = host.filter("the_password_form", text("x"), &[json(r#"{"ID":7}"#)]);
    assert_eq!(printed, text(form));
    let none = invoke(Cb::PasswordForm, vec![text("x")]);
    assert_eq!(none, Ok(text(&form.replace("pwbox-7", "pwbox-0"))));
    set(&host, |state| {
        state.printed.remove("esc_url");
    });
    assert!(invoke(Cb::PasswordForm, Vec::new()).is_err());
    set(&host, |state| state.values.clear());
    assert!(invoke(Cb::PasswordForm, Vec::new()).is_err());
}

#[test]
fn an_attachment_s_image_keeps_its_proportions() {
    let host = fresh();
    let picture = Attachment {
        metadata: r#"{"width":640,"height":427}"#.into(),
        ..Attachment::default()
    };
    set(&host, |state| {
        state.attachments.insert(9, picture);
    });
    let style = |attr: &str, id: &str, size: Value| {
        let args = vec![json(attr), json(id), size];
        match invoke(Cb::ImageAttributes, args).unwrap() {
            Value::Json(attr) => crate::members::member(&attr, "style"),
            other => panic!("{other:?}"),
        }
    };
    let id = r#"{"ID":9}"#;
    assert_eq!(
        style(r#"{"class":"x"}"#, id, text("full")),
        "width:100%;height:66.72%;max-width:640px;"
    );
    assert_eq!(
        style(r#"{"style":"a:b"}"#, id, json("[300,150]")),
        "width:100%;height:50%;max-width:300px;a:b"
    );
    assert_eq!(
        style("{}", id, json("[200,205]")),
        "width:100%;height:102.5%;max-width:200px;"
    );
    // A logo, no size and an image without its sides stay as they are.
    assert_eq!(style(r#"{"class":"custom-logo"}"#, id, text("full")), "");
    assert_eq!(style("{}", "{}", text("full")), "");
    assert_eq!(style("{}", id, json("[0,5]")), "");
    assert_eq!(style("{}", id, json("[5]")), "");
    assert_eq!(invoke(Cb::ImageAttributes, vec![text("x")]), Ok(text("x")));
    set(&host, |state| {
        state.fails.insert("attachments.metadata");
    });
    assert!(invoke(Cb::ImageAttributes, vec![json("{}")]).is_err());
    on(&host, &["is_admin"]);
    assert_eq!(style("{}", id, text("full")), "");
    set(&host, |state| {
        state.refused.insert("is_admin".into());
    });
    assert!(invoke(Cb::ImageAttributes, vec![json("{}")]).is_err());
}

#[test]
fn an_excerpt_cut_by_the_host_s_own_mark_links_to_its_post() {
    let host = fresh();
    let excerpt = |given: &str| {
        set(&host, |state| {
            state
                .printed
                .insert("the_excerpt".into(), given.as_bytes().to_vec());
        });
        the_excerpt().map(|printed| String::from_utf8(printed).unwrap())
    };
    let link = "&hellip; <a class=\"more-link\" href=\"[esc_url]\">Continue reading <span class=\"screen-reader-text\">[get_the_title]</span></a>";
    let made = excerpt("<p>a [&hellip;]</p>\n");
    assert_eq!(made, Ok(format!("<p>a{link}</p>\n")));
    for whole in ["<p>a</p>\n", "<p>a [&hellip;] b</p>\n", ""] {
        assert_eq!(excerpt(whole), Ok(whole.to_string()));
    }
    set(&host, |state| {
        state.refused.insert("is_admin".into());
    });
    assert!(excerpt("<p>a [&hellip;]</p>\n").is_err());
    set(&host, |state| {
        state.printed.remove("the_excerpt");
    });
    assert!(the_excerpt().is_err());
}
