// SPDX-License-Identifier: AGPL-3.0-or-later

//! The structure functions of `inc/structure/` and the actions they hang
//! on: GeneratePress's own callbacks of each `generate_*` action run here
//! in priority order, then `do_action()` gives the action to the other
//! extensions. Their whitespace is PHP's, `?>` eating the newline after it.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::attachments::{self, Size};
use hyscribe_sdk::query::{Post, Query};
use hyscribe_sdk::{Value, clock, context, dates, hooks, reads, urls};

use crate::php::Php;
use crate::site::{Site, json_list, php_bool, strings};
use crate::{
    GeneratePress, Made, bytes, esc_attr, esc_html, esc_url, filter, filter_text, get, is,
    php_string, served, text, theme_mod, tr, tr_x, why,
};

/// `do_action( $hook, ...$args )` for the other extensions' callbacks.
pub(crate) fn fire(hook: &str, args: &[Value]) {
    hooks::fire::<GeneratePress>(hook, args);
}

/// Whether `generate_add_post_meta()` added the meta of `filter`'s post
/// types on `wp`, by the main query's first post's type.
fn meta_on(site: &Site, filter: &str) -> bool {
    let types = strings(&crate::filter(filter, json_list(&["post".into()]), &[]));
    types.contains(&site.first_type)
}

fn s(text: &str) -> Vec<u8> {
    text.as_bytes().to_vec()
}

/// `dynamic_sidebar( $index )`'s output.
fn sidebar(index: &str) -> Made {
    served(
        hyscribe_sdk::widgets::dynamic_sidebar(&text(index)),
        Vec::new(),
    )
}

/// `home_url( '/' )`.
pub(crate) fn home() -> Result<String, String> {
    urls::home_url("/", None).map_err(why)
}

/// `get_bloginfo( $show )`.
fn bloginfo(show: &str) -> Result<String, String> {
    hyscribe_sdk::site::get_bloginfo(show).map_err(why)
}

/// `generate_do_skip_to_content_link()`.
fn skip_link() -> String {
    let label = tr("Skip to content");
    format!(
        "<a class=\"screen-reader-text skip-link\" href=\"#content\" title=\"{}\">{}</a>",
        esc_attr(&label),
        esc_html(&label)
    )
}

/// `generate_before_header`.
pub(crate) fn before_header(site: &Site) -> Made {
    let mut out = s(&skip_link());
    if site.active("top-bar") {
        out.extend(s(&format!(
            "\t\t<div {}>\n\t\t\t<div {}>\n\t\t\t\t",
            site.attr("top-bar", &[]),
            site.attr("inside-top-bar", &[])
        )));
        out.extend(sidebar("top-bar")?);
        out.extend(s("\t\t\t</div>\n\t\t</div>\n\t\t"));
    }
    if site.location == "nav-above-header" {
        out.extend(navigation(site)?);
    }
    fire("generate_before_header", &[]);
    Ok(out)
}

/// `generate_header`: `generate_construct_header()`.
pub(crate) fn header(site: &Site) -> Made {
    let mut out = s(&format!(
        "\t\t<header {}>\n\t\t\t<div {}>\n\t\t\t\t",
        site.attr("header", &[]),
        site.attr("inside-header", &[])
    ));
    if site.flex && !needs_branding_container(site)? {
        out.extend(logo(site)?);
    }
    if site.flex {
        out.extend(site_title(site)?);
    }
    fire("generate_before_header_content", &[]);
    if !site.flex {
        out.extend(header_widget(site)?);
        out.extend(site_title(site)?);
        out.extend(logo(site)?);
    }
    if site.floats() {
        out.extend(navigation(site)?);
    }
    if site.flex {
        out.extend(header_widget(site)?);
    }
    fire("generate_after_header_content", &[]);
    out.extend(s("\t\t\t</div>\n\t\t</header>\n\t\t"));
    fire("generate_header", &[]);
    Ok(out)
}

/// `generate_after_header`.
pub(crate) fn after_header(site: &Site) -> Made {
    let mut out = Vec::new();
    if site.location == "nav-below-header" {
        out.extend(navigation(site)?);
    }
    if site.tag("is_page") {
        out.extend(featured_header(site, "page-header-image")?);
    }
    fire("generate_after_header", &[]);
    Ok(out)
}

/// `get_theme_mod( 'custom_logo' )` as an attachment's ID.
fn custom_logo() -> Result<u64, String> {
    let logo = theme_mod("custom_logo")?;
    Ok(logo.map_or(0, |logo| {
        Php::from_value(&logo).intval().max(0).unsigned_abs()
    }))
}

/// `generate_has_logo_site_branding()`.
fn logo_and_branding(site: &Site) -> Result<bool, String> {
    let title = !site.o.option("hide_title").truthy() && Php::Str(bloginfo("name")?).truthy();
    let tagline =
        !site.o.option("hide_tagline").truthy() && Php::Str(bloginfo("description")?).truthy();
    Ok(custom_logo()? != 0 && (title || tagline))
}

/// `generate_needs_site_branding_container()`.
fn needs_branding_container(site: &Site) -> Result<bool, String> {
    Ok(logo_and_branding(site)?
        && (site.flex || site.o.option("inline_logo_site_branding").truthy()))
}

/// `generate_construct_logo()`.
fn logo(site: &Site) -> Made {
    let id = custom_logo()?;
    let mut url = match id {
        0 => None,
        id => served(attachments::image_src(id, Size::Named("full")), None)?.map(|src| src.0),
    }
    .unwrap_or_else(|| site.o.text("logo"));
    url = esc_url(&filter_text("generate_logo", &url))?;
    let retina = esc_url(&filter_text(
        "generate_retina_logo",
        &site.o.text("retina_logo"),
    ))?;
    if url.is_empty() {
        return Ok(Vec::new());
    }
    fire("generate_before_logo", &[]);
    let name = php_string(&get("get_bloginfo", &[text("name"), text("display")])?);
    let alt = esc_attr(&filter_text("generate_logo_title", &name));
    let mut attributes: Vec<(String, String)> = alloc::vec![
        ("class".into(), "header-image is-logo-image".into()),
        ("alt".into(), alt),
        ("src".into(), url.clone()),
    ];
    if !retina.is_empty() {
        attributes.push(("srcset".into(), format!("{url} 1x, {retina} 2x")));
    }
    if id != 0 && (!retina.is_empty() || site.flex) {
        let data = served(attachments::metadata(id), None)?;
        let data = data.map_or(Php::Null, |json| Php::from_value(&Value::Json(json)));
        for side in ["width", "height"] {
            if let Some((_, value)) = data.members().into_iter().find(|(key, _)| key == side)
                && value != Php::Null
            {
                attributes.push((side.into(), value.to_php_string()));
            }
        }
    }
    let html: String = attributes
        .iter()
        .map(|(name, value)| format!(" {name}=\"{}\"", esc_attr(value)))
        .collect();
    let href = esc_url(&filter_text("generate_logo_href", &home()?))?;
    let output = format!(
        "<div class=\"site-logo\">\n\t\t\t\t\t<a href=\"{href}\" rel=\"home\">\n\t\t\t\t\t\t<img {html} />\n\t\t\t\t\t</a>\n\t\t\t\t</div>"
    );
    let output = filter(
        "generate_logo_output",
        Value::Text(output),
        &[text(&url), text(&html)],
    );
    let out = s(&php_string(&output));
    fire("generate_after_logo", &[]);
    Ok(out)
}

