// SPDX-License-Identifier: AGPL-3.0-or-later

//! The theme's template parts under `template-parts/`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use askama::Template;
use hyscribe_sdk::page::{self, Html, Text};
use hyscribe_sdk::{Value, auth, i18n};

use super::{
    around, concat, esc_url, html, link_pages, name_of, option_on, shows_title, template_part,
    the_id,
};
use crate::tags::{self, Made, filled};
use crate::{bytes, bytes_value, continue_reading_text, get, icons, is, text};

/// Renders the template part `file`.
pub(crate) fn render(file: &str) -> Made {
    match file {
        "template-parts/header/site-header.php" => site_header(),
        "template-parts/header/site-branding.php" => site_branding(),
        "template-parts/header/site-nav.php" => site_nav(),
        "template-parts/header/entry-header.php" => bytes(
            "the_title",
            &[text("<h1 class=\"entry-title\">"), text("</h1>")],
        ),
        "template-parts/header/excerpt-header.php" => excerpt_header(),
        "template-parts/footer/footer-widgets.php" => footer_widgets(),
        "template-parts/content/content.php" => content(),
        "template-parts/content/content-single.php" => content_single(),
        "template-parts/content/content-page.php" => content_page(),
        "template-parts/content/content-excerpt.php" => content_excerpt(),
        "template-parts/content/content-none.php" => content_none(),
        "template-parts/post/author-bio.php" => author_bio(),
        "template-parts/excerpt/excerpt.php" => bytes("the_excerpt", &[]),
        "template-parts/excerpt/excerpt-aside.php"
        | "template-parts/excerpt/excerpt-status.php" => bytes("the_content", &[]),
        "template-parts/excerpt/excerpt-link.php" => excerpt_or("core/paragraph", "the_content"),
        "template-parts/excerpt/excerpt-chat.php" => excerpt_or("core/paragraph", "the_excerpt"),
        "template-parts/excerpt/excerpt-gallery.php" => excerpt_or("core/gallery", "the_excerpt"),
        "template-parts/excerpt/excerpt-image.php" => image_excerpt(),
        "template-parts/excerpt/excerpt-quote.php" => quote_excerpt(),
        // Both print a block whichever they find.
        "template-parts/excerpt/excerpt-audio.php" | "template-parts/excerpt/excerpt-video.php" => {
            Err(FIRST_BLOCK.into())
        }
        _ => Err(format!("no template {file}")),
    }
}

/// What a part that prints a post's first block needs.
pub(crate) const FIRST_BLOCK: &str = "twenty_twenty_one_print_first_instance_of_block() needs parse_blocks() and render_block() over arrays, which the SDK does not read yet";

#[derive(Template)]
#[template(path = "template-parts/header/site-header.html", block = "top")]
struct SiteHeaderTop {
    classes: String,
}

#[derive(Template)]
#[template(path = "template-parts/header/site-header.html", block = "bottom")]
struct SiteHeaderBottom;

fn site_header() -> Made {
    let mut classes = String::from("site-header");
    if is("has_custom_logo", &[])? {
        classes.push_str(" has-logo");
    }
    if shows_title()? {
        classes.push_str(" has-title-and-tagline");
    }
    if is("has_nav_menu", &[text("primary")])? {
        classes.push_str(" has-menu");
    }
    concat([
        page::render(&SiteHeaderTop { classes }),
        template_part("template-parts/header/site-branding", None),
        Ok(b"\t".to_vec()),
        template_part("template-parts/header/site-nav", None),
        page::render(&SiteHeaderBottom),
    ])
}

/// How the site's title is shown.
enum Title {
    Front(Text),
    FrontLink(Text, Text),
    Link(Text, Text),
    None,
}

#[derive(Template)]
#[template(path = "template-parts/header/site-branding.html", block = "branding")]
struct SiteBranding {
    logo: Option<Html>,
    show_title: bool,
    class: &'static str,
    title: Title,
    description: Option<Html>,
}

/// The site's title, `name`, as the branding shows it.
fn title(name: Vec<u8>) -> Result<Title, String> {
    if !filled(&name) {
        return Ok(Title::None);
    }
    let front = is("is_front_page", &[])?;
    if front && !is("is_paged", &[])? {
        return Ok(Title::Front(Text(name)));
    }
    let home = esc_url(&bytes("home_url", &[text("/")])?)?;
    Ok(match front && !is("is_home", &[])? {
        true => Title::FrontLink(home, Text(name)),
        false => Title::Link(home, Text(name)),
    })
}

