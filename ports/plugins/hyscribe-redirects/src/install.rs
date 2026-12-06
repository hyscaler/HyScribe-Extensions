// SPDX-License-Identifier: AGPL-3.0-or-later

//! Activation: `plugin_activated()`'s options, then `Latest::install()`'s
//! four tables through `dbDelta()`, two default groups and database version.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db};
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{SdkError, Value, clock, cron, format as text, options};

use crate::options::NAME;

/// `REDIRECTION_DB_VERSION`.
pub const DB_VERSION: &str = "4.2";

/// `Red_Flusher::DELETE_HOOK`.
pub const DELETE_HOOK: &str = "redirection_log_delete";

/// The hash scheme the options' `token` is drawn with.
pub const TOKEN_SCHEME: &str = "redirection_token";

const ITEMS: &str = "CREATE TABLE IF NOT EXISTS `{prefix}redirection_items` (
\t\t\t`id` int(11) unsigned NOT NULL AUTO_INCREMENT,
\t\t\t`url` mediumtext NOT NULL,
\t\t\t`match_url` VARCHAR(2000) DEFAULT NULL,
  \t\t\t`match_data` TEXT DEFAULT NULL,
\t\t\t`regex` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\t`position` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\t`last_count` INT(10) unsigned NOT NULL DEFAULT 0,
\t\t\t`last_access` datetime NOT NULL DEFAULT '1970-01-01 00:00:00',
\t\t\t`group_id` INT(11) NOT NULL DEFAULT 0,
\t\t\t`status` enum('enabled','disabled') NOT NULL DEFAULT 'enabled',
\t\t\t`action_type` VARCHAR(20) NOT NULL,
\t\t\t`action_code` INT(11) unsigned NOT NULL,
\t\t\t`action_data` MEDIUMTEXT DEFAULT NULL,
\t\t\t`match_type` VARCHAR(20) NOT NULL,
\t\t\t`title` TEXT DEFAULT NULL,
\t\t\tPRIMARY KEY (`id`),
\t\t\tKEY `url` (`url`(191)),
\t\t\tKEY `status` (`status`),
\t\t\tKEY `regex` (`regex`),
\t\t\tKEY `group_idpos` (`group_id`,`position`),
\t\t\tKEY `group` (`group_id`),
\t\t\tKEY `match_url` (`match_url`(191))
\t  ) {charset}";

const GROUPS: &str = "CREATE TABLE IF NOT EXISTS `{prefix}redirection_groups` (
\t\t\t`id` int(11) unsigned NOT NULL AUTO_INCREMENT,
\t\t\t`name` VARCHAR(50) NOT NULL,
\t\t\t`tracking` INT(11) NOT NULL DEFAULT 1,
\t\t\t`module_id` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\t`status` enum('enabled','disabled') NOT NULL DEFAULT 'enabled',
\t\t\t`position` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\tPRIMARY KEY (`id`),
\t\t\tKEY `module_id` (`module_id`),
\t\t\tKEY `status` (`status`)
\t\t) {charset}";

const LOGS: &str = "CREATE TABLE IF NOT EXISTS `{prefix}redirection_logs` (
\t\t\t`id` int(11) unsigned NOT NULL AUTO_INCREMENT,
\t\t\t`created` datetime NOT NULL,
\t\t\t`url` MEDIUMTEXT NOT NULL,
\t\t\t`domain` VARCHAR(255) DEFAULT NULL,
\t\t\t`sent_to` MEDIUMTEXT DEFAULT NULL,
\t\t\t`agent` MEDIUMTEXT DEFAULT NULL,
\t\t\t`referrer` MEDIUMTEXT DEFAULT NULL,
\t\t\t`http_code` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\t`request_method` VARCHAR(10) DEFAULT NULL,
\t\t\t`request_data` MEDIUMTEXT DEFAULT NULL,
\t\t\t`redirect_by` VARCHAR(50) DEFAULT NULL,
\t\t\t`redirection_id` INT(11) unsigned DEFAULT NULL,
\t\t\t`ip` VARCHAR(45) DEFAULT NULL,
\t\t\tPRIMARY KEY (`id`),
\t\t\tKEY `created` (`created`),
\t\t\tKEY `redirection_id` (`redirection_id`),
\t\t\tKEY `ip` (`ip`)
\t  \t) {charset}";