/// `'1' == $value` of a setting.
fn is_one(value: &Php) -> bool {
    match value {
        Php::Bool(b) => *b,
        Php::Null => false,
        Php::Arr(_) => false,
        value => value.floatval() == 1.0 && value.is_numeric(),
    }
}

/// `generate_construct_site_title()`.
fn site_title(site: &Site) -> Made {
    let mut info = [String::new(), String::new()];
    for (slot, show) in info.iter_mut().zip(["name", "description"]) {
        *slot = bloginfo(show)?;
    }
    let [title, tagline] = info;
    let hide_title = is_one(&site.o.option("hide_title")) || title.is_empty();
    let hide_tagline = is_one(&site.o.option("hide_tagline")) || tagline.is_empty();
    let micro = site.microdata_on();
    let tag = if site.tag("is_front_page") && site.tag("is_home") {
        "h1"
    } else {
        "p"
    };
    let href = esc_url(&filter_text("generate_site_title_href", &home()?))?;
    let headline = if micro { " itemprop=\"headline\"" } else { "" };
    let site_title = filter_text(
        "generate_site_title_output",
        &format!(
            "<{tag} class=\"main-title\"{headline}>\n\t\t\t\t\t<a href=\"{href}\" rel=\"home\">{title}</a>\n\t\t\t\t</{tag}>"
        ),
    );
    let description = crate::entities::decode(&bloginfo_display("description")?);
    let itemprop = if micro {
        " itemprop=\"description\""
    } else {
        ""
    };
    let site_tagline = filter_text(
        "generate_site_description_output",
        &format!("<p class=\"site-description\"{itemprop}>{description}</p>"),
    );
    let mut out = Vec::new();
    if !hide_title || !hide_tagline {
        let container = needs_branding_container(site)?;
        if container {
            out.extend(s("<div class=\"site-branding-container\">"));
            out.extend(logo(site)?);
        }
        let branding = format!(
            "<div class=\"site-branding\">\n\t\t\t\t\t\t{}\n\t\t\t\t\t\t{}\n\t\t\t\t\t</div>",
            if hide_title { "" } else { &site_title },
            if hide_tagline { "" } else { &site_tagline }
        );
        out.extend(s(&filter_text("generate_site_branding_output", &branding)));
        if container {
            out.extend(s("</div>"));
        }
    }
    Ok(out)
}

/// `get_bloginfo( $show, 'display' )`.
fn bloginfo_display(show: &str) -> Result<String, String> {
    hyscribe_sdk::site::get_bloginfo_display(show).map_err(why)
}

/// `generate_construct_header_widget()`.
fn header_widget(site: &Site) -> Made {
    if !site.active("header") {
        return Ok(Vec::new());
    }
    let mut out = s("\t\t\t<div class=\"header-widget\">\n\t\t\t\t");
    out.extend(sidebar("header")?);
    out.extend(s("\t\t\t</div>\n\t\t\t"));
    Ok(out)
}

/// The mobile menu's label: `$label` filtered, or the screen reader's.
fn menu_label(label: String) -> String {
    let label = filter("generate_mobile_menu_label", Value::Text(label), &[]);
    match php_bool(&label) {
        true => format!("<span class=\"mobile-menu\">{}</span>", php_string(&label)),
        false => format!(
            "<span class=\"screen-reader-text\">{}</span>",
            esc_html(&tr("Menu"))
        ),
    }
}

/// `generate_navigation_position()`.
pub(crate) fn navigation(site: &Site) -> Made {
    let mut out = Vec::new();
    if site.flex && site.inline_toggle() {
        out.extend(mobile_toggle(site));
    }
    fire("generate_before_navigation", &[]);
    out.extend(s(&format!(
        "\t\t<nav {}>\n\t\t\t<div {}>\n\t\t\t\t",
        site.attr("navigation", &[]),
        site.attr("inside-navigation", &[])
    )));
    out.extend(navigation_search(site)?);
    if !site.flex && site.is("nav_search", "enable") {
        out.extend(s("\t\t<div class=\"mobile-bar-items\">\n\t\t\t"));
        fire("generate_inside_mobile_menu_bar", &[]);
        out.extend(s(&format!(
            "\t\t\t<span class=\"search-item\">\n\t\t\t\t<a aria-label=\"{}\" href=\"#\">\n\t\t\t\t\t{}\t\t\t\t</a>\n\t\t\t</span>\n\t\t</div>\n\t\t",
            esc_attr(&tr("Open Search Bar")),
            site.icon("search", true)
        )));
    }
    fire("generate_inside_navigation", &[]);
    out.extend(s(&format!(
        "\t\t\t\t<button {}>\n\t\t\t\t\t",
        site.attr("menu-toggle", &[])
    )));
    fire("generate_inside_mobile_menu", &[]);
    out.extend(s(&site.icon("menu-bars", true)));
    out.extend(s(&menu_label(tr("Menu"))));
    out.extend(s("\t\t\t\t</button>\n\t\t\t\t"));
    fire("generate_after_mobile_menu_button", &[]);
    out.extend(nav_menu(site)?);
    out.extend(menu_bar_items(site));
    fire("generate_after_primary_menu", &[]);
    out.extend(s("\t\t\t</div>\n\t\t</nav>\n\t\t"));
    fire("generate_after_navigation", &[]);
    Ok(out)
}

