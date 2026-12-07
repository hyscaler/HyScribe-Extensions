// SPDX-License-Identifier: AGPL-3.0-or-later

//! `cptui_update_post_type()`, `cptui_update_taxonomy()`, `cptui_delete_post_type()`
//! and `cptui_delete_taxonomy()`: what a submitted form does to the stored options,
//! as pure functions of the form, the options and what the site already has.

use alloc::string::String;
use alloc::vec;
use alloc::vec::Vec;

use crate::json::{Json, NULL};
use crate::php::{
    addslashes, disp_bool, empty, htmlspecialchars, htmlspecialchars_decode, sanitize_text_field,
    special_chars, stripslashes, strtolower, to_str, trim, ucwords,
};

/// `cptui_reserved_post_types()`.
pub(crate) const RESERVED_POST_TYPES: [&str; 22] = [
    "action",
    "attachment",
    "author",
    "custom_css",
    "customize_changeset",
    "fields",
    "nav_menu_item",
    "oembed_cache",
    "order",
    "page",
    "post",
    "post_type",
    "revision",
    "sidebars",
    "theme",
    "themes",
    "user_request",
    "wp_block",
    "wp_global_styles",
    "wp_navigation",
    "wp_template",
    "wp_template_part",
];

/// `cptui_reserved_taxonomies()`.
pub(crate) const RESERVED_TAXONOMIES: [&str; 91] = [
    "action",
    "attachment",
    "attachment_id",
    "author",
    "author_name",
    "calendar",
    "cat",
    "category",
    "category__and",
    "category__in",
    "category__not_in",
    "category_name",
    "comments_per_page",
    "comments_popup",
    "cpage",
    "custom",
    "customize_messenger_channel",
    "customized",
    "date",
    "day",
    "debug",
    "embed",
    "error",
    "exact",
    "feed",
    "fields",
    "hour",
    "include",
    "link_category",
    "m",
    "minute",
    "monthnum",
    "more",
    "name",
    "nav_menu",
    "nonce",
    "nopaging",
    "offset",
    "order",
    "orderby",
    "output",
    "p",
    "page",
    "page_id",
    "paged",
    "pagename",
    "pb",
    "perm",
    "post",
    "post__in",
    "post__not_in",
    "post_format",
    "post_mime_type",
    "post_status",
    "post_tag",
    "post_type",
    "posts",
    "posts_per_archive_page",
    "posts_per_page",
    "preview",
    "robots",
    "s",
    "search",
    "search_terms",
    "second",
    "sentence",
    "showposts",
    "static",
    "status",
    "subpost",
    "subpost_id",
    "tag",
    "tag__and",
    "tag__in",
    "tag__not_in",
    "tag_id",
    "tag_slug__and",
    "tag_slug__in",
    "taxonomy",
    "tb",
    "term",
    "terms",
    "theme",
    "themes",
    "title",
    "type",
    "types",
    "w",
    "withcomments",
    "withoutcomments",
    "year",
];

/// What the site knows that a save checks against.
pub struct Site<'a> {
    /// The option as stored: `Null` for none.
    pub option: &'a Json,
    /// The post types or taxonomies other code registered, built in ones left out.
    pub taken: &'a [String],
    /// Whether a page has the slug (`get_page_by_path()`), for a new post type.
    pub page_exists: &'a dyn Fn(&str) -> bool,
    /// The description the host's `wp_kses_post()` keeps of the posted one,
    /// empty when there was none or the user may not manage options.
    pub description: &'a str,
}

/// Why a save was refused.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Failure {
    /// No name, or no post type for a taxonomy to attach to.
    Invalid,
    /// The slug is taken: a stored one, a reserved one or another plugin's.
    SlugTaken,
    /// The slug is a page's.
    PageSlug,
}

