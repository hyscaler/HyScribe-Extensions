// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the theme's tags answer on a host that does not serve them yet
//! (HyScribe 0.2.10): built from the reads it does serve, as WordPress
//! builds them. A host that serves a tag is never asked here.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::attachments::{self, Size};
use hyscribe_sdk::{
    SdkError, Value, format as formatting, options, query, reads, template, urls, wp,
};

use crate::members::{lists, member, number};
use crate::{
    Answer, bytes, bytes_value, content_more_link, get, php_string, tags::Made, tags::filled, text,
    truthy, why,
};

/// Whether `error` is a host's answer to a call it does not serve.
pub(crate) fn unserved(error: &SdkError) -> bool {
    match error {
        SdkError::Failed(why) | SdkError::Invalid(why) => why.contains("not served by this host"),
        SdkError::Denied(_) => false,
    }
}

/// `get_the_ID()` as a number.
fn global_id() -> Result<u64, String> {
    Ok(id(&get("get_the_ID", &[])?))
}

/// An ID given as a value, 0 for none.
fn id(value: &Value) -> u64 {
    value
        .int()
        .and_then(|id| u64::try_from(id).ok())
        .unwrap_or(0)
}

/// The class of the global post after `prefix`, among `post_class()`'s.
fn post_class(prefix: &str) -> Result<Option<String>, String> {
    let printed = bytes("post_class", &[])?;
    let printed = String::from_utf8_lossy(&printed);
    let mut classes = printed.split(['"', ' ']);
    Ok(classes.find_map(|class| class.strip_prefix(prefix).map(String::from)))
}

/// A conditional tag, none when this port does not know it either.
pub(crate) fn conditional(name: &str) -> Option<Result<bool, String>> {
    Some(match name {
        "is_sticky" => global_id().and_then(|id| {
            let sticky = options::get("sticky_posts").map_err(why)?;
            Ok(matches!(sticky, Some(Value::Json(list)) if lists(&list, id)))
        }),
        "post_password_required" => {
            post_class("post-password-required").map(|class| class.is_some())
        }
        // Read from the request's headers, which this host does not show.
        "$is_IE" | "wp_is_json_request" => Ok(false),
        _ => return None,
    })
}

/// A tag that answers a value.
pub(crate) fn value(name: &str, args: &[Value]) -> Option<Answer> {
    Some(match name {
        "get_post_format" => post_class("format-").map(|format| match format.as_deref() {
            None | Some("standard") => Value::Bool(false),
            Some(format) => text(format),
        }),
        "get_query_var" => order(args),
        "found_posts" => found_posts(),
        "get_post_thumbnail_id" => global_id().and_then(|post| {
            let id = attachments::thumbnail_id(post).map_err(why)?;
            Ok(Value::Int(i64::try_from(id).unwrap_or(0)))
        }),
        "wp_get_post_parent_id" => global_id().and_then(|post| {
            let post = query::get_post(post).map_err(why)?;
            let parent = post.map_or(0, |post| post.parent);
            Ok(Value::Int(i64::try_from(parent).unwrap_or(0)))
        }),
        "single_post_title" => queried_title().map(|title| bytes_value(&title)),
        "wp_get_attachment_metadata" => global_id().and_then(|id| {
            let metadata = attachments::metadata(id).map_err(why)?;
            Ok(metadata.map_or(Value::Bool(false), Value::Json))
        }),
        _ => return None,
    })
}

/// `get_query_var( 'order', $default )` of the request's own query.
fn order(args: &[Value]) -> Answer {
    let uri = php_string(&get("REQUEST_URI", &[])?);
    let mut given = uri
        .split(['?', '&'])
        .filter_map(|pair| pair.strip_prefix("order="));
    let ascending = given.any(|order| order.eq_ignore_ascii_case("asc"));
    Ok(match (ascending, args) {
        (true, _) => text("ASC"),
        (false, [_, default]) => default.clone(),
        (false, _) => text(""),
    })
}

/// `$wp_query->found_posts`: the loop's own posts where one page shows them
/// all. No call counts those of more pages, which is null.
fn found_posts() -> Answer {
    if get("max_num_pages", &[])?.int().unwrap_or(0) > 1 {
        return Ok(Value::Null);
    }
    let mut count = 0;
    while template::have_posts() {
        template::the_post();
        count += 1;
    }
    template::rewind_posts();
    Ok(Value::Int(count))
}

