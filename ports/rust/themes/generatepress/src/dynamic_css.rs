// SPDX-License-Identifier: AGPL-3.0-or-later

//! GeneratePress's dynamic CSS (`inc/css-output.php`, the typography of
//! `inc/class-typography.php` and the legacy one of `inc/typography.php`),
//! function for function in PHP's order of rules: what
//! `generate_enqueue_dynamic_css()` adds inline to `generate-style`.

use alloc::format;
use alloc::string::String;

use crate::css::Css;
use crate::php::{F, Php, t};
use crate::settings::Settings;

/// The filters the CSS reads, applied by name.
pub trait Filters {
    /// `apply_filters( $hook, $value )`.
    fn value(&self, hook: &str, value: Php) -> Php;

    /// A boolean filter's answer, as PHP's truthiness.
    fn on(&self, hook: &str, default: bool) -> bool {
        self.value(hook, Php::Bool(default)).truthy()
    }

    /// A string filter's answer.
    fn text(&self, hook: &str, default: &str) -> String {
        self.value(hook, t(default)).to_php_string()
    }
}

/// What the page the CSS is for decides.
#[derive(Clone, Debug, Default)]
pub struct Page {
    /// `generate_get_layout()`.
    pub layout: String,
    /// `generate_get_navigation_location()`.
    pub location: String,
    /// `generate_has_inline_mobile_toggle()`.
    pub inline_toggle: bool,
}

/// `generate_get_media_query( $name )`.
fn media_query(f: &dyn Filters, name: &str) -> String {
    let mobile = f.text("generate_mobile_media_query", "(max-width:768px)");
    match name {
        "tablet" => "(max-width: 1024px)".into(),
        "mobile" => mobile,
        _ => f.text("generate_mobile_menu_media_query", &mobile),
    }
}

/// `generate_padding_css( $top, $right, $bottom, $left )`.
pub fn padding(sides: [Php; 4]) -> Php {
    // An unset or empty side is 0, as absint() reads it.
    let [top, right, bottom, left] = sides.map(|side| side.intval().saturating_abs());
    if top == right && right == bottom && bottom == left {
        return Php::Str(format!("{left}px"));
    }
    Php::Str(format!("{top}px {right}px {bottom}px {left}px"))
}

/// `absint( $value / 2 )`.
fn half(value: &Php) -> Php {
    Php::Float(value.floatval() / 2.0).absint()
}

/// `'-' . absint( $value )`.
fn minus(value: &Php) -> Php {
    Php::Str(format!("-{}", value.intval().saturating_abs()))
}

/// `'40' == $value`.
fn loose_eq_str(value: &Php, number: &str) -> bool {
    match value {
        Php::Str(text) => loose_eq_strs(text, number),
        Php::Int(_) | Php::Float(_) => value.floatval() == t(number).floatval(),
        Php::Bool(b) => *b == t(number).truthy(),
        Php::Null => number.is_empty(),
        Php::Arr(_) => false,
    }
}

/// `$a == $b` of two strings: as numbers when both are numeric.
fn loose_eq_strs(a: &str, b: &str) -> bool {
    let (left, right) = (t(a), t(b));
    match left.is_numeric() && right.is_numeric() {
        true => left.floatval() == right.floatval(),
        false => a == b,
    }
}

/// The `:root` variables and the colour classes of the global colours.
fn global_colors(c: &mut Css, colors: &Php) {
    let colors: alloc::vec::Vec<(Php, Php)> = colors
        .members()
        .into_iter()
        .map(|(_, data)| (data.key("slug"), data.key("color")))
        .filter(|(slug, color)| !slug.empty() && !color.empty())
        .collect();
    for (slug, color) in &colors {
        c.prop(&format!("--{}", slug.to_php_string()), color.clone());
    }
    for (slug, _) in &colors {
        let slug = slug.to_php_string();
        c.sel(&format!(":root .has-{slug}-color"));
        c.prop("color", t(&format!("var(--{slug})")));
        c.sel(&format!(":root .has-{slug}-background-color"));
        c.prop("background-color", t(&format!("var(--{slug})")));
    }
}

/// The system font stack, `generate_typography_system_stack`.
fn system_stack(f: &dyn Filters) -> String {
    f.text(
        "generate_typography_system_stack",
        "-apple-system, system-ui, BlinkMacSystemFont, \"Segoe UI\", Helvetica, Arial, sans-serif, \"Apple Color Emoji\", \"Segoe UI Emoji\", \"Segoe UI Symbol\"",
    )
}

/// `generate_typography_default_fonts()`.
const SYSTEM_FONTS: [&str; 16] = [
    "inherit",
    "System Stack",
    "Arial, Helvetica, sans-serif",
    "Century Gothic",
    "Comic Sans MS",
    "Courier New",
    "Georgia, Times New Roman, Times, serif",
    "Helvetica",
    "Impact",
    "Lucida Console",
    "Lucida Sans Unicode",
    "Palatino Linotype",
    "Segoe UI, Helvetica Neue, Helvetica, sans-serif",
    "Tahoma, Geneva, sans-serif",
    "Trebuchet MS, Helvetica, sans-serif",
    "Verdana, Geneva, sans-serif",
];

/// `generate_get_font_family_css( $font, 'generate_settings', ... )`, with
/// `generate_get_google_font_category()`: the category theme mod, or the
/// Google font's own.
fn font_family(o: &Settings, f: &dyn Filters, font: &str) -> String {
    let stack = system_stack(f);
    let saved = o.fonts().get(font);
    let mut family = saved.to_php_string();
    if family == "System Stack" {
        family = stack.clone();
    }
    if let Some((first, _)) = family.split_once(':') {
        family = first.into();
    }
    let no_quotes = [
        "inherit",
        "Arial, Helvetica, sans-serif",
        "Georgia, Times New Roman, Times, serif",
        "Helvetica",
        "Impact",
        "Segoe UI, Helvetica Neue, Helvetica, sans-serif",
        "Tahoma, Geneva, sans-serif",
        "Trebuchet MS, Helvetica, sans-serif",
        "Verdana, Geneva, sans-serif",
    ];
    if family == "inherit" {
        return String::new();
    }
    // `in_array()` compares loosely: true equals every name in the list.
    if no_quotes.contains(&family.as_str()) || family == stack || saved == Php::Bool(true) {
        return family;
    }
    let key = format!("{font}_category");
    let saved = o.font_categories.iter().find(|(name, _)| *name == key);
    let category = match saved {
        _ if SYSTEM_FONTS.contains(&family.as_str()) => None,
        Some((_, category)) if t(category).truthy() => Some(category.as_str()),
        _ => crate::fonts::category(&family),
    };
    let category = category.map_or(String::new(), |category| format!(", {category}"));
    format!("\"{family}\"{category}")
}

/// `generate_get_dynamic_css()`.
pub fn dynamic(o: &Settings, x: &Page, f: &dyn Filters) -> String {
    let typography = match o.option("use_dynamic_typography").truthy() {
        true => typography(o, f),
        false => f.text("generate_typography_css_output", &font_css(o, f)),
    };
    let css = [
        f.text("generate_base_css_output", &base(o, x, f)),
        typography,
        f.text("generate_colors_css_output", &advanced(o, f)),
        f.text("generate_spacing_css_output", &spacing(o, f)),
    ]
    .concat();
    f.text("generate_dynamic_css", &css)
}

/// `GeneratePress_Typography::get_css( 'core' )`.
fn typography(o: &Settings, f: &dyn Filters) -> String {
    let units = [
        ("fontSizeUnit", "px"),
        ("letterSpacingUnit", "px"),
        ("marginBottomUnit", "px"),
    ];
    let all = o.option("typography").members();
    let core: alloc::vec::Vec<Php> = all
        .into_iter()
        .map(|(_, data)| data)
        .filter(|data| data.key("module") == t("core"))
        .collect();
    if core.is_empty() {
        return String::new();
    }
    let mut c = Css::default();
    for data in core {
        let option = |name: &str| match data.members().iter().find(|(key, _)| key == name) {
            Some((_, value)) => value.clone(),
            // wp_parse_args() over each field's default: px for the units.
            None => t(units
                .iter()
                .find(|(unit, _)| *unit == name)
                .map_or("", |(_, px)| *px)),
        };
        let saved = option("selector").to_php_string();
        let mut selector = f.text("generate_typography_css_selector", selector_of(&saved));
        if selector == "custom" {
            selector = option("customSelector").to_php_string();
        }
        let unit = |name: &str| option(name).to_php_string();
        c.sel(&selector);
        c.prop("font-family", t(&font_of(o, f, &option("fontFamily"))));
        for (property, name) in [
            ("font-weight", "fontWeight"),
            ("text-transform", "textTransform"),
            ("font-style", "fontStyle"),
            ("text-decoration", "textDecoration"),
        ] {
            c.prop(property, option(name));
        }
        for (suffix, query) in [
            ("", None),
            ("Tablet", Some("tablet")),
            ("Mobile", Some("mobile")),
        ] {
            if let Some(query) = query {
                c.media(&media_query(f, query));
                c.sel(&selector);
            }
            let sized = |name: &str| option(&format!("{name}{suffix}"));
            c.add(
                "font-size",
                sized("fontSize"),
                F,
                Some(&unit("fontSizeUnit")),
            );
            c.add(
                "letter-spacing",
                sized("letterSpacing"),
                F,
                Some(&unit("letterSpacingUnit")),
            );
            if saved != "body" {
                c.add(
                    "line-height",
                    sized("lineHeight"),
                    F,
                    Some(&unit("lineHeightUnit")),
                );
                c.add(
                    "margin-bottom",
                    sized("marginBottom"),
                    F,
                    Some(&unit("marginBottomUnit")),
                );
            } else {
                c.sel("body");
                c.add(
                    "line-height",
                    sized("lineHeight"),
                    F,
                    Some(&unit("lineHeightUnit")),
                );
                c.sel("p");
                c.add(
                    "margin-bottom",
                    sized("marginBottom"),
                    F,
                    Some(&unit("marginBottomUnit")),
                );
            }
            if query.is_some() {
                c.stop_media();
            }
        }
    }
    c.output()
}

