// SPDX-License-Identifier: AGPL-3.0-or-later

//! The theme's PHP templates, file for file, printing what PHP prints in
//! the order it prints it: the page's frame from the askama templates of
//! the same name, the rest from the structure functions and host tags.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use askama::Template;
use hyscribe_sdk::page::{self, Html};
use hyscribe_sdk::{Value, auth, i18n, json, template};

use crate::php::Php;
use crate::setup;
use crate::site::{Site, php_bool};
use crate::structure::{self, fire};
use crate::{
    Made, bytes, esc_html, esc_url, filter, filter_text, get, is, php_string, text, tr, tr_x, why,
};

/// Renders the theme's template `file`.
pub(crate) fn render(file: &str) -> Made {
    let site = Site::load()?;
    match file {
        "header.php" => header(&site),
        "footer.php" => footer(&site),
        "index.php" => listing(&site, "index"),
        "archive.php" => listing(&site, "archive"),
        "search.php" => listing(&site, "search"),
        "single.php" => singular(&site, "single"),
        "page.php" => singular(&site, "page"),
        "404.php" => not_found(&site),
        "content.php" => content(&site, Kind::Listed),
        "content-single.php" => content(&site, Kind::Single),
        "content-page.php" => content(&site, Kind::Page),
        "content-404.php" => content_404(&site),
        "no-results.php" => no_results(&site),
        "sidebar.php" => structure::sidebar_file(&site, "right"),
        "sidebar-left.php" => structure::sidebar_file(&site, "left"),
        "comments.php" => comments(),
        "searchform.php" => searchform(&site),
        _ => Err(format!("{file}: not a template of the theme")),
    }
}

fn s(text: &str) -> Vec<u8> {
    text.as_bytes().to_vec()
}

/// A tag that prints markup, as askama's raw markup.
fn html(name: &str, args: &[Value]) -> Result<Html, String> {
    page::print(name, args).map_err(why)
}

/// The file a part function found, rendered; nothing for none.
fn part(found: Option<String>) -> Made {
    found.map_or(Ok(Vec::new()), |file| render(&file))
}

#[derive(Template)]
#[template(path = "header.html", block = "top")]
struct HeaderTop {
    language: Html,
    charset: Html,
    head: Html,
    body_class: Html,
}

/// `header.php`.
fn header(site: &Site) -> Made {
    let top = HeaderTop {
        language: html("language_attributes", &[])?,
        charset: html("bloginfo", &[text("charset")])?,
        head: html("wp_head", &[])?,
        body_class: html("body_class", &[])?,
    };
    // The rest first, as rendering the top runs no hook.
    let mut out = s(&site.do_microdata("body"));
    out.extend(s(">\n\t"));
    out.extend(bytes("wp_body_open", &[])?);
    out.extend(structure::before_header(site)?);
    out.extend(structure::header(site)?);
    out.extend(structure::after_header(site)?);
    out.extend(s(&format!("\n\t<div {}>\n\t\t", site.attr("page", &[]))));
    fire("generate_inside_site_container", &[]);
    out.extend(s(&format!(
        "\t\t<div {}>\n\t\t\t",
        site.attr("site-content", &[])
    )));
    fire("generate_inside_container", &[]);
    page::render(&top).map(|mut page| {
        page.extend(out);
        page
    })
}

#[derive(Template)]
#[template(path = "footer.html", block = "bottom")]
struct FooterBottom;

/// `footer.php`.
fn footer(site: &Site) -> Made {
    let mut out = s("\n\t</div>\n</div>\n\n");
    fire("generate_before_footer", &[]);
    out.extend(s(&format!("\n<div {}>\n\t", site.attr("footer", &[]))));
    fire("generate_before_footer_content", &[]);
    out.extend(structure::footer(site)?);
    fire("generate_after_footer_content", &[]);
    out.extend(s("</div>\n\n"));
    out.extend(structure::after_footer(site));
    out.extend(bytes("wp_footer", &[])?);
    page::render(&FooterBottom).map(|bottom| {
        out.extend(bottom);
        out
    })
}

/// The opening of a main template, after `get_header()`.
fn main_open(site: &Site) -> Made {
    let mut out = part(template::get_header(None, &[]))?;
    out.extend(s(&format!(
        "\n\t<div {}>\n\t\t<main {}>\n\t\t\t",
        site.attr("content", &[]),
        site.attr("main", &[])
    )));
    fire("generate_before_main_content", &[]);
    Ok(out)
}

/// The closing of a main template: the sidebars and `get_footer()`.
fn main_close(site: &Site, mut out: Vec<u8>) -> Made {
    fire("generate_after_main_content", &[]);
    out.extend(s("\t\t</main>\n\t</div>\n\n\t"));
    let (left, right) = structure::sidebars(site);
    if left {
        out.extend(part(template::get_sidebar(Some("left"), &[]))?);
    }
    if right {
        out.extend(part(template::get_sidebar(None, &[]))?);
    }
    out.extend(part(template::get_footer(None, &[]))?);
    Ok(out)
}

