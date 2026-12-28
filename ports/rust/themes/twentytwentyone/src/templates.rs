// SPDX-License-Identifier: AGPL-3.0-or-later

//! The theme's PHP templates, file for file: each computes what it prints
//! in PHP's order of calls and renders the blocks of its askama template
//! of the same path, with the template parts, the theme's template tags
//! and what host tags print whole in between, as PHP prints them. Where
//! PHP asks a tag twice for the same answer, it is asked once.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use askama::Template;
use hyscribe_sdk::page::{self, Html, Text};
use hyscribe_sdk::{Value, attachments, hooks, i18n, json, options, template};

use crate::members::{member, number};
use crate::tags::{self, Made, filled};
use crate::{
    TwentyTwentyOne, bytes, bytes_value, esc_html__, get, is, mod_or, php_string, text, the_title,
    truthy, why,
};

mod parts;
#[cfg(test)]
pub(crate) use parts::first;

/// Renders the theme's template `file`.
pub(crate) fn render(file: &str) -> Made {
    match file {
        "header.php" => header(),
        "footer.php" => footer(),
        "index.php" => index(),
        "single.php" => looped(single_post),
        "page.php" => looped(page_post),
        "archive.php" => archive(),
        "search.php" => search(),
        "404.php" => not_found(),
        "image.php" => looped(image_post),
        "comments.php" => comments(),
        "searchform.php" => searchform(&Value::Null),
        _ => parts::render(file),
    }
}

/// A block of a template that takes no value.
macro_rules! fixed {
    ($path:tt, $block:tt) => {{
        #[derive(Template)]
        #[template(path = $path, block = $block)]
        struct Fixed;
        page::render(&Fixed)
    }};
}
use fixed;

/// A tag that prints markup, which every host serves.
pub(crate) fn html(name: &str, args: &[Value]) -> Result<Html, String> {
    page::print(name, args).map_err(why)
}

/// `get_search_form()`, which includes the theme's `searchform.php`.
pub(crate) fn search_form() -> Made {
    template::get_search_form::<TwentyTwentyOne>(&[], searchform)
}

/// `esc_url( $url )`.
pub(crate) fn esc_url(url: &[u8]) -> Result<Text, String> {
    bytes("esc_url", &[bytes_value(url)]).map(Text)
}

/// The file a part function found, rendered; nothing for none.
fn part(found: Option<String>) -> Made {
    found.map_or(Ok(Vec::new()), |file| render(&file))
}

/// `get_template_part( $slug, $name )`, rendered.
pub(crate) fn template_part(slug: &str, name: Option<&str>) -> Made {
    part(template::get_template_part(slug, name, &[]))
}

/// A name for `get_template_part()` from a value: a string only.
pub(crate) fn name_of(value: &Value) -> Option<&str> {
    value.text().filter(|name| !name.is_empty())
}

/// What `pieces` print, one after the other; the first that failed.
pub(crate) fn concat(pieces: impl IntoIterator<Item = Made>) -> Made {
    let pieces: Result<Vec<Vec<u8>>, String> = pieces.into_iter().collect();
    pieces.map(|pieces| pieces.concat())
}

/// A format of one `%s`, split around it.
pub(crate) fn around(format: &str) -> (String, String) {
    let (before, after) = format.split_once("%s").unwrap_or((format, ""));
    (before.into(), after.into())
}

/// `get_the_ID()`, as `the_ID()` prints it.
pub(crate) fn the_id() -> Result<String, String> {
    get("get_the_ID", &[]).map(|id| php_string(&id))
}

/// The `wp_link_pages()` of the theme's templates.
pub(crate) fn link_pages() -> Made {
    let before = format!(
        "<nav class=\"page-links\" aria-label=\"{}\">",
        esc_html__("Page")
    );
    let args = json::object(&[
        ("before", &json::string(&before)),
        ("after", "\"</nav>\""),
        ("pagelink", &json::string(&esc_html__("Page %"))),
    ]);
    bytes("wp_link_pages", &[Value::Json(args)])
}