/// What a save or delete did.
#[derive(Debug, PartialEq)]
pub struct Outcome {
    /// `add_success`, `update_success`, `delete_success`, `delete_fail`, `error` (a
    /// message the filters chose), `notice` (a notice PHP builds and drops) or `fatal`
    /// (PHP stops on a `TypeError`).
    pub result: &'static str,
    /// Why, for an `error`.
    pub failure: Option<Failure>,
    /// The option to store, when the save writes it.
    pub option: Option<Json>,
    /// The rename asked for the posts or terms of the old slug.
    pub convert: bool,
    /// An option `default_term_<slug>` to delete.
    pub delete_option: Option<String>,
    /// The `cptui_flush_rewrite_rules` transient to set.
    pub flush: bool,
}

impl Outcome {
    fn new(result: &'static str) -> Outcome {
        Outcome {
            result,
            failure: None,
            option: None,
            convert: false,
            delete_option: None,
            flush: false,
        }
    }

    fn refused(result: &'static str, failure: Option<Failure>, state: &Progress) -> Outcome {
        Outcome {
            failure,
            convert: state.convert,
            delete_option: state.delete_option.clone(),
            ..Outcome::new(result)
        }
    }
}

/// What a save has done before it stops.
#[derive(Default)]
struct Progress {
    convert: bool,
    delete_option: Option<String>,
}

fn stop(state: &Progress) -> Outcome {
    Outcome::refused("fatal", None, state)
}

fn fail(failure: Failure, state: &Progress) -> Outcome {
    Outcome::refused("error", Some(failure), state)
}

/// A value as `trim()` or `strtolower()` take it: an array is a `TypeError`.
fn string(value: &Json) -> Option<String> {
    if value.is_array() {
        None
    } else {
        to_str(value)
    }
}

/// `filter_var( $value, FILTER_SANITIZE_SPECIAL_CHARS, FILTER_REQUIRE_ARRAY )`.
fn filter_all(value: &Json) -> Json {
    match value {
        Json::List(items) => Json::List(items.iter().map(filter_all).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(k, v)| (k.clone(), filter_all(v)))
                .collect(),
        ),
        leaf => Json::Str(special_chars(&to_str(leaf).unwrap_or_default())),
    }
}

/// The form as `cptui_filtered_*_post_global()` reads it with `filter_input()`.
fn filtered(post: &Json, arrays: &[&str], strings: &[&str]) -> Vec<(String, Json)> {
    let mut data = Vec::new();
    for item in arrays {
        let value = post.get(item);
        if value.is_array() {
            let kept = filter_all(value);
            if !empty(&kept) {
                data.push(((*item).into(), kept));
            }
        }
    }
    for item in strings {
        if let Json::Str(text) = post.get(item) {
            let kept = Json::Str(special_chars(text));
            if !empty(&kept) {
                data.push(((*item).into(), kept));
            }
        }
    }
    data
}

fn field<'a>(data: &'a [(String, Json)], key: &str) -> &'a Json {
    data.iter()
        .find(|(k, _)| k == key)
        .map_or(&NULL, |(_, v)| v)
}

/// `$data[ $section ][ $key ]`.
fn sub<'a>(data: &'a [(String, Json)], section: &str, key: &str) -> &'a Json {
    field(data, section).get(key)
}

/// `$data[ $section ][ $key ] = $value`.
fn set_sub(data: &mut [(String, Json)], section: &str, key: &str, value: Json) {
    if let Some((_, Json::Map(entries))) = data.iter_mut().find(|(k, _)| k == section) {
        Json::set(entries, key, value);
    }
}

/// `disp_boolean()`: the texts `true` and `false`.
fn disp(value: &Json) -> Json {
    Json::text(if disp_bool(value).unwrap_or(false) {
        "true"
    } else {
        "false"
    })
}

