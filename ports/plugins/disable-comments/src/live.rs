// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site: `filter_comment_status()` on `comments_open` and
//! `pings_open`, and `filter_comments_number()`, all at priority 20.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, hooks, options, query};

use crate::Callback;
use crate::json::{Json, parse};
use crate::settings::{Settings, defaults};

/// The option the settings are stored in.
pub(crate) const OPTION: &str = "disable_comments_options";

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

pub(crate) fn init() -> Result<(), String> {
    for (hook, callback) in [
        ("comments_open", Callback::CommentsOpen),
        ("pings_open", Callback::CommentsOpen),
        ("get_comments_number", Callback::CommentsNumber),
    ] {
        hooks::on_filter(hook, callback, 20, 2).map_err(why)?;
    }
    Ok(())
}

/// What `check_db_upgrades()` and `check_upgrades()` store the first time
/// the plugin loads; settings of this version already stored are kept.
pub(crate) fn activate() -> Result<(), String> {
    let stored = match options::get(OPTION).map_err(why)? {
        Some(Value::Json(json)) => parse(&json),
        None => None,
        Some(_) => return Err(String::from("the stored settings are not an array")),
    };
    let current = matches!(
        stored.as_ref().and_then(|o| o.get("db_version")),
        Some(Json::Int(8))
    );
    let used = stored.as_ref().is_some_and(Json::truthy);
    if !current && used {
        return Err(String::from("settings of another version are not upgraded"));
    }
    if !current {
        let (settings, _) = defaults();
        options::set(OPTION, &Value::Json(settings), None).map_err(why)?;
    }
    let (_, version) = defaults();
    options::set(
        "disable_comment_version",
        &Value::Text(version.into()),
        None,
    )
    .map(|_| ())
    .map_err(why)
}

/// Whether the post is closed by the settings, none where core decides.
fn disabled(post: Option<&Value>) -> Option<(Settings, bool)> {
    let Ok(Some(Value::Json(json))) = options::get(OPTION) else {
        return None;
    };
    let settings = Settings::parse(&json)?;
    let id = u64::try_from(post.and_then(Value::int)?).unwrap_or(0);
    let post_type = match settings.needs_type() {
        true => query::get_post(id).ok().flatten().map(|p| p.post_type),
        false => None,
    };
    let closed = settings.disabled(post_type.as_deref());
    Some((settings, closed))
}

fn given(args: &[Value]) -> Value {
    args.first().cloned().unwrap_or(Value::Null)
}

/// `filter_comment_status( $open, $post_id )`.
pub(crate) fn comments_open(args: Vec<Value>) -> Result<Value, String> {
    Ok(match disabled(args.get(1)) {
        Some((_, true)) => Value::Bool(false),
        _ => given(&args),
    })
}

/// `filter_comments_number( $count, $post_id )`.
pub(crate) fn comments_number(args: Vec<Value>) -> Result<Value, String> {
    Ok(match disabled(args.get(1)) {
        Some((settings, true)) if !settings.show_existing => Value::Text(String::from("0")),
        _ => given(&args),
    })
}
