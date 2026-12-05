// SPDX-License-Identifier: AGPL-3.0-or-later

//! `frontend/index.php`: the maintenance page and the status and headers
//! it answers with, from the option's `options` array.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};

use crate::fonts::FONTS;
use crate::json::Json;
use crate::markup::{Wp, kses};

/// What the page reads of the site.
pub struct Site<'a> {
    /// `get_home_url()`.
    pub home: &'a str,
    /// `site_url()`.
    pub siteurl: &'a str,
    /// `get_bloginfo( 'name' )`.
    pub name: &'a str,
    /// `get_bloginfo( 'description' )`.
    pub tagline: &'a str,
    /// `get_locale()`.
    pub locale: &'a str,
    /// `is_rtl()`.
    pub rtl: bool,
    /// `$_SERVER['REQUEST_URI']`.
    pub request_uri: &'a str,
    /// `wp_create_nonce( 'mtnc_login' )`.
    pub nonce: &'a str,
}

/// The answer: status, the headers the page sets and its body.
#[derive(Debug, PartialEq)]
pub struct Answer {
    /// The status.
    pub status: u16,
    /// The headers.
    pub headers: Vec<(&'static str, &'static str)>,
    /// The page.
    pub body: String,
}

/// The plugin's version, as `?ver=` of its script.
const VERSION: &str = "4.33";
/// `filemtime()` of `frontend/css/style.css` in the archive, as `unzip` writes it in UTC.
const STYLE_VERSION: &str = "1783974808";

/// What `$a->b->c->value` reads, as text; empty for what is missing.
fn field(json: &Json, path: &[&str]) -> String {
    json.at(path).map(Json::text).unwrap_or_default()
}

/// `! empty( $a->b->c )`.
fn set(json: &Json, path: &[&str]) -> bool {
    json.at(path).is_some_and(|value| !value.is_empty())
}

/// `get_bloginfo( 'language' )`'s language attributes.
fn language_attributes(site: &Site) -> String {
    let lang = site.locale.replace('_', "-");
    if site.rtl {
        format!("dir=\"rtl\" lang=\"{lang}\"")
    } else {
        format!("lang=\"{lang}\"")
    }
}

/// `get_bunny_font()`: the font and its variants where the list has it.
fn bunny_font(font: &str) -> Option<String> {
    let (name, variants) = FONTS
        .binary_search_by(|(name, _)| name.as_bytes().cmp(font.as_bytes()))
        .ok()
        .and_then(|at| FONTS.get(at))?;
    Some(format!("{name}:{variants}"))
}

/// `add_bunny_fonts()`: every `font` field of the theme's modules.
fn bunny_fonts(theme: &Json) -> Vec<String> {
    let mut fonts = Vec::new();
    let Some(modules) = theme.get("modules") else {
        return fonts;
    };
    for module in modules.values() {
        let Some(groups) = module.get("groups") else {
            continue;
        };
        for group in groups.values() {
            let Some(fields) = group.get("fields") else {
                continue;
            };
            for entry in fields.values() {
                if entry.get("type").map(Json::text).as_deref() == Some("font") {
                    let value = entry.get("value").map(Json::text).unwrap_or_default();
                    fonts.extend(bunny_font(&esc_attr(&value)));
                }
            }
        }
    }
    fonts
}

/// `pathinfo( $path, PATHINFO_EXTENSION )`.
fn extension(path: &str) -> String {
    let base = path
        .trim_end_matches('/')
        .rsplit('/')
        .next()
        .unwrap_or_default();
    base.rsplit_once('.')
        .map(|(_, ext)| ext.replace('.', ""))
        .unwrap_or_default()
}

/// `round( $x / 2 )` as PHP prints it.
fn half(spacing: &str) -> String {
    let number: f64 = spacing.trim().parse().unwrap_or(0.0);
    let half = number / 2.0;
    let rounded = (half + 0.5_f64.copysign(half)) as i64;
    if rounded == 0 && half.is_sign_negative() {
        return "-0".into();
    }
    rounded.to_string()
}

/// `str_replace( 'percent', '%', $unit )` after the value, for a layout field.
fn sized(layout: &Json, name: &str) -> Option<String> {
    let entry = layout.get(name)?;
    let value = entry.get("value")?;
    if value.is_empty() {
        return None;
    }
    let unit = entry.get("unit_value").map(Json::text).unwrap_or_default();
    Some(format!("{}{}", value.text(), unit.replace("percent", "%")))
}