/// PHP 8's `$a != $b` for two texts: numbers compare as numbers.
fn loosely_differs(a: &str, b: &str) -> bool {
    let number = |t: &str| {
        let t = t.trim_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
        let shaped = !t.is_empty() && t.chars().all(|c| c.is_ascii_digit() || "+-.eE".contains(c));
        if shaped { t.parse::<f64>().ok() } else { None }
    };
    match (number(a), number(b)) {
        (Some(x), Some(y)) => x != y,
        _ => a != b,
    }
}

/// A label as the saves clean it: no quotes, the characters encoded once, trimmed.
fn clean_label(label: &str) -> String {
    let decoded = htmlspecialchars_decode(label).replace('"', "");
    trim(&htmlspecialchars(&decoded)).into()
}

/// The `foreach` over the posted labels that cleans each one. An empty label
/// leaves the array, then comes back at the end as the empty text.
fn labels(posted: &Json, parent_colon: bool) -> Json {
    let mut out = posted.clone().into_map();
    for (key, label) in out.clone() {
        if empty(&label) {
            out.retain(|(k, _)| *k != key);
        }
        let text = Json::Str(stripslashes(&clean_label(
            &to_str(&label).unwrap_or_default(),
        )));
        let key = if parent_colon && key == "parent" {
            "parent_item_colon"
        } else {
            &key
        };
        Json::set(&mut out, key, text);
    }
    Json::Map(out)
}

/// An array field the form may lack, as the save normalizes it.
fn array_or_empty(value: &Json) -> Json {
    if value.is_array() && !empty(value) {
        value.clone()
    } else {
        Json::List(Vec::new())
    }
}

/// The text a label field becomes: the name made readable, or the posted one cleaned.
fn display(posted: &Json, name: &str) -> Option<Json> {
    if empty(posted) {
        return Some(Json::Str(ucwords(&name.replace('_', " "))));
    }
    let decoded = htmlspecialchars_decode(&string(posted)?).replace('"', "");
    Some(Json::Str(htmlspecialchars(&stripslashes(&decoded))))
}

/// `stripslashes_deep()`.
fn stripslashes_deep(value: &Json) -> Json {
    match value {
        Json::Str(text) => Json::Str(stripslashes(text)),
        Json::List(items) => Json::List(items.iter().map(stripslashes_deep).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(k, v)| (k.clone(), stripslashes_deep(v)))
                .collect(),
        ),
        other => other.clone(),
    }
}

/// The stored option as an array to change: none is an empty one, anything but an array a `TypeError`.
fn stored(option: &Json) -> Option<Vec<(String, Json)>> {
    match option {
        Json::Null => Some(Vec::new()),
        Json::Map(_) | Json::List(_) => Some(option.clone().into_map()),
        _ => None,
    }
}

/// The second item of a `Site`'s slug checks: `array_key_exists( strtolower( $slug ), $stored )`.
fn has_key(entries: &[(String, Json)], slug: &str) -> bool {
    let lower = strtolower(slug);
    entries.iter().any(|(k, _)| *k == lower)
}

/// What the three `cptui_*_slug_exists` filters answer, in order.
struct Taken<'a> {
    site: &'a Site<'a>,
    entries: &'a [(String, Json)],
    reserved: &'a [&'a str],
    status: &'a str,
    original: &'a str,
    /// Post types only: `cpt_override_validation` lets a slug through.
    overridable: bool,
}

impl Taken<'_> {
    fn answer(&self, post: &Json, slug: &str) -> bool {
        let mut taken = has_key(self.entries, slug)
            || self.reserved.contains(&slug)
            || self.site.taken.iter().any(|t| t == slug);
        let posted = |key: &str| addslashes(&to_str(post.get(key)).unwrap_or_default());
        if matches!(post.get(self.status), Json::Str(s) if s == "edit")
            && !self.reserved.contains(&slug)
            && !empty(&Json::Str(posted(self.original)))
            && slug == posted(self.original)
        {
            taken = false;
        }
        if self.overridable && !matches!(post.get("cpt_override_validation"), Json::Null) {
            taken = false;
        }
        taken
    }
}

