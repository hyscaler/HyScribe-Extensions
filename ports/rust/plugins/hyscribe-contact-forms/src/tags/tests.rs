// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::form_tag::scan;

fn render(text: &str) -> Markup {
    let tag = scan(text).remove(0);
    Render::default().tag(&tag)
}

#[test]
fn tags_without_a_name_print_nothing() {
    for kind in [
        "text",
        "textarea",
        "select",
        "checkbox",
        "acceptance",
        "number",
        "date",
        "hidden",
        "quiz",
        "count",
        "reflection",
        "output",
        "file",
    ] {
        let tag = FormTag {
            kind: kind.into(),
            basetype: kind.into(),
            ..FormTag::default()
        };
        assert_eq!(Render::default().tag(&tag), Ok(String::new()), "{kind}");
    }
}

#[test]
fn defaults_read_their_sources() {
    let host = Host::<ContactForm7>::new();
    assert!(
        render("[text t default:user_login]")
            .unwrap()
            .contains("value=\"\"")
    );
    host.state(|state| state.user = 2);
    assert!(render("[text t default:user_login]").is_err());
    assert!(
        render("[text t default:post_meta]").is_err() && render("[text t default:Post]").is_err()
    );
    assert!(
        render("[text t default:2 default:get \"a\" \"b\"]")
            .unwrap()
            .contains("value=\"b\"")
    );
    assert!(
        render("[text t default:_ default:9 default:99999999999999999999999 default:x]")
            .unwrap()
            .contains("value=\"\"")
    );
    let mut with_atts = Render::new(BTreeMap::from([("t".into(), "given".into())]));
    let tag = scan("[text t default:shortcode_attr]").remove(0);
    assert!(with_atts.tag(&tag).unwrap().contains("value=\"given\""));
    let tag = scan("[checkbox c default:1_2_1 \"a\" \"b\"]").remove(0);
    let boxes = Render::default().tag(&tag).unwrap();
    assert_eq!(boxes.matches("checked=\"checked\"").count(), 2);
}

#[test]
fn a_default_the_port_cannot_read_refuses_every_control() {
    for kind in [
        "text", "textarea", "select", "checkbox", "radio", "number", "date", "hidden",
    ] {
        assert!(
            render(&format!("[{kind} f default:get]")).is_err(),
            "{kind}"
        );
    }
    assert!(render("[range r min:1 max:9000000000000000]").is_err());
    assert!(render("[date d max:today]").is_err());
    assert!(render("[range r \"30\"]").unwrap().contains("value=\"30\""));
    let sized = render("[select s multiple size \"a\"]").unwrap();
    assert!(sized.contains("size=\"4\" multiple=\"multiple\" name=\"s[]\""));
}

#[test]
fn tabindexes_count_up_from_a_positive_start() {
    let boxes = render("[checkbox c tabindex:99999999999999999999 \"a\" \"b\"]").unwrap();
    assert!(boxes.contains(&format!("tabindex=\"{}\"", i64::MAX)));
    assert_eq!(php_int("-99999999999999999999"), i64::MIN);
}

#[test]
fn ranges_take_php_s_midpoint() {
    assert_eq!(midpoint("0", "100"), Ok("50".into()));
    assert_eq!(
        midpoint("9007199254740993", "9007199254740995"),
        Ok("9007199254740994".into())
    );
    assert_eq!(midpoint("1", "2"), Ok("1.5".into()));
    assert_eq!(midpoint("-.5", "3"), Ok("1.25".into()));
    assert_eq!(midpoint("1.0", "3.0"), Ok("2".into()));
    assert_eq!(midpoint("5", "1"), Ok("5".into()));
    assert_eq!(
        midpoint("9223372036854775807", "9223372036854775807"),
        Ok("9223372036854775807".into())
    );
    assert_eq!(
        midpoint("1", "9223372036854775807"),
        float(4.611686018427388e18)
    );
    assert_eq!(float(1.0 / 3.0), Ok("0.33333333333333".into()));
    assert_eq!(float(0.0), Ok("0".into()));
    assert_eq!(float(10000000000000.0), Ok("10000000000000".into()));
    assert_eq!(float(-0.5), Ok("-0.5".into()));
    assert_eq!(
        float(123456789012345.0),
        Err("a range's value PHP prints with an exponent".into())
    );
    assert!(float(0.00001).is_err() && float(0.0001).is_ok());
    assert!(
        float(99999999999999.9).is_err(),
        "rounds up to an exponent of 14"
    );
}

