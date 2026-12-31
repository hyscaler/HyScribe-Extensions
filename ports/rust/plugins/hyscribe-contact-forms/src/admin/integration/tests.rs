// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Case, Golden, integration, same};

/// The site of a case, its services read from the case's option.
fn site(case: &Case, state: &Json) -> Golden {
    let mut site = Golden::new(case);
    site.services = Services::of(state, &mut |_, value| value);
    site
}

/// PHP's page without the secrets' hidden fields, which the port leaves
/// out.
fn without_secret(php: &str) -> String {
    let mut out = String::new();
    let mut rest = php;
    while let Some(at) = rest.find("<input type=\"hidden\" value=\"") {
        let end = at + rest.get(at..).unwrap().find("/>").unwrap() + 2;
        let input = rest.get(at..end).unwrap();
        out.push_str(rest.get(..at).unwrap());
        if !input.contains("id=\"secret\"") {
            out.push_str(input);
        }
        rest = rest.get(end..).unwrap();
    }
    out.push_str(rest);
    out
}

/// `serialize()` of the option as `update_option()` stores it.
fn serialize(json: &Json) -> String {
    let string = |text: &str| format!("s:{}:\"{text}\";", text.len());
    match json {
        Json::Null => "N;".into(),
        Json::Bool(bit) => format!("b:{};", u8::from(*bit)),
        Json::Number(number) => format!("i:{number};"),
        Json::Text(text) => string(text),
        Json::List(items) => {
            let items = items.iter().enumerate();
            let parts: String = items
                .map(|(at, item)| format!("i:{at};{}", serialize(item)))
                .collect();
            format!("a:{}:{{{parts}}}", json.items().len())
        }
        Json::Map(entries) => {
            let parts: String = entries
                .iter()
                .map(|(key, value)| format!("{}{}", string(key), serialize(value)))
                .collect();
            format!("a:{}:{{{parts}}}", entries.len())
        }
    }
}

#[test]
fn the_page_is_php_s_in_each_state() {
    let cases = integration().into_iter();
    let pages = cases.filter(|(case, _)| case.page == SLUG && case.posted == "[]");
    let mut seen = 0;
    for (case, state) in pages.filter(|(case, _)| case.user == 1) {
        let site = site(&case, &state);
        let printed = site.masked(&page(&site).unwrap());
        same(&printed, &without_secret(&case.answer), &case.name);
        seen += 1;
    }
    assert_eq!(seen, 39);
}

#[test]
fn other_screens_carry_the_services_warnings() {
    let cases = integration().into_iter();
    let others = cases.filter(|(case, _)| case.page != SLUG);
    let mut seen = 0;
    for (case, state) in others {
        let site = site(&case, &state);
        let here = Here::new(&site).unwrap();
        let printed = notices(&site, &here, &case.page, "", None);
        let ours = [
            "removal of the Constant Contact integration",
            "Attention reCAPTCHA users",
            "API keys for reCAPTCHA v3",
        ];
        for text in ours {
            let php = case.answer.contains(text);
            assert_eq!(printed.contains(text), php, "{} {text}", case.name);
        }
        let warnings = printed.split("<div class=\"notice notice-warning\">");
        for warning in warnings.filter(|part| ours.iter().any(|text| part.contains(text))) {
            assert!(case.answer.contains(warning), "{}", case.name);
        }
        seen += 1;
    }
    assert_eq!(seen, 5);
}

#[test]
fn saves_store_the_option_as_php_stores_it() {
    let cases = integration().into_iter();
    let saves = cases.filter(|(case, _)| case.posted != "[]" && case.user == 1);
    let mut seen = 0;
    for (case, state) in saves {
        let site = site(&case, &state);
        let php = Json::parse(&case.answer).unwrap();
        let mut option = state.clone();
        let plan = match load(&site).unwrap().unwrap() {
            Plan::Update(entries, then) => {
                option = update(option, entries);
                *then
            }
            plan => plan,
        };
        match plan {
            Plan::Redirect(url) => {
                let url = Some(Json::Text(url));
                assert_eq!(php.get("redirect"), url.as_ref(), "{}", case.name);
            }
            Plan::Die(message, status) => {
                let message = Some(Json::Text(message));
                assert_eq!(php.get("die"), message.as_ref(), "{}", case.name);
                assert_eq!(php.get("status").unwrap().string(), status.to_string());
            }
            _ => panic!("{}", case.name),
        }
        let stored = crate::tests::unhex(&php.get("option").unwrap().string());
        assert_eq!(serialize(&option), stored, "{}", case.name);
        seen += 1;
    }
    assert_eq!(seen, 23);
}