/// `true === get_theme_mod( 'display_title_and_tagline', true )`.
pub(crate) fn shows_title() -> Result<bool, String> {
    Ok(mod_or("display_title_and_tagline", Value::Bool(true))? == Value::Bool(true))
}

/// `get_option( $name )`'s truthiness.
pub(crate) fn option_on(name: &str) -> Result<bool, String> {
    let option = options::get(name).map_err(why)?;
    Ok(option.as_ref().is_some_and(truthy))
}

#[derive(Template)]
#[template(path = "header.html", block = "top")]
struct HeaderTop {
    language: Html,
    html_classes: Option<String>,
    charset: Html,
    head: Html,
    body_class: Html,
    body_open: Html,
    skip: String,
}

/// `twentytwentyone_the_html_classes()`'s classes, if any.
fn html_classes() -> Option<String> {
    let classes = hooks::filter::<TwentyTwentyOne>("twentytwentyone_html_classes", text(""), &[]);
    truthy(&classes).then(|| php_string(&classes))
}

fn header() -> Made {
    let top = HeaderTop {
        language: html("language_attributes", &[])?,
        html_classes: html_classes(),
        charset: html("bloginfo", &[text("charset")])?,
        head: html("wp_head", &[])?,
        body_class: html("body_class", &[])?,
        body_open: html("wp_body_open", &[])?,
        skip: i18n::translate("Skip to content"),
    };
    concat([
        page::render(&top),
        template_part("template-parts/header/site-header", None),
        fixed!("header.html", "bottom"),
    ])
}

/// What the footer's site name is.
enum SiteName {
    Logo(Html),
    Plain(Html),
    Link(Text, Html),
    Hidden,
}

#[derive(Template)]
#[template(path = "footer.html", block = "name")]
struct FooterName {
    menu: Option<Html>,
    secondary: String,
    name: SiteName,
}

#[derive(Template)]
#[template(path = "footer.html", block = "bottom")]
struct FooterBottom {
    powered_before: String,
    wordpress: Text,
    powered_after: String,
    footer: Html,
}

/// The footer menu's `wp_nav_menu()` arguments.
const FOOTER_MENU: &str = r#"{"theme_location":"footer","items_wrap":"%3$s","container":false,"depth":1,"link_before":"<span>","link_after":"</span>","fallback_cb":false}"#;

fn site_name() -> Result<SiteName, String> {
    if is("has_custom_logo", &[])? {
        return html("the_custom_logo", &[]).map(SiteName::Logo);
    }
    let named = filled(&bytes("get_bloginfo", &[text("name")])?);
    if !(named && truthy(&mod_or("display_title_and_tagline", Value::Bool(true))?)) {
        return Ok(SiteName::Hidden);
    }
    if is("is_front_page", &[])? && !is("is_paged", &[])? {
        return html("bloginfo", &[text("name")]).map(SiteName::Plain);
    }
    let home = esc_url(&bytes("home_url", &[text("/")])?)?;
    html("bloginfo", &[text("name")]).map(|name| SiteName::Link(home, name))
}

fn footer() -> Made {
    let top = fixed!("footer.html", "top");
    let widgets = template_part("template-parts/footer/footer-widgets", None);
    let menu = match is("has_nav_menu", &[text("footer")])? {
        true => Some(html("wp_nav_menu", &[Value::Json(FOOTER_MENU.into())])?),
        false => None,
    };
    let name = page::render(&FooterName {
        menu,
        secondary: i18n::translate("Secondary menu"),
        name: site_name()?,
    });
    let privacy = [text("<div class=\"privacy-policy\">"), text("</div>")];
    let privacy = bytes("the_privacy_policy_link", &privacy)?;
    let (powered_before, powered_after) = around(&i18n::translate("Proudly powered by %s."));
    let bottom = FooterBottom {
        powered_before,
        wordpress: esc_url(i18n::translate("https://wordpress.org/").as_bytes())?,
        powered_after,
        footer: html("wp_footer", &[])?,
    };
    concat([top, widgets, name, Ok(privacy), page::render(&bottom)])
}

