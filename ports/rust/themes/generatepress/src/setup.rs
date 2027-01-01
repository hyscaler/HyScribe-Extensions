// SPDX-License-Identifier: AGPL-3.0-or-later

//! The theme's hooks on WordPress's own actions and filters:
//! `generate_setup()`, its widget areas, scripts and styles
//! (`inc/general.php`), the dynamic CSS's enqueue (`inc/css-output.php`),
//! the body and post classes of `inc/markup.php` and the filters of
//! `inc/structure/`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{Value, context, json, reads, theme};

use crate::dynamic_css;
use crate::php::Php;
use crate::settings::Settings;
use crate::site::{Hooked, Site, json_list, php_bool, post_meta, strings};
use crate::structure::{fire, home};
use crate::{
    Answer, Made, VERSION, all, bytes, esc_attr, esc_url, filter, filter_text, first, get, is,
    off_page, php_string, served, text, theme_mod, tr, tr_x, why,
};

/// `generate_get_editor_color_palette()` as JSON.
fn palette(o: &Settings) -> String {
    let colors = o.option("global_colors");
    let fixed = php_bool(&filter(
        "generate_color_palette_use_static_colors",
        Value::Bool(false),
        &[],
    ));
    let entries: Vec<String> = colors
        .members()
        .into_iter()
        .map(|(_, data)| {
            let slug = data.key("slug").to_php_string();
            let color = match fixed {
                true => data.key("color").to_php_string(),
                false => format!("var(--{slug})"),
            };
            json::object(&[
                ("name", &json::string(&data.key("name").to_php_string())),
                ("slug", &json::string(&slug)),
                ("color", &json::string(&color)),
            ])
        })
        .collect();
    format!("[{}]", entries.join(","))
}

/// `generate_setup()`, on `after_setup_theme`.
pub(crate) fn setup(_: Vec<Value>) -> Answer {
    let settings = Site::settings()?;
    let listed = |json: &str| [Value::Json(json.into())];
    let mut done = Vec::new();
    for feature in ["automatic-feed-links", "post-thumbnails"] {
        done.push(theme::add_support(feature, &[]));
    }
    let formats = r#"["aside","image","video","quote","link","status"]"#;
    done.push(theme::add_support("post-formats", &listed(formats)));
    for feature in ["woocommerce", "title-tag"] {
        done.push(theme::add_support(feature, &[]));
    }
    let html5 =
        r#"["search-form","comment-form","comment-list","gallery","caption","script","style"]"#;
    done.push(theme::add_support("html5", &listed(html5)));
    for feature in [
        "customize-selective-refresh-widgets",
        "align-wide",
        "responsive-embeds",
    ] {
        done.push(theme::add_support(feature, &[]));
    }
    let palette = palette(&settings);
    if palette != "[]" {
        done.push(theme::add_support(
            "editor-color-palette",
            &listed(&palette),
        ));
    }
    let logo = r#"{"height":70,"width":350,"flex-height":true,"flex-width":true}"#;
    done.push(theme::add_support("custom-logo", &listed(logo)));
    let primary = tr("Primary Menu");
    done.push(theme::register_nav_menus(&[("primary", &primary)]));
    done.push(theme::set_content_width(1200));
    done.push(theme::add_support("editor-styles", &[]));
    let mut own = alloc::vec![String::from("assets/css/admin/block-editor.css")];
    // GeneratePress_Typography::add_editor_styles(), on the same filter.
    if settings.option("use_dynamic_typography").truthy() {
        own.push("assets/css/admin/editor-typography.css".into());
    }
    let styles = strings(&filter("generate_editor_styles", json_list(&own), &[]));
    let styles: Vec<&str> = styles.iter().map(String::as_str).collect();
    done.push(theme::add_editor_style(&styles));
    all(done).map(|()| Value::Null)
}

