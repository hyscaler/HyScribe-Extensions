// SPDX-License-Identifier: AGPL-3.0-or-later

//! The honeypot's settings (`legacy-honeypot/includes/honeypot4cf7-admin.php`
//! and `includes/cf7apps-functions.php`): CF7 Apps' `cf7apps_settings`,
//! whose `honeypot` entry the app keeps, or the older `honeypot4cf7_config`
//! where it has none, read into the one configuration the form-tag and the
//! spam check use; the count of spam stopped and the weekly counts written
//! where a submission is caught; the defaults and the move from the older
//! option on activation.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Value, clock, dates, hooks, options};

use crate::php::{Key, Val};
use crate::{Honeypot, VERSION, why};

/// CF7 Apps' settings, an entry for each of its apps.
pub const SETTINGS: &str = "cf7apps_settings";
/// The settings of the plugin before CF7 Apps.
pub const LEGACY: &str = "honeypot4cf7_config";
/// The spam stopped each week, by the week's Monday.
pub const WEEKLY: &str = "cf7apps_honeypot_weekly_counts";
/// The app's entry in [`SETTINGS`].
const APP: &str = "honeypot";
/// The most weeks [`WEEKLY`] keeps.
const WEEKS: usize = 52;

/// `get_option( $name )`: false for none.
pub fn option(name: &str) -> Result<Val, String> {
    let value = options::get(name).map_err(why)?;
    Ok(value.as_ref().map_or(Val::Bool(false), Val::of))
}

/// `get_option()` of each of `names`, in order.
pub fn options<const N: usize>(names: [&str; N]) -> Result<[Val; N], String> {
    let mut read = [const { Val::Null }; N];
    for (value, name) in read.iter_mut().zip(names) {
        *value = option(name)?;
    }
    Ok(read)
}

/// `update_option( $name, $value, $autoload )`.
fn update(name: &str, value: &Val, autoload: Option<bool>) -> Result<(), String> {
    options::set(name, &value.value(), autoload)
        .map(|_| ())
        .map_err(why)
}

/// `honeypot4cf7_is_app_enabled()`: the app's `is_enabled` as
/// `FILTER_VALIDATE_BOOLEAN` reads it, true where it is not set.
pub fn enabled(settings: &Val) -> bool {
    match settings.at(APP).get("is_enabled") {
        Some(set) if settings.truthy() && *set != Val::Null => set.filter_bool(),
        _ => true,
    }
}

/// `array( 'true' )` where `value == 1`, else `array( 'false' )`.
fn flag(value: &Val) -> Val {
    Val::list_of(if value.equals_one() { "true" } else { "false" })
}

/// `empty( $value ) ? $or : $value`.
fn or(value: &Val, or: Val) -> Val {
    if value.truthy() { value.clone() } else { or }
}

/// `honeypot4cf7_get_config()`: the configuration from the app's entry,
/// or from [`LEGACY`] with its defaults, which it writes back as PHP does
/// on every read (a write only where it changes, as `update_option()`
/// makes it).
pub fn config(settings: &Val) -> Result<Val, String> {
    let app = settings.at(APP);
    if settings.truthy() && app.truthy() {
        return Ok(Val::map(Vec::from([
            ("store_honeypot", app.at("store_value").clone()),
            ("placeholder", app.at("global_placeholder").clone()),
            ("accessibility_message", app.at("accessibility_msg").clone()),
            (
                "w3c_valid_autocomplete",
                flag(app.at("standard_auto_complete")),
            ),
            ("move_inline_css", flag(app.at("inline_css"))),
            ("nomessage", flag(app.at("accessibility_label"))),
            ("timecheck_enabled", flag(app.at("enable_time_check"))),
            ("timecheck_value", app.at("time_check").clone()),
            (
                "silent_spam_response",
                Val::Int(app.at("silent_spam_response").truthy().into()),
            ),
            ("honeypot_count", or(app.at("honeypot_count"), Val::Int(0))),
            (
                "honeypot_install_date",
                or_now(app.at("honeypot_install_date"))?,
            ),
            (
                "honeypot_cf7_req_msg_dismissed",
                or(app.at("honeypot_cf7_req_msg_dismissed"), Val::Int(0)),
            ),
            ("honeypot4cf7_version", Val::str(VERSION)),
            (
                "enable_dynamic_honeypot",
                Val::Bool(app.at("enable_dynamic_honeypot").truthy()),
            ),
        ])));
    }
    let stored = option(LEGACY)?;
    let legacy = |key: &str, default: Val| or(stored.at(key), default);
    let silent = stored.at("silent_spam_response");
    let config = Val::map(Vec::from([
        ("store_honeypot", legacy("store_honeypot", Val::Int(0))),
        ("placeholder", legacy("placeholder", Val::str(""))),
        (
            "accessibility_message",
            legacy("accessibility_message", Val::str("")),
        ),
        (
            "w3c_valid_autocomplete",
            legacy("w3c_valid_autocomplete", Val::list_of("false")),
        ),
        (
            "move_inline_css",
            legacy("move_inline_css", Val::list_of("false")),
        ),
        ("nomessage", legacy("nomessage", Val::list_of("false"))),
        (
            "timecheck_enabled",
            legacy("timecheck_enabled", Val::list_of("false")),
        ),
        ("timecheck_value", legacy("timecheck_value", Val::Int(4))),
        (
            "silent_spam_response",
            Val::Int(if silent.truthy() { silent.int() } else { 0 }),
        ),
        ("honeypot_count", legacy("honeypot_count", Val::Int(0))),
        (
            "honeypot_install_date",
            or_now(stored.at("honeypot_install_date"))?,
        ),
        (
            "honeypot_cf7_req_msg_dismissed",
            legacy("honeypot_cf7_req_msg_dismissed", Val::Int(0)),
        ),
        ("honeypot4cf7_version", Val::str(VERSION)),
        ("enable_dynamic_honeypot", Val::Bool(false)),
    ]));
    if config != stored {
        update(LEGACY, &config, None)?;
    }
    Ok(config)
}