fn site_branding() -> Made {
    let name = bytes("get_bloginfo", &[text("name")])?;
    let description = bytes("get_bloginfo", &[text("description"), text("display")])?;
    let show_title = shows_title()?;
    let logo = match is("has_custom_logo", &[])? {
        true => Some(html("the_custom_logo", &[])?),
        false => None,
    };
    let title = title(name)?;
    // PHP echoes the tagline as it is, so it is asked again as markup.
    let description = filled(&description) && show_title;
    let description =
        description.then(|| html("get_bloginfo", &[text("description"), text("display")]));
    description.transpose().and_then(|description| {
        page::render(&SiteBranding {
            logo,
            show_title,
            class: if show_title {
                "site-title"
            } else {
                "screen-reader-text"
            },
            title,
            description,
        })
    })
}

/// The primary menu's button labels.
struct Nav {
    label: String,
    open: String,
}

#[derive(Template)]
#[template(path = "template-parts/header/site-nav.html", block = "top")]
struct SiteNavTop {
    nav: Option<Nav>,
}

#[derive(Template)]
#[template(path = "template-parts/header/site-nav.html", block = "middle")]
struct SiteNavMiddle {
    close: String,
}

#[derive(Template)]
#[template(path = "template-parts/header/site-nav.html", block = "bottom")]
struct SiteNavBottom {
    menu: Html,
}

/// The primary menu's `wp_nav_menu()` arguments.
const PRIMARY_MENU: &str = r#"{"theme_location":"primary","menu_class":"menu-wrapper","container_class":"primary-menu-container","items_wrap":"<ul id=\"primary-menu-list\" class=\"%2$s\">%3$s</ul>","fallback_cb":false}"#;