/// `get_module_style()`.
fn module_style(theme: &Json, module: &Json) -> String {
    let mut styles = format!(
        "padding:0px; margin:{}px auto; text-align:center;",
        half(&field(theme, &["modules_spacing"]))
    );
    let layout = module
        .at(&["groups", "layout", "fields"])
        .cloned()
        .unwrap_or(Json::Null);
    for (property, name) in [
        ("padding-top", "padding_top"),
        ("padding-right", "padding_right"),
        ("padding-bottom", "padding_bottom"),
        ("padding-left", "padding_left"),
        ("margin-top", "margin_top"),
        ("margin-right", "margin_right"),
        ("margin-bottom", "margin_bottom"),
        ("margin-left", "margin_left"),
    ] {
        if let Some(value) = sized(&layout, name) {
            styles.push_str(&format!("{property}:{value};"));
        }
    }
    if set(&layout, &["background_color", "value"]) {
        styles.push_str(&format!(
            "background-color:{};",
            field(&layout, &["background_color", "value"])
        ));
    }
    if set(&layout, &["background", "value"]) {
        styles.push_str(&format!(
            "background:url({});",
            field(&layout, &["background", "value"])
        ));
    }
    if field(module, &["type"]) == "footer" {
        styles.push_str("position:absolute; bottom:0px; left: 0px;");
    }
    styles
}

/// One declaration of a module's text style, for a field set.
fn declaration(fields: &Json, name: &str, property: &str, quote: &str, unit: bool) -> String {
    if !set(fields, &[name, "value"]) {
        return String::new();
    }
    let value = field(fields, &[name, "value"]);
    let unit = if unit {
        field(fields, &[name, "unit_value"])
    } else {
        String::new()
    };
    format!("{property}:{quote}{value}{unit}{quote};")
}

/// What one module prints inside its wrappers, through KSES.
fn module_body<W: Wp>(wp: &W, module: &Json) -> String {
    match field(module, &["type"]).as_str() {
        "logo" => {
            let fields = module
                .at(&["groups", "logo", "fields"])
                .cloned()
                .unwrap_or(Json::Null);
            let mut styles = String::new();
            for (name, property) in [("width", "width"), ("height", "height")] {
                if set(&fields, &[name, "value"]) {
                    let unit = field(&fields, &[name, "unit_value"]).replace("percent", "%");
                    styles.push_str(&format!(
                        "{property}:{}{unit};",
                        field(&fields, &[name, "value"])
                    ));
                }
            }
            // `Our "logo"` leaves junk after the title that KSES drops; other quotes are left out.
            let given = field(&fields, &["title", "value"]);
            let title = match given.split_once('"') {
                _ if !set(&fields, &["title", "value"]) || given.contains(['<', '>']) => None,
                None => Some(given.as_str()),
                Some((kept, junk)) => junk
                    .strip_suffix('"')
                    .filter(|word| word.bytes().all(|b| b.is_ascii_alphanumeric()))
                    .map(|_| kept),
            }
            .map(|title| format!("title=\"{title}\""))
            .unwrap_or_default();
            let src = field(&fields, &["logo", "value"]);
            kses(
                wp,
                &format!("<img {title} style=\"{styles}\" src=\"{src}\" />"),
            )
        }
        "header" => {
            let fields = module
                .at(&["groups", "header", "fields"])
                .cloned()
                .unwrap_or(Json::Null);
            let styles = [
                declaration(&fields, "font", "font-family", "", false),
                declaration(&fields, "font_size", "font-size", "", true),
                declaration(&fields, "color", "color", "", false),
                declaration(&fields, "line_height", "line-height", "", true),
                declaration(&fields, "text_align", "text-align", "", false),
            ]
            .concat();
            let text = field(&fields, &["text", "value"]);
            kses(wp, &format!("<h2 style=\"{styles}\">{text}</h2>"))
        }
        "footer" | "content" => {
            let fields = module
                .at(&["groups", "col1", "fields"])
                .cloned()
                .unwrap_or(Json::Null);
            let styles = [
                declaration(&fields, "font", "font-family", "'", false),
                declaration(&fields, "font_size", "font-size", "", true),
                declaration(&fields, "color", "color", "", false),
                declaration(&fields, "line_height", "line-height", "", true),
            ]
            .concat();
            let text = field(&fields, &["text", "value"]);
            kses(wp, &format!("<div style=\"{styles}\">{text}</div>"))
        }
        _ => String::new(),
    }
}