/// `empty( $value ) ? time() : $value`, the clock read only where it is
/// needed.
fn or_now(value: &Val) -> Result<Val, String> {
    match value.truthy() {
        true => Ok(value.clone()),
        false => now().map(Val::Int),
    }
}

/// `time()`.
pub fn now() -> Result<i64, String> {
    clock::time().map_err(why)
}

/// `array_merge( $into, $from )`: string keys replaced in place, integer
/// keys added after, numbered on.
fn merge(into: &Val, from: &Val) -> Val {
    let mut merged = Vec::new();
    for (key, value) in into.entries().iter().chain(from.entries()) {
        match key {
            Key::Int(_) => {
                let next = merged
                    .iter()
                    .filter(|(k, _)| matches!(k, Key::Int(_)))
                    .count();
                merged.push((
                    Key::Int(i64::try_from(next).unwrap_or(i64::MAX)),
                    value.clone(),
                ));
            }
            Key::Str(_) => match merged.iter_mut().find(|(k, _)| k == key) {
                Some(entry) => entry.1 = value.clone(),
                None => merged.push((key.clone(), value.clone())),
            },
        }
    }
    Val::Arr(merged)
}

/// `cf7apps_save_app_settings( 'honeypot', $settings )`: through
/// `cf7apps_pre_save_app_settings`, merged into the app's entry.
pub fn save_app(settings: Val) -> Result<(), String> {
    let args = [Value::Text(APP.into())];
    let settings = Val::of(&hooks::filter::<Honeypot>(
        "cf7apps_pre_save_app_settings",
        settings.value(),
        &args,
    ));
    let existing = option(SETTINGS)?;
    let saved = match existing {
        Val::Arr(_) => {
            let mut saved = existing;
            let app = match saved.get(APP) {
                Some(app) if app.is_array() => merge(app, &settings),
                _ => settings,
            };
            saved.set(APP, app);
            saved
        }
        _ => Val::map(Vec::from([(APP, settings)])),
    };
    update(SETTINGS, &saved, None)
}

/// `cf7apps_record_honeypot_spam_detection()`: the count one more, in the
/// app's entry where [`SETTINGS`] is set, else in [`LEGACY`], and this
/// week's count one more.
pub fn record(config: &Val, settings: &Val) -> Result<(), String> {
    let count = config
        .get("honeypot_count")
        .map_or(1, |count| count.int().saturating_add(1));
    weekly()?;
    if settings.truthy() {
        save_app(Val::map(Vec::from([("honeypot_count", Val::Int(count))])))
    } else {
        let mut config = config.clone();
        config.set("honeypot_count", Val::Int(count));
        update(LEGACY, &config, None)
    }
}

/// The days from 1970-01-01 to a date, by Howard Hinnant's reckoning.
fn days(year: i64, month: i64, day: i64) -> i64 {
    let year = if month <= 2 { year - 1 } else { year };
    let era = year.div_euclid(400);
    let of_era = year - era * 400;
    let of_year = (153 * ((month + 9) % 12) + 2) / 5 + day - 1;
    let of_era_days = of_era * 365 + of_era / 4 - of_era / 100 + of_year;
    era * 146_097 + of_era_days - 719_468
}

/// The date of a day count, the inverse of [`days`].
fn date(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let of_era = z - era * 146_097;
    let year_of_era = (of_era - of_era / 1460 + of_era / 36_524 - of_era / 146_096) / 365;
    let of_year = of_era - (365 * year_of_era + year_of_era / 4 - year_of_era / 100);
    let mp = (5 * of_year + 2) / 153;
    let day = of_year - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    let year = year_of_era + era * 400 + i64::from(month <= 2);
    (year, month, day)
}

