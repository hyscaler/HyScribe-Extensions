// SPDX-License-Identifier: AGPL-3.0-or-later

//! The tokens a form carries (`WPForms\Forms\Token`): the day's token of
//! `data-token` and the signed render time of `wpforms[time_token]`.

use alloc::format;
use alloc::string::String;

use crate::crypto::{hex, hmac_sha256, md5};

/// A calendar date from days since 1970-01-01 (proleptic Gregorian).
fn civil(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z.rem_euclid(146_097);
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    let year = yoe + era * 400 + i64::from(month <= 2);
    (year, month, day)
}

/// Days since 1970-01-01 of January 1 of a year.
fn new_year(year: i64) -> i64 {
    let y = year - 1;
    let era = y.div_euclid(400);
    let yoe = y.rem_euclid(400);
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + 306;
    era * 146_097 + doe - 719_468
}

/// The ISO 8601 week count of a year: 53 when it starts on a Thursday,
/// or the year before ended on one (`p( y )` is the weekday of its last day).
fn weeks_in(year: i64) -> i64 {
    let p = |y: i64| (y + y.div_euclid(4) - y.div_euclid(100) + y.div_euclid(400)).rem_euclid(7);
    if p(year) == 4 || p(year - 1) == 3 {
        53
    } else {
        52
    }
}

/// `gmdate( 'dmYzW', $time )`.
pub(crate) fn dmyzw(time: i64) -> String {
    let day_number = time.div_euclid(86_400);
    let (year, month, day) = civil(day_number);
    let ordinal = day_number - new_year(year);
    let weekday = (day_number + 3).rem_euclid(7) + 1;
    let mut week = (ordinal + 1 - weekday + 10) / 7;
    if week < 1 {
        week = weeks_in(year - 1);
    } else if week > weeks_in(year) {
        week = 1;
    }
    format!("{day:02}{month:02}{year}{ordinal}{week:02}")
}

/// `Token::get()`: the day's token of a form.
pub(crate) fn day_token(time: i64, form: &str, key: &[u8]) -> String {
    let mut data = dmyzw(time).into_bytes();
    if !crate::php::empty(form) {
        data.extend_from_slice(format!("::{form}").as_bytes());
    }
    data.extend_from_slice(key);
    hex(&md5(&data))
}

/// `Token::get_time_token()`.
pub(crate) fn time_token(time: i64, form: u64, key: &[u8]) -> String {
    let signature = hmac_sha256(key, format!("{time}|{form}").as_bytes());
    format!("{time}.{}", hex(&signature))
}

#[cfg(test)]
mod tests;