/// `generate_widgets_init()`, on `widgets_init`.
pub(crate) fn widgets_init(_: Vec<Value>) -> Answer {
    let areas = [
        ("sidebar-1", "Right Sidebar"),
        ("sidebar-2", "Left Sidebar"),
        ("header", "Header"),
        ("footer-1", "Footer Widget 1"),
        ("footer-2", "Footer Widget 2"),
        ("footer-3", "Footer Widget 3"),
        ("footer-4", "Footer Widget 4"),
        ("footer-5", "Footer Widget 5"),
        ("footer-bar", "Footer Bar"),
        ("top-bar", "Top Bar"),
    ];
    let before_title = filter_text("generate_start_widget_title", "<h2 class=\"widget-title\">");
    let after_title = filter_text("generate_end_widget_title", "</h2>");
    for (id, name) in areas {
        let args = json::object(&[
            ("name", &json::string(&tr(name))),
            ("id", &json::string(id)),
            (
                "before_widget",
                &json::string("<aside id=\"%1$s\" class=\"widget inner-padding %2$s\">"),
            ),
            ("after_widget", "\"</aside>\""),
            ("before_title", &json::string(&before_title)),
            ("after_title", &json::string(&after_title)),
        ]);
        theme::register_sidebar(&args).map_err(why)?;
    }
    Ok(Value::Null)
}

/// A file of the package's `public/` at a version.
fn asset(kind: AssetKind, handle: &str, src: &str, version: &str, placement: &str) -> Asset {
    Asset {
        kind,
        handle: handle.into(),
        src: src.into(),
        deps: Vec::new(),
        version: Some(version.into()),
        placement: placement.into(),
    }
}

fn style(handle: &str, src: &str) -> Asset {
    asset(AssetKind::Style, handle, src, VERSION, "all")
}

fn script(handle: &str, src: &str) -> Asset {
    asset(AssetKind::Script, handle, src, VERSION, "true")
}

/// `wp_enqueue_style()` or `wp_enqueue_script()` with a source.
fn enqueue(asset: &Asset) -> Result<(), hyscribe_sdk::SdkError> {
    assets::register(asset).and_then(|()| assets::enqueue(asset.kind, &asset.handle))
}

/// `generate_add_inline_script( $handle, $data, $var )`.
fn inline_script(handle: &str, data: &str, var: &str) -> Result<(), hyscribe_sdk::SdkError> {
    assets::add_inline(
        AssetKind::Script,
        handle,
        &format!("var {var} = {data};"),
        true,
    )
}

/// A filtered array as the JSON `wp_json_encode()` writes of it.
fn filtered_json(hook: &str, own: String) -> String {
    match filter(hook, Value::Json(own.clone()), &[]) {
        Value::Json(json) => json,
        _ => own,
    }
}

