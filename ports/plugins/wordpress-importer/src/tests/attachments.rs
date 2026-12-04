// SPDX-License-Identifier: AGPL-3.0-or-later

//! What PHP's goldens do not record: attachments fetched through the host,
//! the URLs remapped after them, calls that fail, and the imports refused.

use super::support::Replay;
use crate::import::{self, AuthorForm, Options, Refused};
use crate::wxr;

const HEAD: &str = r#"<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:wp="http://wordpress.org/export/1.2/"><channel><wp:wxr_version>1.2</wp:wxr_version>"#;

fn item(id: u32, post_type: &str, date: &str, rest: &str) -> String {
    format!(
        "<item><title>T{id}</title><wp:post_id>{id}</wp:post_id><wp:post_date>{date}</wp:post_date>\
         <wp:status>publish</wp:status><wp:post_type>{post_type}</wp:post_type>{rest}</item>"
    )
}

fn meta(key: &str, value: &str) -> String {
    format!(
        "<wp:postmeta><wp:meta_key>{key}</wp:meta_key><wp:meta_value><![CDATA[{value}]]></wp:meta_value></wp:postmeta>"
    )
}

const FETCH: Options = Options {
    fetch_attachments: true,
    rewrite_urls: false,
    create_users: true,
};

#[test]
fn attachments_are_fetched_and_their_urls_remapped() {
    let file = [
        HEAD.to_string(),
        "<wp:base_site_url>http://old.example/</wp:base_site_url>".to_string(),
        item(1, "attachment", "2024-01-01 00:00:00", &format!(
            "<wp:attachment_url>/wp-content/uploads/2020/01/a.jpg</wp:attachment_url>{}",
            meta("_wp_attached_file", "2020/01/a.jpg")
        )),
        item(2, "attachment", "2024-02-02 00:00:00", &format!(
            "<guid>http://old.example/b.pdf</guid><wp:attachment_url></wp:attachment_url>{}",
            meta("_wp_attached_file", "b.pdf")
        )),
        item(3, "attachment", "2024-03-03 00:00:00",
            "<wp:attachment_url>http://old.example/wp-content/uploads/2020/01/longer-name.png</wp:attachment_url>"),
        item(4, "attachment", "2024-04-04 00:00:00", "<wp:attachment_url>/d.gif</wp:attachment_url>"),
        item(5, "post", "2024-05-05 00:00:00", &meta("_thumbnail_id", "1")),
        item(6, "attachment", "2024-06-06 00:00:00", &format!(
            "<wp:attachment_url>/</wp:attachment_url>{}",
            meta("_wp_attached_file", "abcd/12/e.png")
        )),
        "</channel></rss>".to_string(),
    ]
    .concat();
    let wxr = wxr::parse(file.as_bytes()).unwrap();
    let new = |n: u32, date: &str, t: &str| {
        format!(
            "post_type_exists\t{t}\t=>\t1\npost_exists\tT{n}\t\t{date}\t{t}\t=>\t0\n\
             sanitize_user\t\t=>\t\nget_current_user_id\t=>\t1\n"
        )
    };
    let old = "http://old.example/wp-content/uploads/2020/01";
    let fresh = "http://new.example/wp-content/uploads/2020/01";
    let trace = [
        // A file without `wp:author` lists its items' creators first.
        "sanitize_user\t\t=>\t\n".repeat(6),
        new(1, "2024-01-01 00:00:00", "attachment"),
        "esc_url\thttp://old.example/\t=>\thttp://old.example/\n".to_string(),
        format!("sideload\t1\t2020/01\t{old}/a.jpg\t=>\t11 {fresh}/a-1.jpg image/jpeg\n"),
        new(2, "2024-02-02 00:00:00", "attachment"),
        "sideload\t2\t2024-02-02 00:00:00\thttp://old.example/b.pdf\t=>\t12 http://new.example/b.pdf application/pdf\n"
            .to_string(),
        new(3, "2024-03-03 00:00:00", "attachment"),
        format!("sideload\t3\t2024-03-03 00:00:00\t{old}/longer-name.png\t=>\t13 {fresh}/longer-name.png image/png\n"),
        new(4, "2024-04-04 00:00:00", "attachment"),
        "sideload\t4\t2024-04-04 00:00:00\thttp://old.example/d.gif\t=>\t\\N\n".to_string(),
        new(5, "2024-05-05 00:00:00", "post"),
        "wp_insert_post\timport_id=5\tpost_author=1\tpost_date=2024-05-05 00:00:00\tpost_date_gmt=\t\
         post_content=\tpost_excerpt=\tpost_title=T5\tpost_status=publish\tpost_name=\tcomment_status=\t\
         ping_status=\tguid=\tpost_parent=0\tmenu_order=0\tpost_type=post\tpost_password=\t=>\t5\n"
            .to_string(),
        "add_post_meta\t5\t_thumbnail_id\ts:1:\"1\";\n".to_string(),
        new(6, "2024-06-06 00:00:00", "attachment"),
        "sideload\t6\t2024-06-06 00:00:00\t/\t=>\t\\N\n".to_string(),
        format!("replace_url\t{old}/longer-name\t{fresh}/longer-name\n"),
        format!("replace_url\t{old}/a\t{fresh}/a-1\n"),
        "update_post_meta\t5\t_thumbnail_id\ti:11;\n".to_string(),
    ]
    .concat();
    let mut replay = Replay::calls(&trace);
    import::import(&mut replay, &wxr, &FETCH, &[]).unwrap();
    replay.finish("attachments");
}

