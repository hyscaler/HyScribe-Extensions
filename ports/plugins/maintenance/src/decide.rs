// SPDX-License-Identifier: AGPL-3.0-or-later

//! `MTNC::load_maintenance_page()`: whether a request gets the maintenance
//! page, from the option and the request.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::json::Json;

/// What the decision reads of the request.
pub struct Request<'a> {
    /// `get_home_url()`.
    pub home: &'a str,
    /// `site_url()`.
    pub siteurl: &'a str,
    /// `$_SERVER['REQUEST_URI']`.
    pub uri: &'a str,
    /// `$_SERVER['REMOTE_ADDR']`, empty when unset.
    pub ip: &'a str,
    /// `$_SERVER['HTTP_USER_AGENT']`.
    pub agent: &'a str,
    /// `is_user_logged_in()`.
    pub logged_in: bool,
    /// `isset( $_GET['maintenance-preview'] )`.
    pub preview: bool,
    /// `isset( $_GET['mainwpsignature'] )`.
    pub mainwp: bool,
}

/// The crawlers `check_referrer()` looks for in the user agent.
const CRAWLERS: [&str; 24] = [
    "AbachoBOT",
    "Acoon",
    "AcoiRobot",
    "adidxbot",
    "Altavista",
    "Scooter",
    "ASPSeek",
    "Atomz",
    "bingbot",
    "BingPreview",
    "CrocCrawler",
    "Dumbot",
    "eStyle",
    "FAST-WebCrawler",
    "GeonaBot",
    "Gigabot",
    "Googlebot",
    "IDBot",
    "Lycos",
    "msnbot",
    "MSRBOT",
    "Rambler",
    "Scrubby",
    "Yahoo",
];

/// `MTNC::slashit()`.
pub(crate) fn slashit(url: &str) -> String {
    // `substr( $url, -4, 1 )`, which starts at the first byte of a shorter string.
    let fourth_last = url.as_bytes().get(url.len().saturating_sub(4));
    let mut url = String::from(url);
    if !url.contains('?') && fourth_last != Some(&b'.') {
        url = String::from(url.trim_end_matches(['/', '\\']));
        url.push('/');
    }
    if url != "/" {
        url = alloc::format!("/{}", url.trim_start_matches('/'));
    }
    url
}

/// `MTNC::check_referrer()`.
fn crawler(agent: &str) -> bool {
    let agent = agent.to_ascii_lowercase();
    CRAWLERS
        .iter()
        .any(|name| agent.contains(&name.to_ascii_lowercase()))
}

/// The lines of a setting, trimmed: `explode( "\n", $text )`.
fn lines(text: &str) -> Vec<&str> {
    text.split('\n').map(str::trim).collect()
}

/// PHP's truthiness of a filter's answer.
fn truthy(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Int(n) => *n != 0,
        Value::Float(n) => *n != 0.0,
        Value::Text(text) => !text.is_empty() && text != "0",
        Value::Json(json) => json != "[]" && json != "{}",
    }
}

/// PHP's `$value == 1`.
fn is_one(value: &Value) -> bool {
    match value {
        Value::Bool(b) => *b,
        Value::Int(n) => *n == 1,
        Value::Float(n) => *n == 1.0,
        Value::Text(text) => text.trim().parse::<f64>().is_ok_and(|n| n == 1.0),
        Value::Null | Value::Json(_) => false,
    }
}

/// Whether the request gets the page. `force` is `apply_filters(
/// 'mtnc_force_display', $value )`.
pub fn shows(options: &Json, request: &Request, force: impl Fn(Value) -> Value) -> bool {
    let text = |key: &str| options.get(key).map(Json::text).unwrap_or_default();
    let on = options.get("status").is_some_and(Json::is_one)
        || truthy(&force(Value::Bool(false)))
        || request.preview;
    if !on {
        return false;
    }
    let path = request.uri.split(['?', '#']).next().unwrap_or_default();
    let uri = slashit(&path.to_lowercase());
    let server_url = alloc::format!("{}{uri}", request.home);
    let login_url = alloc::format!("{}/wp-login.php", request.siteurl);
    let left_alone = [
        "/wp-login.php",
        "/wp-admin/",
        "/async-upload.php",
        "/upgrade.php",
        "/xmlrpc.php",
    ]
    .iter()
    .any(|part| server_url.contains(part))
        || server_url.contains(&login_url)
        || request.mainwp;
    if left_alone {
        return false;
    }
    let mut show = true;
    let custom = text("custom_login_url");
    if !custom.is_empty()
        && server_url.contains(&alloc::format!("{}{}", request.home, slashit(&custom)))
    {
        show = false;
    }
    if text("excludese") == "1" && crawler(request.agent) {
        show = false;
    }
    if options.get("show_logged_in").is_some_and(Json::is_one) && request.logged_in {
        show = false;
    }
    // PHP lets an unset address match the empty line of an empty list; the port does not.
    if !request.ip.is_empty() && lines(&text("ip_whitelist")).contains(&request.ip) {
        show = false;
    }
    let urls = text("per_url_enable_disable");
    let urls = lines(urls.trim());
    match text("per_url_settings").as_str() {
        "whitelist" if urls.contains(&uri.as_str()) => show = false,
        "blacklist" if !urls.contains(&uri.as_str()) => show = false,
        _ => {}
    }
    is_one(&force(Value::Int(i64::from(show)))) || request.preview
}

#[cfg(test)]
mod tests;