/// `generate_has_default_loop()`.
fn default_loop() -> bool {
    php_bool(&filter("generate_has_default_loop", Value::Bool(true), &[]))
}

/// `generate_do_template_part( $template )`; post formats are not served,
/// so every listed post is `content.php`.
fn template_part(name: &str) -> Made {
    fire("generate_before_do_template_part", &[text(name)]);
    let mut out = Vec::new();
    if php_bool(&filter(
        "generate_do_template_part",
        Value::Bool(true),
        &[text(name)],
    )) {
        let found = match name {
            "archive" | "index" => template::get_template_part("content", None, &[]),
            "none" => template::get_template_part("no-results", None, &[]),
            name => template::get_template_part("content", Some(name), &[]),
        };
        out.extend(part(found)?);
    }
    out.extend(structure::after_template_part(name)?);
    Ok(out)
}

/// The loop's posts, each through `template_part( $name )`.
fn each_post(name: &str) -> Made {
    let mut out = Vec::new();
    while template::have_posts() {
        template::the_post();
        out.extend(template_part(name)?);
    }
    Ok(out)
}

/// `index.php`, `archive.php` and `search.php`.
fn listing(site: &Site, name: &str) -> Made {
    let mut out = main_open(site)?;
    if default_loop() {
        if template::have_posts() {
            if name == "archive" {
                out.extend(structure::archive_title(site)?);
            }
            out.extend(structure::before_loop(site, name)?);
            out.extend(each_post(name)?);
            out.extend(structure::after_loop(site, name)?);
        } else {
            out.extend(template_part("none")?);
        }
    }
    main_close(site, out)
}

/// `single.php` and `page.php`.
fn singular(site: &Site, name: &str) -> Made {
    let mut out = main_open(site)?;
    if default_loop() {
        out.extend(each_post(name)?);
    }
    main_close(site, out)
}

/// `404.php`.
fn not_found(site: &Site) -> Made {
    let mut out = main_open(site)?;
    out.extend(template_part("404")?);
    main_close(site, out)
}

/// Which `content*.php` is printing.
#[derive(Clone, Copy, PartialEq)]
enum Kind {
    Listed,
    Single,
    Page,
}

/// `post_class()`. The host prints the classes without applying the
/// `post_class` filter to extensions' callbacks; applied here, with
/// `get_post_class()`'s `array_unique()` after it.
fn post_class() -> Made {
    let printed = String::from_utf8_lossy(&bytes("post_class", &[])?).into_owned();
    let Some(inner) = printed
        .strip_prefix("class=\"")
        .and_then(|rest| rest.strip_suffix('"'))
    else {
        return Ok(printed.into_bytes());
    };
    let classes: Vec<String> = inner.split(' ').map(String::from).collect();
    let id = crate::scalar("get_the_ID", &[])?;
    let given = crate::site::json_list(&classes);
    let filtered = filter("post_class", given, &[Value::Json("[]".into()), id]);
    let mut kept: Vec<String> = Vec::new();
    for class in crate::site::strings(&filtered) {
        if !kept.contains(&class) {
            kept.push(class);
        }
    }
    Ok(s(&format!(
        "class=\"{}\"",
        crate::esc_attr(&kept.join(" "))
    )))
}

/// `generate_show_excerpt()`.
fn show_excerpt(site: &Site) -> Result<bool, String> {
    // The host serves a post's fields to extensions through reads, not
    // the template tag.
    let content = match crate::served(hyscribe_sdk::context::get_the_id(), None)? {
        Some(id) => crate::served(
            hyscribe_sdk::reads::get_post_field("post_content", id),
            String::new(),
        )?,
        None => String::new(),
    };
    let more = content
        .find("<!--more-->")
        .map_or(Php::Bool(false), |at| Php::Int(at as i64));
    let more = Php::from_value(&filter(
        "generate_more_tag",
        crate::site::to_value(&more),
        &[],
    ));
    let mut show = site.is("post_content", "excerpt");
    if more.truthy() {
        show = false;
    }
    if site.tag("is_search") {
        show = true;
    }
    Ok(php_bool(&filter(
        "generate_show_excerpt",
        Value::Bool(show),
        &[],
    )))
}