/// `generate_do_header_mobile_menu_toggle()`.
fn mobile_toggle(site: &Site) -> Vec<u8> {
    let mut out = s(&format!(
        "\t<nav {}>\n\t\t",
        site.attr("mobile-menu-control-wrapper", &[])
    ));
    out.extend(menu_bar_items(site));
    fire("generate_inside_mobile_menu_control_wrapper", &[]);
    let toggle = site.attr("menu-toggle", &[("data-nav", "site-navigation")]);
    out.extend(s(&format!("\t\t<button {toggle}>\n\t\t\t")));
    fire("generate_inside_mobile_menu", &[]);
    out.extend(s(&site.icon("menu-bars", true)));
    let label = if site.floats() {
        String::new()
    } else {
        tr("Menu")
    };
    out.extend(s(&menu_label(label)));
    out.extend(s("\t\t</button>\n\t</nav>\n\t"));
    out
}

/// `generate_do_menu_bar_item_container()`.
fn menu_bar_items(site: &Site) -> Vec<u8> {
    if !site.flex || !site.menu_bar_items() {
        return Vec::new();
    }
    let mut out = s("<div class=\"menu-bar-items\">");
    if site.is("nav_search", "enable") {
        let item = format!(
            "<span class=\"menu-bar-item search-item\"><a aria-label=\"{}\" href=\"#\">{}</a></span>",
            esc_attr(&tr("Open Search Bar")),
            site.icon("search", true)
        );
        out.extend(s(&filter_text(
            "generate_navigation_search_menu_item_output",
            &item,
        )));
    }
    if site.search_modal_trigger() {
        out.extend(s(&format!(
            "\t<span class=\"menu-bar-item\">\n\t\t<a href=\"#\" role=\"button\" aria-label=\"{}\" aria-haspopup=\"dialog\" aria-controls=\"gp-search\" data-gpmodal-trigger=\"gp-search\">{}</a>\n\t</span>\n\t",
            tr("Open search"),
            site.icon("search", true)
        )));
    }
    fire("generate_menu_bar_items", &[]);
    out.extend(s("</div>"));
    out
}

/// `generate_navigation_search()`.
fn navigation_search(site: &Site) -> Made {
    if !site.is("nav_search", "enable") {
        return Ok(Vec::new());
    }
    let query = php_string(&get("get_search_query", &[])?);
    let form = format!(
        "<form method=\"get\" class=\"search-form navigation-search\" action=\"{}\">\n\t\t\t\t\t<input type=\"search\" class=\"search-field\" value=\"{}\" name=\"s\" title=\"{}\" />\n\t\t\t\t</form>",
        esc_url(&home()?)?,
        esc_attr(&query),
        esc_attr(&tr_x("Search", "label"))
    );
    Ok(s(&filter_text("generate_navigation_search_output", &form)))
}

/// The primary menu: `wp_nav_menu()`, or `generate_menu_fallback()` when
/// the location has no menu.
fn nav_menu(site: &Site) -> Made {
    let menu_classes = site.classes("menu").join(" ");
    if is("has_nav_menu", &[text("primary")])? {
        let wrap = format!("<ul id=\"%1$s\" class=\"%2$s {menu_classes}\">%3$s</ul>");
        let args = hyscribe_sdk::json::object(&[
            ("theme_location", "\"primary\""),
            ("container", "\"div\""),
            ("container_class", "\"main-nav\""),
            ("container_id", "\"primary-menu\""),
            ("menu_class", "\"\""),
            ("fallback_cb", "false"),
            ("items_wrap", &hyscribe_sdk::json::string(&wrap)),
        ]);
        return bytes("wp_nav_menu", &[Value::Json(args)]);
    }
    let mut out = s(&format!(
        "\t\t<div id=\"primary-menu\" class=\"main-nav\">\n\t\t\t<ul {}>\n\t\t\t\t",
        site.element_classes("menu")
    ));
    out.extend(s(&list_pages(site)?));
    if !site.flex && site.is("nav_search", "enable") {
        let item = format!(
            "<li class=\"search-item menu-item-align-right\"><a aria-label=\"{}\" href=\"#\">{}</a></li>",
            esc_attr(&tr("Open Search Bar")),
            site.icon("search", true)
        );
        out.extend(s(&filter_text(
            "generate_navigation_search_menu_item_output",
            &item,
        )));
    }
    out.extend(s("\t\t\t</ul>\n\t\t</div>\n\t\t"));
    Ok(out)
}

/// `wp_list_pages()` of the published pages by `menu_order`, through
/// `Generate_Page_Walker`.
fn list_pages(site: &Site) -> Result<String, String> {
    let found = Query::new()
        .var("post_type", "\"page\"")
        .var("post_status", "\"publish\"")
        // wp_list_pages()'s sort_column, `menu_order, post_title`.
        .var("orderby", "\"menu_order title\"")
        .var("order", "\"ASC\"")
        .var("posts_per_page", "-1")
        .posts()
        .map_err(why)?;
    let pages = found.posts;
    let current = match site.tag("is_page")
        || site.tag("is_attachment")
        || site.tag("is_home") && !site.tag("is_front_page")
    {
        true => served(context::get_queried_object_id(), 0)?,
        false => 0,
    };
    let posts_page = crate::once::option("page_for_posts").map_err(why)?;
    let posts_page = posts_page.map_or(0, |id| Php::from_value(&id).intval());
    let walker = Walker {
        site,
        pages: &pages,
        current,
        posts_page,
    };
    let mut output = String::new();
    let ids: Vec<u64> = pages.iter().map(|page| page.id).collect();
    // Walker::walk(): the top level, then the pages whose parent is not
    // listed.
    let top = pages.iter().filter(|page| page.parent == 0);
    let orphans = pages
        .iter()
        .filter(|page| page.parent != 0 && !ids.contains(&page.parent));
    for page in top.chain(orphans) {
        walker.element(page, 0, &mut output)?;
    }
    Ok(php_string(&filter(
        "wp_list_pages",
        Value::Text(output),
        &[],
    )))
}

struct Walker<'a> {
    site: &'a Site,
    pages: &'a [Post],
    current: u64,
    posts_page: i64,
}