/// What a tag prints, or the text it answers.
pub(crate) fn printed(name: &str, args: &[Value]) -> Option<Made> {
    let first = args.first().cloned().unwrap_or(Value::Null);
    Some(match name {
        "the_privacy_policy_link" => privacy_policy_link(args),
        "wp_link_pages" if !args.is_empty() => bytes(name, &[]).map(|pages| linked_pages(&pages)),
        "the_content" if !args.is_empty() => bytes(name, &[]).and_then(|content| more(&content)),
        "wp_kses" => {
            let allowed = args.get(1).map(|allowed| match allowed {
                Value::Json(allowed) => allowed.as_str(),
                _ => "{}",
            });
            let kept = wp::wp_kses(&php_string(&first), allowed.unwrap_or("{}"));
            kept.map(String::into_bytes).map_err(why)
        }
        "admin_url" => urls::admin_url(&php_string(&first), None)
            .map(String::into_bytes)
            .map_err(why),
        "esc_url_raw" => bytes("esc_url", args).map(|url| {
            let url = String::from_utf8_lossy(&url).replace("&#038;", "&");
            url.replace("&#039;", "'").into_bytes()
        }),
        "wp_get_attachment_image" => {
            let size = args.get(1).map(php_string).unwrap_or_default();
            attached_image(id(&first), &size).map(String::into_bytes)
        }
        "wpautop" => Ok(paragraphs(&php_string(&first)).into_bytes()),
        "wp_get_attachment_caption" => attachment(&first)
            .and_then(|id| visible(reads::get_post_field("post_excerpt", id)))
            .map(String::into_bytes),
        "get_the_permalink" => {
            let link = visible(reads::get_permalink(id(&first)));
            link.map(|link| link.unwrap_or_default().into_bytes())
        }
        "get_the_title" if !args.is_empty() => title(id(&first)),
        "single_post_title" => queried_title(),
        "get_the_content" => global_id()
            .and_then(|id| visible(reads::get_post_field("post_content", id)))
            .map(String::into_bytes),
        "get_the_archive_description" => archive_description(),
        "the_author_meta" => bytes("get_the_author_meta", args),
        "get_avatar" => avatar(args),
        // Its older and newer links stand in for the numbered ones.
        "the_comments_pagination" => bytes("the_comments_navigation", &[]),
        _ => return None,
    })
}

/// `wp_get_attachment_image()` of a page's first image: the host answers it
/// as of no loop, where WordPress loads the first one at once, and with
/// priority from 50000 pixels.
fn attached_image(id: u64, size: &str) -> Result<String, String> {
    let source = attachments::image_src(id, Size::Named(size)).map_err(why)?;
    let area = source.map_or(0, |(_, width, height, _)| {
        u64::from(width) * u64::from(height)
    });
    let priority = match area >= 50_000 {
        true => " fetchpriority=\"high\"",
        false => "",
    };
    let image = attachments::image(id, Size::Named(size), &[]).map_err(why)?;
    let image = image.replacen(" loading=\"lazy\"", priority, 1);
    Ok(image.replacen(" sizes=\"auto, ", " sizes=\"", 1))
}

/// The attachment `given`, or the global post for none.
fn attachment(given: &Value) -> Result<u64, String> {
    match truthy(given) {
        true => Ok(id(given)),
        false => global_id(),
    }
}

/// A read of a post, which 0.2.10 refuses of one a visitor does not see:
/// it is empty then.
pub(crate) fn visible<T: Default>(answer: Result<T, SdkError>) -> Result<T, String> {
    match answer {
        Err(SdkError::Failed(answer)) if answer == "a visitor does not see the post" => {
            Ok(T::default())
        }
        answer => answer.map_err(why),
    }
}

/// `get_the_title( $id )` as an attribute holds it, which text prints too.
fn title(id: u64) -> Made {
    let title = visible(reads::the_title_attribute(id))?;
    Ok(title.unwrap_or_default().into_bytes())
}

/// `single_post_title()`, empty where no post is queried.
fn queried_title() -> Made {
    match id(&get("get_queried_object_id", &[])?) {
        0 => Ok(Vec::new()),
        id => title(id),
    }
}

/// `the_privacy_policy_link( $before, $after )`: nothing for a page that is
/// not published, whose title the host does not show.
fn privacy_policy_link(args: &[Value]) -> Made {
    let page = options::get("wp_page_for_privacy_policy").map_err(why)?;
    let page = php_string(&page.unwrap_or(Value::Null));
    let Some(page) = page.parse::<u64>().ok().filter(|id| *id != 0) else {
        return Ok(Vec::new());
    };
    let title = title(page)?;
    let url = visible(reads::get_permalink(page))?.unwrap_or_default();
    if title.is_empty() || url.is_empty() {
        return Ok(Vec::new());
    }
    let url = bytes("esc_url", &[text(&url)])?;
    let around = |at: usize| args.get(at).map(php_string).unwrap_or_default();
    Ok([
        around(0).as_bytes(),
        b"<a class=\"privacy-policy-link\" href=\"",
        &url,
        b"\" rel=\"privacy-policy\">",
        &title,
        b"</a>",
        around(1).as_bytes(),
    ]
    .concat())
}

