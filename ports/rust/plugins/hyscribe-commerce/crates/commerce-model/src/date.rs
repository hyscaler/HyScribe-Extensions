// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WC_DateTime` and the readers of date strings that `set_date_prop()` and
//! `wc_string_to_datetime()` use.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, dates, options};

use crate::php::{gmdate, gmmktime, utc_seconds};
use crate::prop::Prop;

/// A `WC_DateTime`: a moment and the site's offset from UTC at it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct WcDateTime {
    /// `getTimestamp()`.
    pub timestamp: i64,
    /// `getOffset()`, in seconds.
    pub offset: i64,
    /// The site has no time zone name: the offset stands apart from the
    /// moment, which `__toString()` still shows in UTC.
    pub fixed: bool,
}

impl WcDateTime {
    /// `getOffsetTimestamp()`.
    pub fn offset_timestamp(&self) -> i64 {
        self.timestamp + self.offset
    }

    /// `date( $format )`: `gmdate()` over the offset timestamp.
    pub fn date(&self, format: &str) -> String {
        gmdate(format, self.offset_timestamp())
    }

    /// `__toString()`: `DATE_ATOM` in the site's zone, or in UTC for a site
    /// that has an offset only.
    pub fn to_atom(&self) -> String {
        let offset = if self.fixed { 0 } else { self.offset };
        gmdate("Y-m-d\\TH:i:s", self.timestamp + offset) + &zone_text(offset)
    }

    /// `date_i18n( $format )`, the host's.
    pub fn date_i18n(&self, format: &str) -> Result<String, SdkError> {
        date_text(dates::date_i18n(
            format,
            Some(self.offset_timestamp()),
            false,
        )?)
    }

    /// A moment `timestamp` seen in the site's time zone.
    pub fn at(timestamp: i64) -> Result<WcDateTime, SdkError> {
        let zone = dates::wp_date("Z", Some(timestamp))?;
        let offset = zone
            .parse()
            .map_err(|_| SdkError::Failed(format!("{zone:?} is no offset")))?;
        let named =
            matches!(options::get("timezone_string")?, Some(Value::Text(name)) if !name.is_empty());
        Ok(WcDateTime {
            timestamp,
            offset,
            fixed: !named,
        })
    }
}

/// A date as the host answers it: text, or a number for the format `U`.
pub(crate) fn date_text(shown: Value) -> Result<String, SdkError> {
    match shown {
        Value::Text(text) => Ok(text),
        Value::Int(n) => Ok(format!("{n}")),
        other => Err(SdkError::Failed(format!("{other:?} is no date"))),
    }
}

/// `+05:30` as `P` writes an offset in seconds.
fn zone_text(offset: i64) -> String {
    let sign = if offset < 0 { '-' } else { '+' };
    let magnitude = offset.abs();
    format!("{sign}{:02}:{:02}", magnitude / 3600, magnitude % 3600 / 60)
}

/// The year, month, day, hour, minute and second of an ISO 8601 string with
/// a zone, and the zone: the regular expression of `wc_string_to_datetime()`.
pub struct Iso<'a> {
    fields: [i64; 6],
    zone: &'a str,
}

/// The number written by the `len` ASCII digits of `text` from `at`.
fn digits(text: &str, at: usize, len: usize) -> Option<i64> {
    let part: Vec<u8> = text.bytes().skip(at).take(len).collect();
    let all = part.len() == len && part.iter().all(u8::is_ascii_digit);
    all.then(|| {
        part.iter()
            .fold(0, |n, digit| n * 10 + i64::from(digit - b'0'))
    })
}

