// SPDX-License-Identifier: AGPL-3.0-or-later

//! `inc/template-tags.php`: the entry meta, the post thumbnail and the
//! posts navigation, each the bytes it prints; and
//! `twenty_twenty_one_can_show_post_thumbnail()`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Value, hooks, i18n, json, page};

use crate::{
    TwentyTwentyOne, bytes, bytes_value, continue_reading_text, esc_html__, esc_html_x, get,
    get_the_title, icons, is, permalink, text, truthy,
};

pub(crate) type Made = Result<Vec<u8>, String>;

/// PHP's truthiness of bytes.
pub(crate) fn filled(bytes: &[u8]) -> bool {
    !bytes.is_empty() && bytes != b"0"
}

/// `sprintf( $format, $arg )` of a format with one `%s`.
fn sprintf(format: &str, arg: &[u8]) -> Vec<u8> {
    let (before, after) = format.split_once("%s").unwrap_or((format, ""));
    [before.as_bytes(), arg, after.as_bytes()].concat()
}

/// `twenty_twenty_one_can_show_post_thumbnail()`.
pub(crate) fn can_show_post_thumbnail() -> Result<bool, String> {
    let can = !is("post_password_required", &[])?
        && !is("is_attachment", &[])?
        && is("has_post_thumbnail", &[])?;
    let filtered = hooks::filter::<TwentyTwentyOne>(
        "twenty_twenty_one_can_show_post_thumbnail",
        Value::Bool(can),
        &[],
    );
    Ok(truthy(&filtered))
}

/// `twenty_twenty_one_posted_on()`.
fn posted_on() -> Made {
    let w3c = bytes("get_the_date", &[text("Y-m-d\\TH:i:sP")])?;
    let date = bytes("get_the_date", &[])?;
    let time = [
        &b"<time class=\"entry-date published updated\" datetime=\""[..],
        &page::esc_html(&w3c),
        b"\">",
        &page::esc_html(&date),
        b"</time>",
    ]
    .concat();
    let published = sprintf(&esc_html__("Published %s"), &time);
    Ok([&b"<span class=\"posted-on\">"[..], &published, b"</span>"].concat())
}

/// `twenty_twenty_one_posted_by()` of a post of `post_type`.
fn posted_by(post_type: Value) -> Made {
    let description = bytes("get_the_author_meta", &[text("description")])?;
    if filled(&description) || !is("post_type_supports", &[post_type, text("author")])? {
        return Ok(Vec::new());
    }
    let id = get("get_the_author_meta", &[text("ID")])?;
    let url = bytes("get_author_posts_url", &[id])?;
    let url = bytes("esc_url", &[bytes_value(&url)])?;
    let author = bytes("get_the_author", &[])?;
    let link = [
        &b"<a href=\""[..],
        &url,
        b"\" rel=\"author\">",
        &page::esc_html(&author),
        b"</a>",
    ]
    .concat();
    let by = sprintf(&esc_html__("By %s"), &link);
    Ok([&b"<span class=\"byline\">"[..], &by, b"</span>"].concat())
}

/// The arguments of `edit_post_link()` as the theme calls it, closed by
/// `after`.
pub(crate) fn edit_link_args(after: &str) -> Result<[Value; 3], String> {
    let title = get_the_title()?;
    let span = [
        &b"<span class=\"screen-reader-text\">"[..],
        &title,
        b"</span>",
    ]
    .concat();
    let label = sprintf(&esc_html__("Edit %s"), &span);
    Ok([
        bytes_value(&label),
        text("<span class=\"edit-link\">"),
        text(after),
    ])
}

/// `edit_post_link()` as the theme calls it, closed by `after`.
pub(crate) fn edit_post_link(after: &str) -> Made {
    bytes("edit_post_link", &edit_link_args(after)?)
}

/// The categories and tags of the entry meta.
fn taxonomies() -> Made {
    if !(is("has_category", &[])? || is("has_tag", &[])?) {
        return Ok(Vec::new());
    }
    let mut out = b"<div class=\"post-taxonomies\">".to_vec();
    // PHP asks for the separator again for the tags, with the same answer.
    let separator = bytes("wp_get_list_item_separator", &[])?;
    let categories = bytes("get_the_category_list", &[bytes_value(&separator)])?;
    if filled(&categories) {
        let label = format!(
            "<span class=\"cat-links\">{} </span>",
            esc_html__("Categorized as %s")
        );
        out.extend(sprintf(&label, &categories));
    }
    let tags = bytes("get_the_tag_list", &[text(""), bytes_value(&separator)])?;
    if filled(&tags) {
        let label = format!(
            "<span class=\"tags-links\">{}</span>",
            esc_html__("Tagged %s")
        );
        out.extend(sprintf(&label, &tags));
    }
    out.extend(b"</div>");
    Ok(out)
}