/// The name of a post type or taxonomy as the saves read it: lower case, none for empty.
fn lowered_name(data: &mut [(String, Json)], section: &str) -> Option<Result<String, ()>> {
    let name = sub(data, section, "name");
    if empty(name) {
        return None;
    }
    let lower = string(name).map(|n| strtolower(&n)).ok_or(());
    if let Ok(lower) = &lower {
        set_sub(data, section, "name", Json::text(lower));
    }
    Some(lower)
}

/// The case-only rename: the slug the option still keeps in its old case.
fn legacy(data: &mut [(String, Json)], key: &str, name: &str) -> Option<String> {
    let (_, value) = data.iter_mut().find(|(k, _)| k == key)?;
    // The posted strings kept are texts; anything else was dropped when the form was filtered.
    let original = to_str(value).unwrap_or_default();
    let lower = strtolower(&original);
    if lower != original && lower == name {
        *value = Json::Str(lower);
        return Some(original);
    }
    None
}

/// The top level strings of the data, through `sanitize_text_field()`.
fn sanitize_top(data: &mut [(String, Json)]) {
    for (_, value) in data.iter_mut() {
        if let Json::Str(text) = value {
            *text = sanitize_text_field(text);
        }
    }
}

fn record(entries: &mut Vec<(String, Json)>, key: &str, entry: Vec<(&str, Json)>) {
    let entry = Json::Map(entry.into_iter().map(|(k, v)| (k.into(), v)).collect());
    Json::set(entries, key, entry);
}

/// `trim()` of a field that may not be an array.
fn trimmed(data: &[(String, Json)], section: &str, key: &str) -> Option<String> {
    string(sub(data, section, key)).map(|t| trim(&t).into())
}