/// `generate_scripts()`, on `wp_enqueue_scripts`.
pub(crate) fn scripts(_: Vec<Value>) -> Answer {
    let child = child_version()?;
    let site = Site::load()?;
    let mut done = Vec::new();
    if site.flex {
        let count = php_string(&get("get_comments_number", &[])?);
        if site.tag("is_singular") && (is("comments_open", &[])? || count != "0") {
            done.push(enqueue(&style(
                "generate-comments",
                "assets/css/components/comments.min.css",
            )));
        }
        let areas = [
            "top-bar",
            "footer-bar",
            "footer-1",
            "footer-2",
            "footer-3",
            "footer-4",
            "footer-5",
        ];
        if areas.iter().any(|area| site.active(area)) {
            done.push(enqueue(&style(
                "generate-widget-areas",
                "assets/css/components/widget-areas.min.css",
            )));
        }
        done.push(enqueue(&style("generate-style", "assets/css/main.min.css")));
    } else if site.o.option("combine_css").truthy() {
        done.push(enqueue(&style("generate-style", "assets/css/all.min.css")));
    } else {
        done.push(enqueue(&style(
            "generate-style-grid",
            "assets/css/unsemantic-grid.min.css",
        )));
        done.push(enqueue(&style(
            "generate-style",
            "assets/css/style.min.css",
        )));
        done.push(enqueue(&style(
            "generate-mobile-style",
            "assets/css/mobile.min.css",
        )));
    }
    if site.is("icons", "font") {
        done.push(enqueue(&style(
            "generate-font-icons",
            "assets/css/components/font-icons.min.css",
        )));
    }
    let essentials = site.o.option("font_awesome_essentials").truthy();
    if !php_bool(&filter(
        "generate_fontawesome_essentials",
        Value::Bool(essentials),
        &[],
    )) {
        let awesome = asset(
            AssetKind::Style,
            "font-awesome",
            "assets/css/components/font-awesome.min.css",
            "4.7",
            "all",
        );
        done.push(enqueue(&awesome));
    }
    if site.o.rtl {
        let file = if site.flex {
            "assets/css/main-rtl.min.css"
        } else {
            "assets/css/style-rtl.min.css"
        };
        done.push(enqueue(&style("generate-rtl", file)));
    }
    if let Some(version) = child
        && php_bool(&filter(
            "generate_load_child_theme_stylesheet",
            Value::Bool(true),
            &[],
        ))
    {
        // `get_stylesheet_uri()`: the host serves `style.css` from the
        // stylesheet's folder, the child's.
        let child = Asset {
            kind: AssetKind::Style,
            handle: "generate-child".into(),
            src: "style.css".into(),
            deps: alloc::vec!["generate-style".into()],
            version,
            placement: "all".into(),
        };
        done.push(enqueue(&child));
    }
    let open = json::string(&esc_attr(&tr("Open Sub-Menu")));
    let close = json::string(&esc_attr(&tr("Close Sub-Menu")));
    let active_menu = Php::Str(site.location.clone()).truthy();
    if php_bool(&filter(
        "generate_has_active_menu",
        Value::Bool(active_menu),
        &[],
    )) {
        done.push(enqueue(&script("generate-menu", "assets/js/menu.min.js")));
        let args = format!(
            "{{\"toggleOpenedSubMenus\":true,\"openSubMenuLabel\":{open},\"closeSubMenuLabel\":{close}}}"
        );
        let args = filtered_json("generate_localize_js_args", args);
        done.push(inline_script("generate-menu", &args, "generatepressMenu"));
    }
    if site.is("nav_dropdown_type", "click") || site.is("nav_dropdown_type", "click-arrow") {
        done.push(enqueue(&script(
            "generate-dropdown-click",
            "assets/js/dropdown-click.min.js",
        )));
        let args = format!("{{\"openSubMenuLabel\":{open},\"closeSubMenuLabel\":{close}}}");
        done.push(inline_script(
            "generate-dropdown-click",
            &args,
            "generatepressDropdownClick",
        ));
    }
    if dynamic_css::modal_on(&site.o, &Hooked) {
        done.push(enqueue(&script("generate-modal", "assets/dist/modal.js")));
    }
    if site.is("nav_search", "enable") {
        done.push(enqueue(&script(
            "generate-navigation-search",
            "assets/js/navigation-search.min.js",
        )));
        let args = format!(
            "{{\"open\":{},\"close\":{}}}",
            json::string(&esc_attr(&tr("Open Search Bar"))),
            json::string(&esc_attr(&tr("Close Search Bar")))
        );
        done.push(inline_script(
            "generate-navigation-search",
            &args,
            "generatepressNavSearch",
        ));
    }
    if site.is("back_to_top", "enable") {
        done.push(enqueue(&script(
            "generate-back-to-top",
            "assets/js/back-to-top.min.js",
        )));
        let args = filtered_json("generate_back_to_top_js_args", "{\"smooth\":true}".into());
        done.push(inline_script(
            "generate-back-to-top",
            &args,
            "generatepressBackToTop",
        ));
    }
    if site.tag("is_singular") && is("comments_open", &[])? {
        let threaded = crate::once::option("thread_comments").map_err(why)?;
        if threaded.as_ref().is_some_and(php_bool) {
            done.push(assets::enqueue(AssetKind::Script, "comment-reply"));
        }
    }
    all(done).map(|()| Value::Null)
}

/// `is_child_theme()`, the `stylesheet` and `template` options differing,
/// with the version `generate-child` is versioned by: PHP takes the time of
/// the child's `style.css`, which a component cannot read, so the child's
/// `Version` where the host serves `wp_get_theme()` (only for its embedded
/// themes on HyScribe 0.2.13), else none, the host's default.
fn child_version() -> Result<Option<Option<String>>, String> {
    let [stylesheet, template] = option(["stylesheet", "template"])?;
    if stylesheet.to_php_string() == template.to_php_string() {
        return Ok(None);
    }
    let theme = served(hyscribe_sdk::site::wp_get_theme(), Value::Null)?;
    let version = Php::from_value(&theme).key("Version").to_php_string();
    Ok(Some(Some(version).filter(|version| !version.is_empty())))
}

/// `get_option()` of each name, false where unset.
fn option<const N: usize>(names: [&str; N]) -> Result<[Php; N], String> {
    let held = crate::options(names)?;
    Ok(held.map(|value| value.as_ref().map_or(Php::Bool(false), Php::from_value)))
}