impl Walker<'_> {
    fn children(&self, id: u64) -> impl Iterator<Item = &Post> {
        self.pages.iter().filter(move |page| page.parent == id)
    }

    fn ancestors(&self, id: u64) -> Vec<u64> {
        let parent = |id: u64| {
            let found = self.pages.iter().find(|page| page.id == id);
            found.map_or(0, |page| page.parent)
        };
        // At most one step for each page, should the parents loop.
        core::iter::successors(Some(parent(id)), |at| Some(parent(*at)))
            .take_while(|at| *at != 0)
            .take(self.pages.len())
            .collect()
    }

    /// `Walker::display_element()` of one page and its children.
    fn element(&self, page: &Post, depth: usize, output: &mut String) -> Result<(), String> {
        let has_children = self.children(page.id).next().is_some();
        let mut classes = alloc::vec![String::from("page_item"), format!("page-item-{}", page.id)];
        let mut button = String::new();
        if has_children {
            classes.push("menu-item-has-children".into());
            let icon = self.site.icon("arrow", false);
            button =
                format!("<span role=\"presentation\" class=\"dropdown-menu-toggle\">{icon}</span>");
        }
        if self.current != 0 {
            let current = self
                .pages
                .iter()
                .find(|candidate| candidate.id == self.current);
            if self.ancestors(self.current).contains(&page.id) {
                classes.push("current-menu-ancestor".into());
            }
            if page.id == self.current {
                classes.push("current-menu-item".into());
            } else if current.is_some_and(|current| current.parent == page.id) {
                classes.push("current-menu-parent".into());
            }
        } else if i64::try_from(page.id).is_ok_and(|id| id == self.posts_page) {
            classes.push("current-menu-parent".into());
        }
        let link = served(reads::get_permalink(page.id), None)?.unwrap_or_default();
        let title = php_string(&filter(
            "the_title",
            Value::Text(page.title.clone()),
            &[Value::Int(page.id as i64)],
        ));
        output.push_str(&format!(
            "<li class=\"{}\"><a href=\"{link}\">{title}{button}</a>",
            classes.join(" ")
        ));
        if has_children {
            let indent = "\t".repeat(depth);
            output.push_str(&format!("\n{indent}<ul class='children'>\n"));
            for child in self.children(page.id) {
                self.element(child, depth + 1, output)?;
            }
            output.push_str(&format!("{indent}</ul>\n"));
        }
        output.push_str("</li>\n");
        Ok(())
    }
}

/// `generate_after_primary_content_area` and the sidebars:
/// `generate_construct_sidebars()`.
pub(crate) fn sidebars(site: &Site) -> (bool, bool) {
    fire("generate_after_primary_content_area", &[]);
    let layout = site.layout.as_str();
    let left = matches!(
        layout,
        "left-sidebar" | "both-sidebars" | "both-right" | "both-left"
    );
    let right = matches!(
        layout,
        "right-sidebar" | "both-sidebars" | "both-right" | "both-left"
    );
    (left, right)
}

/// `sidebar.php` or `sidebar-left.php`.
pub(crate) fn sidebar_file(site: &Site, side: &str) -> Made {
    let (context, index) = match side {
        "left" => ("left-sidebar", "sidebar-2"),
        _ => ("right-sidebar", "sidebar-1"),
    };
    let mut out = s(&format!(
        "<div {}>\n\t<div class=\"inside-{context}\">\n\t\t",
        site.attr(context, &[])
    ));
    if site.location == format!("nav-{context}") {
        out.extend(s("<div class=\"gen-sidebar-nav\">"));
        out.extend(navigation(site)?);
        out.extend(s("</div>"));
    }
    fire(&format!("generate_before_{side}_sidebar_content"), &[]);
    out.extend(sidebar(index)?);
    fire(&format!("generate_after_{side}_sidebar_content"), &[]);
    out.extend(s("\t</div>\n</div>\n"));
    Ok(out)
}

/// `generate_footer`.
pub(crate) fn footer(site: &Site) -> Made {
    let mut out = footer_widgets(site)?;
    out.extend(s(&format!(
        "\t\t<footer {}>\n\t\t\t<div {}>\n\t\t\t\t",
        site.attr("site-info", &[]),
        site.attr("inside-site-info", &[])
    )));
    if site.active("footer-bar") {
        out.extend(s("\t\t<div class=\"footer-bar\">\n\t\t\t"));
        out.extend(sidebar("footer-bar")?);
        out.extend(s("\t\t</div>\n\t\t"));
    }
    fire("generate_before_copyright", &[]);
    out.extend(s("\t\t\t\t<div class=\"copyright-bar\">\n\t\t\t\t\t"));
    out.extend(s(&credits(site)?));
    fire("generate_credits", &[]);
    out.extend(s("\t\t\t\t</div>\n\t\t\t</div>\n\t\t</footer>\n\t\t"));
    fire("generate_footer", &[]);
    Ok(out)
}

/// `date( 'Y' )` of a time in UTC, as WordPress sets PHP's zone.
pub(crate) fn year(time: i64) -> String {
    let z = time.div_euclid(86_400) + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z - era * 146_097;
    // The century terms of the day's own algorithm never move the year.
    let yoe = (doe - doe / 1460) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let year = yoe + era * 400 + i64::from(mp >= 10);
    match year.is_negative() {
        true => format!("-{:04}", -year),
        false => format!("{year:04}"),
    }
}

/// `generate_add_footer_info()`.
fn credits(site: &Site) -> Result<String, String> {
    let itemprop = if site.microdata_on() {
        " itemprop=\"url\""
    } else {
        ""
    };
    let copyright = format!(
        "<span class=\"copyright\">&copy; {} {}</span> &bull; {} <a href=\"{}\"{itemprop}>{}</a>",
        year(clock::time().map_err(why)?),
        bloginfo("name")?,
        tr_x("Built with", "GeneratePress"),
        esc_url("https://generatepress.com")?,
        tr("GeneratePress"),
    );
    Ok(filter_text("generate_copyright", &copyright))
}