/// `cptui_update_post_type( $data )` for a posted form.
pub fn update_post_type(post: &Json, site: &Site<'_>) -> Outcome {
    const SECTION: &str = "cpt_custom_post_type";
    let mut data = filtered(
        post,
        &[
            SECTION,
            "cpt_labels",
            "cpt_supports",
            "cpt_addon_taxes",
            "update_post_types",
        ],
        &["cpt_original", "cpt_type_status"],
    );
    let mut state = Progress::default();
    let name = match lowered_name(&mut data, SECTION) {
        None => return Outcome::refused("notice", Some(Failure::Invalid), &state),
        Some(Err(())) => return stop(&state),
        Some(Ok(name)) => name,
    };
    let legacy = legacy(&mut data, "cpt_original", &name);
    if let Json::Str(original) = field(&data, "cpt_original") {
        state.convert = !original.is_empty()
            && original != "0"
            && loosely_differs(original, &name)
            && !empty(field(&data, "update_post_types"));
    }
    sanitize_top(&mut data);
    // PHP's quote check on the slug fails on an array. A filtered text never holds the quotes it looks for.
    if string(sub(&data, SECTION, "rewrite_slug")).is_none() {
        return stop(&state);
    }
    let Some(mut entries) = stored(site.option) else {
        return stop(&state);
    };
    if let Some(old) = &legacy {
        entries.retain(|(k, _)| k != old);
    }
    let taken = Taken {
        site,
        entries: &entries,
        reserved: &RESERVED_POST_TYPES,
        status: "cpt_type_status",
        original: "cpt_original",
        overridable: true,
    };
    if taken.answer(post, &name) {
        return fail(Failure::SlugTaken, &state);
    }
    if field(&data, "cpt_type_status") == &Json::text("new") && (site.page_exists)(&name) {
        return fail(Failure::PageSlug, &state);
    }

    let supports = array_or_empty(field(&data, "cpt_supports"));
    let taxonomies = array_or_empty(field(&data, "cpt_addon_taxes"));
    let labels = labels(&array_or_empty(field(&data, "cpt_labels")), true);

    // Only a posted empty text is `null`; a missing field is `trim( null )`.
    let Some(icon) = string(sub(&data, SECTION, "menu_icon")) else {
        return stop(&state);
    };
    let posted_empty =
        matches!(sub(&data, SECTION, "menu_icon"), Json::Str(text) if text.is_empty());
    let menu_icon = if posted_empty {
        Json::Null
    } else {
        Json::text(trim(&icon))
    };
    let Some(callback) = trimmed(&data, SECTION, "register_meta_box_cb") else {
        return stop(&state);
    };
    let callback = if empty(&Json::Str(callback.clone())) {
        Json::Null
    } else {
        Json::Str(callback)
    };
    let Some(label) = display(sub(&data, SECTION, "label"), &name) else {
        return stop(&state);
    };
    let Some(singular) = display(sub(&data, SECTION, "singular_label"), &name) else {
        return stop(&state);
    };

    let mut texts = Vec::new();
    for key in [
        "rest_base",
        "rest_controller_class",
        "rest_namespace",
        "has_archive_string",
        "capability_type",
        "rewrite_slug",
        "query_var_slug",
        "menu_position",
        "show_in_menu_string",
        "custom_supports",
        "enter_title_here",
    ] {
        let Some(text) = trimmed(&data, SECTION, key) else {
            return stop(&state);
        };
        texts.push(Json::Str(text));
    }
    let mut texts = texts.into_iter();
    let mut next = || texts.next().unwrap_or(Json::Null);
    let rest_base = next();
    let rest_controller_class = next();
    let rest_namespace = next();
    let has_archive_string = next();
    let capability_type = next();
    let rewrite_slug = next();
    let query_var_slug = next();
    let menu_position = next();
    let show_in_menu_string = next();
    let custom_supports = next();
    let enter_title_here = next();
    let flag = |key: &str| disp(sub(&data, SECTION, key));

    record(
        &mut entries,
        &name,
        vec![
            ("name", Json::text(trim(&name))),
            ("label", label),
            ("singular_label", singular),
            ("description", Json::text(site.description)),
            ("public", flag("public")),
            ("publicly_queryable", flag("publicly_queryable")),
            ("show_ui", flag("show_ui")),
            ("show_in_nav_menus", flag("show_in_nav_menus")),
            ("delete_with_user", flag("delete_with_user")),
            ("show_in_rest", flag("show_in_rest")),
            ("rest_base", rest_base),
            ("rest_controller_class", rest_controller_class),
            ("rest_namespace", rest_namespace),
            ("has_archive", flag("has_archive")),
            ("has_archive_string", has_archive_string),
            ("exclude_from_search", flag("exclude_from_search")),
            ("capability_type", capability_type),
            ("hierarchical", flag("hierarchical")),
            ("can_export", flag("can_export")),
            ("rewrite", flag("rewrite")),
            ("rewrite_slug", rewrite_slug),
            ("rewrite_withfront", flag("rewrite_withfront")),
            ("query_var", flag("query_var")),
            ("query_var_slug", query_var_slug),
            ("menu_position", menu_position),
            ("show_in_menu", flag("show_in_menu")),
            ("show_in_menu_string", show_in_menu_string),
            ("menu_icon", menu_icon),
            ("register_meta_box_cb", callback),
            ("supports", supports),
            ("taxonomies", taxonomies),
            ("labels", labels),
            ("custom_supports", custom_supports),
            ("enter_title_here", enter_title_here),
        ],
    );
    let result = if field(&data, "cpt_type_status") == &Json::text("new") {
        "add_success"
    } else {
        "update_success"
    };
    Outcome {
        option: Some(Json::Map(entries)),
        convert: state.convert,
        flush: true,
        ..Outcome::new(result)
    }
}