/// `generate_set_dynamic_css_cache()` on `init`, which the host does not
/// give extensions, run here first; then `generate_enqueue_dynamic_css()`,
/// on `wp_enqueue_scripts` at 50.
pub(crate) fn dynamic_css(_: Vec<Value>) -> Answer {
    let mut site = Site::load()?;
    site.o.font_categories = font_categories()?;
    let page = site.page();
    let cache_off = !site.o.option("dynamic_css_cache").truthy();
    let skip = php_bool(&filter(
        "generate_dynamic_css_skip_cache",
        Value::Bool(cache_off),
        &[],
    ));
    if !skip {
        let [cached, version] = option([
            "generate_dynamic_css_output",
            "generate_dynamic_css_cached_version",
        ])?;
        if !cached.truthy() || version != Php::Str(VERSION.into()) {
            let css = strip_tags(&dynamic_css::dynamic(&site.o, &page, &Hooked))?;
            // A site that may not write (shadow mode) prints the CSS uncached,
            // as PHP does when update_option() fails.
            let _ = crate::once::set_option("generate_dynamic_css_output", &Value::Text(css), None);
            let _ = crate::once::set_option(
                "generate_dynamic_css_cached_version",
                &text(VERSION),
                None,
            );
        }
    }
    let external = php_bool(&filter(
        "generate_using_dynamic_css_external_file",
        Value::Bool(false),
        &[],
    ));
    let [cached] = option(["generate_dynamic_css_output"])?;
    let css = if external {
        String::new()
    } else if !cached.truthy() || skip {
        dynamic_css::dynamic(&site.o, &page, &Hooked)
    } else {
        format!("{}/* End cached CSS */", cached.to_php_string())
    };
    let css = format!("{css}{}", dynamic_css::no_cache(&site.o, &page, &Hooked));
    assets::add_inline(
        AssetKind::Style,
        "generate-style",
        &strip_tags(&css)?,
        false,
    )
    .map_err(why)?;
    Ok(Value::Null)
}

/// The `<font>_category` theme mods the legacy typography reads.
fn font_categories() -> Result<Vec<(String, String)>, String> {
    let mut found = Vec::new();
    let keys = crate::defaults::FONTS.iter().map(|(key, _)| *key);
    for key in keys.filter(|key| key.ends_with("_category")) {
        if let Some(value) = theme_mod(key)? {
            found.push((key.into(), php_string(&value)));
        }
    }
    Ok(found)
}

/// `wp_strip_all_tags( $text )`; the text as it is where the host does
/// not serve it.
fn strip_tags(text: &str) -> Result<String, String> {
    served(
        hyscribe_sdk::format::wp_strip_all_tags(text, false),
        text.into(),
    )
}

/// Classes added to a filter's list.
fn appended(classes: Value, added: &[String]) -> Value {
    let mut list = strings(&classes);
    list.extend(added.iter().cloned());
    json_list(&list)
}

/// `generate_body_classes()`, on `body_class`.
pub(crate) fn body_classes(args: Vec<Value>) -> Answer {
    let site = Site::load()?;
    let o = &site.o;
    let mut classes: Vec<String> = Vec::new();
    let or = |value: &str, default: &str| {
        String::from(if Php::Str(value.into()).truthy() {
            value
        } else {
            default
        })
    };
    classes.push(or(&site.layout, "right-sidebar"));
    classes.push(or(&site.location, "nav-below-header"));
    classes.push(or(&o.text("content_layout_setting"), "separate-containers"));
    if !site.flex {
        classes.push(or(&o.text("header_layout_setting"), "fluid-header"));
        let widgets = php_string(&filter(
            "generate_footer_widgets",
            crate::site::to_value(&o.option("footer_widget_setting")),
            &[],
        ));
        classes.push(match widgets.is_empty() {
            true => "active-footer-widgets-3".into(),
            false => format!(
                "active-footer-widgets-{}",
                Php::Str(widgets).absint().to_php_string()
            ),
        });
    }
    if site.is("nav_search", "enable") {
        classes.push("nav-search-enabled".into());
    }
    let alignment = o.text("nav_alignment_setting");
    let placed =
        (!site.flex && site.location == "nav-below-header") || site.location == "nav-above-header";
    if placed && matches!(alignment.as_str(), "center" | "right" | "left") {
        classes.push(format!("nav-aligned-{alignment}"));
    }
    let header = o.text("header_alignment_setting");
    if matches!(header.as_str(), "center" | "right" | "left") {
        classes.push(format!("header-aligned-{header}"));
    }
    match o.text("nav_dropdown_type").as_str() {
        "click" => classes.extend(["dropdown-click".into(), "dropdown-click-menu-item".into()]),
        "click-arrow" => classes.extend(["dropdown-click-arrow".into(), "dropdown-click".into()]),
        _ => classes.push("dropdown-hover".into()),
    }
    if site.tag("is_singular") {
        match post_meta("_generate-full-width-content")?.as_str() {
            "true" => classes.push("full-width-content".into()),
            "contained" => classes.push("contained-content".into()),
            _ => {}
        }
        if is("has_post_thumbnail", &[])? {
            classes.push("featured-image-active".into());
        }
    }
    Ok(appended(first(args), &classes))
}

