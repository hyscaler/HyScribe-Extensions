// SPDX-License-Identifier: AGPL-3.0-or-later

//! The video, Google Maps and text path widgets. Nothing is fetched: a
//! video or map prints the player's or map's address for the browser.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use super::rawurlencode;
use crate::attributes::Attributes;
use crate::elements::Settings;
use crate::php::{Value, trunc};
use crate::{Refused, Site, Wp};

/// The video's address and the markup of its player, with its image
/// overlay and lightbox.
pub(crate) fn video(settings: &Settings<'_>, wp: &dyn Wp) -> Result<String, Refused> {
    let kind = settings.get("video_type").to_php_string();
    if kind == "videopress" {
        return Err(Refused::new("a VideoPress video"));
    }
    let url = if kind == "hosted" {
        hosted_url(settings)
    } else {
        settings.get(&format!("{kind}_url")).to_php_string()
    };
    if Value::Str(url.clone()).is_empty() {
        return Ok(String::new());
    }
    let image = settings.get("image_overlay");
    let overlay =
        !image.get("url").is_empty() && settings.get("show_image_overlay").identical(&"yes".into());
    let params = embed_params(settings, &kind, overlay);
    let lightbox = settings.get("lightbox").truthy();
    let mut wrapper = Attributes::default();
    let html = match kind.as_str() {
        "hosted" => {
            wrapper.add("class", ["e-hosted-video"]);
            let params = hosted_params(settings)
                .iter()
                .map(|(key, value)| format!("{key}=\"{}\"", wp.esc_attr(&value.to_php_string())))
                .collect::<Vec<_>>()
                .join(" ");
            format!(
                "\t\t<video class=\"elementor-video\" src=\"{}\" {params}></video>\n\t\t",
                wp.esc_attr(&url)
            )
        }
        "youtube" => String::from("<div class=\"elementor-video\"></div>"),
        _ => match embed_html(&url, &params, settings, wp)? {
            Some(html) => html,
            None => return Ok(wp.esc_url(&url, false)),
        },
    };
    wrapper.add("class", ["elementor-wrapper"]);
    let open = if lightbox { "lightbox" } else { "inline" };
    wrapper.add("class", [format!("elementor-open-{open}")]);
    let mut out = format!("\t\t<div {}>\n\t\t\t", wrapper.render(wp));
    if !lightbox {
        out.push_str(&html);
    }
    if overlay {
        out.push_str(&image_overlay(
            settings, wp, &url, &kind, &params, lightbox,
        )?);
    }
    out.push_str("\t\t</div>\n\t\t");
    Ok(out)
}