/// The loop's posts, each `get_template_part( $slug, $name )` with
/// `glue` before and after it.
fn posts(slug: &str, name: impl Fn() -> Result<Value, String>, glue: (&[u8], &[u8])) -> Made {
    let mut page = Vec::new();
    while template::have_posts() {
        page.extend(glue.0);
        template::the_post();
        let name = name()?;
        page.extend(template_part(slug, name_of(&name))?);
        page.extend(glue.1);
    }
    Ok(page)
}

/// `get_theme_mod( 'display_excerpt_or_full_post', 'excerpt' )`.
fn excerpt_or_full() -> Result<Value, String> {
    mod_or("display_excerpt_or_full_post", text("excerpt"))
}

fn header_part() -> Made {
    part(template::get_header(None, &[]))
}

fn footer_part() -> Made {
    part(template::get_footer(None, &[]))
}

fn index() -> Made {
    let header = header_part()?;
    let titled = is("is_home", &[])?
        && !is("is_front_page", &[])?
        && truthy(&get("single_post_title", &[text(""), Value::Bool(false)])?);
    let title = match titled {
        true => concat([
            fixed!("index.html", "title"),
            bytes("single_post_title", &[]),
            fixed!("index.html", "titled"),
        ])?,
        false => Vec::new(),
    };
    let line = || Ok(b"\n".to_vec());
    let posts = match template::have_posts() {
        true => concat([
            posts(
                "template-parts/content/content",
                excerpt_or_full,
                (b"", b""),
            ),
            tags::posts_navigation(),
        ]),
        false => template_part("template-parts/content/content-none", None),
    };
    concat([Ok(header), line(), Ok(title), line(), posts, footer_part()])
}

/// `comments_template()` where comments are open or there are some: the
/// host sets the post's comments up and names the file to render, none
/// when the page shows no comments.
fn comments_template() -> Made {
    let count = get("get_comments_number", &[])?;
    // `comments.php` prints nothing under a password not given.
    if !(is("comments_open", &[])? || truthy(&count)) || is("post_password_required", &[])? {
        return Ok(Vec::new());
    }
    match get("comments_template", &[])? {
        Value::Text(file) => render(&file),
        _ => Ok(Vec::new()),
    }
}

/// `the_post_navigation( $args )`, each argument a string.
fn post_navigation(args: &[(&str, &str)]) -> Made {
    let quoted: Vec<(&str, String)> = args.iter().map(|(k, v)| (*k, json::string(v))).collect();
    let args: Vec<(&str, &str)> = quoted.iter().map(|(k, v)| (*k, v.as_str())).collect();
    bytes("the_post_navigation", &[Value::Json(json::object(&args))])
}

/// A template of one loop: the header, `post` for each post, the footer.
fn looped(post: fn() -> Made) -> Made {
    let mut page = header_part()?;
    while template::have_posts() {
        template::the_post();
        page.extend(post()?);
    }
    page.extend(footer_part()?);
    Ok(page)
}

fn single_post() -> Made {
    let mut page = template_part("template-parts/content/content-single", None)?;
    if is("is_attachment", &[])? {
        let published = i18n::translate(
            "<span class=\"meta-nav\">Published in</span><span class=\"post-title\">%s</span>",
        );
        let published = published.replacen("%s", "%title", 1);
        page.extend(post_navigation(&[("prev_text", &published)])?);
    }
    page.extend(comments_template()?);
    let (previous, next) = tags::arrows()?;
    let next = format!(
        "<p class=\"meta-nav\">{}{next}</p><p class=\"post-title\">%title</p>",
        esc_html__("Next post")
    );
    let previous = format!(
        "<p class=\"meta-nav\">{previous}{}</p><p class=\"post-title\">%title</p>",
        esc_html__("Previous post")
    );
    page.extend(post_navigation(&[
        ("next_text", &next),
        ("prev_text", &previous),
    ])?);
    Ok(page)
}

