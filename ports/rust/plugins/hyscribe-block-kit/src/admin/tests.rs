// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings screen against what PHP printed (admin.tsv): each tab of
//! each state with the host's markup PHP printed around the fields, the
//! notices and the boolean sanitizer; then the registrations and what the
//! recording leaves out.

use hyscribe_sdk::Plugin;
use hyscribe_sdk::admin::Piece;
use hyscribe_sdk::test::Host;

use super::*;
use crate::tests::golden;

/// The rows of `kind`, each column after the kind.
fn rows(kind: &str) -> Vec<Vec<String>> {
    golden("admin.tsv")
        .lines()
        .map(|line| line.split('\t').map(String::from).collect::<Vec<_>>())
        .filter(|row| row.first().map(String::as_str) == Some(kind))
        .map(|row| row.into_iter().skip(1).collect())
        .collect()
}

/// A JSON column that holds a string.
fn text_of(column: &str) -> String {
    serde_json::from_str::<String>(column).unwrap()
}

const STATES: [&str; 4] = ["default", "changed", "odd", "zero"];

/// An option row as `get_option()` answers it: the one serialized array
/// of the states as an array, the rest as stored.
fn option_value(raw: String) -> Value {
    match raw.as_str() {
        "a:1:{i:0;s:1:\"1\";}" => Value::Json("[\"1\"]".into()),
        _ => Value::Text(raw),
    }
}

/// `esc_url()` of the screen's URLs: spaces as `%20`, the characters it
/// drops dropped, and `&` and `'` as entities.
fn esc(url: &str) -> String {
    let kept = |c: &char| {
        c.is_ascii_alphanumeric() || "-~+_.?#=!&;,/:%@$|*'()[]\\".contains(*c) || !c.is_ascii()
    };
    let url: String = url.replace(' ', "%20").chars().filter(kept).collect();
    url.replace('&', "&#038;").replace('\'', "&#039;")
}

fn key(name: &str, args: &[Value]) -> String {
    format!("{name}{args:?}")
}

/// The site the recording viewed in `state`, as the administrator.
fn site(state: &str) -> Host<BlockKit> {
    let host = Host::<BlockKit>::new();
    host.init().unwrap();
    let fields = host.state(|s| s.fields.clone());
    host.state(|s| {
        for row in rows("option").into_iter().filter(|row| row[0] == state) {
            s.options
                .insert(text_of(&row[1]), option_value(text_of(&row[2])));
        }
        s.caps.insert("manage_options".into());
        let admin = "%site%/wp-admin/";
        for path in [
            "options-general.php",
            "edit.php?post_type=getwid_template_part",
        ] {
            let args = [Value::from(path), Value::Null];
            s.values.insert(
                key("admin_url", &args),
                Value::from(format!("{admin}{path}")),
            );
        }
        for row in rows("fields").into_iter().filter(|row| row[0] == state) {
            let printed = text_of(&row[2]).into_bytes();
            s.printed
                .insert(format!("settings_fields[getwid_{}]", row[1]), printed);
        }
        for row in rows("sections").into_iter().filter(|row| row[0] == state) {
            let recorded = text_of(&row[2]);
            let mut pieces = Vec::new();
            for (at, part) in recorded.split('\x01').enumerate() {
                if at % 2 == 0 {
                    pieces.push(Piece::Markup(part.as_bytes().to_vec()));
                } else {
                    let field = fields.iter().find(|f| f.id == part).unwrap();
                    pieces.push(Piece::Call((field.callback, "[]".into())));
                }
            }
            s.pieces.insert(format!("getwid_{}", row[1]), pieces);
        }
    });
    let token = host.state(|s| php::string(s.options.get(TOKEN)));
    let (connect, refresh) = token_links(
        "%site%/wp-admin/options-general.php",
        "nonce-getwid_nonce_save_instagram_token",
        &token,
    );
    let mut urls = Vec::from([
        connect,
        refresh,
        "%site%/wp-admin/edit.php?post_type=getwid_template_part".into(),
    ]);
    urls.extend(
        TABS.iter()
            .map(|(id, _)| tab_url("%site%/wp-admin/options-general.php", id)),
    );
    host.state(|s| {
        for url in urls {
            s.values.insert(
                key("esc_url", &[Value::from(url.as_str())]),
                Value::from(esc(&url)),
            );
        }
    });
    host
}

/// The callback `callback` answered, its nonces as the recording masks them.
fn answer(host: &Host<BlockKit>, callback: Callback, get: &str) -> String {
    host.state(|s| s.get = get.into());
    let answered = BlockKit::invoke(callback.into(), Vec::new()).unwrap();
    answered
        .text()
        .unwrap()
        .replace("nonce-getwid_nonce_save_instagram_token", "%nonce%")
}

/// `$_GET` of a query string, as the host hands it over.
fn query_json(query: &str) -> String {
    let mut get = serde_json::Map::new();
    for pair in query.split('&').filter(|pair| !pair.is_empty()) {
        let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
        get.insert(name.into(), serde_json::Value::from(value));
    }
    serde_json::Value::Object(get).to_string()
}

