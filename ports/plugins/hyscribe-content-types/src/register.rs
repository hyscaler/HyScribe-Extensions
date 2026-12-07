// SPDX-License-Identifier: AGPL-3.0-or-later

//! `cptui_register_single_post_type()` and `cptui_register_single_taxonomy()`:
//! the arguments of `register_post_type()` and `register_taxonomy()` that a
//! stored entry gives, field by field as the plugin builds them.

use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use crate::json::Json;
use crate::php::{disp_bool, empty, explode_commas, to_int, to_str, trim};

/// A `register_post_type( $name, $args )` call.
#[derive(Debug, PartialEq)]
pub struct PostTypeCall {
    /// The post type's name.
    pub name: String,
    /// The arguments, as the array PHP passes.
    pub args: Json,
}

/// A `register_taxonomy( $name, $object_type, $args )` call.
#[derive(Debug, PartialEq)]
pub struct TaxonomyCall {
    /// The taxonomy's name.
    pub name: String,
    /// `$object_type` as the plugin passes it: the stored list, or an empty text.
    pub object_type: Json,
    /// `(array) $object_type`, as `register_taxonomy()` reads it.
    pub object_types: Vec<String>,
    /// The arguments, as the array PHP passes.
    pub args: Json,
}

/// The post type labels made from the singular name, and their formats.
const POST_TYPE_SINGULAR: [(&str, &str); 4] = [
    ("add_new_item", "Add new %s"),
    ("edit_item", "Edit %s"),
    ("new_item", "New %s"),
    ("view_item", "View %s"),
];

/// The post type labels made from the plural name, and their formats.
const POST_TYPE_PLURAL: [(&str, &str); 5] = [
    ("view_items", "View %s"),
    ("all_items", "All %s"),
    ("search_items", "Search %s"),
    ("not_found", "No %s found."),
    ("not_found_in_trash", "No %s found in trash."),
];

/// The taxonomy labels made from the singular name.
const TAXONOMY_SINGULAR: [(&str, &str); 6] = [
    ("parent_item", "Parent %s"),
    ("parent_item_colon", "Parent %s:"),
    ("edit_item", "Edit %s"),
    ("update_item", "Update %s"),
    ("add_new_item", "Add new %s"),
    ("new_item_name", "New %s name"),
];

/// The taxonomy labels made from the plural name.
const TAXONOMY_PLURAL: [(&str, &str); 6] = [
    ("search_items", "Search %s"),
    ("popular_items", "Popular %s"),
    ("all_items", "All %s"),
    ("separate_items_with_commas", "Separate %s with commas"),
    ("add_or_remove_items", "Add or remove %s"),
    ("choose_from_most_used", "Choose from the most used %s"),
];

/// The fields of an entry, where PHP reads them: `None` for one it stops on.
fn fields(entry: &Json) -> Option<&Json> {
    match entry {
        Json::Map(_) | Json::List(_) | Json::Null | Json::Bool(false) => Some(entry),
        _ => None,
    }
}

fn boolean(value: &Json) -> Option<Json> {
    disp_bool(value).map(Json::Bool)
}

/// `!empty( $value ) ? $value : null`.
fn or_null(value: &Json) -> Json {
    if empty(value) {
        Json::Null
    } else {
        value.clone()
    }
}

/// The labels array `register_post_type()` and `register_taxonomy()` get.
fn labels(
    entry: &Json,
    preserved: &[(&str, &str)],
    plural: &[&str],
    post_type: bool,
) -> Option<Json> {
    let mut out = vec![
        ("name".into(), entry.get("label").clone()),
        ("singular_name".into(), entry.get("singular_label").clone()),
    ];
    for (key, label) in entry.get("labels").entries() {
        if !empty(label) {
            let key = if post_type && key == "parent" {
                "parent_item_colon"
            } else {
                key.as_str()
            };
            Json::set(&mut out, key, label.clone());
            continue;
        }
        if let Some((_, format)) = preserved.iter().find(|(name, _)| *name == key) {
            let source = if plural.contains(&key.as_str()) {
                "label"
            } else {
                "singular_label"
            };
            let text = format.replace("%s", &to_str(entry.get(source))?);
            Json::set(&mut out, &key, Json::Str(text));
        }
    }
    Some(Json::Map(out))
}

