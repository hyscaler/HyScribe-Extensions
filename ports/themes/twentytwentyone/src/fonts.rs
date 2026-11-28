// SPDX-License-Identifier: AGPL-3.0-or-later

//! `twenty_twenty_one_get_non_latin_css( 'front-end' )`: the fallback fonts
//! of a locale whose script the theme's fonts lack, for the front end's
//! elements, as `twenty_twenty_one_generate_css()` writes them.

use alloc::format;
use alloc::string::String;

/// Each locale's font families, as `implode( ',', $families )` joins them.
const FAMILIES: [(&str, &str); 31] = [
    ("ar", "Tahoma,Arial,sans-serif"),
    ("ary", "Tahoma,Arial,sans-serif"),
    ("azb", "Tahoma,Arial,sans-serif"),
    ("ckb", "Tahoma,Arial,sans-serif"),
    ("fa-IR", "Tahoma,Arial,sans-serif"),
    ("haz", "Tahoma,Arial,sans-serif"),
    ("ps", "Tahoma,Arial,sans-serif"),
    (
        "zh-CN",
        "'PingFang SC','Helvetica Neue','Microsoft YaHei New','STHeiti Light',sans-serif",
    ),
    (
        "zh-TW",
        "'PingFang TC','Helvetica Neue','Microsoft YaHei New','STHeiti Light',sans-serif",
    ),
    (
        "zh-HK",
        "'PingFang HK','Helvetica Neue','Microsoft YaHei New','STHeiti Light',sans-serif",
    ),
    (
        "bel",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "bg-BG",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "kk",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "mk-MK",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "mn",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "ru-RU",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "sah",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "sr-RS",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "tt-RU",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    (
        "uk",
        "'Helvetica Neue',Helvetica,'Segoe UI',Arial,sans-serif",
    ),
    ("bn-BD", "Arial,sans-serif"),
    ("hi-IN", "Arial,sans-serif"),
    ("mr", "Arial,sans-serif"),
    ("ne-NP", "Arial,sans-serif"),
    ("el", "'Helvetica Neue', Helvetica, Arial, sans-serif"),
    ("gu", "Arial,sans-serif"),
    ("he-IL", "'Arial Hebrew',Arial,sans-serif"),
    ("ja", "sans-serif"),
    (
        "ko-KR",
        "'Apple SD Gothic Neo','Malgun Gothic','Nanum Gothic',Dotum,sans-serif",
    ),
    (
        "th",
        "'Sukhumvit Set','Helvetica Neue',Helvetica,Arial,sans-serif",
    ),
    ("vi", "'Libre Franklin',sans-serif"),
];

/// The front end's elements, joined as `implode( ',', $elements )`.
const FRONT_END: &str = "body,input,textarea,button,.button,.faux-button,.wp-block-button__link,.wp-block-file__button,.has-drop-cap:not(:focus)::first-letter,.entry-content .wp-block-archives,.entry-content .wp-block-categories,.entry-content .wp-block-cover-image,.entry-content .wp-block-latest-comments,.entry-content .wp-block-latest-posts,.entry-content .wp-block-pullquote,.entry-content .wp-block-quote.is-large,.entry-content .wp-block-quote.is-style-large,.entry-content .wp-block-archives *,.entry-content .wp-block-categories *,.entry-content .wp-block-latest-posts *,.entry-content .wp-block-latest-comments *,.entry-content p,.entry-content ol,.entry-content ul,.entry-content dl,.entry-content dt,.entry-content cite,.entry-content figcaption,.entry-content .wp-caption-text,.comment-content p,.comment-content ol,.comment-content ul,.comment-content dl,.comment-content dt,.comment-content cite,.comment-content figcaption,.comment-content .wp-caption-text,.widget_text p,.widget_text ol,.widget_text ul,.widget_text dl,.widget_text dt,.widget-content .rssSummary,.widget-content cite,.widget-content figcaption,.widget-content .wp-caption-text";

/// The CSS for the locale `locale`, empty for a locale with no fallback.
pub fn non_latin_css(locale: &str) -> String {
    FAMILIES
        .iter()
        .find(|(name, _)| *name == locale)
        .map_or_else(String::new, |(_, families)| {
            format!("{FRONT_END} {{ font-family: {families}; }}")
        })
}
