// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{Fake, hex, rows, sha256};

/// What the oracle answered for a page case: the page, or its `wp_die()`.
fn answered(fake: &Fake) -> String {
    match load(fake) {
        Load::Show => page(fake),
        Load::Die(message, title, status) => {
            let mut died = Val::Arr(Vec::new());
            died.set("die", Val::Str(message));
            died.set("title", Val::Str(title));
            died.set("status", Val::Int(i64::from(status)));
            died.json()
        }
        other => unreachable!("{other:?}"),
    }
}

#[test]
fn pages_print_as_php_prints_them() {
    let cases = rows("page.tsv", "page");
    assert_eq!(cases.len(), 24);
    for case in cases {
        let (name, query) = (&case[0], hex(&case[1]));
        let posted = Val::parse_json(&hex(&case[2])).unwrap();
        let mut fake = Fake::new().at(&query).posting(&posted);
        fake.variant = case[3].clone();
        let php = hex(&case[4]);
        let ours = answered(&fake);
        if ours != php {
            let at = ours
                .bytes()
                .zip(php.bytes())
                .take_while(|(a, b)| a == b)
                .count();
            let from = at.saturating_sub(200);
            panic!(
                "{name} differs at {at}:\nours {:?}\nphp  {:?}",
                ours.get(from..(at + 200).min(ours.len())),
                php.get(from..(at + 200).min(php.len()))
            );
        }
        let form = posted_form(&query);
        if form != 7001 {
            let after = Val::parse_json(&hex(&case[5])).unwrap();
            let expected: Vec<Vec<String>> = after
                .entries()
                .iter()
                .map(|(_, row)| row.entries().iter().map(|(_, c)| c.text()).collect())
                .collect();
            let ours: Vec<Vec<String>> = fake
                .rows_of(form)
                .into_iter()
                .map(|e| {
                    let value: String = e.value.bytes().map(|b| format!("{b:02x}")).collect();
                    vec![e.id.to_string(), e.form.to_string(), value, e.date]
                })
                .collect();
            assert_eq!(ours, expected, "{name}");
        }
    }
}

fn posted_form(query: &str) -> u64 {
    let fid = query.split('&').find_map(|pair| pair.strip_prefix("fid="));
    fid.map_or(0, |fid| fid.parse().unwrap())
}

#[test]
fn views_follow_fid_and_ufid_as_php_reads_them() {
    let view_of = |query: &str| view(&Fake::new().at(query));
    assert_eq!(view_of("page=x"), View::Forms);
    assert_eq!(view_of("fid=0&ufid=3"), View::Forms);
    assert_eq!(view_of("fid=7002&ufid="), View::Entries(7002));
    assert_eq!(view_of("fid=7002&ufid=0"), View::Entries(7002));
    assert_eq!(view_of("fid=7002&ufid=abc"), View::Forms);
    assert_eq!(view_of("fid= 12x&ufid=-3"), View::Details(12, -3));
}

#[test]
fn details_of_a_wrong_entry_die() {
    for query in [
        "fid=-7002&ufid=106",
        "fid=7002&ufid=-106",
        "fid=7002&ufid=999",
    ] {
        let fake = Fake::new().at(query);
        assert_eq!(load(&fake), die("Not valid contact form"), "{query}");
        assert_eq!(page(&fake), "", "{query}");
    }
}

#[test]
fn a_user_without_the_capability_cannot_act() {
    let mut fake = Fake::new().at("fid=7002");
    fake.capable = false;
    assert_eq!(load(&fake), die(NOT_ALLOWED));
    let mut fake = Fake::new().at("fid=7002&csv=1&nonce=%25nonce%3Adnonce%25");
    fake.capable = false;
    assert_eq!(load(&fake), die(NOT_ALLOWED));
}

#[test]
fn an_export_needs_its_nonce() {
    let fake = Fake::new().at("fid=7002&csv=true&nonce=bad");
    assert_eq!(load(&fake), die("Invalid nonce..!!"));
    for query in ["fid=7002&csv=0&nonce=bad", "fid=7002&csv=true"] {
        assert_eq!(load(&Fake::new().at(query)), Load::Show, "{query}");
    }
    let fake = Fake::new().at("fid=7002&csv=true&nonce=%25nonce%3Adnonce%25");
    assert!(matches!(load(&fake), Load::Serve(..)));
}