/// The image over a video, opening it inline or in Elementor's lightbox.
fn image_overlay(
    settings: &Settings<'_>,
    wp: &dyn Wp,
    url: &str,
    kind: &str,
    params: &[(String, Value)],
    lightbox: bool,
) -> Result<String, Refused> {
    let image = settings.get("image_overlay");
    let mut overlay = Attributes::default();
    overlay.add("class", ["elementor-custom-embed-image-overlay"]);
    let mut picture = String::new();
    if lightbox {
        let lightbox_url = if kind == "hosted" {
            Value::from(url)
        } else {
            embed_url(url, params, settings)?.map_or(Value::Null, |(_, url)| Value::Str(url))
        };
        let mut modal = Value::Arr(Vec::new());
        modal.set(
            "id",
            Value::Str(format!("elementor-lightbox-{}", settings.id)),
        );
        for (key, setting) in [
            ("entranceAnimation", "lightbox_content_animation"),
            (
                "entranceAnimation_tablet",
                "lightbox_content_animation_tablet",
            ),
            (
                "entranceAnimation_mobile",
                "lightbox_content_animation_mobile",
            ),
        ] {
            modal.set(key, settings.get(setting).clone());
        }
        let ratio = settings.get("aspect_ratio");
        modal.set(
            "videoAspectRatio",
            if ratio.is_set() {
                ratio.clone()
            } else {
                Value::from("169")
            },
        );
        let mut options = Value::Arr(Vec::new());
        options.set("type", Value::from("video"));
        options.set("videoType", Value::from(kind));
        options.set("url", lightbox_url);
        options.set("autoplay", settings.get("autoplay").clone());
        options.set("modalOptions", modal);
        if kind == "hosted" {
            options.set(
                "videoParams",
                Value::Arr(
                    hosted_params(settings)
                        .into_iter()
                        .map(|(key, value)| (crate::php::Key::from(key), value))
                        .collect(),
                ),
            );
        }
        // Strings, null and arrays of them always encode.
        let json = crate::json::encode(&options).unwrap_or_default();
        overlay.add("data-elementor-open-lightbox", ["yes"]);
        let hash = super::action_hash(&json);
        overlay.add("data-elementor-lightbox", [json]);
        overlay.add("data-e-action-hash", [hash]);
        picture = format!(
            "\t\t\t\t\t\t{}\t\t\t\t\t",
            super::image_html(settings, "image_overlay", wp)?
        );
    } else {
        let source = match super::attachment_id(image.get("id"))? {
            Some(id) => {
                super::gallery::image_src(id, "image_overlay", settings, wp)?.unwrap_or_default()
            }
            None => image.get("url").to_php_string(),
        };
        overlay.add("style", [format!("background-image: url({source});")]);
    }
    let mut out = format!(
        "\t\t\t\t<div {}>\n\t\t\t\t\t{picture}\t\t\t\t\t",
        overlay.render(wp)
    );
    if settings.get("show_play_icon").identical(&"yes".into()) {
        let alt = image.get("alt");
        let label = if alt.is_empty() {
            String::from("Play Video")
        } else {
            format!("Play Video about {}", wp.esc_attr(&alt.to_php_string()))
        };
        let icon = settings.get("play_icon");
        let mut fallback = Value::Arr(Vec::new());
        fallback.set("library", Value::from("eicons"));
        fallback.set("value", Value::from("eicon-play"));
        let icon = if icon.get("value").is_empty() {
            &fallback
        } else {
            icon
        };
        out.push_str(&format!(
            "\t\t\t\t\t\t<div class=\"elementor-custom-embed-play\" role=\"button\" aria-label=\"{label}\" tabindex=\"0\">\n\t\t\t\t\t\t\t{}\t\t\t\t\t\t</div>\n\t\t\t\t\t",
            crate::icons::hidden(icon, wp)?
        ));
    }
    out.push_str("\t\t\t\t</div>\n\t\t\t");
    Ok(out)
}

/// `get_hosted_video_url()`: the inserted or uploaded file, with its
/// start and end as a media fragment.
fn hosted_url(settings: &Settings<'_>) -> String {
    let source = if settings.get("insert_url").is_empty() {
        "hosted_url"
    } else {
        "external_url"
    };
    let url = settings.get(source).get("url");
    if url.is_empty() {
        return String::new();
    }
    let mut url = url.to_php_string();
    let (start, end) = (settings.get("start"), settings.get("end"));
    if start.truthy() || end.truthy() {
        url.push_str("#t=");
    }
    if start.truthy() {
        url.push_str(&start.to_php_string());
    }
    if end.truthy() {
        url.push(',');
        url.push_str(&end.to_php_string());
    }
    url
}

/// `get_hosted_params()`.
fn hosted_params(settings: &Settings<'_>) -> Vec<(&'static str, Value)> {
    let mut params = Vec::new();
    for name in ["autoplay", "loop", "controls"] {
        if settings.get(name).truthy() {
            params.push((name, Value::from("")));
        }
    }
    let preload = settings.get("preload");
    if preload.truthy() {
        params.push(("preload", preload.clone()));
    }
    if settings.get("mute").truthy() {
        params.push(("muted", Value::from("muted")));
    }
    if settings.get("play_on_mobile").truthy() {
        params.push(("playsinline", Value::from("")));
    }
    if !settings.get("download_button").truthy() {
        params.push(("controlsList", Value::from("nodownload")));
    }
    let poster = settings.get("poster").get("url");
    if poster.truthy() {
        params.push(("poster", poster.clone()));
    }
    params
}