/// `generate_post_classes()`, on `post_class`.
pub(crate) fn post_classes(args: Vec<Value>) -> Answer {
    let classes = first(args);
    let post_type = off_page(hyscribe_sdk::template::get("get_post_type", &[]))?;
    let page = php_string(&post_type) == "page";
    let hatom = php_bool(&filter("generate_is_using_hatom", Value::Bool(true), &[]));
    if !page && hatom {
        return Ok(classes);
    }
    // array_diff() keeps each class's key.
    let mut kept = Php::from_value(&classes).members();
    kept.retain(|(_, class)| class.to_php_string() != "hentry");
    Ok(Value::Json(crate::site::to_json(&Php::Arr(kept))))
}

/// `generate_add_viewport()`, on `wp_head` at 1.
pub(crate) fn viewport(_: Vec<Value>) -> Answer {
    let meta = "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">";
    Ok(Value::Text(filter_text("generate_meta_viewport", meta)))
}

/// `generate_pingback_header()`, on `wp_head`.
pub(crate) fn pingback(_: Vec<Value>) -> Answer {
    let [singular, pings] = crate::tags(["is_singular", "pings_open"])?;
    if !(singular && pings) {
        return Ok(Value::Null);
    }
    let url = hyscribe_sdk::site::get_bloginfo("pingback_url").map_err(why)?;
    Ok(Value::Text(format!(
        "<link rel=\"pingback\" href=\"{}\">\n",
        esc_url(&url)?
    )))
}

/// `generate_do_a11y_scripts()`, on `wp_footer`.
pub(crate) fn a11y(_: Vec<Value>) -> Answer {
    if !php_bool(&filter(
        "generate_print_a11y_script",
        Value::Bool(true),
        &[],
    )) {
        return Ok(Value::Null);
    }
    let js = "!function(){\"use strict\";if(\"querySelector\"in document&&\"addEventListener\"in window){var e=document.body;e.addEventListener(\"pointerdown\",(function(){e.classList.add(\"using-mouse\")}),{passive:!0}),e.addEventListener(\"keydown\",(function(){e.classList.remove(\"using-mouse\")}),{passive:!0})}}();";
    let tag = bytes(
        "wp_print_inline_script_tag",
        &[text(js), Value::Json("{\"id\":\"generate-a11y\"}".into())],
    )?;
    Ok(Value::Text(String::from_utf8_lossy(&tag).into()))
}

/// `generate_clone_sidebar_navigation()`, on `wp_footer`.
pub(crate) fn sidebar_nav(_: Vec<Value>) -> Answer {
    let site = Site::load()?;
    if site.location != "nav-left-sidebar" && site.location != "nav-right-sidebar" {
        return Ok(Value::Null);
    }
    let label = esc_attr(&tr("Mobile Menu"));
    Ok(Value::Text(format!(
        "\t<script>\n\t\tvar target, nav, clone;\n\t\tnav = document.getElementById( 'site-navigation' );\n\t\tif ( nav ) {{\n\t\t\tclone = nav.cloneNode( true );\n\t\t\tclone.className += ' sidebar-nav-mobile';\n\t\t\tclone.setAttribute( 'aria-label', '{label}' );\n\t\t\ttarget = document.getElementById( 'masthead' );\n\t\t\tif ( target ) {{\n\t\t\t\ttarget.insertAdjacentHTML( 'afterend', clone.outerHTML );\n\t\t\t}} else {{\n\t\t\t\tdocument.body.insertAdjacentHTML( 'afterbegin', clone.outerHTML )\n\t\t\t}}\n\t\t}}\n\t</script>\n\t"
    )))
}