fn page_post() -> Made {
    concat([
        template_part("template-parts/content/content-page", None),
        comments_template(),
    ])
}

#[derive(Template)]
#[template(path = "archive.html", block = "heading")]
struct ArchiveHeading {
    title: Html,
    description: Option<Html>,
}

fn archive_posts(description: &[u8]) -> Made {
    let title = [text("<h1 class=\"page-title\">"), text("</h1>")];
    let title = html("the_archive_title", &title)?;
    let description = match filled(description) {
        true => {
            let paragraphs = bytes("wpautop", &[bytes_value(description)])?;
            Some(html("wp_kses_post", &[bytes_value(&paragraphs)])?)
        }
        false => None,
    };
    let glue: (&[u8], &[u8]) = (b"\t\t\t\t", b"\t");
    concat([
        page::render(&ArchiveHeading { title, description }),
        posts("template-parts/content/content", excerpt_or_full, glue),
        Ok(b"\n\t".to_vec()),
        tags::posts_navigation(),
        Ok(b"\n".to_vec()),
    ])
}

fn archive() -> Made {
    let header = header_part()?;
    let description = bytes("get_the_archive_description", &[])?;
    let posts = match template::have_posts() {
        true => archive_posts(&description),
        false => concat([
            Ok(b"\t".to_vec()),
            template_part("template-parts/content/content-none", None),
        ]),
    };
    let line = || Ok(b"\n".to_vec());
    concat([Ok(header), line(), posts, line(), footer_part()])
}

#[derive(Template)]
#[template(path = "search.html", block = "heading")]
struct SearchHeading {
    results_before: String,
    query: Text,
    results_after: String,
    count: String,
}

fn search_posts() -> Made {
    let (results_before, results_after) = around(&i18n::translate("Results for \"%s\""));
    let query = bytes("get_search_query", &[Value::Bool(false)])?;
    let count = get("found_posts", &[])?.int().map(|found| {
        let count = i18n::plural(
            "We found %d result for your search.",
            "We found %d results for your search.",
            u64::try_from(found).unwrap_or(0),
        );
        count.replacen("%d", &format!("{found}"), 1)
    });
    let heading = SearchHeading {
        results_before,
        query: Text(query),
        results_after,
        count: count.unwrap_or_default(),
    };
    let format = || get("get_post_format", &[]);
    concat([
        page::render(&heading),
        posts("template-parts/content/content-excerpt", format, (b"", b"")),
        tags::posts_navigation(),
    ])
}

fn search() -> Made {
    let header = header_part()?;
    let posts = match template::have_posts() {
        true => search_posts(),
        false => template_part("template-parts/content/content-none", None),
    };
    concat([Ok(header), posts, footer_part()])
}

#[derive(Template)]
#[template(path = "404.html", block = "top")]
struct NotFound {
    nothing: String,
    maybe: String,
}

fn not_found() -> Made {
    let header = header_part()?;
    let found = NotFound {
        nothing: i18n::translate("Nothing here"),
        maybe: i18n::translate(
            "It looks like nothing was found at this location. Maybe try a search?",
        ),
    };
    let form = search_form()?;
    concat([
        Ok(header),
        page::render(&found),
        Ok(form),
        fixed!("404.html", "bottom"),
        footer_part(),
    ])
}

#[derive(Template)]
#[template(path = "image.html", block = "top")]
struct ImageTop {
    id: String,
    post_class: Html,
}

#[derive(Template)]
#[template(path = "image.html", block = "caption")]
struct ImageCaption {
    caption: Option<Html>,
}

/// `Published in %s` and the attachment's parent.
#[derive(Template)]
#[template(path = "image.html", block = "parent")]
struct ImageParent {
    before: String,
    url: Text,
    title: Text,
    after: String,
}