/// `cf7apps_get_honeypot_spam_week_key()`: the Monday of this week in the
/// site's time zone, `Y-m-d`, from `wp_date( 'Y-m-d N' )`.
pub fn week_key(today: &str) -> Option<String> {
    let parts: Vec<Option<i64>> = today
        .split([' ', '-'])
        .map(|part| part.parse().ok())
        .collect();
    let [Some(year), Some(month), Some(day), Some(weekday)] = parts.as_slice() else {
        return None;
    };
    let (year, month, day) = date(days(*year, *month, *day) - (weekday - 1));
    Some(format!("{year:04}-{month:02}-{day:02}"))
}

/// `cf7apps_increment_honeypot_weekly_spam_count()`: this week's count one
/// more, the oldest past [`WEEKS`] dropped, not autoloaded.
fn weekly() -> Result<(), String> {
    let today = dates::wp_date("Y-m-d N", None).map_err(why)?;
    let key = week_key(&today).ok_or_else(|| format!("{today} is not a date"))?;
    let mut counts = match option(WEEKLY)? {
        counts @ Val::Arr(_) => counts,
        _ => Val::Arr(Vec::new()),
    };
    let count = counts
        .get(&key)
        .map_or(1, |count| count.int().saturating_add(1));
    counts.set(&key, Val::Int(count));
    if let Val::Arr(entries) = &mut counts
        && entries.len() > WEEKS
    {
        entries.sort_by_key(|(key, _)| key.text());
        let drop = entries.len() - WEEKS;
        entries.drain(..drop);
    }
    update(WEEKLY, &counts, Some(false))
}

/// `cf7apps_get_default_settings()`.
fn defaults() -> Result<Val, String> {
    let zero = || Val::Int(0);
    Ok(Val::map(Vec::from([
        ("is_enabled", Val::Int(1)),
        ("store_value", zero()),
        ("global_placeholder", Val::str("")),
        ("accessibility_msg", Val::str("")),
        ("inline_css", zero()),
        ("enable_time_check", zero()),
        ("time_check", Val::Int(4)),
        ("standard_auto_complete", zero()),
        ("accessibility_label", zero()),
        ("silent_spam_response", zero()),
        ("honeypot_count", zero()),
        ("honeypot_install_date", Val::Int(now()?)),
        ("honeypot_cf7_req_msg_dismissed", zero()),
        ("honeypot4cf7_version", Val::str(VERSION)),
        ("enable_dynamic_honeypot", zero()),
    ])))
}

/// `[ 'true' ] == $value[0]`, as `cf7apps_migrate_legacy_settings()` tests
/// each of the older flags.
fn was_true(value: &Val) -> Val {
    let first = value.get("0").filter(|_| value.is_array());
    Val::Int(
        first
            .is_some_and(|first| first.truthy() && *first == Val::str("true"))
            .into(),
    )
}

/// `CF7Apps::activate()`: [`LEGACY`] moved into the app's entry by
/// `cf7apps_migrate_legacy_settings()` and deleted, or where neither is
/// set the defaults saved.
pub fn activate() -> Result<(), String> {
    let [settings, legacy] = options([SETTINGS, LEGACY])?;
    if legacy.truthy() {
        let kept = |key: &str, default: Val| or(legacy.at(key), default);
        let settings = Val::map(Vec::from([
            ("is_enabled", Val::Int(1)),
            ("store_value", kept("store_honeypot", Val::str(""))),
            ("global_placeholder", kept("placeholder", Val::str(""))),
            (
                "accessibility_msg",
                kept("accessibility_message", Val::str("")),
            ),
            ("inline_css", was_true(legacy.at("move_inline_css"))),
            (
                "enable_time_check",
                was_true(legacy.at("timecheck_enabled")),
            ),
            ("time_check", kept("timecheck_value", Val::str(""))),
            (
                "standard_auto_complete",
                was_true(legacy.at("w3c_valid_autocomplete")),
            ),
            ("accessibility_label", was_true(legacy.at("nomessage"))),
            (
                "silent_spam_response",
                Val::Int(legacy.at("silent_spam_response").truthy().into()),
            ),
            ("honeypot_count", kept("honeypot_count", Val::Int(0))),
            (
                "honeypot_install_date",
                or_now(legacy.at("honeypot_install_date"))?,
            ),
            (
                "honeypot_cf7_req_msg_dismissed",
                kept("honeypot_cf7_req_msg_dismissed", Val::Int(0)),
            ),
            (
                "honeypot4cf7_version",
                kept("honeypot4cf7_version", Val::str(VERSION)),
            ),
            ("enable_dynamic_honeypot", Val::Int(0)),
        ]));
        save_app(settings)?;
        options::delete(LEGACY).map_err(why)?;
    } else if !settings.truthy() {
        save_app(defaults()?)?;
    }
    Ok(())
}

#[cfg(test)]
mod tests;
