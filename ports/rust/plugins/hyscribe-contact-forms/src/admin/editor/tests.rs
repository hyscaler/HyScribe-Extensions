// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Case, Form, Golden, addon_forms, addon_pages, forms, pages, same};

/// The editors of `cases`, each checked against PHP's page and, with the
/// test add-on, the hooks it logged: how many there were.
fn editors(cases: Vec<Case>, all: &[Form]) -> usize {
    let mut template = crate::install::get_template(
        "admin@default-install.test",
        "http://127.0.0.1:8081",
        "en_US",
    );
    template.title = "Untitled".into();
    let editors = cases
        .into_iter()
        .filter(|case| case.answer.contains("id=\"wpcf7-contact-form-editor\""));
    let mut seen = 0;
    for case in editors {
        let site = Golden::new(&case);
        let editing = match site.arg("post") {
            Some(id) => {
                let form = all
                    .iter()
                    .find(|form| form.form.id.to_string() == id)
                    .unwrap();
                Editing {
                    form: &form.form,
                    hash: &form.hash,
                    initial: false,
                }
            }
            None => Editing {
                form: &template,
                hash: "",
                initial: true,
            },
        };
        let printed = page(&site, &editing).unwrap();
        same(&site.masked(&printed), &case.answer, &case.name);
        let logged = site.log.borrow().join("\n");
        assert_eq!(logged, case.hooks.unwrap_or_default(), "{}", case.name);
        seen += 1;
    }
    seen
}

#[test]
fn editors_are_php_s() {
    assert_eq!(editors(pages(), &forms()), 15);
}

#[test]
fn other_extensions_add_panels_and_print_at_the_foot_as_php_lets_them() {
    assert_eq!(editors(addon_pages(), &addon_forms()), 4);
}

#[test]
fn panels_are_added_as_wpcf7_editor_does() {
    assert!(is_name("a") && is_name("Z-_:.9"));
    assert!(!is_name("") && !is_name("9a") && !is_name("-a") && !is_name("a b"));
    let form = forms().remove(0).form;
    let site = Golden::new(&pages().remove(0));
    let generators = taggen::List::of(&site, String::new());
    let panels = Json::parse(
        r#"{"a":{"title":"One","content":"<p>1</p>"},"b":{"title":2,"callback":"wpcf7_editor_panel_none"},"a":{"title":"Again","content":"<p>2</p>"}}"#,
    )
    .unwrap();
    let added = added(&form, &panels, &generators);
    let expected = [("a", "Again", "<p>2</p>"), ("b", "2", "")];
    let added: Vec<(&str, &str, &str)> = added
        .iter()
        .map(|(id, title, body)| (id.as_str(), title.as_str(), body.as_str()))
        .collect();
    assert_eq!(added, expected);
    assert!(super::added(&form, &Json::List(Vec::new()), &generators).is_empty());
}

#[test]
fn mail_tags_are_found_as_preg_grep_finds_them() {
    assert!(uses("a [your-name] b", "your-name"));
    assert!(uses("[_raw_your-name]", "your-name"));
    assert!(uses("[your-name\tx]", "your-name"));
    assert!(uses("[your-name  ]", "your-name"));
    assert!(!uses("[your-name ]", "your-name"));
    assert!(!uses("[_Raw_your-name]", "your-name"));
    assert!(!uses("[__your-name]", "your-name"));
    assert!(!uses("[your-names]", "your-name"));
    assert!(!uses("[your-name x", "your-name"));
}

#[test]
fn values_print_as_wpcf7_format_atts_reads_them() {
    assert_eq!(att(Some(&Json::List(Vec::new()))), Att::Off);
    assert_eq!(att(None), Att::Off);
    assert_eq!(att(Some(&Json::Bool(true))), Att::On);
}

#[test]
fn a_bracketed_url_is_refused() {
    let mut case = pages().remove(0);
    case.query = "x[]=1".into();
    let site = Golden::new(&case);
    let form = forms().remove(0);
    let editing = Editing {
        form: &form.form,
        hash: "",
        initial: false,
    };
    let refused = Err(String::from("the query argument x[] is not ported"));
    assert_eq!(page(&site, &editing), refused);
    assert_eq!(crate::admin::integration::page(&site), refused);
    assert_eq!(crate::admin::list::validate_page(&site, 1), refused);
}