#[derive(Template)]
#[template(path = "image.html", block = "bottom")]
struct ImageBottom {
    id: String,
}

/// The attachment's caption through `wp_kses_post()`, none when empty.
fn kept_caption() -> Result<Option<Html>, String> {
    let caption = bytes("wp_get_attachment_caption", &[])?;
    match filled(&caption) {
        true => html("wp_kses_post", &[bytes_value(&caption)]).map(Some),
        false => Ok(None),
    }
}

#[derive(Template)]
#[template(path = "image.html", block = "full")]
struct FullSize {
    label: String,
    url: Text,
    width: u64,
    height: u64,
}

/// The link to the attachment's file, of the sizes in its `metadata`.
pub(crate) fn full_size_link(metadata: &str) -> Made {
    let id = get("get_the_ID", &[])?.int().unwrap_or(0);
    let url = attachments::url(u64::try_from(id).unwrap_or(0)).map_err(why)?;
    page::render(&FullSize {
        label: i18n::translate_with_context("Full size", "Used before full size attachment link."),
        url: esc_url(url.unwrap_or_default().as_bytes())?,
        width: number(metadata, "width"),
        height: number(metadata, "height"),
    })
}

/// The footer of an attachment's page: its parent, or its edit link.
fn image_footer() -> Made {
    let parent = get("wp_get_post_parent_id", &[])?;
    let mut page = match truthy(&parent) {
        true => {
            let (before, after) = around(&esc_html__("Published in %s"));
            let url = esc_url(&bytes("get_the_permalink", core::slice::from_ref(&parent))?)?;
            let title = Text(bytes("get_the_title", core::slice::from_ref(&parent))?);
            page::render(&ImageParent {
                before,
                url,
                title,
                after,
            })
        }
        false => tags::edit_post_link("</span>"),
    }?;
    if let Value::Json(metadata) = get("wp_get_attachment_metadata", &[])? {
        page.extend(full_size_link(&metadata)?);
    }
    if truthy(&parent) {
        page.extend(tags::edit_post_link("</span><br>")?);
    }
    Ok(page)
}

fn image_post() -> Made {
    let the_id = get("get_the_ID", &[])?;
    let id = php_string(&the_id);
    let post_class = html("post_class", &[])?;
    let title = the_title("<h1 class=\"entry-title\">", "</h1>")?;
    let size =
        hooks::filter::<TwentyTwentyOne>("twenty_twenty_one_attachment_size", text("full"), &[]);
    let image = bytes("wp_get_attachment_image", &[the_id, size])?;
    let top = ImageTop {
        id: id.clone(),
        post_class,
    };
    let caption = kept_caption()?;
    concat([
        page::render(&top),
        Ok(title),
        fixed!("image.html", "titled"),
        Ok(image),
        page::render(&ImageCaption { caption }),
        bytes("the_content", &[]).map(described),
        link_pages(),
        fixed!("image.html", "contents"),
        image_footer(),
        page::render(&ImageBottom { id }),
        comments_template(),
    ])
}

/// An image's description, without the picture `prepend_attachment()` puts
/// before it, which WordPress leaves out of an attachment's own template.
pub(crate) fn described(content: Vec<u8>) -> Vec<u8> {
    let whole = String::from_utf8_lossy(&content);
    let rest = whole
        .strip_prefix("<p class=\"attachment\">")
        .and_then(|content| content.split_once("</p>\n"))
        .map(|(_, rest)| rest.as_bytes().to_vec());
    rest.unwrap_or(content)
}

/// The comments' title and list, where there are comments.
struct CommentList {
    title: String,
    comments: Html,
}

/// What follows the comments' pagination.
struct CommentsEnd {
    open: bool,
    closed: String,
}

#[derive(Template)]
#[template(path = "comments.html", block = "comments")]
struct Comments {
    avatars: bool,
    list: Option<CommentList>,
}