/// `GeneratePress_Typography::get_css_selector()`, before its filter.
fn selector_of(selector: &str) -> &str {
    match selector {
        "body" => "body, button, input, select, textarea",
        "main-title" => ".main-title",
        "site-description" => ".site-description",
        "primary-menu-items" => {
            ".main-navigation a, .main-navigation .menu-toggle, .main-navigation .menu-bar-items"
        }
        "primary-sub-menu-items" => ".main-navigation .main-nav ul ul li a",
        "primary-menu-toggle" => ".main-navigation .menu-toggle",
        "buttons" => {
            "button:not(.menu-toggle),html input[type=\"button\"],input[type=\"reset\"],input[type=\"submit\"],.button,.wp-block-button .wp-block-button__link"
        }
        "all-headings" => "h1, h2, h3, h4, h5, h6",
        "single-content-title" => "h1.entry-title",
        "archive-content-title" => "h2.entry-title",
        "top-bar" => ".top-bar",
        "widget-titles" => ".widget-title",
        "footer" => ".site-info",
        other => other,
    }
}

/// `GeneratePress_Typography::get_font_family()`.
fn font_of(o: &Settings, f: &dyn Filters, family: &Php) -> String {
    if !family.truthy() {
        return family.to_php_string();
    }
    let name = family.to_php_string();
    let managed = o
        .option("font_manager")
        .members()
        .into_iter()
        .rev()
        .map(|(_, data)| data)
        .find(|data| data.key("fontFamily").to_php_string() == name);
    let args = managed.unwrap_or_default();
    if !args.key("googleFont").empty() && !args.key("googleFontCategory").empty() {
        let quoted = match has_bare_number(&name) {
            true => format!("\"{name}\""),
            false => name,
        };
        return format!(
            "{quoted}, {}",
            args.key("googleFontCategory").to_php_string()
        );
    }
    if name == "System Default" {
        return system_stack(f);
    }
    name
}

/// `preg_match( '/(?<!\S)\d+(?!\S)/', $name )`: a word of digits alone.
pub(crate) fn has_bare_number(name: &str) -> bool {
    name.split(|c: char| c.is_ascii_whitespace() || c == '\x0B')
        .any(|word| !word.is_empty() && word.bytes().all(|b| b.is_ascii_digit()))
}

/// `generate_base_css()`.
fn base(o: &Settings, x: &Page, f: &dyn Filters) -> String {
    let mut css = Css::default();
    let c = &mut css;
    let flex = o.flexbox();
    let s = o.main();
    c.sel("body");
    c.prop("background-color", s.get("background_color"));
    c.prop("color", s.get("text_color"));
    c.sel("a");
    c.prop("color", s.get("link_color"));
    c.sel("a:visited");
    c.prop("color", s.get("link_color_visited"));
    let underline = o.option("underline_links");
    if underline != t("never") {
        if underline == t("always") {
            c.sel("a");
            c.prop("text-decoration", t("underline"));
        }
        if underline == t("hover") {
            c.sel("a:hover, a:focus");
            c.prop("text-decoration", t("underline"));
        }
        if underline == t("not-hover") {
            c.sel("a");
            c.prop("text-decoration", t("underline"));
            c.sel("a:hover, a:focus");
            c.prop("text-decoration", t("none"));
        }
        c.sel(".entry-title a, .site-branding a, a.button, .wp-block-button__link, .main-navigation a");
        c.prop("text-decoration", t("none"));
    }
    c.sel("a:hover, a:focus, a:active");
    c.prop("color", s.get("link_color_hover"));
    if flex {
        if s.get("container_width").intval() != 1200 {
            c.sel(".grid-container");
            c.add("max-width", s.absint("container_width"), F, Some("px"));
        }
    } else {
        c.sel("body .grid-container");
        c.add("max-width", s.absint("container_width"), F, Some("px"));
    }
    if f.on("generate_do_group_inner_container_style", true) {
        c.sel(".wp-block-group__inner-container");
        c.add("max-width", s.absint("container_width"), F, Some("px"));
        c.prop("margin-left", t("auto"));
        c.prop("margin-right", t("auto"));
    }
    let drop_point = o.option("nav_drop_point");
    let location = &x.location;
    if (location == "nav-float-right" || location == "nav-float-left") && drop_point.truthy() {
        let not_mobile = f.text("generate_not_mobile_menu_media_query", "(min-width: 769px)");
        c.media(&format!(
            "(max-width: {}px) and {not_mobile}",
            drop_point.intval().saturating_abs()
        ));
        c.sel(".inside-header");
        c.prop("display", t("flex"));
        c.prop("flex-direction", t("column"));
        c.prop("align-items", t("center"));
        c.sel(".site-logo, .site-branding");
        c.prop("margin-bottom", t("1.5em"));
        c.sel("#site-navigation");
        c.prop("margin", t("0 auto"));
        c.sel(".header-widget");
        c.prop("margin-top", t("1.5em"));
        if o.is("nav_position_setting", "nav-float-left") {
            c.sel(".nav-float-left .site-logo,.nav-float-left .site-branding,.nav-float-left .header-widget");
            c.prop("order", t("initial"));
        }
        c.stop_media();
    }
    if o.option("logo_width").truthy() {
        c.sel(".site-header .header-image");
        c.add("width", o.option("logo_width").absint(), F, Some("px"));
    }
    if o.option("back_to_top").truthy() {
        c.sel(".generate-back-to-top");
        c.prop("font-size", t("20px"));
        c.prop("border-radius", t("3px"));
        c.prop("position", t("fixed"));
        c.prop("bottom", t("30px"));
        c.prop("right", t("30px"));
        c.prop("line-height", t("40px"));
        c.prop("width", t("40px"));
        c.prop("text-align", t("center"));
        c.prop("z-index", t("10"));
        c.prop("transition", t("opacity 300ms ease-in-out"));
        c.prop("opacity", t("0.1"));
        c.prop("transform", t("translateY(1000px)"));
        c.sel(".generate-back-to-top__show");
        c.prop("opacity", t("1"));
        c.prop("transform", t("translateY(0)"));
    }
    if o.is("nav_search", "enable") {
        c.sel(".navigation-search");
        c.prop("position", t("absolute"));
        c.prop("left", t("-99999px"));
        c.prop("pointer-events", t("none"));
        c.prop("visibility", t("hidden"));
        c.prop("z-index", t("20"));
        c.prop("width", t("100%"));
        c.prop("top", t("0"));
        c.prop("transition", t("opacity 100ms ease-in-out"));
        c.prop("opacity", t("0"));
        c.sel(".navigation-search.nav-search-active");
        c.prop("left", t("0"));
        c.prop("right", t("0"));
        c.prop("pointer-events", t("auto"));
        c.prop("visibility", t("visible"));
        c.prop("opacity", t("1"));
        c.sel(".navigation-search input[type=\"search\"]");
        c.prop("outline", t("0"));
        c.prop("border", t("0"));
        c.prop("vertical-align", t("bottom"));
        c.prop("line-height", t("1"));
        c.prop("opacity", t("0.9"));
        c.prop("width", t("100%"));
        c.prop("z-index", t("20"));
        c.prop("border-radius", t("0"));
        c.prop("-webkit-appearance", t("none"));
        c.prop("height", t("60px"));
        c.sel(".navigation-search input::-ms-clear");
        c.prop("display", t("none"));
        c.prop("width", t("0"));
        c.prop("height", t("0"));
        c.sel(".navigation-search input::-ms-reveal");
        c.prop("display", t("none"));
        c.prop("width", t("0"));
        c.prop("height", t("0"));
        c.sel(".navigation-search input::-webkit-search-decoration, .navigation-search input::-webkit-search-cancel-button, .navigation-search input::-webkit-search-results-button, .navigation-search input::-webkit-search-results-decoration");
        c.prop("display", t("none"));
        if !flex {
            c.sel(".main-navigation li.search-item");
            c.prop("z-index", t("21"));
            c.sel("li.search-item.active");
            c.prop("transition", t("opacity 100ms ease-in-out"));
            c.sel(".nav-left-sidebar .main-navigation li.search-item.active,.nav-right-sidebar .main-navigation li.search-item.active");
            c.prop("width", t("auto"));
            c.prop("display", t("inline-block"));
            c.prop("float", t("right"));
        }
        c.sel(".gen-sidebar-nav .navigation-search");
        c.prop("top", t("auto"));
        c.prop("bottom", t("0"));
    }
    if o.is("nav_dropdown_type", "click") || o.is("nav_dropdown_type", "click-arrow") {
        c.sel(".dropdown-click .main-navigation ul ul");
        c.prop("display", t("none"));
        c.prop("visibility", t("hidden"));
        c.sel(".dropdown-click .main-navigation ul ul ul.toggled-on");
        c.prop("left", t("0"));
        c.prop("top", t("auto"));
        c.prop("position", t("relative"));
        c.prop("box-shadow", t("none"));
        c.prop("border-bottom", t("1px solid rgba(0,0,0,0.05)"));
        c.sel(".dropdown-click .main-navigation ul ul li:last-child > ul.toggled-on");
        c.prop("border-bottom", t("0"));
        c.sel(".dropdown-click .main-navigation ul.toggled-on, .dropdown-click .main-navigation ul li.sfHover > ul.toggled-on");
        c.prop("display", t("block"));
        c.prop("left", t("auto"));
        c.prop("right", t("auto"));
        c.prop("opacity", t("1"));
        c.prop("visibility", t("visible"));
        c.prop("pointer-events", t("auto"));
        c.prop("height", t("auto"));
        c.prop("overflow", t("visible"));
        c.prop("float", t("none"));
        c.sel(".dropdown-click .main-navigation.sub-menu-left .sub-menu.toggled-on, .dropdown-click .main-navigation.sub-menu-left ul li.sfHover > ul.toggled-on");
        c.prop("right", t("0"));
        c.sel(".dropdown-click nav ul ul ul");
        c.prop("background-color", t("transparent"));
        c.sel(".dropdown-click .widget-area .main-navigation ul ul");
        c.prop("top", t("auto"));
        c.prop("position", t("absolute"));
        c.prop("float", t("none"));
        c.prop("width", t("100%"));
        c.prop("left", t("-99999px"));
        c.sel(".dropdown-click .widget-area .main-navigation ul ul.toggled-on");
        c.prop("position", t("relative"));
        c.prop("left", t("0"));
        c.prop("right", t("0"));
        c.sel(".dropdown-click .widget-area.sidebar .main-navigation ul li.sfHover ul, .dropdown-click .widget-area.sidebar .main-navigation ul li:hover ul");
        c.prop("right", t("0"));
        c.prop("left", t("0"));
        c.sel(".dropdown-click .sfHover > a > .dropdown-menu-toggle > .gp-icon svg");
        c.prop("transform", t("rotate(180deg)"));
        if o.is("nav_dropdown_type", "click") {
            c.sel(".menu-item-has-children  .dropdown-menu-toggle[role=\"presentation\"]");
            c.prop("pointer-events", t("none"));
        }
    }
    c.sel(":root");
    global_colors(c, &o.option("global_colors"));
    if modal_on(o, f) {
        modal(c);
    }
    if o.option("nav_search_modal").truthy() {
        search_modal(c);
    }
    css.output()
}