/// `$mtnc_options_style`.
fn options_style(theme: &Json) -> String {
    let mut style = String::new();
    if set(theme, &["background_color"]) {
        let color = esc_attr(&field(theme, &["background_color"]));
        style.push_str(&format!(
            "body {{background-color: {color}}}.preloader {{background-color: {color}}}"
        ));
    }
    if set(theme, &["background_image"]) {
        style.push_str(&format!(
            "\n        .mtnc-background-image{{\n            background-image: url(\"{}\");\n            width: 110%;\n            height: 110%;\n            position: fixed;\n            top: 0;\n            left: 0;\n            bottom: 0;\n            right: 0;\n            margin:-5%;",
            esc_html(&field(theme, &["background_image"]))
        ));
        if set(theme, &["background_size_opt"]) {
            style.push_str(&format!(
                "background-size: {};",
                esc_html(&field(theme, &["background_size_opt"]))
            ));
        }
        if set(theme, &["background_position"]) {
            style.push_str(&format!(
                "background-position: {};",
                esc_html(&field(theme, &["background_position"]))
            ));
        }
        style.push_str("\n        }\r\n");
    }
    let blur = field(theme, &["background_blur"]);
    if set(theme, &["background_blur"]) && blur.trim().parse::<f64>().is_ok_and(|n| n > 0.0) {
        let blur = esc_html(&blur);
        style.push_str(&format!(
            ".mtnc-background-image{{-webkit-filter: blur({blur}px);-moz-filter: blur({blur}px);-o-filter: blur({blur}px);-ms-filter: blur({blur}px);filter:blur({blur}px);filter:progid:DXImageTransform.Microsoft.Blur(PixelRadius={blur}, enabled='true');}}"
        ));
    }
    if set(theme, &["body_font"]) {
        style.push_str(&format!(
            "body {{font-family: {}; }}",
            esc_attr(&field(theme, &["body_font"]))
        ));
    }
    if set(theme, &["body_link_color"]) {
        let color = esc_attr(&field(theme, &["body_link_hover_color"]));
        style.push_str(&format!(
            "a, #login-form a.lost-pass, .maintenance a{{color: {color}; }}"
        ));
        style.push_str(&format!(
            "a:hover, .login-form a.lost-pass:hover, .maintenance a:hover{{color: {color}; }}"
        ));
    }
    if set(theme, &["body_font_color"]) {
        let color = esc_attr(&field(theme, &["body_font_color"]));
        style.push_str(&format!("body, #login-form, .site-title, .preloader i, .login-form, .login-form a.lost-pass, .btn-open-login-form, .site-content, .user-content-wrapper, .user-content, footer{{color: {color};}} "));
        style.push_str(&format!("a.close-user-content, #mailchimp-box form input[type=\"submit\"], .login-form input#submit.button  {{border-color:{color}}} "));
        style.push_str(&format!(
            "input[type=\"submit\"]:hover{{background-color:{color}}} "
        ));
        style.push_str(&format!("input:-webkit-autofill, input:-webkit-autofill:focus{{-webkit-text-fill-color:{color}}} "));
    }
    if set(theme, &["login_background_color"]) {
        let color = esc_attr(&field(theme, &["login_background_color"]));
        style.push_str(&format!(
            "body .login-form-container{{background-color:{color}}}"
        ));
        style.push_str(&format!(
            ".btn-open-login-form,.side-button{{background-color:{color}}}"
        ));
        style.push_str(&format!("input:-webkit-autofill, input:-webkit-autofill:focus{{-webkit-box-shadow:0 0 0 50px {color} inset}}"));
        style.push_str(&format!("input[type='submit']:hover{{color:{color}}} "));
        style.push_str(&format!(
            "#custom-subscribe #submit-subscribe:before{{background-color:{color}}} "
        ));
    }
    if set(theme, &["custom_css"]) {
        style.push_str(&field(theme, &["custom_css"]).replace("\\\"", "\""));
    }
    if set(theme, &["content_overlay"]) {
        style.push_str(&format!(
            ".mtnc-overlay{{background-color: {};}}",
            esc_attr(&field(theme, &["content_overlay_color"]))
        ));
        if theme
            .get("content_overlay_shadow_color")
            .is_some_and(|v| *v != Json::Null)
        {
            style.push_str(&format!(
                ".mtnc-overlay{{box-shadow: 0 0 10px 0 {};}}",
                esc_attr(&field(theme, &["content_overlay_shadow_color"]))
            ));
        }
        style.push_str(&format!(
            ".mtnc-overlay{{max-width: {}px;}}",
            esc_attr(&field(theme, &["content_width"]))
        ));
        style.push_str(match field(theme, &["content_position"]).as_str() {
            "left" => ".mtnc-overlay{margin: 80px auto auto 80px;}",
            "right" => ".mtnc-overlay{margin: 80px 80px auto auto;}",
            "center" => ".mtnc-overlay{margin: 80px auto auto auto;}",
            "middle" => ".mtnc-overlay{margin: 0; position: absolute; top: 50%; left: 50%; width: 100%; transform: translate(-50%, -50%); padding-bottom:50px;}",
            "bottom" => ".mtnc-overlay{margin: 0 auto; position: absolute; left: 50%; transform: translate(-50%, -5%); bottom: 0; padding-bottom:50px;}",
            _ => "",
        });
    }
    style
}