#[test]
fn failed_calls_skip_what_depends_on_them() {
    let first = item(
        1,
        "post",
        "D1",
        &format!(
            "<wp:comment><wp:comment_id>1</wp:comment_id>{}</wp:comment>{}",
            [
                "author",
                "author_email",
                "author_IP",
                "author_url",
                "date",
                "date_gmt",
                "content",
                "approved",
                "type",
                "parent"
            ]
            .map(|f| format!("<wp:comment_{f}>q'</wp:comment_{f}>"))
            .concat(),
            meta("_edit_last", "7")
        ),
    );
    let menu = item(
        3,
        "nav_menu_item",
        "D3",
        &format!(
            "<category domain=\"nav_menu\" nicename=\"m\">M</category>{}",
            meta("_menu_item_type", "custom")
        ),
    );
    let file = [
        HEAD,
        "<wp:author><wp:author_id>7</wp:author_id><wp:author_login>al</wp:author_login></wp:author>",
        "<wp:category><wp:term_id>1</wp:term_id><wp:category_nicename>c</wp:category_nicename><wp:cat_name>C</wp:cat_name></wp:category>",
        "<wp:tag><wp:term_id>2</wp:term_id><wp:tag_slug>t</wp:tag_slug><wp:tag_name>T</wp:tag_name></wp:tag>",
        &first,
        &item(2, "post", "D2", ""),
        &menu,
        "</channel></rss>",
    ]
    .concat();
    let wxr = wxr::parse(file.as_bytes()).unwrap();
    let post = |n: u32, answer: &str| {
        format!(
            "post_type_exists\tpost\t=>\t1\npost_exists\tT{n}\t\tD{n}\tpost\t=>\t0\n\
             sanitize_user\t\t=>\t\nget_current_user_id\t=>\t1\n\
             wp_insert_post\timport_id={n}\tpost_author=1\tpost_date=D{n}\tpost_date_gmt=\t\
             post_content=\tpost_excerpt=\tpost_title=T{n}\tpost_status=publish\tpost_name=\t\
             comment_status=\tping_status=\tguid=\tpost_parent=0\tmenu_order=0\tpost_type=post\t\
             post_password=\t=>\t{answer}\n"
        )
    };
    let trace = [
        "sanitize_user\tal\t=>\tal\n",
        "get_current_user_id\t=>\t1\n".repeat(2).as_str(),
        "term_exists\tc\tcategory\t=>\t\\N\n",
        "wp_insert_category\tcategory_nicename=c\tcategory_parent=0\tcat_name=C\t\
         category_description=\t=>\t\\N\n",
        "term_exists\tt\tpost_tag\t=>\t3\n",
        post(1, "5").as_str(),
        "wp_insert_comment\tcomment_post_ID=5\tcomment_author=q\\\\'\tcomment_author_email=q\\\\'\t\
         comment_author_IP=q\\\\'\tcomment_author_url=q\\\\'\tcomment_date=q\\\\'\tcomment_date_gmt=q\\\\'\t\
         comment_content=q\\\\'\tcomment_approved=q\\\\'\tcomment_type=q\\\\'\tcomment_parent=q\\\\'\t=>\t\\N\n",
        "add_post_meta\t5\t_edit_last\ti:1;\n",
        post(2, "\\N").as_str(),
        "post_type_exists\tnav_menu_item\t=>\t1\nterm_exists\tm\tnav_menu\t=>\t9\n",
        "wp_update_nav_menu_item\t9\tmenu-item-object-id=\\N\tmenu-item-object=\\N\t\
         menu-item-parent-id=\\N\tmenu-item-position=0\tmenu-item-type=custom\tmenu-item-title=T3\t\
         menu-item-url=\\N\tmenu-item-description=\tmenu-item-attr-title=\tmenu-item-target=\\N\t\
         menu-item-classes=\\N\tmenu-item-xfn=\\N\tmenu-item-status=publish\t=>\t\\N\n",
    ]
    .concat();
    let form = [AuthorForm {
        login: "al".into(),
        user_map: "0".into(),
        user_new: String::new(),
    }];
    let options = Options {
        create_users: false,
        ..FETCH
    };
    let mut replay = Replay::calls(&trace);
    import::import(&mut replay, &wxr, &options, &form).unwrap();
    replay.finish("failures");
}