/// `generate_advanced_css()`.
fn advanced(o: &Settings, f: &dyn Filters) -> String {
    let mut css = Css::default();
    let c = &mut css;
    let flex = o.flexbox();
    let q = |name: &str| media_query(f, name);
    let s = o.colors();
    c.sel(".top-bar");
    c.prop("background-color", s.get("top_bar_background_color"));
    c.prop("color", s.get("top_bar_text_color"));
    c.sel(".top-bar a");
    c.prop("color", s.get("top_bar_link_color"));
    c.sel(".top-bar a:hover");
    c.prop("color", s.get("top_bar_link_color_hover"));
    c.sel(".site-header");
    c.prop("background-color", s.get("header_background_color"));
    c.prop("color", s.get("header_text_color"));
    c.sel(".site-header a");
    c.prop("color", s.get("header_link_color"));
    c.sel(".site-header a:hover");
    c.prop("color", s.get("header_link_hover_color"));
    c.sel(".main-title a,.main-title a:hover");
    c.prop("color", s.get("site_title_color"));
    c.sel(".site-description");
    c.prop("color", s.get("site_tagline_color"));
    if s.get("navigation_background_color") == s.get("header_background_color") {
        c.sel(".mobile-menu-control-wrapper .menu-toggle,.mobile-menu-control-wrapper .menu-toggle:hover,.mobile-menu-control-wrapper .menu-toggle:focus,.has-inline-mobile-toggle #site-navigation.toggled");
        c.prop("background-color", t("rgba(0, 0, 0, 0.02)"));
    }
    c.sel(".main-navigation,.main-navigation ul ul");
    c.prop("background-color", s.get("navigation_background_color"));
    c.sel(".main-navigation .main-nav ul li a, .main-navigation .menu-toggle, .main-navigation .menu-bar-items");
    c.prop("color", s.get("navigation_text_color"));
    c.sel(".main-navigation .main-nav ul li:not([class*=\"current-menu-\"]):hover > a, .main-navigation .main-nav ul li:not([class*=\"current-menu-\"]):focus > a, .main-navigation .main-nav ul li.sfHover:not([class*=\"current-menu-\"]) > a, .main-navigation .menu-bar-item:hover > a, .main-navigation .menu-bar-item.sfHover > a");
    c.prop("color", s.get("navigation_text_hover_color"));
    c.prop(
        "background-color",
        s.get("navigation_background_hover_color"),
    );
    if flex {
        c.sel("button.menu-toggle:hover,button.menu-toggle:focus");
    } else {
        c.sel("button.menu-toggle:hover,button.menu-toggle:focus,.main-navigation .mobile-bar-items a,.main-navigation .mobile-bar-items a:hover,.main-navigation .mobile-bar-items a:focus");
    }
    c.prop("color", s.get("navigation_text_color"));
    c.sel(".main-navigation .main-nav ul li[class*=\"current-menu-\"] > a");
    c.prop("color", s.get("navigation_text_current_color"));
    c.prop(
        "background-color",
        s.get("navigation_background_current_color"),
    );
    let mut search_background = s.get("navigation_background_hover_color");
    let mut search_text = s.get("navigation_text_hover_color");
    if !s.get("navigation_search_background_color").same(&t("")) {
        search_background = s.get("navigation_search_background_color");
    }
    if !s.get("navigation_search_text_color").same(&t("")) {
        search_text = s.get("navigation_search_text_color");
    }
    c.sel(".navigation-search input[type=\"search\"],.navigation-search input[type=\"search\"]:active, .navigation-search input[type=\"search\"]:focus, .main-navigation .main-nav ul li.search-item.active > a, .main-navigation .menu-bar-items .search-item.active > a");
    c.prop("color", search_text);
    c.prop("background-color", search_background);
    if !s.get("navigation_search_background_color").same(&t("")) {
        c.prop("opacity", t("1"));
    }
    c.sel(".main-navigation ul ul");
    c.prop("background-color", s.get("subnavigation_background_color"));
    c.sel(".main-navigation .main-nav ul ul li a");
    c.prop("color", s.get("subnavigation_text_color"));
    c.sel(".main-navigation .main-nav ul ul li:not([class*=\"current-menu-\"]):hover > a,.main-navigation .main-nav ul ul li:not([class*=\"current-menu-\"]):focus > a, .main-navigation .main-nav ul ul li.sfHover:not([class*=\"current-menu-\"]) > a");
    c.prop("color", s.get("subnavigation_text_hover_color"));
    c.prop(
        "background-color",
        s.get("subnavigation_background_hover_color"),
    );
    c.sel(".main-navigation .main-nav ul ul li[class*=\"current-menu-\"] > a");
    c.prop("color", s.get("subnavigation_text_current_color"));
    c.prop(
        "background-color",
        s.get("subnavigation_background_current_color"),
    );
    c.sel(".separate-containers .inside-article, .separate-containers .comments-area, .separate-containers .page-header, .one-container .container, .separate-containers .paging-navigation, .inside-page-header");
    c.prop("color", s.get("content_text_color"));
    c.prop("background-color", s.get("content_background_color"));
    c.sel(".inside-article a,.paging-navigation a,.comments-area a,.page-header a");
    c.prop("color", s.get("content_link_color"));
    c.sel(".inside-article a:hover,.paging-navigation a:hover,.comments-area a:hover,.page-header a:hover");
    c.prop("color", s.get("content_link_hover_color"));
    c.sel(".entry-header h1,.page-header h1");
    c.prop("color", s.get("content_title_color"));
    c.sel(".entry-title a");
    c.prop("color", s.get("blog_post_title_color"));
    c.sel(".entry-title a:hover");
    c.prop("color", s.get("blog_post_title_hover_color"));
    c.sel(".entry-meta");
    c.prop("color", s.get("entry_meta_text_color"));
    c.sel(".entry-meta a");
    c.prop("color", s.get("entry_meta_link_color"));
    c.sel(".entry-meta a:hover");
    c.prop("color", s.get("entry_meta_link_color_hover"));
    c.sel("h1");
    c.prop("color", s.get("h1_color"));
    c.sel("h2");
    c.prop("color", s.get("h2_color"));
    c.sel("h3");
    c.prop("color", s.get("h3_color"));
    c.sel("h4");
    c.prop("color", s.get("h4_color"));
    c.sel("h5");
    c.prop("color", s.get("h5_color"));
    c.sel("h6");
    c.prop("color", s.get("h6_color"));
    c.sel(".sidebar .widget");
    c.prop("color", s.get("sidebar_widget_text_color"));
    c.prop("background-color", s.get("sidebar_widget_background_color"));
    c.sel(".sidebar .widget a");
    c.prop("color", s.get("sidebar_widget_link_color"));
    c.sel(".sidebar .widget a:hover");
    c.prop("color", s.get("sidebar_widget_link_hover_color"));
    c.sel(".sidebar .widget .widget-title");
    c.prop("color", s.get("sidebar_widget_title_color"));
    c.sel(".footer-widgets");
    c.prop("color", s.get("footer_widget_text_color"));
    c.prop("background-color", s.get("footer_widget_background_color"));
    c.sel(".footer-widgets a");
    c.prop("color", s.get("footer_widget_link_color"));
    c.sel(".footer-widgets a:hover");
    c.prop("color", s.get("footer_widget_link_hover_color"));
    c.sel(".footer-widgets .widget-title");
    c.prop("color", s.get("footer_widget_title_color"));
    c.sel(".site-info");
    c.prop("color", s.get("footer_text_color"));
    c.prop("background-color", s.get("footer_background_color"));
    c.sel(".site-info a");
    c.prop("color", s.get("footer_link_color"));
    c.sel(".site-info a:hover");
    c.prop("color", s.get("footer_link_hover_color"));
    c.sel(".footer-bar .widget_nav_menu .current-menu-item a");
    c.prop("color", s.get("footer_link_hover_color"));
    c.sel("input[type=\"text\"],input[type=\"email\"],input[type=\"url\"],input[type=\"password\"],input[type=\"search\"],input[type=\"tel\"],input[type=\"number\"],textarea,select");
    c.prop("color", s.get("form_text_color"));
    c.prop("background-color", s.get("form_background_color"));
    c.prop("border-color", s.get("form_border_color"));
    c.sel("input[type=\"text\"]:focus,input[type=\"email\"]:focus,input[type=\"url\"]:focus,input[type=\"password\"]:focus,input[type=\"search\"]:focus,input[type=\"tel\"]:focus,input[type=\"number\"]:focus,textarea:focus,select:focus");
    c.prop("color", s.get("form_text_color_focus"));
    c.prop("background-color", s.get("form_background_color_focus"));
    c.prop("border-color", s.get("form_border_color_focus"));
    c.sel("button,html input[type=\"button\"],input[type=\"reset\"],input[type=\"submit\"],a.button,a.wp-block-button__link:not(.has-background)");
    c.prop("color", s.get("form_button_text_color"));
    c.prop("background-color", s.get("form_button_background_color"));
    c.sel("button:hover,html input[type=\"button\"]:hover,input[type=\"reset\"]:hover,input[type=\"submit\"]:hover,a.button:hover,button:focus,html input[type=\"button\"]:focus,input[type=\"reset\"]:focus,input[type=\"submit\"]:focus,a.button:focus,a.wp-block-button__link:not(.has-background):active,a.wp-block-button__link:not(.has-background):focus,a.wp-block-button__link:not(.has-background):hover");
    c.prop("color", s.get("form_button_text_color_hover"));
    c.prop(
        "background-color",
        s.get("form_button_background_color_hover"),
    );
    c.sel("a.generate-back-to-top");
    c.prop("background-color", s.get("back_to_top_background_color"));
    c.prop("color", s.get("back_to_top_text_color"));
    c.sel("a.generate-back-to-top:hover,a.generate-back-to-top:focus");
    c.prop(
        "background-color",
        s.get("back_to_top_background_color_hover"),
    );
    c.prop("color", s.get("back_to_top_text_color_hover"));
    c.sel(":root");
    c.prop("--gp-search-modal-bg-color", s.get("search_modal_bg_color"));
    c.prop(
        "--gp-search-modal-text-color",
        s.get("search_modal_text_color"),
    );
    c.prop(
        "--gp-search-modal-overlay-bg-color",
        s.get("search_modal_overlay_bg_color"),
    );
    c.media(&q("mobile-menu"));
    c.sel(".main-navigation .menu-bar-item:hover > a, .main-navigation .menu-bar-item.sfHover > a");
    c.prop("background", t("none"));
    c.prop("color", s.get("navigation_text_color"));
    c.stop_media();
    css.output()
}