/// `get_embed_params()`, in order: autoplay without an image overlay,
/// then the provider's own.
fn embed_params(settings: &Settings<'_>, kind: &str, overlay: bool) -> Vec<(String, Value)> {
    // Each key is set once, so pushing keeps PHP's order.
    let mut params: Vec<(String, Value)> = Vec::new();
    let mut set = |key: &str, value: Value| params.push((String::from(key), value));
    if settings.get("autoplay").truthy() && !overlay {
        set("autoplay", Value::from("1"));
        if settings.get("play_on_mobile").truthy() {
            set("playsinline", Value::from("1"));
        }
    }
    let color = Value::Str(settings.get("color").to_php_string().replace('#', ""));
    let dictionary: &[(&str, &str)] = match kind {
        "youtube" => {
            if settings.get("loop").truthy() {
                let url = settings.get("youtube_url").to_php_string();
                let id = youtube_id(&url).map_or(Value::Null, Value::from);
                set("playlist", id);
            }
            set("start", settings.get("start").clone());
            set("end", settings.get("end").clone());
            set("wmode", Value::from("opaque"));
            &[
                ("loop", "loop"),
                ("controls", "controls"),
                ("mute", "mute"),
                ("rel", "rel"),
                ("cc_load_policy", "cc_load_policy"),
            ]
        }
        "vimeo" => {
            set("color", color);
            set("autopause", Value::from("0"));
            if !settings.get("yt_privacy").is_empty() {
                set("dnt", Value::from("true"));
            }
            &[
                ("loop", "loop"),
                ("mute", "muted"),
                ("vimeo_title", "title"),
                ("vimeo_portrait", "portrait"),
                ("vimeo_byline", "byline"),
            ]
        }
        "dailymotion" => {
            set("ui-highlight", color);
            set("start", settings.get("start").clone());
            set("endscreen-enable", Value::from("0"));
            &[
                ("controls", "controls"),
                ("mute", "mute"),
                ("showinfo", "ui-start-screen-info"),
                ("logo", "ui-logo"),
            ]
        }
        _ => &[],
    };
    for (setting, param) in dictionary {
        let on = if settings.get(setting).truthy() {
            "1"
        } else {
            "0"
        };
        set(param, Value::from(on));
    }
    params
}

/// The id `[^\?&\"\'>]+` a text starts with.
fn capture(text: &str) -> Option<&str> {
    let length = text.find(['?', '&', '"', '\'', '>']).unwrap_or(text.len());
    (length > 0).then(|| text.get(..length)).flatten()
}

/// `vi?=` and the id after it, the `i` tried first.
fn value(text: &str) -> Option<&str> {
    text.strip_prefix("vi=")
        .and_then(capture)
        .or_else(|| text.strip_prefix("v=").and_then(capture))
}

/// The id of a YouTube address, at the last place
/// `Embed::$provider_match_masks['youtube']` matches.
fn youtube_id(url: &str) -> Option<&str> {
    let starts: Vec<usize> = url.match_indices("youtu").map(|(at, _)| at).collect();
    starts.into_iter().rev().find_map(|at| {
        let rest = url.get(at..).unwrap_or_default();
        if let Some(after) = rest.strip_prefix("youtu.be/") {
            return capture(after);
        }
        let after = rest.strip_prefix("youtube")?;
        let after = after
            .strip_prefix("-nocookie")
            .unwrap_or(after)
            .strip_prefix(".com/")?;
        let query = after
            .strip_prefix("watch?")
            .or_else(|| after.strip_prefix('?'));
        // `(?:.*&)?` takes the last `&` it can, then none.
        let found = query.and_then(|query| {
            let amps: Vec<usize> = query.match_indices('&').map(|(at, _)| at).collect();
            amps.into_iter()
                .rev()
                .find_map(|amp| value(query.get(amp + 1..).unwrap_or_default()))
                .or_else(|| value(query))
        });
        found.or_else(|| {
            ["embed/", "v/", "vi/", "user/", "shorts/"]
                .iter()
                .find_map(|path| after.strip_prefix(path).and_then(capture))
        })
    })
}