impl<'a> Iso<'a> {
    /// `^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(Z|((-|\+)\d{2}:\d{2}))$`,
    /// where `$` also matches before a final line feed.
    pub fn parse(text: &'a str) -> Option<Iso<'a>> {
        let text = text.strip_suffix('\n').unwrap_or(text);
        let bytes = text.as_bytes();
        let separators = [(4, b'-'), (7, b'-'), (10, b'T'), (13, b':'), (16, b':')];
        if !separators
            .iter()
            .all(|(at, byte)| bytes.get(*at) == Some(byte))
        {
            return None;
        }
        let zone = text.get(19..)?;
        let valid = zone == "Z"
            || (zone.len() == 6
                && zone.starts_with(['+', '-'])
                && digits(zone, 1, 2).is_some()
                && zone.as_bytes().get(3) == Some(&b':')
                && digits(zone, 4, 2).is_some());
        let places = [(0, 4), (5, 2), (8, 2), (11, 2), (14, 2), (17, 2)];
        let mut fields = [0; 6];
        for (field, (at, len)) in fields.iter_mut().zip(places) {
            *field = digits(text, at, len)?;
        }
        valid.then_some(Iso { fields, zone })
    }

    /// `gmmktime()` of the fields less the zone's offset.
    pub fn timestamp(&self) -> i64 {
        let [year, month, day, hour, minute, second] = self.fields;
        gmmktime(hour, minute, second, month, day, year) - iso8601_timezone_to_offset(self.zone)
    }
}

/// WordPress's `iso8601_timezone_to_offset()` of `Z` or `+hh:mm`, in seconds:
/// it reads the minutes from the colon on, as 0, so only the hours count.
pub fn iso8601_timezone_to_offset(zone: &str) -> i64 {
    if zone == "Z" {
        return 0;
    }
    let sign = if zone.starts_with('+') { 1 } else { -1 };
    sign * digits(zone, 1, 2).unwrap_or(0) * 3600
}

/// The number at the start of `text`, at most `max` digits, and the rest.
fn number(text: &str, max: usize) -> Option<(i64, &str)> {
    let len = text.bytes().take_while(u8::is_ascii_digit).count().min(max);
    let (head, rest) = text.split_at(len);
    Some((head.parse().ok()?, rest))
}

/// `strtotime( $text )` in UTC for the forms the host's date functions read:
/// `@seconds`, `YYYY-MM-DD` and `YYYY-MM-DD[T ]HH:MM[:SS[.fraction]]`, with an
/// optional `Z`, `UTC`, `GMT` or `+hh[:]mm`. Other forms answer none.
pub fn strtotime(text: &str) -> Option<i64> {
    let text = text.trim_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    if let Some(seconds) = text.strip_prefix('@') {
        return at_seconds(seconds);
    }
    let (year, rest) = number(text, 4).filter(|(_, rest)| text.len() - rest.len() == 4)?;
    let (month, rest) = number(rest.strip_prefix('-')?, 2)?;
    let (day, rest) = number(rest.strip_prefix('-')?, 2)?;
    if month > 12 || day > 31 {
        return None;
    }
    let (mut hour, mut minute, mut second, mut offset) = (0, 0, 0, 0);
    if !rest.is_empty() {
        let rest = rest.strip_prefix(['T', 't', ' '])?;
        let (h, rest) = number(rest, 2)?;
        let (m, mut rest) = number(rest.strip_prefix(':')?, 2)?;
        (hour, minute) = (h, m);
        if let Some(after) = rest.strip_prefix(':') {
            let (s, after) = number(after, 2)?;
            second = s;
            rest = after;
            if let Some(fraction) = rest.strip_prefix('.') {
                let len = fraction.bytes().take_while(u8::is_ascii_digit).count();
                rest = fraction.split_at(len).1;
            }
        }
        if hour > 24 || minute > 59 || second > 60 {
            return None;
        }
        offset = zone(rest.trim_start_matches(' '))?;
    }
    Some(utc_seconds(hour, minute, second, month, day, year) - offset)
}

/// A zone suffix in seconds; none for text that is not one.
fn zone(text: &str) -> Option<i64> {
    if matches!(text, "" | "Z" | "z" | "UTC" | "utc" | "GMT" | "gmt") {
        return Some(0);
    }
    let sign = match text.chars().next() {
        Some('+') => 1,
        Some('-') => -1,
        _ => return None,
    };
    let (hours, rest) = number(text.split_at(1).1, 2)?;
    let minutes = match rest.strip_prefix(':').unwrap_or(rest) {
        "" => 0,
        rest => {
            number(rest, 2)
                .filter(|(_, tail)| tail.is_empty() && rest.len() == 2)?
                .0
        }
    };
    (hours <= 24 && minutes <= 59).then_some(sign * (hours * 3600 + minutes * 60))
}

/// `new DateTime( "@$text" )`'s seconds: an optional minus, digits and a
/// fraction of at most six digits.
pub(crate) fn at_seconds(text: &str) -> Option<i64> {
    let text = text.trim_end_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (negative, digits) = text
        .strip_prefix('-')
        .map_or((false, text), |rest| (true, rest));
    let (whole, rest) = number(digits, 18)?;
    let fraction = match rest.strip_prefix('.') {
        Some(fraction) => ((1..=6).contains(&fraction.len())
            && fraction.bytes().all(|b| b.is_ascii_digit()))
        .then_some(fraction)?,
        None if rest.is_empty() => "",
        None => return None,
    };
    let seconds = if negative { -whole } else { whole };
    Some(seconds - i64::from(negative && fraction.bytes().any(|b| b != b'0')))
}

/// `wc_string_to_timestamp( $text )`: none where `strtotime()` answers false.
pub fn wc_string_to_timestamp(text: &str) -> Option<i64> {
    strtotime(text)
}

/// `wc_string_to_datetime( $text )`.
pub fn wc_string_to_datetime(text: &str) -> Result<WcDateTime, SdkError> {
    let timestamp = match Iso::parse(text) {
        Some(iso) => iso.timestamp(),
        None => {
            let local = gmdate("Y-m-d H:i:s", wc_string_to_timestamp(text).unwrap_or(0));
            let utc = dates::get_gmt_from_date(&local, "Y-m-d H:i:s")?;
            wc_string_to_timestamp(&utc)
                .ok_or_else(|| SdkError::Failed(format!("{utc:?} is no date")))?
        }
    };
    WcDateTime::at(timestamp)
}

/// What `set_date_prop()` does with a value.
#[derive(Debug, PartialEq, Eq)]
pub enum DateInput {
    /// The property is emptied.
    Cleared,
    /// The property is this moment.
    Set(WcDateTime),
    /// The value is no date: PHP's `try` swallows the error and sets nothing.
    Ignored,
}

/// The seconds of a numeric value, as `"@{$value}"` reads them.
fn numeric_seconds(value: &Prop) -> Option<Option<i64>> {
    match value {
        Prop::Int(n) => Some(Some(*n)),
        Prop::Float(f) => Some(float_seconds(*f)),
        Prop::Text(text) => is_numeric(text).then(|| at_seconds(text)),
        _ => None,
    }
}

/// A float as PHP prints it with `precision` 14: `%.14G`, an exponent from
/// 1.0E+14 and below 0.0001.
pub fn float_text(f: f64) -> String {
    if f.is_nan() {
        return "NAN".into();
    }
    if f.is_infinite() {
        return (if f.is_sign_negative() { "-INF" } else { "INF" }).into();
    }
    if f == 0.0 {
        return (if f.is_sign_negative() { "-0" } else { "0" }).into();
    }
    let sci = format!("{f:.13e}");
    let (mantissa, exponent) = sci.split_once('e').unwrap_or((&sci, "0"));
    let exponent: i32 = exponent.parse().unwrap_or(0);
    if !(-5 < exponent && exponent < 14) {
        let mantissa = mantissa.trim_end_matches('0');
        let mantissa = if mantissa.ends_with('.') {
            format!("{mantissa}0")
        } else {
            mantissa.into()
        };
        return format!(
            "{mantissa}E{}{}",
            if exponent < 0 { '-' } else { '+' },
            exponent.abs()
        );
    }
    let places = usize::try_from(13 - exponent).unwrap_or(0);
    let fixed = format!("{f:.places$}");
    match fixed.contains('.') {
        true => fixed.trim_end_matches('0').trim_end_matches('.').into(),
        false => fixed,
    }
}

/// A float read as seconds through its text.
fn float_seconds(f: f64) -> Option<i64> {
    at_seconds(&float_text(f))
}

/// PHP's `is_numeric()` of a string: white space, a sign, digits with a
/// fraction or exponent, white space.
pub(crate) fn is_numeric(text: &str) -> bool {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let text = text.trim_end_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let text = text.strip_prefix(['+', '-']).unwrap_or(text);
    let (mantissa, exponent) = match text.find(['e', 'E']) {
        Some(at) => (text.get(..at).unwrap_or(""), text.get(at + 1..)),
        None => (text, None),
    };
    let (whole, fraction) = mantissa.split_once('.').unwrap_or((mantissa, ""));
    let all = |part: &str| part.bytes().all(|b| b.is_ascii_digit());
    let exponent_ok = exponent.is_none_or(|e| {
        let e = e.strip_prefix(['+', '-']).unwrap_or(e);
        !e.is_empty() && all(e)
    });
    all(whole) && all(fraction) && !(whole.is_empty() && fraction.is_empty()) && exponent_ok
}

/// `set_date_prop()`'s reading of `value`.
pub fn read_date_prop(value: &Prop) -> Result<DateInput, SdkError> {
    if value.is_empty() || matches!(value, Prop::Text(text) if text == "0000-00-00 00:00:00") {
        return Ok(DateInput::Cleared);
    }
    if let Prop::Date(date) = value {
        return WcDateTime::at(date.timestamp).map(DateInput::Set);
    }
    if let Some(seconds) = numeric_seconds(value) {
        return seconds.map_or(Ok(DateInput::Ignored), |at| {
            WcDateTime::at(at).map(DateInput::Set)
        });
    }
    match value {
        Prop::Text(text) => wc_string_to_datetime(text).map(DateInput::Set),
        _ => Ok(DateInput::Ignored),
    }
}