/// `content.php`, `content-single.php` and `content-page.php`.
fn content(site: &Site, kind: Kind) -> Made {
    let id = php_string(&get("get_the_ID", &[])?);
    let lead = if kind == Kind::Listed { "" } else { "\n" };
    let mut out = s(&format!("{lead}<article id=\"post-{id}\" "));
    out.extend(post_class()?);
    out.extend(s(&format!(
        " {}>\n\t<div class=\"inside-article\">\n\t\t",
        site.do_microdata("article")
    )));
    out.extend(structure::before_content(site)?);
    let page = kind == Kind::Page;
    if structure::show_entry_header(site, page)? {
        let lead = if page { "\n" } else { "" };
        out.extend(s(&format!(
            "{lead}\t\t\t<header {}>\n\t\t\t\t",
            site.attr("entry-header", &[])
        )));
        fire(
            if page {
                "generate_before_page_title"
            } else {
                "generate_before_entry_title"
            },
            &[],
        );
        if structure::show_title(site)? {
            let (before, after) = structure::title_parameters(site)?;
            out.extend(bytes(
                "the_title",
                &[Value::Text(before), Value::Text(after)],
            )?);
        }
        match page {
            true => fire("generate_after_page_title", &[]),
            false => out.extend(structure::after_entry_title(site)?),
        }
        out.extend(s(if page {
            "\t\t\t</header>\n\n\t\t\t"
        } else {
            "\t\t\t</header>\n\t\t\t"
        }));
    }
    out.extend(structure::after_entry_header(site)?);
    let itemprop = if site.microdata_on() {
        " itemprop=\"text\""
    } else {
        ""
    };
    if kind == Kind::Listed && show_excerpt(site)? {
        out.extend(s(&format!(
            "\n\t\t\t<div class=\"entry-summary\"{itemprop}>\n\t\t\t\t"
        )));
        out.extend(setup::the_excerpt()?);
        out.extend(s("\t\t\t</div>\n\n\t\t"));
    } else {
        let indent = match kind {
            Kind::Listed => "\t\t\t",
            _ => "\t\t",
        };
        out.extend(s(&format!(
            "\n{indent}<div class=\"entry-content\"{itemprop}>\n{indent}\t"
        )));
        let before = format!("<div class=\"page-links\">{}", tr("Pages:"));
        let args = json::object(&[("before", &json::string(&before)), ("after", "\"</div>\"")]);
        let link_pages = [Value::Json(args)];
        for made in [setup::the_content(), bytes("wp_link_pages", &link_pages)] {
            out.extend(made?);
        }
        out.extend(s(&format!("{indent}</div>\n\n{indent}")));
    }
    if !page {
        out.extend(structure::after_entry_content(site)?);
    }
    fire("generate_after_content", &[]);
    out.extend(s("\t</div>\n</article>\n"));
    Ok(out)
}

/// `content-404.php`.
fn content_404(site: &Site) -> Made {
    let mut out = s("<div class=\"inside-article\">\n\n\t");
    // Never a single post here, so no featured header before the content.
    fire("generate_before_content", &[]);
    let title = filter_text(
        "generate_404_title",
        &tr("Oops! That page can&rsquo;t be found."),
    );
    out.extend(s(&format!(
        "\n\t<header {}>\n\t\t\t\t<h1 class=\"entry-title\" itemprop=\"headline\">{title}</h1>\n\t</header>\n\n\t",
        site.attr("entry-header", &[])
    )));
    out.extend(structure::after_entry_header(site)?);
    let itemprop = if site.microdata_on() {
        " itemprop=\"text\""
    } else {
        ""
    };
    let maybe = tr("It looks like nothing was found at this location. Maybe try searching?");
    out.extend(s(&format!(
        "\n\t<div class=\"entry-content\"{itemprop}>\n\t\t<p>{}</p>",
        filter_text("generate_404_text", &maybe)
    )));
    out.extend(search_form()?);
    out.extend(s("\t</div>\n\n\t"));
    fire("generate_after_content", &[]);
    out.extend(s("\n</div>\n"));
    Ok(out)
}

/// `no-results.php`.
fn no_results(site: &Site) -> Made {
    let mut out =
        s("\n<div class=\"no-results not-found\">\n\t<div class=\"inside-article\">\n\t\t");
    // Never a single post here, so no featured header before the content.
    fire("generate_before_content", &[]);
    out.extend(s(&format!(
        "\n\t\t<header {}>\n\t\t\t<h1 class=\"entry-title\">{}</h1>\n\t\t</header>\n\n\t\t",
        site.attr("entry-header", &[]),
        tr("Nothing Found")
    )));
    out.extend(structure::after_entry_header(site)?);
    out.extend(s("\n\t\t<div class=\"entry-content\">\n\n\t\t\t\t"));
    if site.tag("is_home") && auth::can("publish_posts", &[]) {
        let url = esc_url(&hyscribe_sdk::urls::admin_url("post-new.php", None).map_err(why)?)?;
        let ready = tr("Ready to publish your first post? <a href=\"%1$s\">Get started here</a>.")
            .replace("%1$s", &url);
        out.extend(s(&format!(
            "\n\t\t\t\t\t<p>\n\t\t\t\t\t\t{ready}\t\t\t\t\t</p>\n\n\t\t\t\t"
        )));
    } else {
        let sorry = match site.tag("is_search") {
            true => {
                "Sorry, but nothing matched your search terms. Please try again with some different keywords."
            }
            false => {
                "It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help."
            }
        };
        out.extend(s(&format!("\n\t\t\t\t\t<p>{}</p>\n\t\t\t\t\t", tr(sorry))));
        out.extend(search_form()?);
        out.extend(s("\n\t\t\t\t"));
    }
    out.extend(s("\n\t\t</div>\n\n\t\t"));
    fire("generate_after_content", &[]);
    out.extend(s("\t</div>\n</div>\n"));
    Ok(out)
}

