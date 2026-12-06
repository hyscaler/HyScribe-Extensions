// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, forms, pages, same, scripts};

#[test]
fn editors_are_php_s() {
    let all = forms();
    let template = crate::install::get_template(
        "admin@default-install.test",
        "http://127.0.0.1:8081",
        "en_US",
    );
    let editors = pages()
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
        seen += 1;
    }
    assert_eq!(seen, 15);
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

#[test]
fn scripts_are_php_s() {
    let all = forms();
    let template = crate::install::get_template("", "", "en_US");
    let cases = pages();
    for (name, php) in scripts() {
        let case = cases.iter().find(|case| case.name == name).unwrap();
        let site = Golden::new(case);
        let found = site
            .arg("post")
            .and_then(|id| all.iter().find(|form| form.form.id.to_string() == id));
        let editor = case.answer.contains("id=\"wpcf7-contact-form-editor\"");
        let editing = match found {
            Some(form) => Some((
                Editing {
                    form: &form.form,
                    hash: "",
                    initial: false,
                },
                crate::admin::validator::Errors::restore(&form.errors),
            )),
            None if editor => Some((
                Editing {
                    form: &template,
                    hash: "",
                    initial: true,
                },
                Default::default(),
            )),
            None => None,
        };
        let editing = editing.as_ref().map(|(editing, errors)| (editing, errors));
        let printed = site.masked(&script(&site, editing).unwrap());
        let php = php.items().last().map(|code| code.string());
        assert_eq!(Some(printed), php, "{name}");
    }
}
