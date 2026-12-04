// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP functions the sitemaps lean on: `round()` and `number_format()`
//! to one decimal, `gmdate()`, `mktime()` of a MySQL date and `strrpos()`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

/// `round( $x, 1 )`: PHP rounds the value to 15 significant digits first,
/// then half away from zero, so `0.25` gives `0.3`.
pub fn round1(x: f64) -> f64 {
    if !x.is_finite() {
        return x;
    }
    let shown = format!("{:.14e}", x.abs());
    let Some((mantissa, exponent)) = shown.split_once('e') else {
        return x;
    };
    let digits: Vec<u8> = mantissa.bytes().filter(u8::is_ascii_digit).collect();
    let Ok(exponent) = exponent.parse::<i32>() else {
        return x;
    };
    let kept = exponent + 2;
    let digit = |at: i32| {
        usize::try_from(at)
            .ok()
            .and_then(|at| digits.get(at))
            .copied()
    };
    let up = digit(kept).is_some_and(|d| d >= b'5');
    let tenths: u64 = if kept <= 0 {
        u64::from(kept == 0 && up)
    } else if digit(kept).is_none() {
        return x;
    } else {
        let whole = digits
            .iter()
            .take(usize::try_from(kept).unwrap_or(0))
            .fold(0u64, |n, d| n * 10 + u64::from(d - b'0'));
        whole + u64::from(up)
    };
    let rounded = tenths as f64 / 10.0;
    if x < 0.0 { -rounded } else { rounded }
}

/// `number_format( $x, 1 )` of a value below a thousand.
pub fn number_format1(x: f64) -> String {
    format!("{:.1}", round1(x))
}

const DAYS: [&str; 7] = [
    "Sunday",
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
];
const MONTHS: [&str; 12] = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
];

/// Days since 1970-01-01 of a civil date, a month or day out of range
/// carrying over as `mktime()` carries it.
fn days_from_civil(year: i64, month: i64, day: i64) -> i64 {
    let month0 = month - 1;
    let year = year + month0.div_euclid(12);
    let month = month0.rem_euclid(12) + 1;
    let y = if month <= 2 { year - 1 } else { year };
    let era = y.div_euclid(400);
    let yoe = y - era * 400;
    let mp = (month + 9) % 12;
    let doy = (153 * mp + 2) / 5;
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    era * 146_097 + doe - 719_468 + day - 1
}

/// The civil date of a day count.
fn civil_from_days(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    let year = yoe + era * 400 + i64::from(month <= 2);
    (year, month, day)
}

fn leap(year: i64) -> bool {
    (year % 4 == 0 && year % 100 != 0) || year % 400 == 0
}

fn month_days(year: i64, month: i64) -> i64 {
    match month {
        2 if leap(year) => 29,
        2 => 28,
        4 | 6 | 9 | 11 => 30,
        _ => 31,
    }
}