const STEP_QUERY: &str = "page=cfdb7-list&fid=7103&csv=true&nonce=%25nonce%3Adnonce%25";

/// An export's later requests check the nonce and the capability again,
/// and show its progress only when both pass.
#[test]
fn every_request_of_an_export_is_checked() {
    let fake = Fake::batches().at(STEP_QUERY);
    assert!(!page(&fake).contains("Preparing your export"));
    let Load::Redirect(location) = load(&fake) else {
        panic!("not sent on");
    };
    let token = location.rsplit("&export=").next().unwrap().to_string();
    let step = format!("{STEP_QUERY}&export={token}");
    let fake = fake.at(&step);
    assert_eq!(load(&fake), Load::Show);
    assert!(page(&fake).contains("Preparing your export"));
    let bad = step.replace("%25nonce%3Adnonce%25", "bad");
    let fake = fake.at(&bad);
    assert_eq!(load(&fake), die("Invalid nonce..!!"));
    assert!(!page(&fake).contains("Preparing your export"));
    let mut fake = fake.at(&step);
    fake.capable = false;
    assert_eq!(load(&fake), die(NOT_ALLOWED));
    assert!(!page(&fake).contains("Preparing your export"));
    fake.capable = true;
    let fake = fake.at(&step.replace("csv=true", "csv=0"));
    assert!(!page(&fake).contains("Preparing your export"));
    let fake = fake.at(&step.replace("&nonce=%25nonce%3Adnonce%25", ""));
    assert!(!page(&fake).contains("Preparing your export"));
    let other = fake.at(&step.replace("fid=7103", "fid=7102"));
    assert_eq!(load(&other), crate::csv::expired());
    let fake = other.at(&step);
    let mut answer = load(&fake);
    while answer == Load::Show {
        answer = load(&fake);
    }
    assert_eq!(
        answer,
        Load::Serve(
            format!("cfdb7_exports/{token}.csv"),
            "cfdb7-2026-12-19.csv".into()
        )
    );
    assert_eq!(load(&fake), crate::csv::expired());
    assert!(page(&fake).contains("This export has finished or expired."));
}

/// `fe_bpage_cases()`, whose entries in date order are left out: entries
/// of the same date come in the database's own order there.
const BATCH_PAGES: [&str; 7] = [
    "page=cfdb7-list.php",
    "page=cfdb7-list.php&paged=2",
    "page=cfdb7-list.php&fid=7103",
    "page=cfdb7-list.php&fid=7103&paged=100",
    "page=cfdb7-list.php&fid=7103&paged=200",
    "page=cfdb7-list.php&fid=7103&s=Person+1999",
    "page=cfdb7-list.php&fid=7103&s=beta&paged=3",
];

#[test]
fn batch_pages_print_as_php_prints_them() {
    let cases = rows("batches.tsv", "bpage");
    assert_eq!(cases.len(), 11);
    for (case, query) in cases.iter().zip(BATCH_PAGES) {
        let fake = Fake::batches().at(query);
        let ours = page(&fake);
        assert_eq!(sha256(ours.as_bytes()), case[1], "{query}");
    }
}

#[test]
fn a_filter_action_or_an_unknown_one_changes_nothing() {
    let before = Fake::new().rows_of(7002);
    let posted = Val::parse_json(
        r#"{"action":"read","filter_action":"Filter","contact_form":["106"],"_wpnonce":"bad"}"#,
    );
    let fake = Fake::new().at("fid=7002").posting(&posted.unwrap());
    assert_eq!(load(&fake), Load::Show);
    assert_eq!(fake.rows_of(7002), before);
    let posted = Val::parse_json(
        r#"{"action":"archive","contact_form":["106","5000","x"],"_wpnonce":"%nonce:bulk-contact_forms%"}"#,
    );
    let fake = Fake::new().at("fid=7002").posting(&posted.unwrap());
    assert_eq!(load(&fake), Load::Show);
    assert_eq!(fake.rows_of(7002), before);
}