/// `explode( ',', $text )` of a value PHP accepts as a string.
fn parts(value: &Json) -> Option<Vec<String>> {
    if value.is_array() {
        return None;
    }
    Some(
        explode_commas(&to_str(value)?)
            .into_iter()
            .map(String::from)
            .collect(),
    )
}

/// The key `$array[] = ...` gives: one past the largest integer key, 0 for none.
fn next_index(entries: &[(String, Json)]) -> Option<i64> {
    let largest = entries
        .iter()
        .filter_map(|(key, _)| {
            let number: i64 = key.parse().ok()?;
            (alloc::format!("{number}") == *key).then_some(number)
        })
        .max();
    largest.map_or(Some(0), |n| n.checked_add(1))
}

/// The call `cptui_register_single_post_type()` makes for a stored entry;
/// `None` where PHP stops with an error or the entry holds a float.
pub fn post_type_call(entry: &Json) -> Option<PostTypeCall> {
    let entry = fields(entry)?;
    let name = to_str(entry.get("name"))?;

    let mut supports = if empty(entry.get("supports")) {
        Json::List(Vec::new())
    } else {
        entry.get("supports").clone()
    };
    let mut yarpp = false;
    if !empty(entry.get("custom_supports")) {
        for part in parts(entry.get("custom_supports"))? {
            if part == "YARPP" || part == "yarpp" {
                yarpp = true;
                continue;
            }
            match &mut supports {
                Json::List(items) => items.push(Json::text(trim(&part))),
                Json::Map(entries) => {
                    let next = next_index(entries)?;
                    entries.push((alloc::format!("{next}"), Json::text(trim(&part))));
                }
                _ => return None,
            }
        }
    }
    if supports.values().iter().any(|v| **v == Json::text("none")) && supports.is_array() {
        supports = Json::Bool(false);
    }

    let mut preserved = Vec::new();
    preserved.extend(POST_TYPE_SINGULAR);
    preserved.extend(POST_TYPE_PLURAL);
    let plural: Vec<&str> = POST_TYPE_PLURAL.iter().map(|(k, _)| *k).collect();
    let labels = labels(entry, &preserved, &plural, true)?;

    let mut has_archive = if matches!(entry.get("has_archive"), Json::Null) {
        Json::Bool(false)
    } else {
        boolean(entry.get("has_archive"))?
    };
    if has_archive == Json::Bool(true) && !empty(entry.get("has_archive_string")) {
        has_archive = entry.get("has_archive_string").clone();
    }

    let mut show_in_menu = boolean(entry.get("show_in_menu"))?;
    if !empty(entry.get("show_in_menu_string")) {
        show_in_menu = entry.get("show_in_menu_string").clone();
    }

    let rewrite = if disp_bool(entry.get("rewrite"))? {
        let slug = if empty(entry.get("rewrite_slug")) {
            Json::Str(name.clone())
        } else {
            entry.get("rewrite_slug").clone()
        };
        let with_front = if matches!(entry.get("rewrite_withfront"), Json::Null) {
            true
        } else {
            disp_bool(entry.get("rewrite_withfront"))?
        };
        Json::Map(vec![
            ("slug".into(), slug),
            ("with_front".into(), Json::Bool(with_front)),
        ])
    } else {
        Json::Bool(false)
    };

    let mut query_var = entry.get("query_var").clone();
    if matches!(&query_var, Json::Str(s) if ["true", "false", "0", "1"].contains(&s.as_str())) {
        let converted = boolean(&query_var);
        query_var = converted.unwrap_or(query_var);
    }
    if !empty(entry.get("query_var_slug")) {
        query_var = entry.get("query_var_slug").clone();
    }

    let menu_position = if empty(entry.get("menu_position")) {
        Json::Null
    } else {
        Json::Int(to_int(entry.get("menu_position"))?)
    };
    let delete_with_user = if empty(entry.get("delete_with_user")) {
        Json::Null
    } else {
        boolean(entry.get("delete_with_user"))?
    };

    let mut capability_type = Json::text("post");
    if !empty(entry.get("capability_type")) {
        capability_type = entry.get("capability_type").clone();
        let text = to_str(&capability_type).filter(|_| !capability_type.is_array());
        if capability_type.is_array() {
            return None;
        }
        if let Some(text) = text.filter(|t| t.contains(',')) {
            let caps = explode_commas(&text)
                .into_iter()
                .take(2)
                .map(|c| Json::text(trim(c)))
                .collect();
            capability_type = Json::List(caps);
        }
    }

    let public = disp_bool(entry.get("public"))?;
    let exclude_from_search = if empty(entry.get("exclude_from_search")) {
        Json::Bool(!public)
    } else {
        boolean(entry.get("exclude_from_search"))?
    };
    let queryable = if empty(entry.get("publicly_queryable")) {
        Json::Bool(public)
    } else {
        boolean(entry.get("publicly_queryable"))?
    };
    let show_in_nav_menus = if empty(entry.get("show_in_nav_menus")) {
        Json::Bool(public)
    } else {
        boolean(entry.get("show_in_nav_menus"))?
    };
    let show_in_rest = if empty(entry.get("show_in_rest")) {
        Json::Bool(false)
    } else {
        boolean(entry.get("show_in_rest"))?
    };
    let can_export = if empty(entry.get("can_export")) {
        Json::Null
    } else {
        boolean(entry.get("can_export"))?
    };

    let mut args = vec![
        ("labels".to_string(), labels),
        ("description".into(), entry.get("description").clone()),
        ("public".into(), Json::Bool(public)),
        ("publicly_queryable".into(), queryable),
        ("show_ui".into(), boolean(entry.get("show_ui"))?),
        ("show_in_nav_menus".into(), show_in_nav_menus),
        ("has_archive".into(), has_archive),
        ("show_in_menu".into(), show_in_menu),
        ("delete_with_user".into(), delete_with_user),
        ("show_in_rest".into(), show_in_rest),
        ("rest_base".into(), or_null(entry.get("rest_base"))),
        (
            "rest_controller_class".into(),
            or_null(entry.get("rest_controller_class")),
        ),
        (
            "rest_namespace".into(),
            or_null(entry.get("rest_namespace")),
        ),
        ("exclude_from_search".into(), exclude_from_search),
        ("capability_type".into(), capability_type),
        ("map_meta_cap".into(), Json::Bool(true)),
        ("hierarchical".into(), boolean(entry.get("hierarchical"))?),
        ("can_export".into(), can_export),
        ("rewrite".into(), rewrite),
        ("menu_position".into(), menu_position),
        ("menu_icon".into(), or_null(entry.get("menu_icon"))),
        (
            "register_meta_box_cb".into(),
            or_null(entry.get("register_meta_box_cb")),
        ),
        ("query_var".into(), query_var),
        ("supports".into(), supports),
        ("taxonomies".into(), entry.get("taxonomies").clone()),
    ];
    if yarpp {
        args.push(("yarpp_support".into(), Json::Bool(true)));
    }
    Some(PostTypeCall {
        name,
        args: Json::Map(args),
    })
}