/// `cptui_update_taxonomy( $data )` for a posted form.
pub fn update_taxonomy(post: &Json, site: &Site<'_>) -> Outcome {
    const SECTION: &str = "cpt_custom_tax";
    let mut data = filtered(
        post,
        &[
            SECTION,
            "cpt_tax_labels",
            "cpt_post_types",
            "update_taxonomy",
        ],
        &["tax_original", "cpt_tax_status"],
    );
    let mut state = Progress::default();
    let name = match lowered_name(&mut data, SECTION) {
        None => return Outcome::refused("notice", Some(Failure::Invalid), &state),
        Some(Err(())) => return stop(&state),
        Some(Ok(name)) => name,
    };
    let legacy = legacy(&mut data, "tax_original", &name);
    state.delete_option = Some(alloc::format!("default_term_{name}"));
    if empty(field(&data, "cpt_post_types")) {
        return fail(Failure::Invalid, &state);
    }
    if let Json::Str(original) = field(&data, "tax_original") {
        state.convert = !original.is_empty()
            && original != "0"
            && *original != name
            && !empty(field(&data, "update_taxonomy"));
    }
    sanitize_top(&mut data);
    // PHP's quote check on the slug fails on an array. A filtered text never holds the quotes it looks for.
    if string(sub(&data, SECTION, "rewrite_slug")).is_none() {
        return stop(&state);
    }
    let Some(mut entries) = stored(site.option) else {
        return stop(&state);
    };
    if let Some(old) = &legacy {
        entries.retain(|(k, _)| k != old);
    }
    let taken = Taken {
        site,
        entries: &entries,
        reserved: &RESERVED_TAXONOMIES,
        status: "cpt_tax_status",
        original: "tax_original",
        overridable: false,
    };
    if taken.answer(post, &name) {
        return fail(Failure::SlugTaken, &state);
    }

    let labels = labels(&array_or_empty(field(&data, "cpt_tax_labels")), false);
    let Some(label) = display(sub(&data, SECTION, "label"), &name) else {
        return stop(&state);
    };
    let Some(singular) = display(sub(&data, SECTION, "singular_label"), &name) else {
        return stop(&state);
    };
    let description = stripslashes_deep(sub(&data, SECTION, "description"));
    let mut texts = Vec::new();
    for key in [
        "query_var_slug",
        "rewrite_slug",
        "rest_base",
        "rest_controller_class",
        "rest_namespace",
        "default_term",
        "meta_box_cb",
    ] {
        let Some(text) = trimmed(&data, SECTION, key) else {
            return stop(&state);
        };
        texts.push(Json::Str(text));
    }
    let mut texts = texts.into_iter();
    let mut next = || texts.next().unwrap_or(Json::Null);
    let query_var_slug = next();
    let rewrite_slug = next();
    let rest_base = next();
    let rest_controller_class = next();
    let rest_namespace = next();
    let default_term = next();
    let meta_box_cb = next();
    let meta_box_cb = match &meta_box_cb {
        Json::Str(text) if strtolower(text) == "false" => Json::text("false"),
        other => other.clone(),
    };
    let quick_edit = sub(&data, SECTION, "show_in_quick_edit");
    let show_in_quick_edit = if empty(quick_edit) {
        Json::text("")
    } else {
        disp(quick_edit)
    };
    let flag = |key: &str| disp(sub(&data, SECTION, key));

    record(
        &mut entries,
        &name,
        vec![
            ("name", Json::text(trim(&name))),
            ("label", label),
            ("singular_label", singular),
            ("description", description),
            ("public", flag("public")),
            ("publicly_queryable", flag("publicly_queryable")),
            ("hierarchical", flag("hierarchical")),
            ("show_ui", flag("show_ui")),
            ("show_in_menu", flag("show_in_menu")),
            ("show_in_nav_menus", flag("show_in_nav_menus")),
            ("query_var", flag("query_var")),
            ("query_var_slug", query_var_slug),
            ("rewrite", flag("rewrite")),
            ("rewrite_slug", rewrite_slug),
            (
                "rewrite_withfront",
                sub(&data, SECTION, "rewrite_withfront").clone(),
            ),
            (
                "rewrite_hierarchical",
                sub(&data, SECTION, "rewrite_hierarchical").clone(),
            ),
            ("show_admin_column", flag("show_admin_column")),
            ("show_in_rest", flag("show_in_rest")),
            ("show_tagcloud", flag("show_tagcloud")),
            ("sort", flag("sort")),
            ("show_in_quick_edit", show_in_quick_edit),
            ("rest_base", rest_base),
            ("rest_controller_class", rest_controller_class),
            ("rest_namespace", rest_namespace),
            ("labels", labels),
            ("meta_box_cb", meta_box_cb),
            ("default_term", default_term),
            ("object_types", field(&data, "cpt_post_types").clone()),
        ],
    );
    let result = if field(&data, "cpt_tax_status") == &Json::text("new") {
        "add_success"
    } else {
        "update_success"
    };
    Outcome {
        option: Some(Json::Map(entries)),
        convert: state.convert,
        delete_option: state.delete_option,
        flush: true,
        ..Outcome::new(result)
    }
}

