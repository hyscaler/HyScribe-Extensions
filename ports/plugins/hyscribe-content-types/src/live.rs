// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: `cptui_create_custom_taxonomies()` (init, priority 9)
//! then `cptui_create_custom_post_types()` (init, priority 10) over the stored options.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, content, options};

use crate::json::{ARGUMENTS, Json, encode, parse};
use crate::register::{post_type_call, stored, taxonomy_call};

/// The option holding the post types.
pub(crate) const POST_TYPES: &str = "cptui_post_types";
/// The option holding the taxonomies.
pub(crate) const TAXONOMIES: &str = "cptui_taxonomies";

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The option as an array; nothing for none, a text or a value that is not JSON.
pub(crate) fn option(name: &str) -> Result<Json, String> {
    Ok(match options::get(name).map_err(why)? {
        Some(Value::Json(json)) => parse(&json).unwrap_or(Json::Null),
        _ => Json::Null,
    })
}

/// `init`: the stored types, read from the options. SDK 0.7 serves no option
/// read while an extension loads, so on that host this fails and says so.
pub(crate) fn init() -> Result<(), String> {
    register_stored(&option).map_err(|error| {
        format!("registering the stored types needs options::get in init: {error}")
    })
}

/// Registers every entry of the two stored options the host takes, and
/// reports the ones it refused.
pub(crate) fn register_stored(read: &dyn Fn(&str) -> Result<Json, String>) -> Result<(), String> {
    let mut refused: Vec<String> = Vec::new();
    for entry in stored(&read(TAXONOMIES)?) {
        let Some(call) = taxonomy_call(entry) else {
            continue;
        };
        let args = encode(&call.args, ARGUMENTS).ok_or("a taxonomy holds a float")?;
        if let Err(error) = content::register_taxonomy(&call.name, &call.object_types, &args) {
            refused.push(format!("taxonomy {}: {error:?}", call.name));
        }
    }
    for entry in stored(&read(POST_TYPES)?) {
        let Some(call) = post_type_call(entry) else {
            continue;
        };
        let args = encode(&call.args, ARGUMENTS).ok_or("a post type holds a float")?;
        if let Err(error) = content::register_post_type(&call.name, &args) {
            refused.push(format!("post type {}: {error:?}", call.name));
        }
    }
    if refused.is_empty() {
        Ok(())
    } else {
        Err(refused.join("; "))
    }
}