/// `generate_construct_footer_widgets()`.
fn footer_widgets(site: &Site) -> Made {
    let mut widgets = site.o.option("footer_widget_setting");
    if site.tag("is_singular") {
        let meta = crate::site::post_meta("_generate-footer-widget-meta")?;
        if Php::Str(meta.clone()).truthy() || meta == "0" {
            widgets = Php::Str(meta);
        }
    }
    let widgets = Php::from_value(&filter(
        "generate_footer_widgets",
        crate::site::to_value(&widgets),
        &[],
    ));
    if widgets.empty() || widgets == Php::Int(0) {
        fire("generate_after_footer_widgets", &[]);
        return Ok(Vec::new());
    }
    let mut any = false;
    for n in 1..=5 {
        any = any || site.active(&format!("footer-{n}"));
    }
    if !any {
        return Ok(Vec::new());
    }
    let mut out = s(&format!(
        "\t\t\t<div id=\"footer-widgets\" class=\"site footer-widgets\">\n\t\t\t\t<div {}>\n\t\t\t\t\t<div class=\"inside-footer-widgets\">\n\t\t\t\t\t\t",
        site.attr("footer-widgets-container", &[])
    ));
    let count = widgets.floatval();
    let width = match widgets.intval() {
        1 => "100",
        2 => "50",
        3 => "33",
        4 => "25",
        5 => "20",
        _ => "",
    };
    for n in 1..=5 {
        if count >= f64::from(n) {
            let mut classes = format!("footer-widget-{n}");
            if !site.flex {
                let width = filter_text(&format!("generate_footer_widget_{n}_width"), width);
                let tablet = filter_text(&format!("generate_footer_widget_{n}_tablet_width"), "50");
                classes = format!(
                    "{classes} grid-parent grid-{} tablet-grid-{} mobile-grid-100",
                    Php::Str(width).absint().to_php_string(),
                    Php::Str(tablet).absint().to_php_string()
                );
            }
            out.extend(s(&format!("\t<div class=\"{classes}\">\n\t\t")));
            out.extend(sidebar(&format!("footer-{n}"))?);
            out.extend(s("\t</div>\n\t"));
        }
    }
    out.extend(s("\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t"));
    fire("generate_after_footer_widgets", &[]);
    Ok(out)
}

/// `generate_after_footer`: `generate_back_to_top()`.
pub(crate) fn after_footer(site: &Site) -> Vec<u8> {
    let mut out = Vec::new();
    if site.is("back_to_top", "enable") {
        let speed = Php::from_value(&filter(
            "generate_back_to_top_scroll_speed",
            Value::Int(400),
            &[],
        ))
        .absint();
        let start = Php::from_value(&filter(
            "generate_back_to_top_start_scroll",
            Value::Int(300),
            &[],
        ))
        .absint();
        let title = esc_attr(&tr("Scroll back to top"));
        let link = format!(
            "<a title=\"{title}\" aria-label=\"{title}\" rel=\"nofollow\" href=\"#\" class=\"generate-back-to-top\" data-scroll-speed=\"{}\" data-start-scroll=\"{}\" role=\"button\">\n\t\t\t\t\t{}\n\t\t\t\t</a>",
            speed.to_php_string(),
            start.to_php_string(),
            site.icon("arrow-up", false)
        );
        out.extend(s(&filter_text("generate_back_to_top_output", &link)));
    }
    fire("generate_after_footer", &[]);
    out
}

/// The attributes of a featured image: `itemprop` under microdata.
fn image_attrs(site: &Site) -> Value {
    match site.microdata_on() {
        true => Value::Json("{\"itemprop\":\"image\"}".into()),
        false => Value::Json("[]".into()),
    }
}

/// `generate_featured_page_header_area( $class )`.
fn featured_header(site: &Site, class: &str) -> Made {
    if !site.tag("is_singular") || !is("has_post_thumbnail", &[])? {
        return Ok(Vec::new());
    }
    let mut out = s(&format!(
        "\t\t<div class=\"featured-image {} grid-container grid-parent\">\n\t\t\t",
        esc_attr(class)
    ));
    let size = filter_text("generate_page_header_default_size", "full");
    out.extend(bytes(
        "the_post_thumbnail",
        &[text(&size), image_attrs(site)],
    )?);
    out.extend(s("\t\t</div>\n\t\t"));
    Ok(out)
}

/// `generate_before_content`.
pub(crate) fn before_content(site: &Site) -> Made {
    let mut out = Vec::new();
    if site.tag("is_single") {
        out.extend(featured_header(site, "page-header-image-single")?);
    }
    fire("generate_before_content", &[]);
    Ok(out)
}

/// `generate_after_entry_header`: `generate_post_image()`.
pub(crate) fn after_entry_header(site: &Site) -> Made {
    let mut out = Vec::new();
    if is("has_post_thumbnail", &[])? && !site.tag("is_singular") && !site.tag("is_404") {
        let size = filter_text("generate_page_header_default_size", "full");
        // the_post_thumbnail() prints what get_the_post_thumbnail() answers,
        // which the host serves without attributes.
        let image = bytes("the_post_thumbnail", &[text(&size), image_attrs(site)])?;
        let image = String::from_utf8_lossy(&image);
        let inside = filter_text("generate_inside_featured_image_output", "");
        let html = format!(
            "<div class=\"post-image\">\n\t\t\t\t\t\t{inside}\n\t\t\t\t\t\t<a href=\"{}\">\n\t\t\t\t\t\t\t{}\n\t\t\t\t\t\t</a>\n\t\t\t\t\t</div>",
            esc_url(&permalink()?)?,
            image
        );
        out.extend(s(&filter_text("generate_featured_image_output", &html)));
    }
    fire("generate_after_entry_header", &[]);
    Ok(out)
}

/// `get_permalink()` of the current post.
pub(crate) fn permalink() -> Result<String, String> {
    Ok(php_string(&get("get_permalink", &[])?))
}

/// `generate_get_the_title_parameters()`.
pub(crate) fn title_parameters(site: &Site) -> Result<(String, String), String> {
    let headline = if site.microdata_on() {
        " itemprop=\"headline\""
    } else {
        ""
    };
    if site.tag("is_singular") {
        return Ok((
            format!("<h1 class=\"entry-title\"{headline}>"),
            "</h1>".into(),
        ));
    }
    Ok((
        format!(
            "<h2 class=\"entry-title\"{headline}><a href=\"{}\" rel=\"bookmark\">",
            esc_url(&permalink()?)?
        ),
        "</a></h2>".into(),
    ))
}

/// `generate_show_title()`.
pub(crate) fn show_title(site: &Site) -> Result<bool, String> {
    let mut show = true;
    if site.tag("is_singular")
        && Php::Str(crate::site::post_meta("_generate-disable-headline")?).truthy()
    {
        show = false;
    }
    Ok(php_bool(&filter(
        "generate_show_title",
        Value::Bool(show),
        &[],
    )))
}

