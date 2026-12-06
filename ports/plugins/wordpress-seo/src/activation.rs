// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wpseo_activate()` on a single site, as the Plugins screen runs it: the
//! options it adds and the `wpseo` keys it sets, Yoast's roles and
//! capabilities, the daily events its admin requests schedule, the cleanup
//! it schedules on a later activation, and its uninstall hook.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::{Value, auth, clock, cron, options, roles};

use crate::json::{Parsed, parse};
use crate::live::{stored, why};
use crate::pending;

mod settings;

/// `WPSEO_FILE`'s basename.
const FILE: &str = "wordpress-seo/wp-seo.php";

/// `WPSEO_Register_Roles::register()`: each role and its name, copied from
/// the editor's capabilities; a role already there gets the editor's grants
/// of the capabilities they share.
const ROLES: [(&str, &str); 2] = [
    ("wpseo_manager", "SEO Manager"),
    ("wpseo_editor", "SEO Editor"),
];

/// `WPSEO_Register_Capabilities::register()`: each capability and the roles
/// given it, core's `view_site_health_checks` through [`pending`].
const CAPABILITIES: [(&str, &[&str]); 4] = [
    (
        "wpseo_bulk_edit",
        &["editor", "wpseo_editor", "wpseo_manager"],
    ),
    (
        "wpseo_edit_advanced_metadata",
        &["editor", "wpseo_editor", "wpseo_manager"],
    ),
    ("wpseo_manage_options", &["administrator", "wpseo_manager"]),
    ("view_site_health_checks", &["wpseo_manager"]),
];

/// `Cron_Integration` and `Indexable_Permalink_Watcher`'s daily events.
const DAILY: [&str; 2] = ["wpseo-reindex", "wpseo_permalink_structure_check"];

/// `Cleanup_Integration::START_HOOK`.
pub(crate) const CLEANUP: &str = "wpseo_start_cleanup_indexables";

/// `wpseo_activate()`, with the calls of [`pending`] when `served`.
pub(crate) fn run(served: bool) -> Result<(), String> {
    let now = clock::time().map_err(why)?;
    let first_activated_on = settings(now, auth::current_user())?;
    if served {
        for (role, name) in ROLES {
            match pending::add_role(role, name, "editor") {
                Ok(false) => pending::sync_role(role, "editor"),
                added => added,
            }
            .map_err(why)?;
        }
    }
    for (cap, holders) in CAPABILITIES {
        for role in holders {
            match (cap.starts_with("wpseo_"), served) {
                (true, _) => roles::add_cap(role, cap, true),
                (false, true) => pending::add_cap(role, cap, true),
                (false, false) => Ok(false),
            }
            .map_err(why)?;
        }
    }
    for hook in DAILY {
        if cron::next(hook, &[]).is_none() {
            cron::schedule(now, Some("daily"), hook, &[]).map_err(why)?;
        }
    }
    // `register_cleanup_routine()`: not within five minutes of the first activation.
    if now > first_activated_on + 300 && cron::next(CLEANUP, &[]).is_none() {
        cron::schedule(now + 86400, None, CLEANUP, &[]).map_err(why)?;
    }
    match served {
        true => pending::register_uninstall_hook(FILE, "__return_false").map_err(why),
        false => Ok(()),
    }
}

/// The options added where missing and the `wpseo` keys activation sets,
/// with `set_first_install_options()` on a first install: `first_activated_on`,
/// 0 for none.
fn settings(now: i64, user: u64) -> Result<i64, String> {
    let defaults = parse(settings::SETTINGS).unwrap_or(Parsed::Null).entries();
    let mut first_activated_on = 0;
    for (name, default) in defaults {
        let held = stored(&name)?;
        let value = match (name.as_str(), held) {
            ("wpseo", held) => {
                let first = held.is_none();
                let mut wpseo = held.unwrap_or(default);
                set_on_activation(&mut wpseo, first, now, user);
                if let Some(Parsed::Number(on) | Parsed::Str(on)) = wpseo.get("first_activated_on")
                {
                    first_activated_on = on.parse().unwrap_or(0);
                }
                wpseo
            }
            (_, None) => default,
            (_, Some(_)) => continue,
        };
        options::set(&name, &Value::Json(value.encode()), None).map_err(why)?;
    }
    Ok(first_activated_on)
}

/// What `_wpseo_activate()` and, on a first install,
/// `WPSEO_Installation::set_first_install_options()` set.
fn set_on_activation(wpseo: &mut Parsed, first: bool, now: i64, user: u64) {
    wpseo.set("indexing_reason", Parsed::Str("first_install".into()));
    wpseo.set("first_time_install", Parsed::Bool(true));
    wpseo.set("should_redirect_after_install_free", Parsed::Bool(true));
    if wpseo.get("toggled_tracking") != Some(&Parsed::Bool(true)) {
        wpseo.set("tracking", Parsed::Bool(false));
    }
    if first {
        wpseo.set("show_onboarding_notice", Parsed::Bool(true));
        wpseo.set("first_activated_on", Parsed::Number(format!("{now}")));
        wpseo.set("first_activated_by", Parsed::Number(format!("{user}")));
    }
}

#[cfg(test)]
mod tests;