const NOT_FOUND: &str = "CREATE TABLE IF NOT EXISTS `{prefix}redirection_404` (
\t\t\t`id` int(11) unsigned NOT NULL AUTO_INCREMENT,
\t\t\t`created` datetime NOT NULL,
\t\t\t`url` MEDIUMTEXT NOT NULL,
\t\t\t`domain` VARCHAR(255) DEFAULT NULL,
\t\t\t`agent` VARCHAR(255) DEFAULT NULL,
\t\t\t`referrer` VARCHAR(255) DEFAULT NULL,
\t\t\t`http_code` INT(11) unsigned NOT NULL DEFAULT 0,
\t\t\t`request_method` VARCHAR(10) DEFAULT NULL,
\t\t\t`request_data` MEDIUMTEXT DEFAULT NULL,
\t\t\t`ip` VARCHAR(45) DEFAULT NULL,
\t\t\tPRIMARY KEY (`id`),
\t\t\tKEY `created` (`created`),
\t\t\tKEY `referrer` (`referrer`(191)),
\t\t\tKEY `ip` (`ip`)
\t  \t) {charset}";

/// `preg_replace( '/[ \t]{2,}/', '', $sql )`, as `create_tables()` runs
/// each statement.
pub fn squeeze(sql: &str) -> String {
    let mut out = String::with_capacity(sql.len());
    let mut run = String::new();
    for c in sql.chars() {
        if c == ' ' || c == '\t' {
            run.push(c);
            continue;
        }
        if run.chars().count() == 1 {
            out.push_str(&run);
        }
        run.clear();
        out.push(c);
    }
    if run.chars().count() == 1 {
        out.push_str(&run);
    }
    out
}

/// The four tables' statements, prefixed, as `get_all_tables()` lists them.
pub fn tables(prefix: &str, charset: &str) -> Vec<String> {
    [ITEMS, GROUPS, LOGS, NOT_FOUND]
        .iter()
        .map(|sql| {
            squeeze(
                &sql.replace("{prefix}", prefix)
                    .replace("{charset}", charset),
            )
        })
        .collect()
}

/// `build_options()` of a site that never saved them, as activation saves
/// them, after the install's group and database version.
pub fn fresh_options(token: &str, last_group_id: i64) -> String {
    let token = hyscribe_sdk::json::string(token);
    format!(
        concat!(
            r#"{{"support":false,"token":{},"monitor_post":0,"monitor_types":[],"associated_redirect":"","#,
            r#""auto_target":"","expire_redirect":7,"expire_404":7,"log_external":false,"log_header":false,"#,
            r#""track_hits":true,"modules":[],"redirect_cache":1,"ip_logging":0,"ip_headers":[],"ip_proxy":[],"#,
            r#""last_group_id":{},"rest_api":0,"https":false,"headers":[],"database":"{}","relocate":"","#,
            r#""preferred_domain":"","aliases":[],"permalinks":[],"cache_key":0,"plugin_update":"prompt","#,
            r#""update_notice":0,"flag_query":"exact","flag_case":true,"flag_trailing":true,"flag_regex":false}}"#
        ),
        token, last_group_id, DB_VERSION
    )
}

/// Activation and the database install. Options a site already saved are
/// kept, as PHP keeps them.
pub fn activate() -> Result<(), SdkError> {
    cron::unschedule(DELETE_HOOK, &[])?;
    let prefix = db::prefix()?;
    db::delta(&tables(&prefix, &db::charset_collate()?).join(";\n"))?;
    let groups = format!("{prefix}redirection_groups");
    let mut wpdb = Db::default();
    let count = wpdb.get_var(format!("SELECT COUNT(*) FROM {groups}").as_str(), 0, 0);
    if count.as_deref().unwrap_or(b"0") == b"0" {
        for (name, position) in [("Redirections", 0), ("Modified Posts", 1)] {
            let data = [
                ("name", Value::Text(translate(name))),
                ("module_id", Value::Int(1)),
                ("position", Value::Int(position)),
            ];
            wpdb.insert(&groups, &data, &[])
                .ok_or_else(|| SdkError::Failed(wpdb.last_error.clone()))?;
        }
    }
    if options::get(NAME)?.is_some() {
        return Ok(());
    }
    let first = wpdb.get_var(format!("SELECT id FROM {groups} LIMIT 1").as_str(), 0, 0);
    let first = crate::php::intval(&first.unwrap_or_default());
    // A secret of the site's: wp_hash() of the time under a scheme of its own.
    let token = text::wp_hash_scheme(&format!("{}", clock::time()?), TOKEN_SCHEME)?;
    options::set(NAME, &Value::Json(fresh_options(&token, first)), None)?;
    Ok(())
}

/// The options `Latest::remove()` deletes.
pub const REMOVED_OPTIONS: [&str; 6] = [
    "redirection_lookup",
    "redirection_post",
    "redirection_root",
    "redirection_index",
    NAME,
    "redirection_version",
];

/// `plugin_uninstall()`: `Latest::remove()`, its own tables dropped and its
/// options deleted.
pub fn uninstall() -> Result<(), SdkError> {
    for table in [
        "redirection_items",
        "redirection_logs",
        "redirection_groups",
        "redirection_404",
    ] {
        db::drop(table)?;
    }
    for name in REMOVED_OPTIONS {
        options::delete(name)?;
    }
    Ok(())
}

#[cfg(test)]
mod tests;