/// The call `cptui_register_single_taxonomy()` makes for a stored entry;
/// `None` where PHP stops with an error or the entry holds a float.
pub fn taxonomy_call(entry: &Json) -> Option<TaxonomyCall> {
    let entry = fields(entry)?;
    let name = to_str(entry.get("name"))?;

    let description = if empty(entry.get("description")) {
        Json::text("")
    } else {
        entry.get("description").clone()
    };
    let mut preserved = Vec::new();
    preserved.extend(TAXONOMY_SINGULAR);
    preserved.extend(TAXONOMY_PLURAL);
    let plural: Vec<&str> = TAXONOMY_PLURAL.iter().map(|(k, _)| *k).collect();
    let labels = labels(entry, &preserved, &plural, false)?;

    let rewrite = if disp_bool(entry.get("rewrite"))? {
        let slug = if empty(entry.get("rewrite_slug")) {
            Json::Str(name.clone())
        } else {
            entry.get("rewrite_slug").clone()
        };
        let with_front = matches!(entry.get("rewrite_withfront"), Json::Null)
            || disp_bool(entry.get("rewrite_withfront"))?;
        let hierarchical = !matches!(entry.get("rewrite_hierarchical"), Json::Null)
            && disp_bool(entry.get("rewrite_hierarchical"))?;
        Json::Map(vec![
            ("slug".into(), slug),
            ("with_front".into(), Json::Bool(with_front)),
            ("hierarchical".into(), Json::Bool(hierarchical)),
        ])
    } else {
        Json::Bool(false)
    };

    let mut query_var = entry.get("query_var").clone();
    if matches!(&query_var, Json::Str(s) if ["true", "false", "0", "1"].contains(&s.as_str())) {
        let converted = boolean(&query_var);
        query_var = converted.unwrap_or(query_var);
    }
    if query_var == Json::Bool(true) && !empty(entry.get("query_var_slug")) {
        query_var = entry.get("query_var_slug").clone();
    }

    // `! empty( $x ) && false === get_disp_boolean( $x ) ? false : true`.
    let not_false = |key: &str| -> Option<bool> {
        let value = entry.get(key);
        Some(empty(value) || disp_bool(value)?)
    };
    // `! empty( $x ) && false !== get_disp_boolean( $x )`.
    let truthy = |key: &str| -> Option<bool> {
        let value = entry.get(key);
        Some(!empty(value) && disp_bool(value)?)
    };
    let public = not_false("public")?;
    let publicly_queryable = if empty(entry.get("publicly_queryable")) {
        public
    } else {
        not_false("publicly_queryable")?
    };
    let show_ui = disp_bool(entry.get("show_ui"))?;
    let show_in_menu = if empty(entry.get("show_in_menu")) {
        show_ui
    } else {
        truthy("show_in_menu")?
    };
    let show_in_nav_menus = if empty(entry.get("show_in_nav_menus")) {
        public
    } else {
        truthy("show_in_nav_menus")?
    };
    let show_tagcloud = if empty(entry.get("show_tagcloud")) {
        show_ui
    } else {
        truthy("show_tagcloud")?
    };

    let meta_box_cb = if empty(entry.get("meta_box_cb")) {
        Json::Null
    } else if disp_bool(entry.get("meta_box_cb"))? {
        entry.get("meta_box_cb").clone()
    } else {
        Json::Bool(false)
    };

    let mut default_term = Json::Null;
    if !empty(entry.get("default_term")) {
        let parts = parts(entry.get("default_term"))?;
        let mut term = Vec::new();
        for (index, key) in ["name", "slug", "description"].into_iter().enumerate() {
            if let Some(part) = parts.get(index).filter(|p| !(p.is_empty() || *p == "0")) {
                term.push((key.to_string(), Json::text(trim(part))));
            }
        }
        if !term.is_empty() {
            default_term = Json::Map(term);
        }
    }

    let args = vec![
        ("labels".to_string(), labels),
        ("label".into(), entry.get("label").clone()),
        ("description".into(), description),
        ("public".into(), Json::Bool(public)),
        ("publicly_queryable".into(), Json::Bool(publicly_queryable)),
        ("hierarchical".into(), boolean(entry.get("hierarchical"))?),
        ("show_ui".into(), Json::Bool(show_ui)),
        ("show_in_menu".into(), Json::Bool(show_in_menu)),
        ("show_in_nav_menus".into(), Json::Bool(show_in_nav_menus)),
        ("show_tagcloud".into(), Json::Bool(show_tagcloud)),
        ("query_var".into(), query_var),
        ("rewrite".into(), rewrite),
        (
            "show_admin_column".into(),
            Json::Bool(truthy("show_admin_column")?),
        ),
        ("show_in_rest".into(), Json::Bool(truthy("show_in_rest")?)),
        ("rest_base".into(), or_null(entry.get("rest_base"))),
        (
            "rest_controller_class".into(),
            or_null(entry.get("rest_controller_class")),
        ),
        (
            "rest_namespace".into(),
            or_null(entry.get("rest_namespace")),
        ),
        (
            "show_in_quick_edit".into(),
            Json::Bool(truthy("show_in_quick_edit")?),
        ),
        ("sort".into(), Json::Bool(truthy("sort")?)),
        ("meta_box_cb".into(), meta_box_cb),
        ("default_term".into(), default_term),
    ];

    // `register_taxonomy()` turns its object type into an array.
    let object_types = match entry.get("object_types") {
        types if empty(types) => vec![String::new()],
        Json::List(_) | Json::Map(_) => entry
            .get("object_types")
            .values()
            .into_iter()
            .map(to_str)
            .collect::<Option<Vec<_>>>()?,
        single => vec![to_str(single)?],
    };
    let object_type = if empty(entry.get("object_types")) {
        Json::text("")
    } else {
        entry.get("object_types").clone()
    };
    Some(TaxonomyCall {
        name,
        object_type,
        object_types,
        args: Json::Map(args),
    })
}

/// The entries of a stored option as the registration loops visit them.
pub fn stored(option: &Json) -> Vec<&Json> {
    if empty(option) {
        Vec::new()
    } else {
        option.values()
    }
}