/// `twenty_twenty_one_entry_meta_footer()`.
pub(crate) fn entry_meta_footer() -> Made {
    let post_type = get("get_post_type", &[])?;
    if post_type != text("post") {
        return Ok(Vec::new());
    }
    let mut out = Vec::new();
    if !is("is_single", &[])? {
        if is("is_sticky", &[])? {
            let featured = esc_html_x("Featured post", "Label for sticky posts");
            out.extend(format!("<p>{featured}</p>").bytes());
        }
        let format = get("get_post_format", &[])?;
        if format == text("aside") || format == text("status") {
            let link = format!(
                "<p><a href=\"{}\">{}</a></p>",
                permalink()?,
                continue_reading_text()?
            );
            out.extend(link.bytes());
        }
        out.extend(posted_on()?);
        out.extend(edit_post_link("</span><br>")?);
    } else {
        out.extend(b"<div class=\"posted-by\">");
        out.extend(posted_on()?);
        out.extend(posted_by(post_type)?);
        out.extend(edit_post_link("</span>")?);
        out.extend(b"</div>");
    }
    out.extend(taxonomies()?);
    Ok(out)
}

/// The thumbnail's caption, printed through `wp_kses_post()`, if it has one.
fn caption() -> Result<Option<Vec<u8>>, String> {
    let id = get("get_post_thumbnail_id", &[])?;
    let caption = bytes("wp_get_attachment_caption", &[id])?;
    if !filled(&caption) {
        return Ok(None);
    }
    let kept = bytes("wp_kses_post", &[bytes_value(&caption)])?;
    Ok(Some(
        [
            &b"\t\t\t\t\t<figcaption class=\"wp-caption-text\">"[..],
            &kept,
            b"</figcaption>\n\t\t\t\t",
        ]
        .concat(),
    ))
}

/// `twenty_twenty_one_post_thumbnail()`.
pub(crate) fn post_thumbnail() -> Made {
    if !can_show_post_thumbnail()? {
        return Ok(Vec::new());
    }
    let mut out = b"\n\t\t\n\t\t\t<figure class=\"post-thumbnail\">\n\t\t\t\t".to_vec();
    if is("is_singular", &[])? {
        let unloaded = Value::Json(r#"{"loading":false}"#.into());
        out.extend(bytes(
            "the_post_thumbnail",
            &[text("post-thumbnail"), unloaded],
        )?);
        out.extend(b"\t\t\t\t");
    } else {
        out.extend(b"<a class=\"post-thumbnail-inner alignwide\" href=\"");
        out.extend(bytes("the_permalink", &[])?);
        out.extend(b"\" aria-hidden=\"true\" tabindex=\"-1\">\n\t\t\t\t\t");
        out.extend(bytes("the_post_thumbnail", &[text("post-thumbnail")])?);
        out.extend(b"\t\t\t\t</a>\n\t\t\t\t");
    }
    out.extend(caption()?.unwrap_or_default());
    out.extend(b"\t\t\t</figure><!-- .post-thumbnail -->\n\n\t\t\t\t");
    Ok(out)
}

/// `wp_kses( $text, array( 'span' => array( 'class' => array() ) ) )`.
fn kses_span(text: &str) -> Result<String, String> {
    let allowed = Value::Json(r#"{"span":{"class":[]}}"#.into());
    let kept = bytes("wp_kses", &[Value::Text(text.into()), allowed])?;
    Ok(String::from_utf8_lossy(&kept).into())
}

/// The arrows of a navigation: the previous one and the next one.
pub(crate) fn arrows() -> Result<(String, String), String> {
    Ok(match is("is_rtl", &[])? {
        true => (icons::ui("arrow_right", 24), icons::ui("arrow_left", 24)),
        false => (icons::ui("arrow_left", 24), icons::ui("arrow_right", 24)),
    })
}

/// `twenty_twenty_one_the_posts_navigation()`.
pub(crate) fn posts_navigation() -> Made {
    let order = get("get_query_var", &[text("order"), text("DESC")])?;
    let newer = i18n::translate("Newer <span class=\"nav-short\">posts</span>");
    let older = i18n::translate("Older <span class=\"nav-short\">posts</span>");
    let (previous, next) = match order == text("DESC") {
        true => (newer, older),
        false => (older, newer),
    };
    let (left, right) = arrows()?;
    let previous = format!(
        "{left} <span class=\"nav-prev-text\">{}</span>",
        kses_span(&previous)?
    );
    let next = format!(
        "<span class=\"nav-next-text\">{}</span> {right}",
        kses_span(&next)?
    );
    let page = json::string(&format!("{} ", esc_html__("Page")));
    let args = json::object(&[
        ("before_page_number", &page),
        ("mid_size", "0"),
        ("prev_text", &json::string(&previous)),
        ("next_text", &json::string(&next)),
    ]);
    bytes("the_posts_pagination", &[Value::Json(args)])
}
