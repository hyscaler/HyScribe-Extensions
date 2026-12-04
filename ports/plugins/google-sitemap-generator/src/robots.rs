// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's part of the virtual robots.txt: `filter_robots()` fencing
//! every group of a site that discourages search engines, and the sitemap
//! lines `do_robots()` prints after core's.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::Value;

use crate::settings::Settings;

/// `gsg_is_discouraged()`: the site's `blog_public` is `0`.
pub fn discouraged(public: &Value) -> bool {
    match public {
        Value::Bool(on) => !on,
        Value::Null => false,
        Value::Int(n) => *n == 0,
        Value::Float(n) => *n == 0.0,
        Value::Text(text) => text.trim_matches(PHP_TRIM) == "0",
        Value::Json(_) => false,
    }
}

const PHP_TRIM: &[char] = &[' ', '\t', '\n', '\r', '\0', '\x0B'];

/// `\s` of PCRE.
fn space(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\r' | '\x0B' | '\x0C')
}

/// `preg_match( '/^name:/i' )`, giving what follows.
fn after<'a>(line: &'a str, name: &str) -> Option<&'a str> {
    let head = line
        .get(..name.len())
        .filter(|h| h.eq_ignore_ascii_case(name))?;
    line.get(head.len()..)
}

#[derive(Default)]
struct Group {
    run_end: usize,
    blocked: bool,
    wildcard: bool,
    allows_all: bool,
    has_disallow: bool,
    empty_disallow: bool,
    allow_root: Vec<usize>,
}

/// `/^allow:\s*(?:\/|\/?\*[*$]*)\s*$/i` of what follows `allow:`.
fn allows_root(rest: &str) -> bool {
    let rest = rest.trim_start_matches(space);
    let star = rest.strip_prefix('/').unwrap_or(rest);
    rest == "/"
        || star
            .strip_prefix('*')
            .is_some_and(|tail| tail.chars().all(|c| c == '*' || c == '$'))
}

/// `gsg_fence_all_groups()`: `line` after each group's user agents, the
/// groups' allow-all lines removed, a wildcard group added when none is.
pub fn fence(output: &str, line: &str) -> String {
    let output = output.replace("\r\n", "\n").replace('\r', "\n");
    let mut lines: Vec<String> = output.split('\n').map(String::from).collect();
    let mut groups: Vec<Group> = Vec::new();
    let mut in_run = false;
    for (index, raw) in lines.iter().enumerate() {
        let code = raw.split('#').next().unwrap_or_default();
        let trimmed = code.trim_matches(PHP_TRIM);
        if trimmed.is_empty() {
            continue;
        }
        if let Some(agent) = after(trimmed, "user-agent:") {
            if !in_run {
                groups.push(Group::default());
                in_run = true;
            }
            groups.last_mut().into_iter().for_each(|group| {
                group.wildcard |= agent.trim_matches(space) == "*";
                group.run_end = index;
            });
            continue;
        }
        in_run = false;
        let Some(group) = groups.last_mut() else {
            continue;
        };
        if let Some(rest) = after(trimmed, "disallow:") {
            let rest = rest.trim_start_matches(space);
            if rest == "/" {
                group.blocked = true;
                group.has_disallow = true;
                continue;
            }
            group.has_disallow |= !rest.is_empty();
            group.empty_disallow |= rest.is_empty();
            continue;
        }
        if after(trimmed, "allow:").is_some_and(allows_root) {
            group.allow_root.push(index);
            group.allows_all = true;
        }
    }
    for group in groups.iter_mut().rev() {
        let exception = (group.allows_all || group.empty_disallow) && !group.has_disallow;
        if !group.wildcard && exception {
            continue;
        }
        let fencing = !group.blocked;
        if group.wildcard || fencing {
            group.allow_root.sort_unstable_by(|a, b| b.cmp(a));
            for at in &group.allow_root {
                lines.remove(*at);
            }
        }
        if fencing {
            lines.insert(group.run_end + 1, line.to_string());
        }
    }
    if !groups.iter().any(|g| g.wildcard) {
        if lines.last().is_some_and(String::is_empty) {
            lines.pop();
        }
        lines.extend([
            "".into(),
            "User-agent: *".into(),
            line.to_string(),
            "".into(),
        ]);
    }
    lines.join("\n")
}

/// `do_robots()`'s lines: the sitemap and, when `sm_b_html` is on, its page.
pub fn sitemap_lines(settings: &Settings, home: &str, esc_url: impl Fn(&str) -> String) -> String {
    let home = home.trim_end_matches('/');
    let (xml, html) = if settings.name.is_empty() || settings.name == "0" {
        (
            format!("{home}/sitemap.xml"),
            format!("{home}/sitemap.html"),
        )
    } else {
        (
            format!("{home}/{}.xml", settings.name),
            format!("{home}/{}.html", settings.name),
        )
    };
    let mut out = format!("\nSitemap: {}\n", esc_url(&xml));
    if settings.html {
        out.push_str(&format!("Sitemap: {}\n", esc_url(&html)));
    }
    out
}

/// The `robots_txt` answer: the fence when hooked and the site is discouraged, then
/// the plugin's lines, as `filter_robots()` and `do_robots()` give them.
pub fn filter(
    output: &str,
    public: &Value,
    settings: &Settings,
    home: &str,
    esc_url: impl Fn(&str) -> String,
) -> String {
    let fenced = if settings.fence && discouraged(public) {
        fence(output, "Disallow: /")
    } else {
        output.to_string()
    };
    fenced + &sitemap_lines(settings, home, esc_url)
}

#[cfg(test)]
mod tests;