#[test]
fn what_the_port_does_not_set_up_ends_the_request() {
    let (mut case, state) = integration().into_iter().next().unwrap();
    case.page = SLUG.into();
    let unported = [
        ("sendinblue", "Brevo"),
        ("stripe", "Stripe"),
        ("constant_contact", "Constant Contact"),
    ];
    for (service, title) in unported {
        case.query = format!("service={service}&action=setup");
        let plan = load(&site(&case, &state)).unwrap();
        let text = format!("Setting up {title} is not part of this port.");
        assert!(
            matches!(plan, Some(Plan::Die(die, 501)) if die == text),
            "{service}"
        );
    }
    let nothing = [
        "",
        "service=akismet&action=setup",
        "service=recaptcha",
        "service=recaptcha&action=setup",
    ];
    for query in nothing {
        case.query = query.into();
        assert!(load(&site(&case, &state)).unwrap().is_none(), "{query}");
    }
    case.query = "service=recaptcha&action=setup".into();
    let mut bad = site(&case, &state);
    bad.admin = "http://127.0.0.1:8081/wp-admin/admin.php?x[]=1".into();
    bad.posted = Json::parse("{\"_wpnonce\":\"%nonce:wpcf7-recaptcha-setup%\"}").unwrap();
    assert!(load(&bad).is_err());
    assert!(page(&bad).is_err());
}

#[test]
fn the_option_is_merged_key_by_key() {
    let given = Json::Text("not an array".into());
    let entries = Vec::from([(String::from("turnstile"), Json::Null)]);
    assert_eq!(update(given, entries).encode(), "{\"turnstile\":null}");
    let list = Json::List(Vec::from([Json::Null, Json::Bool(true)]));
    assert_eq!(serialize(&list), "a:2:{i:0;N;i:1;b:1;}");
    assert_eq!(serialize(&Json::Number("7".into())), "i:7;");
}

#[test]
fn stripe_offers_its_setup_over_https() {
    let (mut case, state) = integration().into_iter().next().unwrap();
    case.page = SLUG.into();
    case.query = "service=stripe".into();
    let mut site = site(&case, &state);
    site.admin = "https://127.0.0.1:8081/wp-admin/admin.php".into();
    let printed = page(&site).unwrap();
    assert!(printed.contains("service=stripe&#038;action=setup\" class=\"button\""));
    assert!(!printed.contains("HTTPS-enabled"));
}

#[test]
fn each_service_answers_its_own_messages() {
    let error = |text: &str| notice("error", text);
    let brevo = "<strong>Error</strong>: You have not been authenticated. Make sure the provided API key is correct.";
    assert_eq!(Brevo.admin_notice("unauthorized"), error(brevo));
    let invalid = "<strong>Error</strong>: Invalid key values.";
    assert_eq!(Brevo.admin_notice("invalid"), error(invalid));
    let cleared = notice("success", "API configuration cleared.");
    assert_eq!(ConstantContact.admin_notice("reset"), cleared);
    assert_eq!(ConstantContact.admin_notice("success"), "");
    assert_eq!(Recaptcha.admin_notice("unauthorized"), "");
}

#[test]
fn global_keys_offer_no_reset() {
    let (mut case, state) = integration().into_iter().next().unwrap();
    case.page = SLUG.into();
    case.query = "service=recaptcha&action=setup".into();
    let mut site = site(&case, &state);
    let keys = Keys {
        sitekey: "test-global-site-key".into(),
        secret: "test-global-secret".into(),
    };
    site.services.recaptcha = Some(keys);
    site.services.recaptcha_global = true;
    let printed = page(&site).unwrap();
    assert!(printed.contains("test**********cret") && !printed.contains("Remove Keys"));
    assert!(!printed.contains("test-global-secret"));
}