/// The page without the referer `settings_fields()` prints, the request's
/// own address, which the host's markup holds.
fn without_referer(page: &str) -> String {
    let field = "name=\"_wp_http_referer\" value=\"";
    match page.split_once(field) {
        Some((before, after)) => {
            let rest = after.split_once('"').map_or("", |(_, rest)| rest);
            format!("{before}{field}%referer%\"{rest}")
        }
        None => page.into(),
    }
}

/// PHP's page with the port's note under the token field, the one
/// difference the port makes on purpose.
fn with_note(page: &str) -> String {
    let next = "</td></tr><tr><th scope=\"row\">Instagram Cache Timeout</th>";
    page.replacen(next, &format!("{}{next}", token_note()), 1)
}

#[test]
fn every_tab_of_every_state_prints_what_php_printed() {
    let recorded = rows("page");
    assert_eq!(recorded.len(), 24);
    for row in recorded {
        let (state, tab) = (&row[0], &row[1]);
        let host = site(state);
        let mut get = String::from("page=getwid");
        if !tab.is_empty() {
            get.push_str(&format!("&active_tab={tab}"));
        }
        let page = answer(&host, Callback::Page, &query_json(&get));
        let recorded = with_note(&without_referer(&text_of(&row[2])));
        assert_eq!(without_referer(&page), recorded, "{state} {tab}");
    }
}

#[test]
fn the_notices_are_php_s() {
    let recorded = rows("notices");
    assert_eq!(recorded.len(), 20);
    for row in recorded {
        let host = site(&row[0]);
        let query = text_of(&row[1]);
        let notices = answer(&host, Callback::Notices, &query_json(&query));
        assert_eq!(notices, text_of(&row[2]), "{} {query}", row[0]);
    }
}

#[test]
fn the_boolean_settings_are_sanitized_as_rest_sanitize_boolean_does() {
    let recorded = rows("sanitize");
    assert_eq!(recorded.len(), 16);
    for row in recorded {
        let given = match serde_json::from_str::<serde_json::Value>(&row[0]).unwrap() {
            serde_json::Value::Null => Value::Null,
            serde_json::Value::String(text) => Value::Text(text),
            other => Value::Json(other.to_string()),
        };
        let sanitized = BlockKit::invoke(Callback::Sanitize.into(), Vec::from([given]));
        assert_eq!(sanitized, Ok(Value::Bool(row[1] == "true")), "{}", row[0]);
    }
}

#[test]
fn the_screen_registers_getwid_s_page_sections_fields_and_settings() {
    let host = Host::<BlockKit>::new();
    host.init().unwrap();
    host.state(|s| {
        let page = &s.pages[0];
        assert_eq!(
            (
                page.parent.as_deref(),
                page.page_title.as_str(),
                page.menu_title.as_str(),
                page.capability.as_str(),
                page.slug.as_str()
            ),
            (
                Some("options-general.php"),
                "Getwid Settings",
                "Getwid",
                "manage_options",
                "getwid"
            )
        );
        let sections: Vec<(&str, &str, &str)> = s
            .sections
            .iter()
            .map(|section| {
                (
                    section.id.as_str(),
                    section.title.as_str(),
                    section.page.as_str(),
                )
            })
            .collect();
        assert_eq!(
            sections,
            [
                ("getwid_general", "", "getwid_general"),
                (
                    "getwid_contact_from",
                    "Contact Form Settings",
                    "getwid_general"
                ),
                ("getwid_appearance", "", "getwid_appearance"),
                ("getwid_blocks", "", "getwid_blocks"),
                ("getwid_post_templates", "", "getwid_post_templates"),
            ]
        );
        assert_eq!(s.fields.len(), 10);
        assert_eq!(s.settings.len(), 66);
        assert!(s.settings.iter().all(|setting| setting.option != TOKEN));
        let sanitized = s
            .settings
            .iter()
            .filter(|setting| setting.sanitize.is_some());
        assert_eq!(sanitized.count(), 59);
        let blocks = s
            .settings
            .iter()
            .filter(|setting| setting.group == "getwid_blocks");
        assert!(
            blocks
                .clone()
                .all(|setting| setting.args == "{\"type\":\"boolean\"}")
        );
        assert_eq!(blocks.count(), 58);
    });
}

#[test]
fn an_editor_gets_no_page_and_no_token_notice() {
    let host = site("changed");
    host.state(|s| s.caps.clear());
    assert_eq!(answer(&host, Callback::Page, "{\"page\":\"getwid\"}"), "");
    assert_eq!(
        answer(&host, Callback::Notices, "{\"page\":\"getwid\"}"),
        ""
    );
}