/// `generate_do_search_modal()`, on `wp_footer`, with
/// `generate_do_search_fields()` inside it.
pub(crate) fn search_modal(_: Vec<Value>) -> Answer {
    let site = Site::load()?;
    if !site.o.option("nav_search_modal").truthy() {
        return Ok(Value::Null);
    }
    let label = filter_text("generate_search_label", &tr_x("Search for:", "label"));
    let placeholder = esc_attr(&filter_text(
        "generate_search_placeholder",
        &tr_x("Search &hellip;", "placeholder"),
    ));
    let button = esc_attr(&filter_text(
        "generate_search_button",
        &tr_x("Search", "submit button"),
    ));
    let query = php_string(&get("get_search_query", &[])?);
    let mut html = format!(
        "\t<div class=\"gp-modal gp-search-modal\" id=\"gp-search\" role=\"dialog\" aria-modal=\"true\" aria-label=\"{}\">\n\t\t<div class=\"gp-modal__overlay\" tabindex=\"-1\" data-gpmodal-close>\n\t\t\t<div class=\"gp-modal__container\">\n\t\t\t\t",
        esc_attr(&tr("Search"))
    );
    html.push_str(&format!(
        "\t<form role=\"search\" method=\"get\" class=\"search-modal-form\" action=\"{}\">\n\t\t<label for=\"search-modal-input\" class=\"screen-reader-text\">{label}</label>\n\t\t<div class=\"search-modal-fields\">\n\t\t\t<input id=\"search-modal-input\" type=\"search\" class=\"search-field\" placeholder=\"{placeholder}\" value=\"{query}\" name=\"s\" />\n\t\t\t<button aria-label=\"{button}\">{}</button>\n\t\t</div>\n\t\t",
        esc_url(&home()?)?,
        site.icon("search", false)
    ));
    fire("generate_inside_search_modal_form", &[]);
    html.push_str("\t</form>\n\t");
    fire("generate_inside_search_modal", &[]);
    html.push_str("\t\t\t</div>\n\t\t</div>\n\t</div>\n\t");
    Ok(Value::Text(html))
}

/// The current post's read more link: its ID, `the_title_attribute()`,
/// permalink, `generate_get_read_more_text()` and
/// `generate_get_read_more_aria_label()`.
struct ReadMore {
    id: u64,
    title: String,
    link: String,
    label: String,
    aria: String,
}

fn read_more() -> Result<ReadMore, String> {
    let id = served(context::get_the_id(), None)?.unwrap_or(0);
    let title = served(reads::the_title_attribute(id), None)?.unwrap_or_default();
    let link = served(reads::get_permalink(id), None)?.unwrap_or_default();
    let label = filter_text("generate_excerpt_more_text", &tr("Read more"));
    let aria = tr_x("Read more about %s", "read more about post title").replacen("%s", &title, 1);
    let aria = filter_text("generate_excerpt_more_aria_label", &aria);
    Ok(ReadMore {
        id,
        title,
        link,
        label,
        aria,
    })
}

/// `generate_excerpt_more()`, on `excerpt_more`.
pub(crate) fn excerpt_more(_: Vec<Value>) -> Answer {
    let ReadMore {
        title,
        link,
        label,
        aria,
        ..
    } = read_more()?;
    let more = format!(
        " ... <a title=\"{title}\" class=\"read-more\" href=\"{}\" aria-label=\"{aria}\">{label}</a>",
        esc_url(&link)?
    );
    Ok(Value::Text(filter_text(
        "generate_excerpt_more_output",
        &more,
    )))
}

/// `generate_content_more()`, on `the_content_more_link`.
pub(crate) fn content_more(_: Vec<Value>) -> Answer {
    let ReadMore {
        id,
        title,
        link,
        label,
        aria,
    } = read_more()?;
    let jump = filter_text("generate_more_jump", &format!("#more-{id}"));
    let more = format!(
        "<p class=\"read-more-container\"><a title=\"{title}\" class=\"read-more content-read-more\" href=\"{}\" aria-label=\"{aria}\">{label}</a></p>",
        esc_url(&format!("{link}{jump}"))?
    );
    Ok(Value::Text(filter_text(
        "generate_content_more_link_output",
        &more,
    )))
}