/// `gmdate( $format, $time )` for the format characters that need no
/// locale or zone; the others (`B`, `o`, `u`, `v`, `W`) are refused.
pub fn gmdate(format: &str, time: i64) -> Result<String, String> {
    let days = time.div_euclid(86_400);
    let secs = time.rem_euclid(86_400);
    let (year, month, day) = civil_from_days(days);
    let (hour, minute, second) = (secs / 3600, secs % 3600 / 60, secs % 60);
    let weekday = (days + 4).rem_euclid(7);
    let name = |names: &[&'static str], at: i64| -> &'static str {
        usize::try_from(at)
            .ok()
            .and_then(|at| names.get(at))
            .copied()
            .unwrap_or_default()
    };
    let hour12 = if hour % 12 == 0 { 12 } else { hour % 12 };
    let mut out = String::new();
    let mut chars = format.chars();
    while let Some(c) = chars.next() {
        let part = match c {
            'd' => format!("{day:02}"),
            'D' => name(&DAYS, weekday).chars().take(3).collect(),
            'j' => day.to_string(),
            'l' => name(&DAYS, weekday).to_string(),
            'N' => (if weekday == 0 { 7 } else { weekday }).to_string(),
            'S' => match (day % 10, day / 10 == 1) {
                (1, false) => "st",
                (2, false) => "nd",
                (3, false) => "rd",
                _ => "th",
            }
            .to_string(),
            'w' => weekday.to_string(),
            'z' => (days - days_from_civil(year, 1, 1)).to_string(),
            'F' => name(&MONTHS, month - 1).to_string(),
            'm' => format!("{month:02}"),
            'M' => name(&MONTHS, month - 1).chars().take(3).collect(),
            'n' => month.to_string(),
            't' => month_days(year, month).to_string(),
            'L' => u8::from(leap(year)).to_string(),
            'Y' => year.to_string(),
            'y' => format!("{:02}", year.rem_euclid(100)),
            'a' => (if hour < 12 { "am" } else { "pm" }).to_string(),
            'A' => (if hour < 12 { "AM" } else { "PM" }).to_string(),
            'g' => hour12.to_string(),
            'G' => hour.to_string(),
            'h' => format!("{hour12:02}"),
            'H' => format!("{hour:02}"),
            'i' => format!("{minute:02}"),
            's' => format!("{second:02}"),
            'e' => "UTC".to_string(),
            'T' => "GMT".to_string(),
            'I' | 'Z' => "0".to_string(),
            'O' => "+0000".to_string(),
            'P' => "+00:00".to_string(),
            'U' => time.to_string(),
            'c' => gmdate("Y-m-d\\TH:i:sP", time)?,
            'r' => gmdate("D, d M Y H:i:s O", time)?,
            '\\' => chars.next().map(String::from).unwrap_or_default(),
            'B' | 'o' | 'u' | 'v' | 'W' => {
                return Err(format!("the date format character {c} is not ported"));
            }
            other => other.to_string(),
        };
        out.push_str(&part);
    }
    Ok(out)
}

/// A whole number as PHP's `is_numeric()` and `(int)` read a MySQL date part.
fn part(text: &str) -> Option<i64> {
    let digits = text.strip_prefix(['+', '-']).unwrap_or(text);
    if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    text.parse().ok()
}

/// `get_timestamp_from_my_sql()`: the UTC time of a MySQL date time, 0 for
/// none or a date PHP cannot read.
pub fn mysql_timestamp(text: &str) -> i64 {
    let text = text.trim();
    if text.is_empty() || text.starts_with("0000-00-00") {
        return 0;
    }
    let mut halves = text.split(' ');
    let date: Vec<&str> = halves.next().unwrap_or_default().split('-').collect();
    let (Some(year), Some(month), Some(day)) = (
        date.first().and_then(|p| part(p)),
        date.get(1).and_then(|p| part(p)),
        date.get(2).and_then(|p| part(p)),
    ) else {
        return 0;
    };
    if year <= 0 || !(1..=12).contains(&month) || !(1..=31).contains(&day) {
        return 0;
    }
    let time: Vec<&str> = halves.next().unwrap_or_default().split(':').collect();
    let at = |i: usize| time.get(i).and_then(|p| part(p)).unwrap_or(0);
    days_from_civil(year, month, day) * 86_400 + at(0) * 3600 + at(1) * 60 + at(2)
}

/// `strrpos( $haystack, $needle, $offset )` for one character, with
/// PHP's reading of a negative offset: the match may not start past it.
pub fn strrpos(haystack: &str, needle: char, offset: i64) -> Option<usize> {
    let len = i64::try_from(haystack.len()).ok()?;
    let (from, end) = if offset >= 0 {
        (offset, len)
    } else {
        (0, (len + offset + 1).min(len))
    };
    let slice = haystack.get(usize::try_from(from).ok()?..usize::try_from(end).ok()?)?;
    slice
        .rfind(needle)
        .map(|at| at + usize::try_from(from).unwrap_or(0))
}

#[cfg(test)]
mod tests;