#[test]
fn another_extension_s_filter_decides_what_the_blocks_tab_shows() {
    let host = site("default");
    host.add("getwid/blocks/is_disabled", 10, |args| {
        match args.get(1) == Some(&Value::from("getwid/banner")) {
            true => Value::Int(1),
            false => Value::from("1 "),
        }
    });
    let field = answer(&host, Callback::Blocks, "");
    assert!(field.contains("Total: 40, Disabled: 58"));
    assert_eq!(field.matches("checked='checked'").count(), 1);
    assert!(
        field.contains("name=\"getwid/banner::disabled\" value=\"1\"\n\t\t\t\t checked='checked'")
    );
}

#[test]
fn a_query_that_is_not_an_object_asks_for_the_general_tab() {
    let host = site("default");
    let page = answer(&host, Callback::Page, "not json");
    assert!(page.contains("active_tab=general\" class=\"nav-tab nav-tab-active\""));
    assert_eq!(active_tab(Some("blocks")), "blocks");
    assert_eq!(active_tab(None), "general");
}

#[test]
fn arguments_join_a_url_that_has_some() {
    assert_eq!(add_query("/a?x=1", "page=getwid"), "/a?x=1&page=getwid");
    assert_eq!(tab_url("/a", "blocks"), "/a?page=getwid&active_tab=blocks");
}

#[test]
fn a_failing_host_fails_each_callback() {
    let callbacks = [
        Callback::Page,
        Callback::Width,
        Callback::Animation,
        Callback::Token,
        Callback::Timeout,
        Callback::Google,
        Callback::Email,
        Callback::SiteKey,
        Callback::SecretKey,
        Callback::Mailchimp,
        Callback::Blocks,
        Callback::Notices,
    ];
    for call in [
        "options.get",
        "superglobals.get",
        "context.get",
        "admin.settings-fields",
    ] {
        let host = site("changed");
        host.state(|s| {
            s.fails.insert(call);
        });
        let failed = callbacks
            .iter()
            .filter(|callback| BlockKit::invoke((**callback).into(), Vec::new()).is_err())
            .count();
        assert!(failed > 0, "{call}");
    }
    // The page's own URLs, each unserved in turn.
    for url in [
        "edit.php?post_type=getwid_template_part",
        "options-general.php",
    ] {
        let host = site("changed");
        host.state(|s| {
            s.values
                .remove(&key("admin_url", &[Value::from(url), Value::Null]));
        });
        let tab = "{\"active_tab\":\"post_templates\"}";
        host.state(|s| s.get = tab.into());
        assert!(BlockKit::invoke(Callback::Page.into(), Vec::new()).is_err());
    }
    let host = site("changed");
    host.state(|s| s.values.retain(|name, _| !name.starts_with("esc_url")));
    for (callback, get) in [
        (Callback::Page, "{\"active_tab\":\"post_templates\"}"),
        (Callback::Page, ""),
        (Callback::Token, ""),
    ] {
        host.state(|s| s.get = get.into());
        assert!(BlockKit::invoke(callback.into(), Vec::new()).is_err());
    }
}

#[test]
fn a_failing_registration_fails_init() {
    for call in [
        "admin.add-page",
        "admin.add-section",
        "admin.add-field",
        "admin.register-setting",
        "hooks.add",
    ] {
        let host = Host::<BlockKit>::new();
        host.state(|s| {
            s.fails.insert(call);
        });
        assert!(host.init().is_err(), "{call}");
    }
}

#[test]
fn the_refresh_link_needs_a_token_that_is_not_empty() {
    let field = token_field("x", "c", Some("r"));
    assert!(field.contains("Refresh Access Token"));
    assert!(!token_field("0", "c", None).contains("Refresh"));
    assert!(STATES.iter().all(|state| {
        !rows("page")
            .iter()
            .filter(|row| row[0] == *state)
            .count()
            .eq(&0)
    }));
}

#[test]
fn each_read_of_the_screen_may_fail() {
    // The token's notice on its page.
    let host = site("changed");
    host.state(|s| {
        s.fails.insert("options.get");
        s.get = "{\"page\":\"getwid\"}".into();
    });
    assert!(BlockKit::invoke(Callback::Notices.into(), Vec::new()).is_err());
    // The admin email after the recipient.
    let host = site("changed");
    host.state(|s| {
        s.fails.insert("options.get");
    });
    assert!(BlockKit::invoke(Callback::Email.into(), Vec::new()).is_err());
    // The post templates' link alone, and the connect link of no token.
    for (state, url) in [
        (
            "changed",
            "%site%/wp-admin/edit.php?post_type=getwid_template_part",
        ),
        ("default", ""),
    ] {
        let host = site(state);
        host.state(|s| {
            s.values.retain(|name, _| match url {
                "" => !name.starts_with("esc_url"),
                url => *name != key("esc_url", &[Value::from(url)]),
            });
            s.get = "{\"active_tab\":\"post_templates\"}".into();
        });
        let callback = if url.is_empty() {
            Callback::Token
        } else {
            Callback::Page
        };
        assert!(BlockKit::invoke(callback.into(), Vec::new()).is_err());
    }
}