/// `cptui_delete_post_type()` and `cptui_delete_taxonomy()` for the posted
/// `cpt_custom_post_type` or `cpt_custom_tax`; `taxonomy` picks which.
pub fn delete(posted: &Json, site: &Site<'_>, taxonomy: bool) -> Outcome {
    let data = match posted {
        Json::List(_) | Json::Map(_) => filter_all(posted),
        _ => Json::Null,
    };
    let name = match (&data, posted) {
        (Json::Null, Json::Str(text)) if site.taken.iter().any(|t| t == text) => {
            Json::Str(text.clone())
        }
        _ => data.get("name").clone(),
    };
    let Some(name) = string(&name).filter(|n| !empty(&Json::Str(n.clone()))) else {
        return Outcome::new("notice");
    };
    let Some(mut entries) = stored(site.option) else {
        return Outcome::new("fatal");
    };
    let mut outcome = Outcome::new("delete_fail");
    if has_key(&entries, &name) {
        entries.retain(|(k, _)| *k != name);
        outcome.option = Some(Json::Map(entries));
        outcome.result = "delete_success";
    }
    if taxonomy {
        outcome.delete_option = Some(alloc::format!("default_term_{name}"));
    }
    outcome.flush = true;
    outcome
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_sub_value_is_set_only_in_a_section_that_is_an_array() {
        let mut data = vec![
            ("a".into(), Json::Map(Vec::new())),
            ("b".into(), Json::text("x")),
        ];
        set_sub(&mut data, "a", "k", Json::Int(1));
        set_sub(&mut data, "b", "k", Json::Int(2));
        set_sub(&mut data, "c", "k", Json::Int(3));
        assert_eq!(data[0].1, Json::Map(vec![("k".into(), Json::Int(1))]));
        assert_eq!(data[1].1, Json::text("x"));
        assert_eq!(data.len(), 2);
    }

    #[test]
    fn text_is_compared_as_a_number_only_when_it_is_shaped_like_one() {
        assert!(!loosely_differs("1", "1.0"));
        assert!(!loosely_differs(" 1e1", "10"));
        assert!(loosely_differs("inf", "infinity"));
        assert!(loosely_differs("nan", "nan "));
        assert!(loosely_differs("", "0"));
        assert!(loosely_differs("a", "b"));
    }

    #[test]
    fn a_field_the_form_lacks_is_an_empty_list() {
        let empty_list = Json::List(Vec::new());
        assert_eq!(array_or_empty(&Json::text("x")), empty_list);
        assert_eq!(array_or_empty(&Json::Map(Vec::new())), empty_list);
        let full = Json::List(vec![Json::Int(1)]);
        assert_eq!(array_or_empty(&full), full);
    }
}