fn site_nav() -> Made {
    if !is("has_nav_menu", &[text("primary")])? {
        return page::render(&SiteNavTop { nav: None });
    }
    let nav = Nav {
        label: i18n::translate("Primary menu"),
        open: i18n::translate("Menu"),
    };
    let close = i18n::translate("Close");
    let menu = html("wp_nav_menu", &[Value::Json(PRIMARY_MENU.into())])?;
    concat([
        page::render(&SiteNavTop { nav: Some(nav) }),
        Ok(icons::ui("menu", 24).into_bytes()),
        page::render(&SiteNavMiddle { close }),
        Ok(icons::ui("close", 24).into_bytes()),
        page::render(&SiteNavBottom { menu }),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/header/excerpt-header.html", block = "top")]
struct ExcerptHeaderTop {
    title: Html,
}

#[derive(Template)]
#[template(path = "template-parts/header/excerpt-header.html", block = "bottom")]
struct ExcerptHeaderBottom;

/// `the_title()` linked to the post, as an excerpt or archive shows it.
fn linked_title() -> Result<Html, String> {
    let url = esc_url(&bytes("get_permalink", &[])?)?;
    let before = format!(
        "<h2 class=\"entry-title default-max-width\"><a href=\"{}\">",
        String::from_utf8_lossy(&url.0)
    );
    html("the_title", &[text(&before), text("</a></h2>")])
}

/// Whether the post is an aside or a status, which show no title.
fn untitled_format() -> Result<bool, String> {
    let format = get("get_post_format", &[])?;
    Ok(format == text("aside") || format == text("status"))
}

fn excerpt_header() -> Made {
    if untitled_format()? {
        return Ok(Vec::new());
    }
    let title = linked_title()?;
    concat([
        page::render(&ExcerptHeaderTop { title }),
        tags::post_thumbnail(),
        page::render(&ExcerptHeaderBottom),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/footer/footer-widgets.html", block = "widgets")]
struct FooterWidgets {
    sidebar: Html,
}

fn footer_widgets() -> Made {
    if !is("is_active_sidebar", &[text("sidebar-1")])? {
        return Ok(Vec::new());
    }
    let sidebar = html("dynamic_sidebar", &[text("sidebar-1")])?;
    page::render(&FooterWidgets { sidebar })
}

#[derive(Template)]
#[template(path = "template-parts/content/content.html", block = "top")]
struct ContentTop {
    id: String,
    post_class: Html,
    title: Html,
}

#[derive(Template)]
#[template(path = "template-parts/content/content.html", block = "middle")]
struct ContentMiddle {
    content: Html,
    link_pages: Html,
}

#[derive(Template)]
#[template(path = "template-parts/content/content.html", block = "bottom")]
struct ContentBottom {
    id: String,
}

fn content() -> Made {
    let id = the_id()?;
    let post_class = html("post_class", &[])?;
    let title = match is("is_singular", &[])? {
        true => {
            let title = [
                text("<h1 class=\"entry-title default-max-width\">"),
                text("</h1>"),
            ];
            html("the_title", &title)?
        }
        false => linked_title()?,
    };
    let top = page::render(&ContentTop {
        id: id.clone(),
        post_class,
        title,
    });
    let thumbnail = tags::post_thumbnail()?;
    let content = html("the_content", &[text(&continue_reading_text()?)])?;
    let middle = ContentMiddle {
        content,
        link_pages: link_pages()?,
    };
    concat([
        top,
        Ok(thumbnail),
        page::render(&middle),
        tags::entry_meta_footer(),
        page::render(&ContentBottom { id }),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-single.html", block = "top")]
struct SingleTop {
    id: String,
    post_class: Html,
    title: Html,
}

#[derive(Template)]
#[template(path = "template-parts/content/content-single.html", block = "middle")]
struct SingleMiddle {
    content: Html,
    link_pages: Html,
}

#[derive(Template)]
#[template(path = "template-parts/content/content-single.html", block = "footer")]
struct SingleFooter;

#[derive(Template)]
#[template(path = "template-parts/content/content-single.html", block = "bottom")]
struct SingleBottom {
    id: String,
}

/// The author's biography, but on an attachment's page:
/// `! is_singular( 'attachment' )` is the main query's `is_attachment()`.
fn single_bio() -> Made {
    match is("is_attachment", &[])? {
        true => Ok(Vec::new()),
        false => concat([
            Ok(b"\t\t".to_vec()),
            template_part("template-parts/post/author-bio", None),
            Ok(b"\t".to_vec()),
        ]),
    }
}

fn content_single() -> Made {
    let id = the_id()?;
    let post_class = html("post_class", &[])?;
    let title = html(
        "the_title",
        &[text("<h1 class=\"entry-title\">"), text("</h1>")],
    )?;
    let top = page::render(&SingleTop {
        id: id.clone(),
        post_class,
        title,
    });
    let thumbnail = tags::post_thumbnail()?;
    let middle = SingleMiddle {
        content: html("the_content", &[])?,
        link_pages: link_pages()?,
    };
    concat([
        top,
        Ok(thumbnail),
        page::render(&middle),
        tags::entry_meta_footer(),
        page::render(&SingleFooter),
        single_bio(),
        page::render(&SingleBottom { id }),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-page.html", block = "top")]
struct PageTop {
    id: String,
    post_class: Html,
}

#[derive(Template)]
#[template(
    path = "template-parts/content/content-page.html",
    block = "header_open"
)]
struct PageHeaderOpen;

#[derive(Template)]
#[template(
    path = "template-parts/content/content-page.html",
    block = "header_close"
)]
struct PageHeaderClose;

#[derive(Template)]
#[template(path = "template-parts/content/content-page.html", block = "bottom")]
struct PageBottom {
    content: Html,
    link_pages: Html,
    edit: Option<Html>,
    id: String,
}

/// A page's header: its title and thumbnail but on the front page, where
/// only a thumbnail shows.
fn page_header() -> Made {
    let pieces = if !is("is_front_page", &[])? {
        Vec::from([
            page::render(&PageHeaderOpen),
            template_part("template-parts/header/entry-header", None),
            Ok(b"\t\t\t".to_vec()),
            tags::post_thumbnail(),
            page::render(&PageHeaderClose),
        ])
    } else if is("has_post_thumbnail", &[])? {
        Vec::from([
            page::render(&PageHeaderOpen),
            tags::post_thumbnail(),
            page::render(&PageHeaderClose),
        ])
    } else {
        Vec::new()
    };
    concat(pieces)
}

fn content_page() -> Made {
    let id = the_id()?;
    let post_class = html("post_class", &[])?;
    let top = page::render(&PageTop {
        id: id.clone(),
        post_class,
    });
    let header = page_header()?;
    let content = html("the_content", &[])?;
    let link_pages = link_pages()?;
    let edit = match filled(&bytes("get_edit_post_link", &[])?) {
        true => Some(html("edit_post_link", &tags::edit_link_args("</span>")?)?),
        false => None,
    };
    let bottom = PageBottom {
        content,
        link_pages,
        edit,
        id,
    };
    concat([top, Ok(header), page::render(&bottom)])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-excerpt.html", block = "top")]
struct ExcerptTop {
    id: String,
    post_class: Html,
}

#[derive(Template)]
#[template(path = "template-parts/content/content-excerpt.html", block = "middle")]
struct ExcerptMiddle;

#[derive(Template)]
#[template(path = "template-parts/content/content-excerpt.html", block = "footer")]
struct ExcerptFooter;

#[derive(Template)]
#[template(path = "template-parts/content/content-excerpt.html", block = "bottom")]
struct ExcerptBottom;

fn content_excerpt() -> Made {
    let id = the_id()?;
    let post_class = html("post_class", &[])?;
    let top = page::render(&ExcerptTop { id, post_class });
    let format = get("get_post_format", &[])?;
    concat([
        top,
        template_part("template-parts/header/excerpt-header", name_of(&format)),
        page::render(&ExcerptMiddle),
        template_part("template-parts/excerpt/excerpt", name_of(&format)),
        page::render(&ExcerptFooter),
        tags::entry_meta_footer(),
        page::render(&ExcerptBottom),
    ])
}

/// What the page without posts offers.
enum NoneBody {
    Ready(Html),
    Search(Html),
    Other(Html),
}

#[derive(Template)]
#[template(path = "template-parts/content/content-none.html", block = "none")]
struct ContentNone {
    query: Option<Text>,
    results_before: String,
    results_after: String,
    nothing: String,
    body: NoneBody,
    sorry: String,
    seems: String,
}

/// The link to the first post: PHP fills it in after `wp_kses()`, which
/// keeps an escaped URL as it is.
fn ready() -> Result<Html, String> {
    let url = esc_url(&bytes("admin_url", &[text("post-new.php")])?)?;
    let ready =
        i18n::translate("Ready to publish your first post? <a href=\"%s\">Get started here</a>.");
    let ready = ready.replacen("%s", &String::from_utf8_lossy(&url.0), 1);
    let allowed = Value::Json(r#"{"a":{"href":[]}}"#.into());
    html("wp_kses", &[text(&ready), allowed])
}

fn content_none() -> Made {
    let (results_before, results_after) = around(&i18n::translate("Results for \"%s\""));
    let search = is("is_search", &[])?;
    let query = match search {
        true => Some(Text(bytes("get_search_query", &[Value::Bool(false)])?)),
        false => None,
    };
    let body = if is("is_home", &[])? && auth::can("publish_posts", &[]) {
        NoneBody::Ready(ready()?)
    } else if search {
        NoneBody::Search(html("get_search_form", &[])?)
    } else {
        NoneBody::Other(html("get_search_form", &[])?)
    };
    page::render(&ContentNone {
        query,
        results_before,
        results_after,
        nothing: i18n::translate("Nothing here"),
        body,
        sorry: i18n::translate(
            "Sorry, but nothing matched your search terms. Please try again with some different keywords.",
        ),
        seems: i18n::translate(
            "It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.",
        ),
    })
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "top")]
struct BioTop {
    avatars: bool,
    avatar: Html,
    by_before: String,
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "middle")]
struct BioMiddle {
    by_after: String,
    description: Html,
    link: Text,
    view_before: String,
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "bottom")]
struct BioBottom {
    view_after: String,
}

fn author_bio() -> Made {
    let description = bytes("get_the_author_meta", &[text("description")])?;
    let post_type = get("get_post_type", &[])?;
    if !filled(&description) || !is("post_type_supports", &[post_type, text("author")])? {
        return Ok(Vec::new());
    }
    let avatars = option_on("show_avatars")?;
    let id = get("get_the_author_meta", &[text("ID")])?;
    let avatar = html("get_avatar", &[id.clone(), text("85")])?;
    let (by_before, by_after) = around(&i18n::translate("By %s"));
    // PHP prints the author as it is, twice, with the same answer.
    let author = bytes("get_the_author", &[])?;
    let description = html("the_author_meta", &[text("description")])?;
    let link = esc_url(&bytes("get_author_posts_url", &[id])?)?;
    let (view_before, view_after) = around(&i18n::translate("View all of %s's posts."));
    let middle = BioMiddle {
        by_after,
        description,
        link,
        view_before,
    };
    concat([
        page::render(&BioTop {
            avatars,
            avatar,
            by_before,
        }),
        Ok(author.clone()),
        page::render(&middle),
        Ok(author),
        page::render(&BioBottom { view_after }),
    ])
}

/// `has_block( $block_name, $content )`.
fn has_block(block: &str, content: &[u8]) -> Result<bool, String> {
    is("has_block", &[text(block), bytes_value(content)])
}

/// An excerpt part that prints the post's first `block` when it has one,
/// or else what the tag `otherwise` prints (after it, for a gallery).
fn excerpt_or(block: &str, otherwise: &str) -> Made {
    match has_block(block, &bytes("get_the_content", &[])?)? {
        true => Err(FIRST_BLOCK.into()),
        false => bytes(otherwise, &[]),
    }
}

/// `excerpt-image.php`: the first image where no thumbnail shows, then
/// the excerpt.
fn image_excerpt() -> Made {
    if !tags::can_show_post_thumbnail()?
        && has_block("core/image", &bytes("get_the_content", &[])?)?
    {
        return Err(FIRST_BLOCK.into());
    }
    bytes("the_excerpt", &[])
}

/// `excerpt-quote.php`: the first quote or pull quote, or else the excerpt.
fn quote_excerpt() -> Made {
    let content = bytes("get_the_content", &[])?;
    for block in ["core/quote", "core/pullquote"] {
        if has_block(block, &content)? {
            return Err(FIRST_BLOCK.into());
        }
    }
    bytes("the_excerpt", &[])
}