/// The background after the content: the video, or the image's div.
fn background(theme: &Json) -> String {
    if field(theme, &["background_type"]) != "video" {
        return format!(
            "<div class=\"mtnc-background-image {}\"></div>",
            esc_html(&field(theme, &["background_image_filter"]))
        );
    }
    let mut fallback = field(theme, &["background_video_fallback"]);
    if fallback.to_ascii_lowercase().contains("undefined index") {
        fallback = String::new();
    }
    let video = field(theme, &["background_video"]);
    let video = video.split('?').next().unwrap_or_default();
    let has = !fallback.is_empty() && fallback != "0";
    format!(
        "<div class=\"video-background\"><div class=\"video-foreground {}{}\" {}>\n            <iframe src=\"https://www.youtube.com/embed/{}?controls=0&amp;showinfo=0&amp;rel=0&amp;autoplay=1&loop=1&amp;mute=1&version=3&playlist={}\" frameborder=\"0\"></iframe></div></div>",
        if has { "mobile-fallback" } else { "" },
        esc_html(&field(theme, &["background_video_filter"])),
        if has {
            format!("style=\"background-image:url({});\"", esc_html(&fallback))
        } else {
            String::new()
        },
        esc_html(video),
        esc_html(video),
    )
}

/// The page the plugin answers with.
pub fn render<W: Wp>(wp: &W, site: &Site, options: &Json, preview: Option<&str>) -> Answer {
    // `str_replace` runs the inner call first: the title token, then the tagline's.
    let title = field(options, &["title"])
        .replace("%sitetitle%", site.name)
        .replace("%sitetagline%", site.tagline);
    let description = field(options, &["description"]);
    let themes = options.get("themes").cloned().unwrap_or(Json::Null);
    let mut theme_id = field(options, &["theme_global"]);
    if let Some(wanted) = preview
        && wanted.len() == 32
        && themes.get(wanted).is_some()
    {
        theme_id = esc_attr(wanted);
    }
    let theme = themes.get(&theme_id).cloned().unwrap_or(Json::Null);

    let mut headers = Vec::new();
    if set(options, &["no_cache_headers"]) {
        headers.push(("Expires", "Wed, 11 Jan 1984 05:00:00 GMT"));
        headers.push((
            "Cache-Control",
            "no-cache, must-revalidate, max-age=0, no-store, private",
        ));
    }
    let mut status = 200;
    if set(options, &["blockse"]) {
        status = 503;
        headers.push(("Retry-After", "3600"));
    }

    let plugin_url = format!("{}/wp-content/plugins/maintenance/", site.siteurl);
    let logo = field(options, &["social_preview"]);
    let logo = if logo.is_empty() || logo == "0" {
        None
    } else {
        Some(esc_attr(&logo))
    };
    let mut fonts = bunny_fonts(&theme);
    let body_font = field(&theme, &["body_font"]);
    if set(&theme, &["body_font"])
        && ![
            "Arial",
            "Helvetica",
            "Georgia",
            "Times New Roman",
            "Tahoma",
            "Verdana",
            "Geneva",
        ]
        .contains(&body_font.as_str())
    {
        fonts.push(body_font);
    }

    let mut out = String::new();
    out.push_str(&format!(
        "<!DOCTYPE html>\n<html {}>\n\n<head>\n    <meta charset=\"UTF-8\" />\n    ",
        language_attributes(site)
    ));
    out.push_str(&format!("    <title>{}</title>\n    ", esc_attr(&title)));
    if set(options, &["favicon"]) {
        let url = wp
            .esc_url(&field(options, &["favicon"]))
            .replace("&#038;", "&")
            .replace("&#039;", "'");
        out.push_str(&format!(
            "        <link rel=\"shortcut icon\" href=\"{url}\" />\n    "
        ));
    }
    out.push_str("\n    <meta name=\"viewport\" content=\"width=device-width, maximum-scale=1, initial-scale=1, minimum-scale=1\">\n");
    out.push_str(&format!(
        "    <meta name=\"description\" content=\"{}\" />\n",
        esc_attr(&description)
    ));
    out.push_str("    <meta http-equiv=\"X-UA-Compatible\" content=\"\" />\n");
    out.push_str(&format!(
        "    <meta property=\"og:site_name\" content=\"{} - {}\" />\n",
        esc_attr(&title),
        esc_attr(&description)
    ));
    out.push_str(&format!(
        "    <meta property=\"og:title\" content=\"{}\" />\n",
        esc_attr(&title)
    ));
    out.push_str("    <meta property=\"og:type\" content=\"Maintenance\" />\n");
    out.push_str(&format!(
        "    <meta property=\"og:url\" content=\"{}\" />\n",
        wp.esc_url(site.siteurl)
    ));
    out.push_str(&format!(
        "    <meta property=\"og:description\" content=\"{}\" />\n    ",
        esc_attr(&description)
    ));
    if let Some(logo) = &logo {
        let url = wp.esc_url(logo);
        out.push_str(&format!(
            "        <meta property=\"og:image\" content=\"{url}\" />\n        <meta property=\"og:image:url\" content=\"{url}\" />\n        <meta property=\"og:image:secure_url\" content=\"{url}\" />\n        <meta property=\"og:image:type\" content=\"{}\" />\n    ",
            esc_attr(&extension(logo))
        ));
    }
    out.push_str("    <link rel=\"profile\" href=\"http://gmpg.org/xfn/11\" />\n");
    out.push_str(&format!(
        "    <link rel=\"pingback\" href=\"{}\" />\n\n    ",
        wp.esc_url(&format!("{}/xmlrpc.php", site.siteurl))
    ));
    if !fonts.is_empty() {
        out.push_str(&format!(
            "<link rel=\"stylesheet\" href=\"{}\">",
            wp.esc_url(&format!(
                "https://fonts.bunny.net/css?family={}",
                fonts.join("|")
            ))
        ));
    }
    out.push_str(&format!(
        "<script type=\"text/javascript\" src=\"{}\"></script>",
        wp.esc_url(&format!("{}/wp-includes/js/jquery/jquery.js", site.siteurl))
    ));
    out.push_str(&format!(
        "<script src=\"{}\" id=\"frontend-js\"></script>",
        wp.esc_url(&format!(
            "{plugin_url}frontend/js/frontend.js?ver={VERSION}"
        ))
    ));
    out.push_str(&format!(
        "<link rel=\"stylesheet\" href=\"{}\">",
        wp.esc_url(&format!(
            "{}/wp-includes/css/dashicons.min.css",
            site.siteurl
        ))
    ));
    out.push_str(&format!(
        "<link rel='stylesheet' id='mtnc-style-css' href='{}' media='all' />\n",
        wp.esc_url(&format!(
            "{plugin_url}frontend/css/style.css?ver={STYLE_VERSION}"
        ))
    ));
    if set(options, &["analytics"]) {
        out.push_str(&format!(
            "<script>\n        (function(i,s,o,g,r,a,m){{i['GoogleAnalyticsObject']=r;i[r]=i[r]||function(){{\n        (i[r].q=i[r].q||[]).push(arguments)}},i[r].l=1*new Date();a=s.createElement(o),\n        m=s.getElementsByTagName(o)[0];a.async=1;a.src=g;m.parentNode.insertBefore(a,m)\n        }})(window,document,'script','https://www.google-analytics.com/analytics.js','ga');\n        ga('create', '{}', 'auto');\n        ga('send', 'pageview');\n      </script>",
            esc_html(&field(options, &["analytics"]))
        ));
    }
    out.push_str("<style type=\"text/css\">");
    out.push_str(&kses(wp, &options_style(&theme)));
    out.push_str(
        "</style>       \n</head>\n\n<body class=\"maintenance \">\n\n<div class=\"preloader\">\n",
    );
    if theme
        .get("preloader_background_image")
        .is_some_and(|v| !v.is_empty())
    {
        out.push_str(&format!(
            "<img src=\"{}\" />",
            esc_html(&field(&theme, &["preloader_background_image"]))
        ));
    } else {
        out.push_str("<i class=\"fi-widget\" aria-hidden=\"true\"></i>");
    }
    out.push_str("</div>\n\n    <div class=\"main-container\">\n");

    let locked = !field(options, &["maintenance_password"]).is_empty();
    let overlay = set(&theme, &["content_overlay"]);
    if !locked {
        out.push_str(&" ".repeat(32));
        out.push_str("<div id=\"wrapper\">\n                ");
        if overlay {
            out.push_str("<div class=\"mtnc-overlay\">");
        }
        let modules = theme.get("modules").cloned().unwrap_or(Json::Null);
        let order = theme
            .get("modules_order")
            .map(|o| o.values())
            .unwrap_or_default();
        for id in order {
            let id = id.text();
            let Some(module) = modules.get(&id) else {
                continue;
            };
            out.push_str(&format!(
                "<div class=\"mtnc_module\" id=\"{}\" style=\"{}\">",
                esc_attr(&id),
                esc_html(&module_style(&theme, module))
            ));
            if !overlay {
                out.push_str(&format!(
                    "<div style=\"margin: 0 auto; overflow: hidden; max-width: {}px\">",
                    esc_attr(&field(&theme, &["content_width"]))
                ));
            }
            out.push_str(&module_body(wp, module));
            if !overlay {
                out.push_str("</div>");
            }
            out.push_str("</div>");
        }
        if overlay {
            out.push_str("</div>");
        }
        out.push_str("            </div> <!-- end wrapper -->\n");
        out.push_str(&" ".repeat(52));
    } else {
        out.push_str(&" ".repeat(16));
    }
    out.push_str(&background(&theme));
    out.push_str("    </div>\n    \n        ");

    let login = options.get("login_button").is_some_and(Json::is_one);
    let nonce_field = format!(
        "<input type=\"hidden\" id=\"mtnc_login_check\" name=\"mtnc_login_check\" value=\"{}\" /><input type=\"hidden\" name=\"_wp_http_referer\" value=\"{}\" />",
        site.nonce,
        esc_attr(site.request_uri)
    );
    if login {
        let tooltip = esc_html(&field(options, &["wplogin_button_tooltip"]));
        out.push_str(&format!(
            "        <div class=\"login-form-container\" style=\"display:block;\">\n            <form name=\"login-form\" id=\"login-form\" class=\"login-form\" method=\"post\"><label>User Login</label><span class=\"login-error\"></span><span class=\"licon user-icon\"><input type=\"text\" name=\"log\" id=\"log\" value=\"\" size=\"20\"  class=\"input username\" placeholder=\"Username\"/></span><span class=\"picon pass-icon\"><input type=\"password\" name=\"pwd\" id=\"login_password\" value=\"\" size=\"20\"  class=\"input password\" placeholder=\"Password\" /></span><a class=\"lost-pass\" href=\"{}\" title=\"Lost Password\">Lost Password</a><input type=\"submit\" class=\"button\" name=\"submit\" id=\"submit\" value=\"Login\" tabindex=\"4\" /><input type=\"hidden\" name=\"is_custom_login\" value=\"1\" />{nonce_field}{nonce_field}</form>\n            <div id=\"btn-open-login-form\" class=\"side-button login-button\" alt=\"{tooltip}\" title=\"{tooltip}\">\n              <i class=\"fab fa-wordpress\"></i>\n            </div>\n        </div>\n\n        \n    ",
            wp.esc_url(&format!("{}/wp-login.php?action=lostpassword", site.siteurl))
        ));
    }
    if options.get("password_button").is_some_and(Json::is_one) {
        let tooltip = match options.get("login_button_tooltip") {
            Some(value) if *value != Json::Null => esc_html(&value.text()),
            _ => String::from("Direct Access login"),
        };
        out.push_str(&format!(
            "<div class=\"side-button auth-button\" title=\"{tooltip}\" id=\"mtnc-access-show-form\"><i class=\"fas fa-unlock-alt\"></i></div>"
        ));
    }
    out.push_str("\n</body>\n\n</html>");
    Answer {
        status,
        headers,
        body: out,
    }
}

#[cfg(test)]
mod tests;
