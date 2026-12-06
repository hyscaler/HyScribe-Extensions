// SPDX-License-Identifier: AGPL-3.0-or-later

//! Yoast's own tables, as `Migration_Runner::run_free_migrations()` leaves
//! them: the schema its migrations build, made here at once with
//! `dbDelta()` from `tables.sql` (the same tables on MariaDB and MySQL, as
//! tests/golden/tables.tsv records), each migration's version noted in
//! `yoast_migrations` and the status in `yoast_migrations_free`, so a
//! switch back finds the schema current.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db};
use hyscribe_sdk::{SdkError, Value, clock, options};

use crate::json::{Parsed, parse};

/// The tables' `CREATE TABLE` statements, after the licence line, with
/// `{prefix}` and `{charset_collate}` to fill.
const TABLES: &str = include_str!("tables.sql");

/// The versions of `src/config/migrations`, in the order they run.
pub(crate) const MIGRATIONS: [&str; 27] = [
    "20171228151840",
    "20171228151841",
    "20190529075038",
    "20191011111109",
    "20200408101900",
    "20200420073606",
    "20200428123747",
    "20200428194858",
    "20200429105310",
    "20200430075614",
    "20200430150130",
    "20200507054848",
    "20200513133401",
    "20200609154515",
    "20200616130143",
    "20200617122511",
    "20200702141921",
    "20200728095334",
    "20201202144329",
    "20201216124002",
    "20201216141134",
    "20210817092415",
    "20211020091404",
    "20230417083836",
    "20260105111111",
    "20260325155530",
    "20260709144332",
];

/// `WPSEO_VERSION`.
const VERSION: &str = "28.9";

/// `Migration_Status::MIGRATION_OPTION_KEY . 'free'`.
pub(crate) const STATUS: &str = "yoast_migrations_free";

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The statements `dbDelta()` is given for the site's prefix and collation.
pub(crate) fn statements(prefix: &str, charset_collate: &str) -> String {
    let (_, text) = TABLES.split_once('\n').unwrap_or_default();
    text.replace("{prefix}", prefix)
        .replace("{charset_collate}", charset_collate)
}

/// A version of digits and dots, by its parts.
fn parts(version: &str) -> Option<Vec<u64>> {
    version.split('.').map(|part| part.parse().ok()).collect()
}

/// `should_run_migration()`: whether to run, and whether an older Yoast's
/// schema is there, which the port does not upgrade.
fn should_run(status: Option<Value>, now: i64) -> Result<(bool, bool), String> {
    let status = match status {
        Some(Value::Json(json)) => parse(&json).unwrap_or(Parsed::Null),
        _ => Parsed::Null,
    };
    let unported = || format!("the {STATUS} status is not ported");
    // Without a version the status is PHP's default, `0.0` and no lock.
    let version = match status.get("version") {
        None | Some(Parsed::Null) => return Ok((true, false)),
        Some(Parsed::Str(version)) => parts(version).ok_or_else(unported)?,
        Some(_) => return Err(unported()),
    };
    let older = version < parts(VERSION).unwrap_or_default();
    let run = match status.get("lock") {
        None => older,
        Some(Parsed::Number(lock)) => now - 600 > lock.parse::<i64>().map_err(|_| unported())?,
        Some(_) => return Err(unported()),
    };
    Ok((run, older))
}

/// `run_free_migrations()` in `activate` and `upgrade`.
pub(crate) fn run() -> Result<(), String> {
    let status = options::get(STATUS).map_err(why)?;
    let (run, older) = should_run(status, clock::time().map_err(why)?)?;
    if !run {
        return Ok(());
    }
    if older {
        return Err(String::from(
            "the tables of an older Yoast SEO are not upgraded",
        ));
    }
    let prefix = db::prefix().map_err(why)?;
    let sql = statements(&prefix, &db::charset_collate().map_err(why)?);
    db::delta(&sql).map_err(why)?;
    let table = format!("{prefix}yoast_migrations");
    let mut db = Db::default();
    let migrated = db.get_col(format!("SELECT version FROM `{table}`"), 0);
    if !db.last_error.is_empty() {
        return Err(db.last_error);
    }
    let migrated: Vec<&[u8]> = migrated.iter().flatten().map(Vec::as_slice).collect();
    let to_do = MIGRATIONS
        .iter()
        .filter(|version| !migrated.contains(&version.as_bytes()));
    let to_do: Vec<&str> = to_do.copied().collect();
    if !migrated.is_empty() && !to_do.is_empty() {
        return Err(String::from(
            "the tables of an older Yoast SEO are not upgraded",
        ));
    }
    for version in to_do {
        let row = [("version", Value::Text(version.into()))];
        if db.insert(&table, &row, &["%s"]).is_none() {
            return Err(db.last_error);
        }
    }
    let done = Value::Json(format!("{{\"version\":\"{VERSION}\"}}"));
    options::set(STATUS, &done, None).map_err(why)?;
    Ok(())
}

#[cfg(test)]
mod tests;