/// `the_excerpt()`. One ending in WordPress's own mark was made by a host
/// that does not run `excerpt_more`, whose link goes there.
pub(crate) fn the_excerpt() -> Made {
    let printed = bytes("the_excerpt", &[])?;
    let Some(cut) = printed.strip_suffix(b" [&hellip;]</p>\n".as_slice()) else {
        return Ok(printed);
    };
    // As wptexturize() leaves its dots.
    let more = php_string(&excerpt_more(Vec::new())?).replacen(" ... ", " &#8230; ", 1);
    Ok([cut, more.as_bytes(), b"</p>\n"].concat())
}

/// `the_content()`. WordPress's own more link was made by a host that does
/// not run `the_content_more_link`: the theme's goes there, a paragraph.
pub(crate) fn the_content() -> Made {
    let printed = bytes("the_content", &[])?;
    let content = String::from_utf8_lossy(&printed);
    let found = content
        .split_once("\" class=\"more-link\"><span aria-label=\"")
        .and_then(|(before, after)| {
            let (before, _) = before.rsplit_once(" <a href=\"")?;
            Some((before, after.split_once("</a>")?.1))
        });
    let Some((before, after)) = found else {
        return Ok(printed);
    };
    let link = php_string(&content_more(Vec::new())?);
    Ok(
        match (after.strip_prefix("</p>"), before.strip_suffix("<p>")) {
            (None, _) => format!("{before}{link}{after}"),
            (Some(after), Some(before)) => format!("{before}{link}{after}"),
            (Some(after), None) => format!("{before}</p>\n{link}{after}"),
        }
        .into_bytes(),
    )
}

/// A field of a JSON object that crossed.
fn field(value: &Value, name: &str) -> Php {
    Php::from_value(value).key(name)
}

/// Whether a menu item's classes have `menu-item-has-children`.
fn has_children(item: &Value) -> bool {
    children_marks(item) > 0
}

/// How often a menu item's classes list `menu-item-has-children`.
fn children_marks(item: &Value) -> usize {
    field(item, "classes")
        .members()
        .into_iter()
        .filter(|(_, class)| *class == Php::Str("menu-item-has-children".into()))
        .count()
}

/// `generate_dropdown_icon_to_menu_link()`, on `nav_menu_item_title`.
pub(crate) fn menu_item_title(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter();
    let title = args.next().unwrap_or(Value::Null);
    let (item, menu, depth) = (
        args.next().unwrap_or(Value::Null),
        args.next().unwrap_or(Value::Null),
        args.next().unwrap_or(Value::Null),
    );
    let marks = children_marks(&item);
    if field(&menu, "container_class") != Php::Str("main-nav".into()) || marks == 0 {
        return Ok(title);
    }
    let site = Site::load()?;
    let click_arrow = site.is("nav_dropdown_type", "click-arrow");
    let (role, tabindex, aria) = match click_arrow {
        true => (
            "button",
            " tabindex=\"0\"",
            format!(" aria-label=\"{}\"", esc_attr(&tr("Open Sub-Menu"))),
        ),
        false => ("presentation", "", String::new()),
    };
    let mut direction = "down";
    if field(&menu, "theme_location") == Php::Str("primary".into()) {
        if Php::from_value(&depth).intval() != 0 {
            direction = if site.is("nav_dropdown_direction", "left") {
                "left"
            } else {
                "right"
            };
        }
        if site.location == "nav-left-sidebar" {
            direction = if site.layout == "both-right" {
                "left"
            } else {
                "right"
            };
        }
        if site.location == "nav-right-sidebar" {
            direction = if site.layout == "both-left" {
                "right"
            } else {
                "left"
            };
        }
        if !site.is("nav_dropdown_type", "hover") {
            direction = "down";
        }
    }
    let direction = filter(
        "generate_menu_item_dropdown_arrow_direction",
        text(direction),
        &[menu, depth],
    );
    let direction = php_string(&direction);
    let suffix = match direction.as_str() {
        "down" => String::new(),
        other => format!("-{other}"),
    };
    let icon = site.icon(&format!("arrow{suffix}"), false);
    // A toggle for each time the class is listed, as PHP's loop adds them.
    let toggle = format!(
        "<span role=\"{role}\" class=\"dropdown-menu-toggle\"{tabindex}{aria}>{icon}</span>"
    );
    Ok(Value::Text(format!(
        "{}{}",
        php_string(&title),
        toggle.repeat(marks)
    )))
}