#[derive(Template)]
#[template(path = "comments.html", block = "bottom")]
struct CommentsBottom {
    list: Option<CommentsEnd>,
    form: Html,
}

/// `number_format_i18n( $number )` of a whole number in English.
fn number_format_i18n(n: u64) -> String {
    let digits = format!("{n}");
    let mut out = String::new();
    for (at, digit) in digits.chars().enumerate() {
        if at > 0 && (digits.len() - at) % 3 == 0 {
            out.push(',');
        }
        out.push(digit);
    }
    out
}

fn comment_list(count: &Value) -> Result<CommentList, String> {
    let title = match *count == text("1") {
        true => i18n::translate("1 comment"),
        false => {
            let n = php_string(count).parse::<u64>().unwrap_or(0);
            let title = i18n::plural_with_context("%s comment", "%s comments", n, "Comments title");
            title.replacen("%s", &number_format_i18n(n), 1)
        }
    };
    let list = r#"{"avatar_size":60,"style":"ol","short_ping":true}"#;
    let comments = html("wp_list_comments", &[Value::Json(list.into())])?;
    Ok(CommentList { title, comments })
}

/// `the_comments_pagination()` of the theme's `comments.php`.
fn comments_pagination() -> Made {
    let (previous, next) = tags::arrows()?;
    let previous = format!(
        "{previous} <span class=\"nav-prev-text\">{}</span>",
        esc_html__("Older comments")
    );
    let next = format!(
        "<span class=\"nav-next-text\">{}</span> {next}",
        esc_html__("Newer comments")
    );
    let page = json::string(&format!("{} ", esc_html__("Page")));
    let args = json::object(&[
        ("before_page_number", &page),
        ("mid_size", "0"),
        ("prev_text", &json::string(&previous)),
        ("next_text", &json::string(&next)),
    ]);
    bytes("the_comments_pagination", &[Value::Json(args)])
}

fn comments() -> Made {
    if is("post_password_required", &[])? {
        return Ok(Vec::new());
    }
    let count = get("get_comments_number", &[])?;
    let avatars = option_on("show_avatars")?;
    let (list, pagination, end) = match is("have_comments", &[])? {
        true => {
            let (list, pagination) = (comment_list(&count)?, comments_pagination()?);
            let end = CommentsEnd {
                open: is("comments_open", &[])?,
                closed: i18n::translate("Comments are closed."),
            };
            (Some(list), pagination, Some(end))
        }
        false => (None, Vec::new(), None),
    };
    let args = json::object(&[
        ("title_reply", &json::string(&esc_html__("Leave a comment"))),
        (
            "title_reply_before",
            r#""<h2 id=\"reply-title\" class=\"comment-reply-title\">""#,
        ),
        ("title_reply_after", r#""</h2>""#),
    ]);
    let form = html("comment_form", &[Value::Json(args)])?;
    concat([
        page::render(&Comments { avatars, list }),
        Ok(pagination),
        page::render(&CommentsBottom { list: end, form }),
    ])
}

#[derive(Template)]
#[template(path = "searchform.html", block = "form")]
struct SearchForm {
    aria_label: Option<String>,
    home: Text,
    id: Text,
    search: String,
    query: Html,
    submit: String,
}

/// `searchform.php` with the `$args` of `get_search_form()`.
pub(crate) fn searchform(args: &Value) -> Made {
    let label = match args {
        Value::Json(args) => member(args, "aria_label"),
        _ => String::new(),
    };
    let id = bytes("wp_unique_id", &[text("search-form-")])?;
    let form = SearchForm {
        aria_label: filled(label.as_bytes()).then_some(label),
        home: esc_url(&bytes("home_url", &[text("/")])?)?,
        id: Text(id),
        search: i18n::translate("Search&hellip;"),
        query: html("get_search_query", &[])?,
        submit: i18n::translate_with_context("Search", "submit button"),
    };
    page::render(&form)
}