/// `wp_link_pages()`'s default list as the theme's arguments print it.
fn linked_pages(list: &[u8]) -> Vec<u8> {
    let list = String::from_utf8_lossy(list);
    let links = list
        .strip_prefix("<p class=\"post-nav-links\">Pages:")
        .and_then(|links| links.strip_suffix("</p>"));
    let Some(links) = links else {
        return list.as_bytes().to_vec();
    };
    let label = crate::esc_html__("Page %");
    let label = label.split_once('%').map_or("", |(before, _)| before);
    let links = links
        .replace(
            " class=\"post-page-numbers\">",
            &format!(" class=\"post-page-numbers\">{label}"),
        )
        .replace(
            " aria-current=\"page\">",
            &format!(" aria-current=\"page\">{label}"),
        );
    let before = format!(
        "<nav class=\"page-links\" aria-label=\"{}\">",
        crate::esc_html__("Page")
    );
    format!("{before}{links}</nav>").into_bytes()
}

/// The content with its more link as `the_content_more_link` makes it, which
/// this host does not filter: a block of its own, out of its paragraph.
fn more(content: &[u8]) -> Made {
    let content = String::from_utf8_lossy(content);
    let end = format!("#more-{}\" class=\"more-link\">", global_id()?);
    let found = content.split_once(&end).and_then(|(before, after)| {
        let (before, _) = before.rsplit_once("<a href=\"")?;
        // WordPress's own link follows a space.
        let before = before.strip_suffix(' ').unwrap_or(before);
        Some((before, after.split_once("</a>")?.1))
    });
    let Some((before, after)) = found else {
        return Ok(content.as_bytes().to_vec());
    };
    let link = php_string(&content_more_link(Vec::new())?);
    let whole = match after.strip_prefix("</p>") {
        None => format!("{before}{link}{after}"),
        Some(after) => match before.trim_end().strip_suffix("<p>") {
            Some(before) => format!("{before}{link}{after}"),
            None => format!("{before}</p>\n{link}{after}"),
        },
    };
    Ok(whole.into_bytes())
}

/// `wpautop()` of plain paragraphs, or of markup that is block level
/// already, which it keeps.
fn paragraphs(text: &str) -> String {
    let text = text.replace("\r\n", "\n").replace('\r', "\n");
    let text = text.trim();
    if text.is_empty() {
        return String::new();
    }
    if ["<p", "<figure", "<div", "<blockquote", "<ul", "<ol", "<h"]
        .iter()
        .any(|tag| text.starts_with(tag))
    {
        let lines = text.split('\n').filter(|line| !line.is_empty());
        return lines.map(|line| format!("{line}\n")).collect();
    }
    text.split("\n\n")
        .map(str::trim)
        .filter(|paragraph| !paragraph.is_empty())
        .map(|paragraph| format!("<p>{}</p>\n", paragraph.replace('\n', "<br />\n")))
        .collect()
}

/// `get_the_archive_description()`: the author's or none as the host prints
/// it, else the queried term's.
fn archive_description() -> Made {
    match template::print("the_archive_description", &[]) {
        Err(error) if unserved(&error) => {}
        printed => return printed.map_err(why),
    }
    let Value::Json(queried) = get("get_queried_object", &[])? else {
        return Ok(Vec::new());
    };
    let term = number(&queried, "term_id");
    description(reads::get_term(term, &member(&queried, "taxonomy")))
}

/// A term's description as `term_description()` prints it.
pub(crate) fn description(term: Result<Value, SdkError>) -> Made {
    match term {
        Ok(Value::Json(term)) => Ok(paragraphs(&member(&term, "description")).into_bytes()),
        // A plugin's taxonomy is not in the manifest.
        Ok(_) | Err(SdkError::Denied(_)) => Ok(Vec::new()),
        Err(error) => Err(why(error)),
    }
}

/// `get_avatar( $id, $size )` of a user, with the attributes WordPress
/// prints by default.
fn avatar(args: &[Value]) -> Made {
    if options::get("show_avatars")
        .map_err(why)?
        .is_some_and(|show| !truthy(&show))
    {
        return Ok(Vec::new());
    }
    let (user, size) = match args {
        [user, size, ..] => (user, php_string(size).parse().unwrap_or(96)),
        _ => return Ok(Vec::new()),
    };
    let url = |size: u32| {
        let url = formatting::get_avatar_url(user, Some(size)).map_err(why)?;
        let url = bytes("esc_url", &[bytes_value(url.as_bytes())])?;
        Ok::<String, String>(String::from_utf8_lossy(&url).to_string())
    };
    let once = url(size)?;
    if !filled(once.as_bytes()) {
        return Ok(Vec::new());
    }
    let twice = url(size * 2)?;
    Ok(format!(
        "<img alt='' src='{once}' srcset='{twice} 2x' class='avatar avatar-{size} photo' height='{size}' width='{size}' decoding='async'/>"
    )
    .into_bytes())
}