#[test]
fn an_entry_that_cannot_be_read_is_never_written() {
    let fake = Fake::new().at("fid=7002&ufid=106");
    fake.set_value(106, "O:8:\"stdClass\":0:{}");
    let posted = Val::parse_json(
        r#"{"action":"read","contact_form":["106"],"_wpnonce":"%nonce:bulk-contact_forms%"}"#,
    );
    let bulk = Fake::new().at("fid=7002").posting(&posted.unwrap());
    bulk.set_value(106, "O:8:\"stdClass\":0:{}");
    assert_eq!(load(&bulk), Load::Show);
    assert_eq!(
        bulk.entry(None, 106).unwrap().value,
        "O:8:\"stdClass\":0:{}"
    );
    assert!(page(&fake).contains("<p></span>2026-11-01 08:30:00</p>"));
    assert_eq!(
        fake.entry(None, 106).unwrap().value,
        "O:8:\"stdClass\":0:{}"
    );
}

#[test]
fn details_fire_their_actions_with_the_form() {
    let fake = Fake::new().at("fid=7002&ufid=106");
    page(&fake);
    let fired: Vec<(String, Vec<Val>)> = fake.fired.take();
    let names: Vec<&str> = fired.iter().map(|(hook, _)| hook.as_str()).collect();
    assert_eq!(
        names,
        [
            "cfdb7_before_formdetails_title",
            "cfdb7_after_formdetails_title",
            "cfdb7_after_formdetails"
        ]
    );
    assert!(fired.iter().all(|(_, args)| args == &[Val::Int(7002)]));
}

#[test]
fn the_export_button_fires_its_action_above_and_below() {
    let fake = Fake::new().at("fid=7002");
    page(&fake);
    let fired = fake.fired.take();
    assert_eq!(fired.len(), 2);
    assert!(
        fired
            .iter()
            .all(|(hook, _)| hook == "cfdb7_after_export_button")
    );
}

#[test]
fn a_long_value_is_cut_at_a_whole_character() {
    let fake = Fake::new().at("fid=7002");
    let mut value = Val::Arr(Vec::new());
    value.set("your-name", Val::Str("é".repeat(80)));
    fake.set_value(109, &value.serialize());
    let page = page(&fake);
    let cut = format!("ufid=109>{}...</a>", "é".repeat(75));
    assert!(page.contains(&cut), "{page}");
}

#[test]
fn an_edit_action_is_hidden_without_scripts() {
    let mut fake = Fake::new().at("fid=7002");
    fake.variant = "edit".into();
    let [top, bottom] = bulk_actions(&fake);
    let edit = "\t<option value=\"edit\" class=\"hide-if-no-js\">Edit</option>\n";
    assert!(top.contains(edit) && bottom.contains("name=\"action2\""));
    fake.variant = "none".into();
    assert_eq!(bulk_actions(&fake), [String::new(), String::new()]);
}

#[test]
fn a_form_id_field_is_hidden_and_a_posts_field_numeric() {
    let page = page(&Fake::odd());
    assert!(page.contains("<span class=\"displaying-num\">1 item</span>"));
    assert!(
        page.contains("manage-column column-form_id hidden"),
        "{page}"
    );
    assert!(page.contains("manage-column column-posts num"), "{page}");
    let cell = "class='form_id column-form_id has-row-actions column-primary hidden'";
    assert!(page.contains(cell), "{page}");
}

#[test]
fn the_links_follow_the_slug_the_page_was_asked_by() {
    for slug in [SLUG, PLAIN_SLUG] {
        let other = if slug == SLUG { PLAIN_SLUG } else { SLUG };
        for query in ["", "&fid=7002"] {
            let page = page(&Fake::new().at(&format!("page={slug}{query}")));
            let linked = format!("href=admin.php?page={slug}&fid=");
            assert!(page.contains(&linked), "{slug}{query}: {page}");
            let wrong = format!("page={other}&");
            assert!(!page.contains(&wrong), "{slug}{query}: {page}");
        }
    }
}

#[test]
fn a_negative_form_lists_nothing() {
    let page = page(&Fake::new().at("page=cfdb7-list.php&fid=-5"));
    assert!(page.contains("class=\"no-items\""), "{page}");
}

#[test]
fn a_value_of_150_bytes_is_not_cut() {
    let fake = Fake::new().at("fid=7002");
    let mut value = Val::Arr(Vec::new());
    value.set("your-name", Val::Str("a".repeat(150)));
    fake.set_value(109, &value.serialize());
    let page = page(&fake);
    assert!(
        page.contains(&format!("ufid=109>{}</a>", "a".repeat(150))),
        "{page}"
    );
}