/// `generate_set_menu_item_link_attributes()`, on `nav_menu_link_attributes`.
pub(crate) fn menu_link_attributes(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter();
    let atts = args.next().unwrap_or(Value::Null);
    let item = args.next().unwrap_or(Value::Null);
    let menu = args.next().unwrap_or(Value::Null);
    if field(&menu, "container_class") != Php::Str("main-nav".into()) {
        return Ok(atts);
    }
    let site = Site::load()?;
    if !site.is("nav_dropdown_type", "click") || !has_children(&item) {
        return Ok(atts);
    }
    let mut members = Php::from_value(&atts).members();
    let label = esc_attr(&tr("Open Sub-Menu"));
    for (name, value) in [
        ("role", "button"),
        ("aria-expanded", "false"),
        ("aria-haspopup", "true"),
        ("aria-label", &label),
    ] {
        match members.iter_mut().find(|(key, _)| key == name) {
            Some((_, held)) => *held = Php::Str(value.into()),
            None => members.push((name.into(), Php::Str(value.into()))),
        }
    }
    let object: Vec<String> = members
        .iter()
        .map(|(key, value)| format!("{}:{}", json::string(key), crate::site::to_json(value)))
        .collect();
    Ok(Value::Json(format!("{{{}}}", object.join(","))))
}

/// `generate_filter_the_archive_title()`, on `get_the_archive_title`: a
/// category's and a tag's name, an author's avatar and name.
pub(crate) fn archive_title(args: Vec<Value>) -> Answer {
    let title = first(args);
    let [author, category, tag] = crate::tags(["is_author", "is_category", "is_tag"])?;
    if !author && !category && !tag {
        return Ok(title);
    }
    // The names are what core's title wraps in a span after its prefix;
    // without a prefix the title is the name.
    let given = php_string(&title);
    // A host that runs this filter itself has the avatar in the title.
    if given.contains("<span class=\"vcard\">") {
        return Ok(title);
    }
    let name = given
        .split_once("<span>")
        .and_then(|(_, rest)| rest.rsplit_once("</span>"))
        .map_or(given.as_str(), |(name, _)| name);
    if !author {
        return Ok(Value::Text(name.into()));
    }
    let id = served(context::get_queried_object_id(), 0)?;
    Ok(Value::Text(format!(
        "{}<span class=\"vcard\">{name}</span>",
        avatar(id, 50)?
    )))
}

/// `get_avatar( $id, $size )` of a user, nothing where avatars are off.
fn avatar(id: u64, size: u32) -> Result<String, String> {
    let shown = crate::once::option("show_avatars").map_err(why)?;
    if !shown
        .as_ref()
        .is_some_and(|on| Php::from_value(on).truthy())
    {
        return Ok(String::new());
    }
    let user = Value::Int(i64::try_from(id).unwrap_or(0));
    let url = |size| {
        served(
            hyscribe_sdk::format::get_avatar_url(&user, Some(size)),
            String::new(),
        )
    };
    let mut urls = [String::new(), String::new()];
    for (slot, size) in urls.iter_mut().zip([size, size.saturating_mul(2)]) {
        *slot = esc_url(&url(size)?)?;
    }
    let [one, two] = urls;
    Ok(format!(
        "<img alt='' src='{one}' srcset='{two} 2x' class='avatar avatar-{size} photo' height='{size}' width='{size}' decoding='async'/>"
    ))
}

/// `generate_modify_posts_pagination_template()`, on
/// `navigation_markup_template`.
pub(crate) fn pagination_template(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter();
    let template = args.next().unwrap_or(Value::Null);
    let class = php_string(&args.next().unwrap_or(Value::Null));
    match class.contains("pagination") {
        true => Ok(text("<div class=\"nav-links\">%3$s</div>")),
        false => Ok(template),
    }
}

/// `generate_remove_caption_padding()`, on `img_caption_shortcode_width`.
pub(crate) fn caption_width(args: Vec<Value>) -> Answer {
    Ok(Value::Int(
        Php::from_value(&first(args)).intval().saturating_sub(10),
    ))
}