/// `generate_show_entry_header()`: the theme's own actions are the post
/// meta's on `generate_after_entry_title`.
pub(crate) fn show_entry_header(site: &Site, page: bool) -> Result<bool, String> {
    let shown = show_title(site)? || (!page && header_meta_on(site));
    Ok(php_bool(&filter(
        "generate_show_entry_header",
        Value::Bool(shown),
        &[],
    )))
}

/// A post meta item's filter of `generate_disable_post_meta_items()`.
fn item_shown(item: &str, singular: bool) -> bool {
    let hook = match item {
        "date" => "generate_post_date",
        "author" => "generate_post_author",
        "categories" => "generate_show_categories",
        "tags" => "generate_show_tags",
        "comments-link" => "generate_show_comments",
        _ => "generate_show_post_navigation",
    };
    let default = !(item == "comments-link" && singular);
    php_bool(&filter(hook, Value::Bool(default), &[]))
}

/// The items of a meta list, filtered by name and then each by its own
/// filter.
fn meta_items(hook: &str, items: &[&str]) -> Vec<String> {
    let own: Vec<String> = items.iter().map(|item| (*item).into()).collect();
    strings(&filter(hook, json_list(&own), &[]))
}

/// `generate_disable_post_meta_items()`.
fn shown(mut items: Vec<String>, singular: bool) -> Vec<String> {
    items.retain(|item| item_shown(item, singular));
    items
}

fn header_items(site: &Site) -> Vec<String> {
    let items = meta_items("generate_header_entry_meta_items", &["date", "author"]);
    shown(items, site.tag("is_singular"))
}

/// `generate_get_footer_entry_meta_items()`.
fn footer_items(site: &Site) -> Vec<String> {
    let nav = "post-navigation";
    let mut items = meta_items(
        "generate_footer_entry_meta_items",
        &["categories", "tags", "comments-link", nav],
    );
    // The floats structure keeps the navigation a filter leaves out.
    if !site.flex && !items.iter().any(|item| item == nav) {
        items.push(nav.into());
    }
    let singular = site.tag("is_singular");
    if !singular {
        items.retain(|item| item != nav);
    }
    shown(items, singular)
}

fn header_meta_on(site: &Site) -> bool {
    meta_on(site, "generate_entry_meta_post_types") && !header_items(site).is_empty()
}

/// `generate_after_entry_title`: `generate_post_meta()`.
pub(crate) fn after_entry_title(site: &Site) -> Made {
    let mut out = Vec::new();
    if header_meta_on(site) {
        out.extend(s("\t\t<div class=\"entry-meta\">\n\t\t\t"));
        for item in header_items(site) {
            out.extend(meta_item(site, &item)?);
        }
        out.extend(s("\t\t</div>\n\t\t"));
    }
    fire("generate_after_entry_title", &[]);
    Ok(out)
}

/// `generate_after_entry_content`: `generate_footer_meta()`.
pub(crate) fn after_entry_content(site: &Site) -> Made {
    let mut out = Vec::new();
    let items = footer_items(site);
    if meta_on(site, "generate_footer_meta_post_types") && !items.is_empty() {
        out.extend(s(&format!(
            "\t\t<footer {}>\n\t\t\t",
            site.attr("footer-entry-meta", &[])
        )));
        for item in items {
            out.extend(meta_item(site, &item)?);
        }
        out.extend(s("\t\t</footer>\n\t\t"));
    }
    fire("generate_after_entry_content", &[]);
    Ok(out)
}

/// `generate_inside_post_meta_item_output` of `$item`.
fn prefix(site: &Site, item: &str) -> String {
    let own = match item {
        "author" => format!("{} ", tr("by")),
        "categories" => site.icon("categories", false),
        "tags" => site.icon("tags", false),
        "comments-link" => site.icon("comments", false),
        _ => String::new(),
    };
    php_string(&filter(
        "generate_inside_post_meta_item_output",
        Value::Text(own),
        &[text(item)],
    ))
}

/// The current post's row.
fn current_post() -> Result<Option<Post>, String> {
    let Some(id) = served(context::get_the_id(), None)? else {
        return Ok(None);
    };
    hyscribe_sdk::query::get_post(id).map_err(why)
}

/// Seconds since the epoch of a `Y-m-d H:i:s` date.
pub(crate) fn seconds(date: &str) -> i64 {
    let number = |from: usize, to: usize| {
        date.get(from..to)
            .and_then(|n| n.parse::<i64>().ok())
            .unwrap_or(0)
    };
    let (year, month, day) = (number(0, 4), number(5, 7), number(8, 10));
    let (y, m) = if month <= 2 {
        (year - 1, month + 9)
    } else {
        (year, month - 3)
    };
    let era = y.div_euclid(400);
    let yoe = y - era * 400;
    let doy = (153 * m + 2) / 5 + day - 1;
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    let days = era * 146_097 + doe - 719_468;
    days * 86_400 + number(11, 13) * 3600 + number(14, 16) * 60 + number(17, 19)
}