#[test]
fn only_calendar_dates_are_read() {
    assert_eq!(calendar_date("2024-02-29"), Ok("2024-02-29".into()));
    for date in [
        "2023-02-29",
        "2024-13-01",
        "2024-04-31",
        "today",
        "2024-1-01",
        "+024-01-01",
        "2024-01-0x",
    ] {
        assert!(calendar_date(date).is_err(), "{date}");
    }
    assert!(
        checkdate(2023, 2, 28)
            && checkdate(2000, 2, 29)
            && !checkdate(1900, 2, 29)
            && checkdate(2024, 12, 31)
            && !checkdate(2024, 6, 31)
    );
    assert!(render("[date d \"tomorrow\"]").is_err() && render("[date d min:today]").is_err());
    assert!(render("[date d min:0]").unwrap().contains("type=\"date\""));
}

#[test]
fn classes_and_keys_clean_as_php_cleans_them() {
    assert_eq!(
        controls_class(" text* ", "a  a 0 b"),
        "wpcf7-form-control wpcf7-text wpcf7-validates-as-required a b"
    );
    assert_eq!(sanitize_key("Ab-C_d!é"), "ab-c_d");
}

#[test]
fn a_posted_field_shows_its_tip_unless_there_is_none() {
    let host = Host::<ContactForm7>::new();
    host.add("wpcf7_validation_error", 10, |args| match &args[1] {
        Value::Text(name) if name == "gone" => Value::Text(String::new()),
        _ => args[0].clone(),
    });
    let invalid = |name: &str, reason: &str| (name.into(), reason.into(), None);
    let posted = Some(Posted {
        unit_tag: "wpcf7-f1-o1".into(),
        invalid: Vec::from([
            invalid("blank", " "),
            invalid("zero", "0"),
            invalid("gone", "Gone."),
            invalid("terms", "Accept <them>."),
        ]),
        ..Posted::default()
    });
    let mut render = Render {
        posted,
        ..Render::default()
    };
    for name in ["blank", "zero", "gone"] {
        let tag = scan(&format!("[text {name}]")).remove(0);
        let html = render.tag(&tag).unwrap();
        assert!(html.contains("aria-invalid=\"false\""), "{html}");
        assert!(!html.contains("tip"), "{html}");
    }
    let tag = scan("[acceptance terms]").remove(0);
    assert_eq!(
        render.tag(&tag).unwrap(),
        "<span class=\"wpcf7-form-control-wrap\" data-name=\"terms\"><span class=\"wpcf7-form-control wpcf7-acceptance wpcf7-not-valid\"><span class=\"wpcf7-list-item\"><input type=\"checkbox\" name=\"terms\" value=\"1\" aria-invalid=\"true\" aria-describedby=\"wpcf7-f1-o1-ve-terms\" /></span></span><span class=\"wpcf7-not-valid-tip\" aria-hidden=\"true\">Accept &lt;them&gt;.</span></span>"
    );
}

#[test]
fn an_array_posted_to_a_textarea_is_refused_as_php_fails_on_it() {
    let _host = Host::<ContactForm7>::new();
    let posted = Some(Posted {
        status: "validation_failed".into(),
        post: Json::map(Vec::from([("m", Json::List(Vec::from([Json::text("y")])))])),
        ..Posted::default()
    });
    let mut render = Render {
        posted,
        ..Render::default()
    };
    assert!(render.tag(&scan("[textarea m]").remove(0)).is_err());
}

#[test]
fn types_other_extensions_add_print_what_they_answer() {
    let host = Host::<ContactForm7>::new();
    host.add("hyscribe_wpcf7_form_tag_types", 10, |_| {
        Value::Json(r#"{"wide":true}"#.into())
    });
    let answer = std::rc::Rc::new(std::cell::RefCell::new(Value::Null));
    let given = answer.clone();
    host.add("hyscribe_wpcf7_form_tag_html", 10, move |args| {
        assert_eq!(args[0], Value::Text(String::new()));
        assert!(matches!(&args[1], Value::Json(tag) if tag.contains("\"name\":\"w\"")));
        assert_eq!(args[3], Value::Text(String::new()), "no tip");
        given.borrow().clone()
    });
    crate::form_tag::forget_added();
    assert_eq!(
        render("[wide w]"),
        Ok(String::new()),
        "an answer that is no text"
    );
    *answer.borrow_mut() = Value::Text("<i>w</i>".into());
    assert_eq!(render("[wide w]"), Ok("<i>w</i>".into()));
    crate::form_tag::forget_added();
}
