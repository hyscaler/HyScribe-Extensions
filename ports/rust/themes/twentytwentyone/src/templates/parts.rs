// SPDX-License-Identifier: AGPL-3.0-or-later

//! The theme's template parts under `template-parts/`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use askama::Template;
use hyscribe_sdk::page::{self, Html, Text};
use hyscribe_sdk::{Value, auth, i18n};

use super::{
    around, concat, esc_url, fixed, html, link_pages, name_of, option_on, search_form, shows_title,
    template_part, the_id,
};
use crate::tags::{self, Made, filled};
use crate::{bytes, continue_reading_text, get, icons, is, text, the_excerpt, the_title};

pub(crate) mod first;

/// Renders the template part `file`.
pub(crate) fn render(file: &str) -> Made {
    match file {
        "template-parts/header/site-header.php" => site_header(),
        "template-parts/header/site-branding.php" => site_branding(),
        "template-parts/header/site-nav.php" => site_nav(),
        "template-parts/header/entry-header.php" => {
            the_title("<h1 class=\"entry-title\">", "</h1>")
        }
        "template-parts/header/excerpt-header.php" => excerpt_header(),
        "template-parts/footer/footer-widgets.php" => footer_widgets(),
        "template-parts/content/content.php" => content(),
        "template-parts/content/content-single.php" => content_single(),
        "template-parts/content/content-page.php" => content_page(),
        "template-parts/content/content-excerpt.php" => content_excerpt(),
        "template-parts/content/content-none.php" => content_none(),
        "template-parts/post/author-bio.php" => author_bio(),
        "template-parts/excerpt/excerpt.php" => the_excerpt(),
        "template-parts/excerpt/excerpt-aside.php"
        | "template-parts/excerpt/excerpt-status.php" => bytes("the_content", &[]),
        "template-parts/excerpt/excerpt-link.php" => excerpt_or("paragraph", 1, "the_content"),
        "template-parts/excerpt/excerpt-chat.php" => excerpt_or("paragraph", 2, "the_excerpt"),
        "template-parts/excerpt/excerpt-gallery.php" => gallery_excerpt(),
        "template-parts/excerpt/excerpt-image.php" => image_excerpt(),
        "template-parts/excerpt/excerpt-quote.php" => quote_excerpt(),
        "template-parts/excerpt/excerpt-audio.php" => media_excerpt("audio"),
        "template-parts/excerpt/excerpt-video.php" => media_excerpt("video"),
        _ => Err(format!("no template {file}")),
    }
}

#[derive(Template)]
#[template(path = "template-parts/header/site-header.html", block = "top")]
struct SiteHeaderTop {
    classes: String,
}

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
        fixed!("template-parts/header/site-header.html", "bottom"),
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