/// `generate_do_post_meta_item( $item )`.
fn meta_item(site: &Site, item: &str) -> Made {
    let micro = site.microdata_on();
    let mut out = String::new();
    match item {
        "date" => {
            let post = current_post()?;
            let (published, modified) = post
                .as_ref()
                .map_or((String::new(), String::new()), |post| {
                    (post.date_gmt.clone(), post.modified_gmt.clone())
                });
            let mut time = String::from(
                "<time class=\"entry-date published\" datetime=\"%1$s\"%5$s>%2$s</time>",
            );
            if seconds(&modified) > seconds(&published) + 1800 {
                time = match php_bool(&filter(
                    "generate_post_date_show_updated_only",
                    Value::Bool(false),
                    &[],
                )) {
                    true => {
                        "<time class=\"entry-date updated-date\" datetime=\"%3$s\"%6$s>%4$s</time>"
                            .into()
                    }
                    false => {
                        format!("<time class=\"updated\" datetime=\"%3$s\"%6$s>%4$s</time>{time}")
                    }
                };
            }
            let date_format = crate::once::option("date_format")
                .map_err(why)?
                .map(|f| php_string(&f))
                .unwrap_or_default();
            let mut modified_dates = [String::new(), String::new()];
            for (slot, format) in modified_dates.iter_mut().zip(["c", &date_format]) {
                *slot = served(dates::get_date_from_gmt(&modified, format), String::new())?;
            }
            let [modified_c, modified_date] = modified_dates;
            let mut dates = [String::new(), String::new()];
            for (slot, args) in dates.iter_mut().zip([alloc::vec![text("c")], Vec::new()]) {
                *slot = php_string(&crate::scalar("get_the_date", &args)?);
            }
            let [shown_c, shown] = dates;
            let time = time
                .replace("%1$s", &esc_attr(&shown_c))
                .replace("%2$s", &esc_html(&shown))
                .replace("%3$s", &esc_attr(&modified_c))
                .replace("%4$s", &esc_html(&modified_date))
                .replace(
                    "%5$s",
                    if micro {
                        " itemprop=\"datePublished\""
                    } else {
                        ""
                    },
                )
                .replace(
                    "%6$s",
                    if micro {
                        " itemprop=\"dateModified\""
                    } else {
                        ""
                    },
                );
            let inside = prefix(site, "date");
            let posted = match php_bool(&filter("generate_post_date_link", Value::Bool(false), &[]))
            {
                true => {
                    let time_format = crate::once::option("time_format")
                        .map_err(why)?
                        .map(|f| php_string(&f))
                        .unwrap_or_default();
                    let at = served(
                        dates::get_date_from_gmt(&published, &time_format),
                        String::new(),
                    )?;
                    format!(
                        "<span class=\"posted-on\">{inside}<a href=\"{}\" title=\"{}\" rel=\"bookmark\">{time}</a></span> ",
                        esc_url(&permalink()?)?,
                        esc_attr(&at)
                    )
                }
                false => format!("<span class=\"posted-on\">{inside}{time}</span> "),
            };
            out = php_string(&filter(
                "generate_post_date_output",
                Value::Text(posted),
                &[text(&time)],
            ));
        }
        "author" => {
            let author = php_string(&get("get_the_author", &[])?);
            // Through the template tag, which needs no users grant.
            let id = crate::scalar("get_the_author_meta", &[text("ID")])?;
            let url = php_string(&crate::scalar("get_author_posts_url", &[id])?);
            let title = esc_attr(&tr("View all posts by %s").replacen("%s", &author, 1));
            let linked = php_bool(&filter("generate_post_author_link", Value::Bool(true), &[]));
            let person = site.microdata("post-author").unwrap_or_default();
            let url_prop = if micro { " itemprop=\"url\"" } else { "" };
            let name_prop = if micro { " itemprop=\"name\"" } else { "" };
            let vcard = if site.hatom() { " vcard" } else { "" };
            let inside = prefix(site, "author");
            let name = esc_html(&author);
            let byline = match linked {
                true => format!(
                    "<span class=\"byline\">{inside}<span class=\"author{vcard}\" {person}><a class=\"url fn n\" href=\"{}\" title=\"{title}\" rel=\"author\"{url_prop}><span class=\"author-name\"{name_prop}>{name}</span></a></span></span> ",
                    esc_url(&url)?
                ),
                false => format!(
                    "<span class=\"byline\">{inside}<span class=\"author{vcard}\" {person}><span class=\"author-name\"{name_prop}>{name}</span></span></span> "
                ),
            };
            out = filter_text("generate_post_author_output", &byline);
        }
        "categories" | "tags" => {
            let separator = php_string(&filter(
                "generate_term_separator",
                Value::Text(tr_x(
                    ", ",
                    "Used between list items, there is a space after the comma.",
                )),
                &[text(item)],
            ));
            let list = match item {
                "categories" => php_string(&get("get_the_category_list", &[text(&separator)])?),
                _ => php_string(&get("get_the_tag_list", &[text(""), text(&separator)])?),
            };
            if !list.is_empty() {
                let (class, label, context, hook) = match item {
                    "categories" => (
                        "cat-links",
                        "Categories",
                        "Used before category names.",
                        "generate_category_list_output",
                    ),
                    _ => (
                        "tags-links",
                        "Tags",
                        "Used before tag names.",
                        "generate_tag_list_output",
                    ),
                };
                let html = format!(
                    "<span class=\"{class}\">{}<span class=\"screen-reader-text\">{} </span>{}</span> ",
                    prefix(site, item),
                    esc_html(&tr_x(label, context)),
                    list
                );
                out = filter_text(hook, &html);
            }
        }
        // In PHP's order: the password, then whether comments are open.
        "comments-link" if !password_required()? => {
            let open = is("comments_open", &[])?;
            let count = Php::from_value(&get("get_comments_number", &[])?).intval();
            if open || count != 0 {
                out = format!(
                    "<span class=\"comments-link\">{}{}</span> ",
                    prefix(site, item),
                    comments_popup_link(count)?
                );
            }
        }
        _ => {}
    }
    // A single post's `post-navigation` item prints nothing: the host does
    // not serve its adjacent posts.
    fire("generate_post_meta_items", &[text(item)]);
    Ok(s(&out))
}

/// `post_password_required()` for a visitor: whether the post has a
/// password.
pub(crate) fn password_required() -> Result<bool, String> {
    let Some(id) = served(context::get_the_id(), None)? else {
        return Ok(false);
    };
    if !served(reads::get_post_field("post_password", id), String::new())?.is_empty() {
        return Ok(true);
    }
    // A host keeps the password from a visitor, and marks the post.
    let class = bytes("post_class", &[])?;
    Ok(String::from_utf8_lossy(&class).contains("post-password-required"))
}

/// `comments_popup_link( 'Leave a comment', '1 Comment', '% Comments' )`.
fn comments_popup_link(count: i64) -> Result<String, String> {
    let link = permalink()?;
    let href = match count {
        0 => php_string(&filter(
            "respond_link",
            Value::Text(format!("{link}#respond")),
            &[],
        )),
        _ => esc_url(&php_string(&filter(
            "get_comments_link",
            Value::Text(format!("{link}#comments")),
            &[],
        )))?,
    };
    let attributes = filter_text("comments_popup_link_attributes", "");
    let label = match count {
        0 => tr("Leave a comment"),
        1 => tr("1 Comment"),
        n => tr("% Comments").replace('%', &n.to_string()),
    };
    let label = php_string(&filter(
        "comments_number",
        Value::Text(label),
        &[Value::Int(count)],
    ));
    Ok(format!("<a href=\"{href}\"{attributes}>{label}</a>"))
}