/// `generate_font_css()`.
fn font_css(o: &Settings, f: &dyn Filters) -> String {
    let mut css = Css::default();
    let c = &mut css;
    let flex = o.flexbox();
    let q = |name: &str| media_query(f, name);
    let s = o.fonts();
    let d = o.font_defaults();
    let body_family = font_family(o, f, "font_body");
    let top_bar_family = font_family(o, f, "font_top_bar");
    let site_title_family = font_family(o, f, "font_site_title");
    let site_tagline_family = font_family(o, f, "font_site_tagline");
    let navigation_family = font_family(o, f, "font_navigation");
    let widget_family = font_family(o, f, "font_widget_title");
    let h1_family = font_family(o, f, "font_heading_1");
    let h2_family = font_family(o, f, "font_heading_2");
    let h3_family = font_family(o, f, "font_heading_3");
    let h4_family = font_family(o, f, "font_heading_4");
    let h5_family = font_family(o, f, "font_heading_5");
    let h6_family = font_family(o, f, "font_heading_6");
    let footer_family = font_family(o, f, "font_footer");
    let buttons_family = font_family(o, f, "font_buttons");
    c.sel("body, button, input, select, textarea");
    c.prop("font-family", t(&body_family));
    c.add(
        "font-weight",
        s.get("body_font_weight"),
        d.get("body_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("body_font_transform"),
        d.get("body_font_transform"),
        None,
    );
    c.add(
        "font-size",
        s.get("body_font_size"),
        d.get("body_font_size"),
        Some("px"),
    );
    c.sel("body");
    c.add(
        "line-height",
        s.floatval("body_line_height"),
        d.get("body_line_height"),
        None,
    );
    c.sel("p");
    c.add(
        "margin-bottom",
        s.floatval("paragraph_margin"),
        d.get("paragraph_margin"),
        Some("em"),
    );
    if f.on("generate_do_wp_block_margin_bottom", true) {
        c.sel(".entry-content > [class*=\"wp-block-\"]:not(:last-child):not(.wp-block-heading)");
        c.add(
            "margin-bottom",
            s.floatval("paragraph_margin"),
            F,
            Some("em"),
        );
    }
    c.sel(".top-bar");
    c.prop(
        "font-family",
        if d.get("font_top_bar") != s.get("font_top_bar") {
            t(&top_bar_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("top_bar_font_weight"),
        d.get("top_bar_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("top_bar_font_transform"),
        d.get("top_bar_font_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("top_bar_font_size"),
        d.absint("top_bar_font_size"),
        Some("px"),
    );
    c.sel(".main-title");
    c.prop(
        "font-family",
        if d.get("font_site_title") != s.get("font_site_title") {
            t(&site_title_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("site_title_font_weight"),
        d.get("site_title_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("site_title_font_transform"),
        d.get("site_title_font_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("site_title_font_size"),
        d.get("site_title_font_size"),
        Some("px"),
    );
    c.sel(".site-description");
    c.prop(
        "font-family",
        if d.get("font_site_tagline") != s.get("font_site_tagline") {
            t(&site_tagline_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("site_tagline_font_weight"),
        d.get("site_tagline_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("site_tagline_font_transform"),
        d.get("site_tagline_font_transform"),
        None,
    );
    if !s.get("site_tagline_font_size").empty() {
        c.add(
            "font-size",
            s.absint("site_tagline_font_size"),
            d.get("site_tagline_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    c.sel(".main-navigation a, .menu-toggle");
    c.prop(
        "font-family",
        if d.get("font_navigation") != s.get("font_navigation") {
            t(&navigation_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("navigation_font_weight"),
        d.get("navigation_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("navigation_font_transform"),
        d.get("navigation_font_transform"),
        None,
    );
    if !s.get("navigation_font_size").empty() {
        c.add(
            "font-size",
            s.absint("navigation_font_size"),
            d.get("navigation_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    if flex {
        c.sel(".main-navigation .menu-bar-items");
        if !s.get("navigation_font_size").empty() {
            c.add(
                "font-size",
                s.absint("navigation_font_size"),
                d.get("navigation_font_size"),
                Some("px"),
            );
        } else {
            c.prop("font-size", t("inherit"));
        }
    }
    c.sel(".main-navigation .main-nav ul ul li a");
    if !s.get("navigation_font_size").empty() {
        let size = s.get("navigation_font_size").floatval();
        let subnav = if size >= 17.0 { size - 3.0 } else { size - 1.0 };
        c.add("font-size", Php::Float(subnav).absint(), F, Some("px"));
    }
    c.sel(".widget-title");
    c.prop(
        "font-family",
        if d.get("font_widget_title") != s.get("font_widget_title") {
            t(&widget_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("widget_title_font_weight"),
        d.get("widget_title_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("widget_title_font_transform"),
        d.get("widget_title_font_transform"),
        None,
    );
    if !s.get("widget_title_font_size").empty() {
        c.add(
            "font-size",
            s.get("widget_title_font_size"),
            d.get("widget_title_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    c.add(
        "margin-bottom",
        s.absint("widget_title_separator"),
        d.absint("widget_title_separator"),
        Some("px"),
    );
    c.sel(".sidebar .widget, .footer-widgets .widget");
    if !s.get("widget_content_font_size").empty() {
        c.add(
            "font-size",
            s.absint("widget_content_font_size"),
            F,
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    c.sel("button:not(.menu-toggle),html input[type=\"button\"],input[type=\"reset\"],input[type=\"submit\"],.button,.wp-block-button .wp-block-button__link");
    c.prop(
        "font-family",
        if d.get("font_buttons") != s.get("font_buttons") {
            t(&buttons_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("buttons_font_weight"),
        d.get("buttons_font_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("buttons_font_transform"),
        d.get("buttons_font_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("buttons_font_size"),
        d.get("buttons_font_size"),
        Some("px"),
    );
    c.sel("h1");
    c.prop(
        "font-family",
        if d.get("font_heading_1") != s.get("font_heading_1") {
            t(&h1_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_1_weight"),
        d.get("heading_1_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_1_transform"),
        d.get("heading_1_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("heading_1_font_size"),
        d.get("heading_1_font_size"),
        Some("px"),
    );
    c.add(
        "line-height",
        s.floatval("heading_1_line_height"),
        d.get("heading_1_line_height"),
        Some("em"),
    );
    c.add(
        "margin-bottom",
        s.floatval("heading_1_margin_bottom"),
        d.get("heading_1_margin_bottom"),
        Some("px"),
    );
    c.sel("h2");
    c.prop(
        "font-family",
        if d.get("font_heading_2") != s.get("font_heading_2") {
            t(&h2_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_2_weight"),
        d.get("heading_2_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_2_transform"),
        d.get("heading_2_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("heading_2_font_size"),
        d.get("heading_2_font_size"),
        Some("px"),
    );
    c.add(
        "line-height",
        s.floatval("heading_2_line_height"),
        d.get("heading_2_line_height"),
        Some("em"),
    );
    c.add(
        "margin-bottom",
        s.floatval("heading_2_margin_bottom"),
        d.get("heading_2_margin_bottom"),
        Some("px"),
    );
    c.sel("h3");
    c.prop(
        "font-family",
        if d.get("font_heading_3") != s.get("font_heading_3") {
            t(&h3_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_3_weight"),
        d.get("heading_3_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_3_transform"),
        d.get("heading_3_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("heading_3_font_size"),
        d.get("heading_3_font_size"),
        Some("px"),
    );
    c.add(
        "line-height",
        s.floatval("heading_3_line_height"),
        d.get("heading_3_line_height"),
        Some("em"),
    );
    c.add(
        "margin-bottom",
        s.floatval("heading_3_margin_bottom"),
        d.get("heading_3_margin_bottom"),
        Some("px"),
    );
    c.sel("h4");
    c.prop(
        "font-family",
        if d.get("font_heading_4") != s.get("font_heading_4") {
            t(&h4_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_4_weight"),
        d.get("heading_4_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_4_transform"),
        d.get("heading_4_transform"),
        None,
    );
    if !s.get("heading_4_font_size").empty() {
        c.add(
            "font-size",
            s.absint("heading_4_font_size"),
            d.get("heading_4_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    if !s.get("heading_4_line_height").same(&t("")) {
        c.add(
            "line-height",
            s.floatval("heading_4_line_height"),
            d.get("heading_4_line_height"),
            Some("em"),
        );
    }
    c.sel("h5");
    c.prop(
        "font-family",
        if d.get("font_heading_5") != s.get("font_heading_5") {
            t(&h5_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_5_weight"),
        d.get("heading_5_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_5_transform"),
        d.get("heading_5_transform"),
        None,
    );
    if !s.get("heading_5_font_size").empty() {
        c.add(
            "font-size",
            s.absint("heading_5_font_size"),
            d.get("heading_5_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    if !s.get("heading_5_line_height").same(&t("")) {
        c.add(
            "line-height",
            s.floatval("heading_5_line_height"),
            d.get("heading_5_line_height"),
            Some("em"),
        );
    }
    c.sel("h6");
    c.prop(
        "font-family",
        if d.get("font_heading_6") != s.get("font_heading_6") {
            t(&h6_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("heading_6_weight"),
        d.get("heading_6_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("heading_6_transform"),
        d.get("heading_6_transform"),
        None,
    );
    c.add(
        "font-size",
        s.absint("heading_6_font_size"),
        d.get("heading_6_font_size"),
        Some("px"),
    );
    if !s.get("heading_6_line_height").same(&t("")) {
        c.add(
            "line-height",
            s.floatval("heading_6_line_height"),
            d.get("heading_6_line_height"),
            Some("em"),
        );
    }
    c.sel(".site-info");
    c.prop(
        "font-family",
        if d.get("font_footer") != s.get("font_footer") {
            t(&footer_family)
        } else {
            Php::Null
        },
    );
    c.add(
        "font-weight",
        s.get("footer_weight"),
        d.get("footer_weight"),
        None,
    );
    c.add(
        "text-transform",
        s.get("footer_transform"),
        d.get("footer_transform"),
        None,
    );
    if !s.get("footer_font_size").empty() {
        c.add(
            "font-size",
            s.absint("footer_font_size"),
            d.get("footer_font_size"),
            Some("px"),
        );
    } else {
        c.prop("font-size", t("inherit"));
    }
    c.media(&q("mobile"));
    c.sel(".main-title");
    c.add(
        "font-size",
        s.absint("mobile_site_title_font_size"),
        F,
        Some("px"),
    );
    c.sel("h1");
    c.add(
        "font-size",
        s.absint("mobile_heading_1_font_size"),
        F,
        Some("px"),
    );
    c.sel("h2");
    c.add(
        "font-size",
        s.absint("mobile_heading_2_font_size"),
        F,
        Some("px"),
    );
    c.sel("h3");
    c.add(
        "font-size",
        s.absint("mobile_heading_3_font_size"),
        F,
        Some("px"),
    );
    c.sel("h4");
    c.add(
        "font-size",
        s.absint("mobile_heading_4_font_size"),
        F,
        Some("px"),
    );
    c.sel("h5");
    c.add(
        "font-size",
        s.absint("mobile_heading_5_font_size"),
        F,
        Some("px"),
    );
    c.stop_media();
    css.output()
}

/// `generate_spacing_css()`.
fn spacing(o: &Settings, f: &dyn Filters) -> String {
    let mut css = Css::default();
    let c = &mut css;
    let flex = o.flexbox();
    let q = |name: &str| media_query(f, name);
    let s = o.spacing();
    let d = o.spacing_defaults();
    c.sel(".inside-top-bar");
    c.add(
        "padding",
        padding([
            s.get("top_bar_top"),
            s.get("top_bar_right"),
            s.get("top_bar_bottom"),
            s.get("top_bar_left"),
        ]),
        padding([
            d.get("top_bar_top"),
            d.get("top_bar_right"),
            d.get("top_bar_bottom"),
            d.get("top_bar_left"),
        ]),
        None,
    );
    if flex && o.is("container_alignment", "boxes") {
        let top_bar_padding =
            s.absint("top_bar_right").intval() + s.absint("top_bar_left").intval();
        c.sel(".inside-top-bar.grid-container");
        c.add(
            "max-width",
            o.option("container_width").plus(&Php::Int(top_bar_padding)),
            F,
            Some("px"),
        );
    }
    c.sel(".inside-header");
    c.add(
        "padding",
        padding([
            s.get("header_top"),
            s.get("header_right"),
            s.get("header_bottom"),
            s.get("header_left"),
        ]),
        padding([
            d.get("header_top"),
            d.get("header_right"),
            d.get("header_bottom"),
            d.get("header_left"),
        ]),
        None,
    );
    if flex {
        if o.is("container_alignment", "boxes") {
            let header_padding =
                s.absint("header_right").intval() + s.absint("header_left").intval();
            c.sel(".inside-header.grid-container");
            c.add(
                "max-width",
                o.option("container_width").plus(&Php::Int(header_padding)),
                F,
                Some("px"),
            );
        }
        if o.is("container_alignment", "text") {
            let navigation_left_padding =
                s.absint("header_left").intval() - s.absint("menu_item").intval();
            let navigation_right_padding =
                s.absint("header_right").intval() - s.absint("menu_item").intval();
            c.sel(".nav-below-header .main-navigation .inside-navigation.grid-container, .nav-above-header .main-navigation .inside-navigation.grid-container");
            c.prop(
                "padding",
                padding([
                    Php::Int(0),
                    Php::Int(navigation_right_padding),
                    Php::Int(0),
                    Php::Int(navigation_left_padding),
                ]),
            );
        }
    }
    c.sel(".separate-containers .inside-article, .separate-containers .comments-area, .separate-containers .page-header, .separate-containers .paging-navigation, .one-container .site-content, .inside-page-header");
    c.add(
        "padding",
        padding([
            s.get("content_top"),
            s.get("content_right"),
            s.get("content_bottom"),
            s.get("content_left"),
        ]),
        padding([
            d.get("content_top"),
            d.get("content_right"),
            d.get("content_bottom"),
            d.get("content_left"),
        ]),
        None,
    );
    if f.on("generate_do_group_inner_container_style", true) {
        c.sel(".site-main .wp-block-group__inner-container");
        c.prop(
            "padding",
            padding([
                s.get("content_top"),
                s.get("content_right"),
                s.get("content_bottom"),
                s.get("content_left"),
            ]),
        );
    }
    if flex {
        c.sel(".separate-containers .paging-navigation");
        c.prop("padding-top", t("20px"));
        c.prop("padding-bottom", t("20px"));
    }
    let content_padding = s.absint("content_right").intval() + s.absint("content_left").intval();
    c.sel(".entry-content .alignwide, body:not(.no-sidebar) .entry-content .alignfull");
    c.prop(
        "margin-left",
        t(&format!("-{}px", s.absint("content_left").to_php_string())),
    );
    c.prop(
        "width",
        t(&format!(
            "calc(100% + {}px)",
            content_padding.saturating_abs()
        )),
    );
    c.prop(
        "max-width",
        t(&format!(
            "calc(100% + {}px)",
            content_padding.saturating_abs()
        )),
    );
    if !flex && o.is("container_alignment", "text") {
        c.sel(".container.grid-container");
        c.add(
            "max-width",
            o.option("container_width").plus(&Php::Int(content_padding)),
            F,
            Some("px"),
        );
    }
    c.sel(".one-container.right-sidebar .site-main,.one-container.both-right .site-main");
    c.add(
        "margin-right",
        s.absint("content_right"),
        d.absint("content_right"),
        Some("px"),
    );
    c.sel(".one-container.left-sidebar .site-main,.one-container.both-left .site-main");
    c.add(
        "margin-left",
        s.absint("content_left"),
        d.absint("content_left"),
        Some("px"),
    );
    c.sel(".one-container.both-sidebars .site-main");
    c.add(
        "margin",
        padding([
            t("0"),
            s.get("content_right"),
            t("0"),
            s.get("content_left"),
        ]),
        padding([
            t("0"),
            d.get("content_right"),
            t("0"),
            d.get("content_left"),
        ]),
        None,
    );
    if flex {
        c.sel(".sidebar .widget, .page-header, .widget-area .main-navigation, .site-main > *");
    } else {
        c.sel(".separate-containers .widget, .separate-containers .site-main > *, .separate-containers .page-header, .widget-area .main-navigation");
    }
    c.add(
        "margin-bottom",
        s.absint("separator"),
        d.absint("separator"),
        Some("px"),
    );
    c.sel(".separate-containers .site-main");
    c.add(
        "margin",
        s.absint("separator"),
        d.get("separator"),
        Some("px"),
    );
    if flex {
        c.sel(".both-right .inside-left-sidebar,.both-left .inside-left-sidebar");
        c.add(
            "margin-right",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
        c.sel(".both-right .inside-right-sidebar,.both-left .inside-right-sidebar");
        c.add(
            "margin-left",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
        c.sel(".one-container.archive .post:not(:last-child):not(.is-loop-template-item), .one-container.blog .post:not(:last-child):not(.is-loop-template-item)");
        c.add(
            "padding-bottom",
            s.absint("content_bottom"),
            d.absint("content_bottom"),
            Some("px"),
        );
    } else {
        c.sel(".both-right.separate-containers .inside-left-sidebar");
        c.add(
            "margin-right",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
        c.sel(".both-right.separate-containers .inside-right-sidebar");
        c.add(
            "margin-left",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
        c.sel(".both-left.separate-containers .inside-left-sidebar");
        c.add(
            "margin-right",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
        c.sel(".both-left.separate-containers .inside-right-sidebar");
        c.add(
            "margin-left",
            half(&s.get("separator")),
            half(&d.get("separator")),
            Some("px"),
        );
    }
    if flex {
        c.sel(".separate-containers .featured-image");
    } else {
        c.sel(".separate-containers .page-header-image, .separate-containers .page-header-contained, .separate-containers .page-header-image-single, .separate-containers .page-header-content-single");
    }
    c.add(
        "margin-top",
        s.absint("separator"),
        d.absint("separator"),
        Some("px"),
    );
    c.sel(".separate-containers .inside-right-sidebar, .separate-containers .inside-left-sidebar");
    c.add(
        "margin-top",
        s.absint("separator"),
        d.absint("separator"),
        Some("px"),
    );
    c.add(
        "margin-bottom",
        s.absint("separator"),
        d.absint("separator"),
        Some("px"),
    );
    if flex {
        c.sel(
            ".main-navigation .main-nav ul li a,.menu-toggle,.main-navigation .menu-bar-item > a",
        );
    } else {
        c.sel(
            ".main-navigation .main-nav ul li a,.menu-toggle,.main-navigation .mobile-bar-items a",
        );
    }
    c.add(
        "padding-left",
        s.absint("menu_item"),
        d.absint("menu_item"),
        Some("px"),
    );
    c.add(
        "padding-right",
        s.absint("menu_item"),
        d.absint("menu_item"),
        Some("px"),
    );
    c.add(
        "line-height",
        s.absint("menu_item_height"),
        d.absint("menu_item_height"),
        Some("px"),
    );
    c.sel(".main-navigation .main-nav ul ul li a");
    c.add(
        "padding",
        padding([
            s.get("sub_menu_item_height"),
            s.get("menu_item"),
            s.get("sub_menu_item_height"),
            s.get("menu_item"),
        ]),
        padding([
            d.get("sub_menu_item_height"),
            d.get("menu_item"),
            d.get("sub_menu_item_height"),
            d.get("menu_item"),
        ]),
        None,
    );
    c.sel(".main-navigation ul ul");
    c.add(
        "width",
        s.absint("sub_menu_width"),
        d.absint("sub_menu_width"),
        Some("px"),
    );
    c.sel(".navigation-search input[type=\"search\"]");
    c.add(
        "height",
        s.absint("menu_item_height"),
        d.absint("menu_item_height"),
        Some("px"),
    );
    c.sel(".rtl .menu-item-has-children .dropdown-menu-toggle");
    c.add("padding-left", s.absint("menu_item"), F, Some("px"));
    c.sel(".menu-item-has-children .dropdown-menu-toggle");
    c.add(
        "padding-right",
        s.absint("menu_item"),
        d.absint("menu_item"),
        Some("px"),
    );
    c.sel(".menu-item-has-children ul .dropdown-menu-toggle");
    c.add(
        "padding-top",
        s.absint("sub_menu_item_height"),
        d.absint("sub_menu_item_height"),
        Some("px"),
    );
    c.add(
        "padding-bottom",
        s.absint("sub_menu_item_height"),
        d.absint("sub_menu_item_height"),
        Some("px"),
    );
    c.add(
        "margin-top",
        minus(&s.get("sub_menu_item_height")),
        minus(&d.get("sub_menu_item_height")),
        Some("px"),
    );
    c.sel(".rtl .main-navigation .main-nav ul li.menu-item-has-children > a");
    c.add("padding-right", s.absint("menu_item"), F, Some("px"));
    c.sel(".widget-area .widget");
    c.add(
        "padding",
        padding([
            s.get("widget_top"),
            s.get("widget_right"),
            s.get("widget_bottom"),
            s.get("widget_left"),
        ]),
        padding([
            d.get("widget_top"),
            d.get("widget_right"),
            d.get("widget_bottom"),
            d.get("widget_left"),
        ]),
        None,
    );
    if flex {
        c.sel(".footer-widgets-container");
        c.add(
            "padding",
            padding([
                s.get("footer_widget_container_top"),
                s.get("footer_widget_container_right"),
                s.get("footer_widget_container_bottom"),
                s.get("footer_widget_container_left"),
            ]),
            padding([
                d.get("footer_widget_container_top"),
                d.get("footer_widget_container_right"),
                d.get("footer_widget_container_bottom"),
                d.get("footer_widget_container_left"),
            ]),
            None,
        );
        if o.is("container_alignment", "boxes") {
            let footer_widgets_padding = s.absint("footer_widget_container_right").intval()
                + s.absint("footer_widget_container_left").intval();
            c.sel(".footer-widgets-container.grid-container");
            c.add(
                "max-width",
                o.option("container_width")
                    .plus(&Php::Int(footer_widgets_padding)),
                F,
                Some("px"),
            );
        }
    } else {
        c.sel(".footer-widgets");
        c.add(
            "padding",
            padding([
                s.get("footer_widget_container_top"),
                s.get("footer_widget_container_right"),
                s.get("footer_widget_container_bottom"),
                s.get("footer_widget_container_left"),
            ]),
            padding([
                d.get("footer_widget_container_top"),
                d.get("footer_widget_container_right"),
                d.get("footer_widget_container_bottom"),
                d.get("footer_widget_container_left"),
            ]),
            None,
        );
    }
    c.sel(".site-footer .footer-widgets-container .inner-padding");
    c.add(
        "padding",
        padding([t("0"), t("0"), t("0"), s.get("footer_widget_separator")]),
        padding([t("0"), t("0"), t("0"), d.get("footer_widget_separator")]),
        None,
    );
    c.sel(".site-footer .footer-widgets-container .inside-footer-widgets");
    c.add(
        "margin-left",
        minus(&s.get("footer_widget_separator")),
        minus(&d.get("footer_widget_separator")),
        Some("px"),
    );
    if flex {
        c.sel(".inside-site-info");
        c.add(
            "padding",
            padding([
                s.get("footer_top"),
                s.get("footer_right"),
                s.get("footer_bottom"),
                s.get("footer_left"),
            ]),
            padding([
                d.get("footer_top"),
                d.get("footer_right"),
                d.get("footer_bottom"),
                d.get("footer_left"),
            ]),
            None,
        );
        if o.is("container_alignment", "boxes") {
            let site_info_padding =
                s.absint("footer_right").intval() + s.absint("footer_left").intval();
            c.sel(".inside-site-info.grid-container");
            c.add(
                "max-width",
                o.option("container_width")
                    .plus(&Php::Int(site_info_padding)),
                F,
                Some("px"),
            );
        }
    } else {
        c.sel(".site-info");
        c.add(
            "padding",
            padding([
                s.get("footer_top"),
                s.get("footer_right"),
                s.get("footer_bottom"),
                s.get("footer_left"),
            ]),
            padding([
                d.get("footer_top"),
                d.get("footer_right"),
                d.get("footer_bottom"),
                d.get("footer_left"),
            ]),
            None,
        );
    }
    c.media(&q("mobile"));
    c.sel(".separate-containers .inside-article, .separate-containers .comments-area, .separate-containers .page-header, .separate-containers .paging-navigation, .one-container .site-content, .inside-page-header");
    c.prop(
        "padding",
        padding([
            s.get("mobile_content_top"),
            s.get("mobile_content_right"),
            s.get("mobile_content_bottom"),
            s.get("mobile_content_left"),
        ]),
    );
    if f.on("generate_do_group_inner_container_style", true) {
        c.sel(".site-main .wp-block-group__inner-container");
        c.prop(
            "padding",
            padding([
                s.get("mobile_content_top"),
                s.get("mobile_content_right"),
                s.get("mobile_content_bottom"),
                s.get("mobile_content_left"),
            ]),
        );
    }
    c.sel(".inside-top-bar");
    if !s.get("mobile_top_bar_top").same(&t("")) {
        c.add("padding-top", s.absint("mobile_top_bar_top"), F, Some("px"));
    }
    if !s.get("mobile_top_bar_right").same(&t("")) {
        c.add(
            "padding-right",
            s.absint("mobile_top_bar_right"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_top_bar_bottom").same(&t("")) {
        c.add(
            "padding-bottom",
            s.absint("mobile_top_bar_bottom"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_top_bar_left").same(&t("")) {
        c.add(
            "padding-left",
            s.absint("mobile_top_bar_left"),
            F,
            Some("px"),
        );
    }
    c.sel(".inside-header");
    if !s.get("mobile_header_top").same(&t("")) {
        c.add("padding-top", s.absint("mobile_header_top"), F, Some("px"));
    }
    if !s.get("mobile_header_right").same(&t("")) {
        c.add(
            "padding-right",
            s.absint("mobile_header_right"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_header_bottom").same(&t("")) {
        c.add(
            "padding-bottom",
            s.absint("mobile_header_bottom"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_header_left").same(&t("")) {
        c.add(
            "padding-left",
            s.absint("mobile_header_left"),
            F,
            Some("px"),
        );
    }
    c.sel(".widget-area .widget");
    if !s.get("mobile_widget_top").same(&t("")) {
        c.add("padding-top", s.absint("mobile_widget_top"), F, Some("px"));
    }
    if !s.get("mobile_widget_right").same(&t("")) {
        c.add(
            "padding-right",
            s.absint("mobile_widget_right"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_widget_bottom").same(&t("")) {
        c.add(
            "padding-bottom",
            s.absint("mobile_widget_bottom"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_widget_left").same(&t("")) {
        c.add(
            "padding-left",
            s.absint("mobile_widget_left"),
            F,
            Some("px"),
        );
    }
    if flex {
        c.sel(".footer-widgets-container");
    } else {
        c.sel(".footer-widgets");
    }
    if !s.get("mobile_footer_widget_container_top").same(&t("")) {
        c.add(
            "padding-top",
            s.absint("mobile_footer_widget_container_top"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_footer_widget_container_right").same(&t("")) {
        c.add(
            "padding-right",
            s.absint("mobile_footer_widget_container_right"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_footer_widget_container_bottom").same(&t("")) {
        c.add(
            "padding-bottom",
            s.absint("mobile_footer_widget_container_bottom"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_footer_widget_container_left").same(&t("")) {
        c.add(
            "padding-left",
            s.absint("mobile_footer_widget_container_left"),
            F,
            Some("px"),
        );
    }
    if flex {
        c.sel(".inside-site-info");
    } else {
        c.sel(".site-info");
    }
    if !s.get("mobile_footer_top").same(&t("")) {
        c.add("padding-top", s.absint("mobile_footer_top"), F, Some("px"));
    }
    if !s.get("mobile_footer_right").same(&t("")) {
        c.add(
            "padding-right",
            s.absint("mobile_footer_right"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_footer_bottom").same(&t("")) {
        c.add(
            "padding-bottom",
            s.absint("mobile_footer_bottom"),
            F,
            Some("px"),
        );
    }
    if !s.get("mobile_footer_left").same(&t("")) {
        c.add(
            "padding-left",
            s.absint("mobile_footer_left"),
            F,
            Some("px"),
        );
    }
    let mobile_content_padding =
        s.absint("mobile_content_right").intval() + s.absint("mobile_content_left").intval();
    c.sel(".entry-content .alignwide, body:not(.no-sidebar) .entry-content .alignfull");
    c.prop(
        "margin-left",
        t(&format!(
            "-{}px",
            s.absint("mobile_content_left").to_php_string()
        )),
    );
    c.prop(
        "width",
        t(&format!(
            "calc(100% + {}px)",
            mobile_content_padding.saturating_abs()
        )),
    );
    c.prop(
        "max-width",
        t(&format!(
            "calc(100% + {}px)",
            mobile_content_padding.saturating_abs()
        )),
    );
    if !s.get("mobile_separator").same(&t("")) {
        if flex {
            c.sel(".sidebar .widget, .page-header, .widget-area .main-navigation, .site-main > *");
        } else {
            c.sel(".separate-containers .widget, .separate-containers .site-main > *, .separate-containers .page-header");
        }
        c.add("margin-bottom", s.absint("mobile_separator"), F, Some("px"));
        c.sel(".separate-containers .site-main");
        c.add("margin", s.absint("mobile_separator"), F, Some("px"));
        if flex {
            c.sel(".separate-containers .featured-image");
        } else {
            c.sel(".separate-containers .page-header-image, .separate-containers .page-header-image-single");
        }
        c.add("margin-top", s.absint("mobile_separator"), F, Some("px"));
        c.sel(
            ".separate-containers .inside-right-sidebar, .separate-containers .inside-left-sidebar",
        );
        c.add("margin-top", s.absint("mobile_separator"), F, Some("px"));
        c.add("margin-bottom", s.absint("mobile_separator"), F, Some("px"));
        if flex {
            c.sel(".one-container .site-main .paging-navigation");
            c.add("margin-bottom", s.absint("mobile_separator"), F, Some("px"));
        }
    } else {
        if flex {
            c.sel(".one-container .site-main .paging-navigation");
            c.add("margin-bottom", s.absint("separator"), F, Some("px"));
        }
    }
    c.stop_media();
    let mut output = String::new();
    if !flex {
        let colors = o.colors();
        let sidebar = colors
            .get("sidebar_widget_background_color")
            .to_php_string()
            .to_ascii_uppercase();
        let content = colors
            .get("content_background_color")
            .to_php_string()
            .to_ascii_uppercase();
        let colors_match = loose_eq_strs(&sidebar, &content) || sidebar.is_empty();
        let forty = |key: &str| loose_eq_str(&s.get(key), "40");
        if forty("widget_top")
            && forty("widget_right")
            && forty("widget_bottom")
            && forty("widget_left")
            && colors_match
        {
            output.push_str(".one-container .sidebar .widget{padding:0px;}");
        }
    }
    css.output() + &output
}

/// `generate_no_cache_dynamic_css()`.
pub fn no_cache(o: &Settings, x: &Page, f: &dyn Filters) -> String {
    let mut css = Css::default();
    let c = &mut css;
    let flex = o.flexbox();
    let q = |name: &str| media_query(f, name);
    if flex {
        let right = f
            .value("generate_right_sidebar_width", t("30"))
            .absint()
            .intval();
        let left = f
            .value("generate_left_sidebar_width", t("30"))
            .absint()
            .intval();
        c.sel(".is-right-sidebar");
        c.prop("width", t(&format!("{right}%")));
        c.sel(".is-left-sidebar");
        c.prop("width", t(&format!("{left}%")));
        let content_width: i64 = 100
            - match x.layout.as_str() {
                "right-sidebar" => right,
                "left-sidebar" => left,
                "both-sidebars" | "both-right" | "both-left" => right + left,
                _ => 0,
            };
        c.sel(".site-content .content-area");
        c.prop("width", t(&format!("{}%", content_width.saturating_abs())));
    }
    c.media(&q("mobile-menu"));
    if flex {
        c.sel(".main-navigation .menu-toggle,.sidebar-nav-mobile:not(#sticky-placeholder)");
        c.prop("display", t("block"));
        c.sel(".main-navigation ul,.gen-sidebar-nav,.main-navigation:not(.slideout-navigation):not(.toggled) .main-nav > ul,.has-inline-mobile-toggle #site-navigation .inside-navigation > *:not(.navigation-search):not(.main-nav)");
        c.prop("display", t("none"));
        c.sel(".nav-align-right .inside-navigation,.nav-align-center .inside-navigation");
        c.prop("justify-content", t("space-between"));
        if o.rtl {
            c.sel(".rtl .nav-align-right .inside-navigation,.rtl .nav-align-center .inside-navigation, .rtl .nav-align-left .inside-navigation");
            c.prop("justify-content", t("space-between"));
        }
        if x.inline_toggle {
            c.sel(".has-inline-mobile-toggle .mobile-menu-control-wrapper");
            c.prop("display", t("flex"));
            c.prop("flex-wrap", t("wrap"));
            c.sel(".has-inline-mobile-toggle .inside-header");
            c.prop("flex-direction", t("row"));
            c.prop("text-align", t("left"));
            c.prop("flex-wrap", t("wrap"));
            c.sel(".has-inline-mobile-toggle .header-widget,.has-inline-mobile-toggle #site-navigation");
            c.prop("flex-basis", t("100%"));
            c.sel(".nav-float-left .has-inline-mobile-toggle #site-navigation");
            c.prop("order", t("10"));
        }
    } else {
        c.sel(".main-navigation .menu-toggle,.main-navigation .mobile-bar-items,.sidebar-nav-mobile:not(#sticky-placeholder)");
        c.prop("display", t("block"));
        c.sel(".main-navigation ul,.gen-sidebar-nav");
        c.prop("display", t("none"));
        c.sel("[class*=\"nav-float-\"] .site-header .inside-header > *");
        c.prop("float", t("none"));
        c.prop("clear", t("both"));
    }
    c.stop_media();
    css.output()
}

/// `generate_do_modal_css()`.
fn modal(c: &mut Css) {
    c.sel(".gp-modal:not(.gp-modal--open):not(.gp-modal--transition)");
    c.prop("display", t("none"));
    c.sel(".gp-modal--transition:not(.gp-modal--open)");
    c.prop("pointer-events", t("none"));
    c.sel(".gp-modal-overlay:not(.gp-modal-overlay--open):not(.gp-modal--transition)");
    c.prop("display", t("none"));
    c.sel(".gp-modal__overlay");
    c.prop("display", t("none"));
    c.prop("position", t("fixed"));
    c.prop("top", t("0"));
    c.prop("left", t("0"));
    c.prop("right", t("0"));
    c.prop("bottom", t("0"));
    c.prop("background", t("rgba(0,0,0,0.2)"));
    c.prop("display", t("flex"));
    c.prop("justify-content", t("center"));
    c.prop("align-items", t("center"));
    c.prop("z-index", t("10000"));
    c.prop("backdrop-filter", t("blur(3px)"));
    c.prop("transition", t("opacity 500ms ease"));
    c.prop("opacity", Php::Int(0));
    c.sel(".gp-modal--open:not(.gp-modal--transition) .gp-modal__overlay");
    c.prop("opacity", Php::Int(1));
    c.sel(".gp-modal__container");
    c.prop("max-width", t("100%"));
    c.prop("max-height", t("100vh"));
    c.prop("transform", t("scale(0.9)"));
    c.prop("transition", t("transform 500ms ease"));
    c.prop("padding", t("0 10px"));
    c.sel(".gp-modal--open:not(.gp-modal--transition) .gp-modal__container");
    c.prop("transform", t("scale(1)"));
}

/// `apply_filters( 'generate_enable_modal_script', false )`, which
/// `generate_enable_search_modal()` answers with `nav_search_modal`.
pub fn modal_on(o: &Settings, f: &dyn Filters) -> bool {
    f.value("generate_enable_modal_script", o.option("nav_search_modal"))
        .truthy()
}

/// `generate_do_search_modal_css()`.
fn search_modal(c: &mut Css) {
    c.sel(".search-modal-fields");
    c.prop("display", t("flex"));
    c.sel(".gp-search-modal .gp-modal__overlay");
    c.prop("align-items", t("flex-start"));
    c.prop("padding-top", t("25vh"));
    c.prop("background", t("var(--gp-search-modal-overlay-bg-color)"));
    c.sel(".search-modal-form");
    c.prop("width", t("500px"));
    c.prop("max-width", t("100%"));
    c.prop("background-color", t("var(--gp-search-modal-bg-color)"));
    c.prop("color", t("var(--gp-search-modal-text-color)"));
    c.sel(".search-modal-form .search-field, .search-modal-form .search-field:focus");
    c.prop("width", t("100%"));
    c.prop("height", t("60px"));
    c.prop("background-color", t("transparent"));
    c.prop("border", Php::Int(0));
    c.prop("appearance", t("none"));
    c.prop("color", t("currentColor"));
    c.sel(".search-modal-fields button, .search-modal-fields button:active, .search-modal-fields button:focus, .search-modal-fields button:hover");
    c.prop("background-color", t("transparent"));
    c.prop("border", Php::Int(0));
    c.prop("color", t("currentColor"));
    c.prop("width", t("60px"));
}
