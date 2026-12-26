// SPDX-License-Identifier: AGPL-3.0-or-later

//! `inc/menu-functions.php`: the primary menu's submenu buttons, the footer
//! menu's social icons and the items' descriptions.

use alloc::format;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::members::{member, number_of, with_member};
use crate::{Answer, esc_html__, icons, php_string};

/// What a menu item is printed with: its markup so far, the item, its depth
/// and the menu's arguments.
struct Item {
    output: Value,
    item: Value,
    top: bool,
    args: Value,
}

/// `walker_nav_menu_start_el`'s arguments.
fn started(args: Vec<Value>) -> Item {
    let mut args = args.into_iter();
    let mut next = || args.next().unwrap_or(Value::Null);
    Item {
        output: next(),
        item: next(),
        top: number_of(&next()) == 0,
        args: next(),
    }
}

/// `twenty_twenty_one_add_sub_menu_toggle()`, on `walker_nav_menu_start_el`.
pub(crate) fn sub_menu_toggle(args: Vec<Value>) -> Answer {
    let given = started(args);
    let (Value::Json(item), Value::Json(menu)) = (&given.item, &given.args) else {
        return Ok(given.output);
    };
    let classes = item.split_once("\"classes\":").map_or("", |(_, rest)| rest);
    let classes = classes.split([']', '}']).next().unwrap_or_default();
    let parent = classes.contains("\"menu-item-has-children\"");
    if member(menu, "theme_location") != "primary" || !given.top || !parent {
        return Ok(given.output);
    }
    Ok(Value::Text(format!(
        "{}<button class=\"sub-menu-toggle\" aria-expanded=\"false\" onClick=\"twentytwentyoneExpandSubMenu(this)\"><span class=\"icon-plus\">{}</span><span class=\"icon-minus\">{}</span><span class=\"screen-reader-text\">{}</span></button>",
        php_string(&given.output),
        icons::ui("plus", 18),
        icons::ui("minus", 18),
        esc_html__("Open menu"),
    )))
}

/// `twenty_twenty_one_nav_menu_social_icons()`, on
/// `walker_nav_menu_start_el`.
pub(crate) fn social_icons(args: Vec<Value>) -> Answer {
    let given = started(args);
    let (Value::Json(item), Value::Json(menu)) = (&given.item, &given.args) else {
        return Ok(given.output);
    };
    let before = member(menu, "link_before");
    if member(menu, "theme_location") != "footer" || before.is_empty() {
        return Ok(given.output);
    }
    Ok(match icons::social(&member(item, "url"), 24) {
        Some(icon) => Value::Text(php_string(&given.output).replace(&before, &icon)),
        None => given.output,
    })
}

/// `twenty_twenty_one_add_menu_description_args()`, on `nav_menu_item_args`.
pub(crate) fn description_args(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter();
    let mut next = || args.next().unwrap_or(Value::Null);
    let (given, item, depth) = (next(), next(), next());
    let (Value::Json(menu), Value::Json(item)) = (&given, &item) else {
        return Ok(given);
    };
    let description = member(item, "description");
    let after = match number_of(&depth) == 0 && !description.is_empty() && description != "0" {
        true => format!("<p class=\"menu-item-description\"><span>{description}</span></p>"),
        false if member(menu, "link_after") == "</span>" => return Ok(given),
        false => "".into(),
    };
    Ok(Value::Json(with_member(menu, "link_after", &after)))
}