/// `generate_content_nav( $nav_id )`; the adjacent posts of a single post
/// are not served, so a single post's navigation prints nothing.
pub(crate) fn content_nav(site: &Site, id: &str) -> Made {
    if site.tag("is_single") {
        return Ok(Vec::new());
    }
    let listing = site.tag("is_home") || site.tag("is_archive") || site.tag("is_search");
    let pages = Php::from_value(&get("max_num_pages", &[])?).intval();
    if pages < 2 && listing {
        return Ok(Vec::new());
    }
    let mut out = s(&format!(
        "\t\t<nav {}>\n\t\t\t",
        site.attr("post-navigation", &[("id", &esc_attr(id))])
    ));
    if listing {
        let older = bytes("next_posts_link", &[text(&tr("Older posts"))])?;
        if !older.is_empty() {
            out.extend(s(&format!(
                "\t\t\t\t\t<div class=\"nav-previous\">\n\t\t\t\t\t\t{}\t\t\t\t\t\t<span class=\"prev\" title=\"{}\">",
                site.icon("arrow", false),
                esc_attr(&tr("Previous"))
            )));
            out.extend(older);
            out.extend(s("</span>\n\t\t\t\t\t</div>\n\t\t\t\t\t"));
        }
        let newer = bytes("previous_posts_link", &[text(&tr("Newer posts"))])?;
        if !newer.is_empty() {
            out.extend(s(&format!(
                "\t\t\t\t\t<div class=\"nav-next\">\n\t\t\t\t\t\t{}\t\t\t\t\t\t<span class=\"next\" title=\"{}\">",
                site.icon("arrow", false),
                esc_attr(&tr("Next"))
            )));
            out.extend(newer);
            out.extend(s("</span>\n\t\t\t\t\t</div>\n\t\t\t\t\t"));
        }
        let mid = Php::from_value(&filter("generate_pagination_mid_size", Value::Int(1), &[]));
        let previous = filter_text(
            "generate_previous_link_text",
            &tr("%s Previous").replacen("%s", "<span aria-hidden=\"true\">&larr;</span>", 1),
        );
        let next = filter_text(
            "generate_next_link_text",
            &tr("Next %s").replacen("%s", "<span aria-hidden=\"true\">&rarr;</span>", 1),
        );
        let before = format!(
            "<span class=\"screen-reader-text\">{}</span>",
            tr_x(
                "Page",
                "prepends the pagination page number for screen readers"
            )
        );
        let args = hyscribe_sdk::json::object(&[
            ("mid_size", &crate::site::to_json(&mid)),
            ("prev_text", &hyscribe_sdk::json::string(&previous)),
            ("next_text", &hyscribe_sdk::json::string(&next)),
            ("before_page_number", &hyscribe_sdk::json::string(&before)),
        ]);
        out.extend(bytes("the_posts_pagination", &[Value::Json(args)])?);
        fire("generate_paging_navigation", &[]);
    }
    out.extend(s("\t\t</nav>\n\t\t"));
    Ok(out)
}

/// `generate_archive_title`: `generate_archive_title()`.
pub(crate) fn archive_title(site: &Site) -> Made {
    let mut out = s(&format!(
        "\t\t<header {}>\n\t\t\t",
        site.attr("page-header", &[])
    ));
    fire("generate_before_archive_title", &[]);
    out.extend(s("\n\t\t\t<h1 class=\"page-title\">\n\t\t\t\t"));
    // The host prints the title without applying get_the_archive_title to
    // extensions' callbacks; applied here, as GeneratePress's own changes it.
    let title = String::from_utf8_lossy(&bytes("the_archive_title", &[])?).into_owned();
    out.extend(s(&filter_text("get_the_archive_title", &title)));
    out.extend(s("\t\t\t</h1>\n\n\t\t\t"));
    let description = bytes("the_archive_description", &[])?;
    if !description.is_empty() {
        let class = if site.tag("is_author") {
            "author-info"
        } else {
            "taxonomy-description"
        };
        out.extend(s(&format!("<div class=\"{class}\">")));
        out.extend(description);
        out.extend(s("</div>"));
    }
    fire("generate_after_archive_description", &[]);
    fire("generate_after_archive_title", &[]);
    out.extend(s("\t\t</header>\n\t\t"));
    fire("generate_archive_title", &[]);
    Ok(out)
}

/// `generate_before_loop`: the search results' title.
pub(crate) fn before_loop(site: &Site, template: &str) -> Made {
    let mut out = Vec::new();
    if template == "search" {
        let query = php_string(&get("get_search_query", &[])?);
        let title =
            tr("Search Results for: %s").replacen("%s", &format!("<span>{query}</span>"), 1);
        let html = format!(
            "<header {}><h1 class=\"page-title\">{title}</h1></header>",
            site.attr("page-header", &[])
        );
        out.extend(s(&filter_text("generate_search_title_output", &html)));
    }
    fire("generate_before_loop", &[text(template)]);
    Ok(out)
}

/// `generate_after_loop`: `generate_do_post_navigation()`.
pub(crate) fn after_loop(site: &Site, template: &str) -> Made {
    let mut out = Vec::new();
    let own: Vec<String> = ["index", "archive", "search"].map(String::from).to_vec();
    let templates = strings(&filter(
        "generate_post_navigation_templates",
        json_list(&own),
        &[],
    ));
    if templates.iter().any(|name| name == template)
        && php_bool(&filter(
            "generate_show_post_navigation",
            Value::Bool(true),
            &[],
        ))
    {
        out.extend(content_nav(site, "nav-below")?);
    }
    fire("generate_after_loop", &[text(template)]);
    Ok(out)
}

/// `generate_after_do_template_part`: `generate_do_comments_template()`.
pub(crate) fn after_template_part(template: &str) -> Made {
    let mut out = Vec::new();
    if template == "single" || template == "page" {
        let count = php_string(&get("get_comments_number", &[])?);
        if is("comments_open", &[])? || count != "0" {
            fire("generate_before_comments_container", &[]);
            out.extend(s("\n\t\t\t<div class=\"comments-area\">\n\t\t\t\t"));
            if let Value::Text(file) = get("comments_template", &[])? {
                out.extend(crate::templates::render(&file)?);
            }
            out.extend(s("\t\t\t</div>\n\n\t\t\t"));
        }
    }
    fire("generate_after_do_template_part", &[text(template)]);
    Ok(out)
}