/// `comments.php`; the comments themselves are core's `wp_list_comments()`
/// and `comment_form()`, as the host takes neither `generate_comment()`
/// nor GeneratePress's form fields yet.
fn comments() -> Made {
    if structure::password_required()? {
        return Ok(Vec::new());
    }
    fire("generate_before_comments", &[]);
    let mut out = s("<div id=\"comments\">\n\n\t");
    fire("generate_inside_comments", &[]);
    if is("have_comments", &[])? {
        let number = Php::from_value(&get("get_comments_number", &[])?).intval();
        let count = u64::try_from(number).unwrap_or(0);
        let format = i18n::plural_with_context(
            "%1$s thought on &ldquo;%2$s&rdquo;",
            "%1$s thoughts on &ldquo;%2$s&rdquo;",
            count,
            "comments title",
        );
        let title = php_string(&crate::scalar("get_the_title", &[])?);
        let title = esc_html(&format)
            .replace("%1$s", &format!("{number}"))
            .replace("%2$s", &title);
        let title = filter_text("generate_comment_form_title", &title);
        let heading = format!("<h2 class=\"comments-title\">{}</h2>", esc_html(&title));
        let heading = filter(
            "generate_comments_title_output",
            Value::Text(heading),
            &[text(&title), Value::Int(number)],
        );
        out.extend(s(&php_string(&heading)));
        fire("generate_below_comments_title", &[]);
        out.extend(s("\n\t\t<ol class=\"comment-list\">\n\t\t\t"));
        let args = Value::Json("{\"avatar_size\":50}".into());
        out.extend(bytes("wp_list_comments", &[args])?);
        out.extend(s("\t\t</ol><!-- .comment-list -->\n\n\t\t"));
    }
    let count = php_string(&get("get_comments_number", &[])?);
    let kind = crate::scalar("get_post_type", &[])?;
    let [open, supports] = crate::conditions([
        ("comments_open", Vec::new()),
        ("post_type_supports", alloc::vec![kind, text("comments")]),
    ])?;
    if !open && count != "0" && supports {
        out.extend(s(&format!(
            "\t\t<p class=\"no-comments\">{}</p>\n\t\t",
            esc_html(&tr("Comments are closed."))
        )));
    }
    let reply = filter_text("generate_leave_comment", &tr("Leave a Comment"));
    let args = json::object(&[("title_reply", &json::string(&reply))]);
    out.extend(bytes("comment_form", &[Value::Json(args)])?);
    out.extend(s("\n</div><!-- #comments -->\n"));
    Ok(out)
}

/// `get_search_form()`: the theme's `searchform.php`, through the host.
fn search_form() -> Made {
    template::get_search_form::<crate::GeneratePress>(&[], |_| render("searchform.php"))
}

/// `searchform.php`.
fn searchform(site: &Site) -> Made {
    let label = filter_text("generate_search_label", &tr_x("Search for:", "label"));
    let placeholder = filter_text(
        "generate_search_placeholder",
        &tr_x("Search &hellip;", "placeholder"),
    );
    let query = php_string(&crate::scalar("get_search_query", &[])?);
    let button = filter_text("generate_search_button", &tr_x("Search", "submit button"));
    let submit = match site.flex {
        true => format!(
            "<button class=\"search-submit\" aria-label=\"{}\">{}</button>",
            crate::esc_attr(&button),
            site.icon("search", false)
        ),
        false => format!("<input type=\"submit\" class=\"search-submit\" value=\"{button}\">"),
    };
    Ok(s(&format!(
        "<form method=\"get\" class=\"search-form\" action=\"{}\">\n\t<label>\n\t\t<span class=\"screen-reader-text\">{label}</span>\n\t\t<input type=\"search\" class=\"search-field\" placeholder=\"{}\" value=\"{}\" name=\"s\" title=\"{}\">\n\t</label>\n\t{submit}</form>\n",
        esc_url(&structure::home()?)?,
        crate::esc_attr(&placeholder),
        crate::esc_attr(&query),
        crate::esc_attr(&label)
    )))
}