#[test]
fn authors_without_entries_come_from_creators_once() {
    let file = format!(
        "{HEAD}{}{}{}</channel></rss>",
        item(1, "post", "", "<dc:creator>a</dc:creator>"),
        item(2, "post", "", ""),
        item(3, "post", "", "<dc:creator>a</dc:creator>"),
    )
    .replace(
        "<rss ",
        "<rss xmlns:dc=\"http://purl.org/dc/elements/1.1/\" ",
    );
    let wxr = wxr::parse(file.as_bytes()).unwrap();
    let trace = "sanitize_user\ta\t=>\ta\nsanitize_user\t\t=>\t\nsanitize_user\ta\t=>\ta\n";
    let mut replay = Replay::calls(trace);
    let authors = import::authors(&mut replay, &wxr);
    replay.finish("authors");
    let logins: Vec<&str> = authors.iter().map(|a| a.login.as_str()).collect();
    assert_eq!(logins, ["a"]);
}

#[test]
fn url_rewriting_is_refused_when_the_file_names_its_site() {
    let options = Options {
        rewrite_urls: true,
        ..FETCH
    };
    let named =
        format!("{HEAD}<wp:base_site_url>http://old.example/</wp:base_site_url></channel></rss>");
    let wxr = wxr::parse(named.as_bytes()).unwrap();
    assert_eq!(
        import::import(&mut Replay::calls(""), &wxr, &options, &[]),
        Err(Refused::RewriteUrls)
    );
    let unnamed = wxr::parse(format!("{HEAD}</channel></rss>").as_bytes()).unwrap();
    assert_eq!(
        import::import(&mut Replay::calls(""), &unnamed, &options, &[]),
        Ok(())
    );
}

#[test]
fn unread_meta_and_menu_classes_are_refused_before_anything_is_written() {
    let terms = "<wp:category><wp:category_nicename>c</wp:category_nicename></wp:category>\
                 <wp:tag><wp:tag_slug>t</wp:tag_slug></wp:tag>\
                 <wp:term><wp:term_slug>u</wp:term_slug></wp:term>";
    let comment = "<wp:comment><wp:commentmeta><wp:meta_key>refs</wp:meta_key>\
                   <wp:meta_value>a:2:{i:0;i:1;i:1;R:2;}</wp:meta_value></wp:commentmeta></wp:comment>";
    let file = format!(
        "{HEAD}{terms}{}</channel></rss>",
        item(1, "post", "", comment)
    );
    let wxr = wxr::parse(file.as_bytes()).unwrap();
    let refused = import::import(&mut Replay::calls(""), &wxr, &FETCH, &[]);
    assert_eq!(refused, Err(Refused::Meta("refs".into())));
    let menu = item(
        2,
        "nav_menu_item",
        "",
        &format!(
            "{}{}",
            meta("_menu_item_classes", "a"),
            meta("_menu_item_classes", "d:1.5;")
        ),
    );
    let wxr = wxr::parse(format!("{HEAD}{menu}</channel></rss>").as_bytes()).unwrap();
    let refused = import::import(&mut Replay::calls(""), &wxr, &FETCH, &[]);
    assert_eq!(refused, Err(Refused::MenuClasses("d:1.5;".into())));
}