/// `the_title()` linked to the post, as an excerpt or archive shows it.
fn linked_title() -> Made {
    let url = esc_url(&bytes("get_permalink", &[])?)?;
    let before = format!(
        "<h2 class=\"entry-title default-max-width\"><a href=\"{}\">",
        String::from_utf8_lossy(&url.0)
    );
    the_title(&before, "</a></h2>")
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
        fixed!("template-parts/header/excerpt-header.html", "top"),
        Ok(title),
        tags::post_thumbnail(),
        fixed!("template-parts/header/excerpt-header.html", "bottom"),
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
            let before = "<h1 class=\"entry-title default-max-width\">";
            the_title(before, "</h1>")?
        }
        false => linked_title()?,
    };
    let top = page::render(&ContentTop {
        id: id.clone(),
        post_class,
    });
    let thumbnail = tags::post_thumbnail()?;
    let content = bytes("the_content", &[text(&continue_reading_text()?)])?;
    concat([
        top,
        Ok(title),
        fixed!("template-parts/content/content.html", "titled"),
        Ok(thumbnail),
        fixed!("template-parts/content/content.html", "middle"),
        Ok(content),
        link_pages(),
        fixed!("template-parts/content/content.html", "contents"),
        tags::entry_meta_footer(),
        page::render(&ContentBottom { id }),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-single.html", block = "top")]
struct SingleTop {
    id: String,
    post_class: Html,
}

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
    let title = the_title("<h1 class=\"entry-title\">", "</h1>")?;
    let top = page::render(&SingleTop {
        id: id.clone(),
        post_class,
    });
    let thumbnail = tags::post_thumbnail()?;
    concat([
        top,
        Ok(title),
        fixed!("template-parts/content/content-single.html", "titled"),
        Ok(thumbnail),
        fixed!("template-parts/content/content-single.html", "middle"),
        bytes("the_content", &[]),
        link_pages(),
        fixed!("template-parts/content/content-single.html", "contents"),
        tags::entry_meta_footer(),
        fixed!("template-parts/content/content-single.html", "footer"),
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
#[template(path = "template-parts/content/content-page.html", block = "bottom")]
struct PageBottom {
    edit: Option<Html>,
    id: String,
}

/// A page's header: its title and thumbnail but on the front page, where
/// only a thumbnail shows.
fn page_header() -> Made {
    let pieces = if !is("is_front_page", &[])? {
        Vec::from([
            fixed!("template-parts/content/content-page.html", "header_open"),
            template_part("template-parts/header/entry-header", None),
            Ok(b"\t\t\t".to_vec()),
            tags::post_thumbnail(),
            fixed!("template-parts/content/content-page.html", "header_close"),
        ])
    } else if is("has_post_thumbnail", &[])? {
        Vec::from([
            fixed!("template-parts/content/content-page.html", "header_open"),
            tags::post_thumbnail(),
            fixed!("template-parts/content/content-page.html", "header_close"),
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
    let content = concat([
        fixed!("template-parts/content/content-page.html", "middle"),
        bytes("the_content", &[]),
        link_pages(),
    ])?;
    let edit = match filled(&bytes("get_edit_post_link", &[])?) {
        true => Some(html("edit_post_link", &tags::edit_link_args("</span>")?)?),
        false => None,
    };
    let bottom = page::render(&PageBottom { edit, id });
    concat([top, Ok(header), Ok(content), bottom])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-excerpt.html", block = "top")]
struct ExcerptTop {
    id: String,
    post_class: Html,
}

fn content_excerpt() -> Made {
    let id = the_id()?;
    let post_class = html("post_class", &[])?;
    let top = page::render(&ExcerptTop { id, post_class });
    let format = get("get_post_format", &[])?;
    concat([
        top,
        template_part("template-parts/header/excerpt-header", name_of(&format)),
        fixed!("template-parts/content/content-excerpt.html", "middle"),
        template_part("template-parts/excerpt/excerpt", name_of(&format)),
        fixed!("template-parts/content/content-excerpt.html", "footer"),
        tags::entry_meta_footer(),
        fixed!("template-parts/content/content-excerpt.html", "bottom"),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/content/content-none.html", block = "top")]
struct ContentNone {
    query: Option<Text>,
    results_before: String,
    results_after: String,
    nothing: String,
    /// Why there are no posts, before the search form.
    why: Option<String>,
}

/// The link to the first post: PHP fills it in after `wp_kses()`, which
/// keeps an escaped URL as it is.
fn ready() -> Made {
    let url = esc_url(&bytes("admin_url", &[text("post-new.php")])?)?;
    let ready =
        i18n::translate("Ready to publish your first post? <a href=\"%s\">Get started here</a>.");
    let ready = ready.replacen("%s", &String::from_utf8_lossy(&url.0), 1);
    let allowed = Value::Json(r#"{"a":{"href":[]}}"#.into());
    bytes("wp_kses", &[text(&ready), allowed])
}

fn content_none() -> Made {
    let (results_before, results_after) = around(&i18n::translate("Results for \"%s\""));
    let search = is("is_search", &[])?;
    let query = match search {
        true => Some(Text(bytes("get_search_query", &[Value::Bool(false)])?)),
        false => None,
    };
    let first = is("is_home", &[])? && auth::can("publish_posts", &[]);
    let why = if first {
        None
    } else if search {
        Some(i18n::translate(
            "Sorry, but nothing matched your search terms. Please try again with some different keywords.",
        ))
    } else {
        Some(i18n::translate(
            "It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.",
        ))
    };
    let body = match first {
        true => concat([
            ready(),
            fixed!("template-parts/content/content-none.html", "ready"),
        ]),
        false => search_form(),
    }?;
    let top = page::render(&ContentNone {
        query,
        results_before,
        results_after,
        nothing: i18n::translate("Nothing here"),
        why,
    });
    concat([
        top,
        Ok(body),
        fixed!("template-parts/content/content-none.html", "bottom"),
    ])
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "top")]
struct BioTop {
    avatars: bool,
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "name")]
struct BioName {
    by_before: String,
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "middle")]
struct BioMiddle {
    by_after: String,
}

#[derive(Template)]
#[template(path = "template-parts/post/author-bio.html", block = "link")]
struct BioLink {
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
    let avatar = bytes("get_avatar", &[id.clone(), text("85")])?;
    let (by_before, by_after) = around(&i18n::translate("By %s"));
    // PHP prints the author as it is, twice, with the same answer.
    let author = bytes("get_the_author", &[])?;
    let description = bytes("the_author_meta", &[text("description")])?;
    let link = esc_url(&bytes("get_author_posts_url", &[id])?)?;
    let (view_before, view_after) = around(&i18n::translate("View all of %s's posts."));
    concat([
        page::render(&BioTop { avatars }),
        Ok(avatar),
        page::render(&BioName { by_before }),
        Ok(author.clone()),
        page::render(&BioMiddle { by_after }),
        Ok(description),
        page::render(&BioLink { link, view_before }),
        Ok(author),
        page::render(&BioBottom { view_after }),
    ])
}

/// Whether the post's content has the core block `block`, as `has_block()`
/// looks for it.
fn has_block(block: &str) -> Result<bool, String> {
    let content = bytes("get_the_content", &[])?;
    let content = String::from_utf8_lossy(&content);
    Ok(content.contains(&format!("<!-- wp:{block} "))
        || content.contains(&format!("<!-- wp:core/{block} ")))
}

/// `excerpt-link.php` and `excerpt-chat.php`: the first `count` of `block`,
/// or else what the tag `otherwise` prints.
fn excerpt_or(block: &str, count: usize, otherwise: &str) -> Made {
    match has_block(block)? {
        true => first_blocks(block, count),
        false if otherwise == "the_excerpt" => the_excerpt(),
        false => bytes(otherwise, &[]),
    }
}

/// `excerpt-gallery.php`: the first gallery, then the excerpt.
fn gallery_excerpt() -> Made {
    let gallery = match has_block("gallery")? {
        true => first_blocks("gallery", 1),
        false => Ok(Vec::new()),
    };
    concat([gallery, the_excerpt()])
}

/// `excerpt-audio.php` and `excerpt-video.php`: the first `block`, or the
/// first embed, then the excerpt.
fn media_excerpt(block: &str) -> Made {
    let block = if has_block(block)? { block } else { "embed" };
    concat([first_blocks(block, 1), the_excerpt()])
}

/// `excerpt-image.php`: the first image where no thumbnail shows, then
/// the excerpt.
fn image_excerpt() -> Made {
    let image = match !tags::can_show_post_thumbnail()? && has_block("image")? {
        true => first_blocks("image", 1),
        false => Ok(Vec::new()),
    };
    concat([image, the_excerpt()])
}

/// `excerpt-quote.php`: the first quote or pull quote, or else the excerpt.
fn quote_excerpt() -> Made {
    match has_block("quote")? {
        true => first_blocks("quote", 1),
        false => excerpt_or("pullquote", 1, "the_excerpt"),
    }
}

/// `twenty_twenty_one_print_first_instance_of_block()`: the first `count`
/// of `block` at the top of the post's content, taken out of the content
/// the host renders, as no host call renders one block.
fn first_blocks(block: &str, count: usize) -> Made {
    let content = bytes("the_content", &[])?;
    let content = String::from_utf8_lossy(&content);
    let found: String = first::roots(&content)
        .into_iter()
        .filter(|root| first::is_block(root, block))
        .take(count)
        .collect::<Vec<&str>>()
        .join("\n\n");
    match found.is_empty() {
        true => Ok(Vec::new()),
        false => bytes("wpautop", &[text(&found)]),
    }
}