/// `Embed::get_video_properties()` for YouTube, Vimeo and Dailymotion: the
/// provider and the id; addresses VideoPress's patterns may match are refused.
fn properties(url: &str) -> Result<Option<(&'static str, &str)>, Refused> {
    let lower = url.to_ascii_lowercase();
    if !url.is_ascii()
        || url.contains('\n')
        || ["videopress", "video.wordpress", "videos.files.wordpress"]
            .iter()
            .any(|p| lower.contains(p))
    {
        return Err(Refused::new("a video address the port does not match"));
    }
    if let Some(id) = youtube_id(url) {
        return Ok(Some(("youtube", id)));
    }
    // `^.*` takes the last place the rest of the pattern matches.
    let vimeo = url
        .match_indices("vimeo.com/")
        .collect::<Vec<_>>()
        .into_iter()
        .rev()
        .find_map(|(at, found)| {
            let mut rest = url
                .get(at..)
                .unwrap_or_default()
                .strip_prefix(found)
                .unwrap_or_default();
            // `(?:[a-z]*\/)*` taken whole: a digit cannot start a segment.
            while let Some((segment, after)) = rest.split_once('/') {
                if !segment.bytes().all(|b| b.is_ascii_lowercase()) {
                    break;
                }
                rest = after;
            }
            let digits = rest.bytes().take(11).take_while(u8::is_ascii_digit).count();
            (digits >= 6).then(|| rest.get(..digits)).flatten()
        });
    if let Some(id) = vimeo {
        return Ok(Some(("vimeo", id)));
    }
    let bytes = url.as_bytes();
    let dailymotion = (0..bytes.len()).rev().find_map(|at| {
        let rest = url.get(at..).unwrap_or_default();
        let after = rest.get(16..)?;
        if !rest.starts_with("dailymotion") || rest.as_bytes().get(12..16) != Some(b"com/") {
            return None;
        }
        let after = after
            .strip_prefix("video/")
            .or_else(|| after.strip_prefix("hub/"))?;
        let length = after.find('_').unwrap_or(after.len());
        (length > 0).then(|| after.get(..length)).flatten()
    });
    Ok(dailymotion.map(|id| ("dailymotion", id)))
}

/// `date( 'H\hi\ms\s', $seconds )` in UTC, of a number control's value.
fn time_text(seconds: &Value) -> String {
    let seconds = trunc(seconds.to_float()) as i64;
    let day = seconds.rem_euclid(86_400);
    format!("{:02}h{:02}m{:02}s", day / 3600, day % 3600 / 60, day % 60)
}

/// The `\w+` a text starts with.
fn word(text: &str) -> Option<&str> {
    let length = text
        .bytes()
        .take_while(|b| b.is_ascii_alphanumeric() || *b == b'_')
        .count();
    (length > 0).then(|| text.get(..length)).flatten()
}

/// The `h` hash of a private Vimeo address: after `?h=`, `&h=` or `|h=`, or
/// after a digit and a slash, whichever comes first.
fn vimeo_hash(url: &str) -> Option<&str> {
    let bytes = url.as_bytes();
    (0..bytes.len()).find_map(|at| {
        let rest = url.get(at..).unwrap_or_default();
        let first = bytes.get(at).copied().unwrap_or_default();
        if b"?|&".contains(&first)
            && let Some(hash) = rest
                .get(1..)
                .and_then(|r| r.strip_prefix("h="))
                .and_then(word)
        {
            return Some(hash);
        }
        if first.is_ascii_digit() && bytes.get(at + 1) == Some(&b'/') {
            return rest.get(2..).and_then(word);
        }
        None
    })
}

/// `add_query_arg( $params, $url )` for an embed pattern: its own query's
/// arguments first, the others after, an empty value without its `=`.
fn add_query_arg(params: &[(String, Value)], url: &str) -> String {
    let (base, fragment) = url.split_at(url.find('#').unwrap_or(url.len()));
    let (base, query) = base.split_once('?').unwrap_or((base, ""));
    let mut all: Vec<(String, Value)> = query
        .split('&')
        .filter(|pair| !pair.is_empty())
        .map(|pair| {
            let (key, value) = pair.split_once('=').unwrap_or((pair, ""));
            (String::from(key), Value::from(value))
        })
        .collect();
    // No parameter is named as the pattern's own `feature`.
    all.extend(params.iter().cloned());
    let query = all
        .iter()
        .filter(|(_, value)| value.is_set())
        .map(|(key, value)| format!("{key}={}", value.to_php_string()))
        .collect::<Vec<_>>()
        .join("&")
        .replace("=&", "&");
    let query = query.strip_suffix('=').unwrap_or(&query);
    let joined = format!("{base}?{query}{fragment}");
    String::from(joined.trim_end_matches('?'))
}

/// `Embed::get_embed_url()`: the provider and the player's address, `None`
/// for an address no provider matches.
fn embed_url(
    url: &str,
    params: &[(String, Value)],
    settings: &Settings<'_>,
) -> Result<Option<(&'static str, String)>, Refused> {
    let Some((provider, id)) = properties(url)? else {
        return Ok(None);
    };
    let mut params = params.to_vec();
    let pattern = match provider {
        "youtube" => {
            let private = !settings.get("yt_privacy").is_empty();
            let cookie = if private { "-nocookie" } else { "" };
            format!("https://www.youtube{cookie}.com/embed/{id}?feature=oembed")
        }
        "vimeo" => {
            let start = settings.get("start");
            let time = if start.is_empty() {
                String::new()
            } else {
                time_text(start)
            };
            if let Some(hash) = vimeo_hash(url) {
                params.push((String::from("h"), Value::from(hash)));
            }
            format!("https://player.vimeo.com/video/{id}#t={time}")
        }
        _ => format!("https://dailymotion.com/embed/video/{id}"),
    };
    Ok(Some((provider, add_query_arg(&params, &pattern))))
}

/// `Embed::get_embed_html()`: `None` for an address no provider matches.
fn embed_html(
    url: &str,
    params: &[(String, Value)],
    settings: &Settings<'_>,
    wp: &dyn Wp,
) -> Result<Option<String>, Refused> {
    let Some((provider, src)) = embed_url(url, params, settings)? else {
        return Ok(None);
    };
    let autoplay = params.iter().any(|(k, _)| k == "autoplay");
    let source = if settings.get("lazy_load").is_empty() {
        "src"
    } else {
        "data-lazy-load"
    };
    Ok(Some(format!(
        "<iframe class=\"elementor-video-iframe\" allowfullscreen allow=\"{}\" title=\"{provider} Video Player\" {source}=\"{}\"></iframe>",
        if autoplay {
            "autoplay"
        } else {
            "clipboard-write"
        },
        wp.esc_attr(&src)
    )))
}

pub(crate) fn google_maps(
    settings: &Settings<'_>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    let address = settings.get("address");
    if address.is_empty() {
        return Ok(String::new());
    }
    // absint(): the integer part, without its sign; PHP reads INF and NAN as 0.
    let zoom = settings.get("zoom").get("size").to_float();
    let zoom = if zoom.is_finite() { trunc(zoom) } else { 0.0 };
    if !(-1e15..1e15).contains(&zoom) {
        return Err(Refused::new("a map zoom past the port's integers"));
    }
    let zoom = match zoom as i64 {
        0 => 10,
        zoom => zoom.unsigned_abs(),
    };
    let address = address.to_php_string();
    let query = rawurlencode(&address);
    if !site.maps_key.is_empty() {
        return Err(Refused::new("a Google Maps API key"));
    }
    let url = format!(
        "https://maps.google.com/maps?q={query}&amp;t=m&amp;z={zoom}&amp;output=embed&amp;iwloc=near"
    );
    let address = wp.esc_attr(&address);
    Ok(format!(
        "\t\t<div class=\"elementor-custom-embed\">\n\t\t\t<iframe loading=\"lazy\"\n\t\t\t\t\tsrc=\"{}\"\n\t\t\t\t\ttitle=\"{address}\"\n\t\t\t\t\taria-label=\"{address}\"\n\t\t\t></iframe>\n\t\t</div>\n\t\t",
        wp.esc_url(&url, false)
    ))
}

pub(crate) fn text_path(
    settings: &Settings<'_>,
    site: &Site<'_>,
    wp: &dyn Wp,
) -> Result<String, Refused> {
    let path = settings.get("path").to_php_string();
    if path == "custom" {
        return Err(Refused::new("a custom text path from the media library"));
    }
    let url = format!("{}svg-paths/{path}.svg", site.assets_url);
    let lower = url.to_ascii_lowercase();
    let url = ["https:", "http:"]
        .iter()
        .find(|scheme| lower.starts_with(*scheme))
        .map_or(url.as_str(), |scheme| {
            url.get(scheme.len()..).unwrap_or_default()
        });
    let text = wp.esc_attr(&settings.get("text").to_php_string());
    if !text.is_ascii() {
        return Err(Refused::new("text path text that is not ASCII"));
    }
    let mut attributes = Attributes::default();
    attributes.add("class", ["e-text-path"]);
    // htmlentities() of escaped text: only its ampersands change.
    attributes.add("data-text", [text.replace('&', "&amp;")]);
    attributes.add("data-url", [wp.esc_url(url, false)]);
    let link = settings.get("link").get("url").to_php_string();
    attributes.add("data-link-url", [wp.esc_url(&link, false)]);
    let animation = settings.get("hover_animation");
    if !animation.is_empty() {
        attributes.add(
            "class",
            [format!("elementor-animation-{}", animation.to_php_string())],
        );
    }
    Ok(format!("\t\t<div {}></div>\n\t\t", attributes.render(wp)))
}

#[cfg(test)]
mod tests;
