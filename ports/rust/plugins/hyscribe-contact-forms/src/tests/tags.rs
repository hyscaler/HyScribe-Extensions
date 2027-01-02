// SPDX-License-Identifier: AGPL-3.0-or-later

//! The quiz, count, reflection, output and file form-tags against PHP's
//! answers, `reference/tags-golden.php`.

use std::collections::BTreeMap;

use hyscribe_sdk::Value;
use hyscribe_sdk::test::Host;

use crate::ContactForm7;
use crate::file::{Upload, acceptable_filetypes, accepts, uploads, within};
use crate::form::{ContactForm, Page, form_html};
use crate::form_tag::scan;
use crate::json::Json;
use crate::rest::tests::{forms_of, posted};
use crate::rest::{create_feedback, get_refill, get_schema};
use crate::tags::{Render, quiz_pairs};
use crate::tests::unhex;
use crate::text::canonicalize;

const GOLDEN: &str = include_str!("../../tests/golden/tags.tsv");

/// The golden's rows of a kind, split.
fn rows(kind: &str) -> impl Iterator<Item = Vec<&'static str>> + '_ {
    GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<&str>>())
        .filter(move |f| f[0] == kind)
}

/// The golden's forms and options, and the quiz's hashes PHP made, on the
/// test host.
fn site() -> (Host<ContactForm7>, Vec<(String, u64)>) {
    let host = Host::<ContactForm7>::new();
    let forms = forms_of(&host, GOLDEN);
    host.state(|state| {
        for f in rows("hash") {
            let key = format!(
                "wp_hash{:?}",
                [Value::from(unhex(f[1]).as_str()), Value::from("wpcf7_quiz")]
            );
            state.values.insert(key, Value::Text(f[2].into()));
        }
    });
    (host, forms)
}

#[test]
fn forms_print_the_tags_as_php_prints_them() {
    let (_host, _) = site();
    let page = Page {
        request_uri: "/sample-page/?a=1&b=2".into(),
        home: "http://127.0.0.1:8081".into(),
        html_type: "text/html".into(),
        in_loop: None,
        rtl: false,
    };
    let mut checked = 0;
    for f in rows("html") {
        let form = ContactForm {
            id: f[2].parse().unwrap(),
            locale: "en_US".into(),
            form: unhex(f[3]),
            ..ContactForm::default()
        };
        let got = form_html(&form, &BTreeMap::new(), &page, &mut 0);
        assert_eq!(got.as_deref(), Ok(unhex(f[4]).as_str()), "{}", f[1]);
        checked += 1;
    }
    assert_eq!(checked, 9);
}

#[test]
fn each_question_prints_as_php_s() {
    let (_host, _) = site();
    let mut checked = 0;
    for f in rows("quiz") {
        let tags = scan(&unhex(f[1]));
        let tag = tags.iter().find(|tag| tag.name == unhex(f[2])).unwrap();
        let (question, answer) = quiz_pairs(tag)[f[3].parse::<usize>().unwrap()].clone();
        let got = Render::new(BTreeMap::new()).quiz_with(tag, &question, &answer);
        assert_eq!(got, Ok(unhex(f[4])), "{}", unhex(f[2]));
        checked += 1;
    }
    assert_eq!(checked, 6);
}

#[test]
fn answers_are_canonical_as_php_makes_them() {
    for f in rows("canon") {
        let (text, php) = (unhex(f[1]), unhex(f[2]));
        match canonicalize(&text, true, true) {
            Some(got) => assert_eq!(got, php, "{text:?}"),
            None => assert!(text.contains("&amp;"), "{text:?}"),
        }
    }
    assert_eq!(canonicalize("\u{ff71}", true, true), None);
    assert_eq!(canonicalize("\u{ff02}", true, true), None);
    assert_eq!(canonicalize("a \t b", false, false).as_deref(), Some("a b"));
    assert_eq!(
        canonicalize("A& &; &# &1", false, false).as_deref(),
        Some("A& &; &# &1")
    );
    assert_eq!(
        canonicalize("&b;", false, false),
        None,
        "an entity PHP may decode"
    );
}

#[test]
fn accepted_types_are_php_s() {
    let mut checked = 0;
    for f in rows("accept") {
        let options: Vec<String> = serde_json::from_str(&unhex(f[1])).unwrap();
        assert_eq!(acceptable_filetypes(&options), unhex(f[2]), "{options:?}");
        checked += 1;
    }
    assert_eq!(checked, 10);
}

#[test]
fn the_mime_types_are_wordpress_s() {
    let f = rows("mime").next().unwrap();
    let php: serde_json::Map<String, serde_json::Value> =
        serde_json::from_str(&unhex(f[1])).unwrap();
    let php: BTreeMap<String, String> = php
        .into_iter()
        .map(|(k, v)| (k, v.as_str().unwrap().to_string()))
        .collect();
    let ours: BTreeMap<String, String> = crate::file::WP_MIME_TYPES
        .iter()
        .map(|(k, v)| (k.to_string(), v.to_string()))
        .collect();
    assert_eq!(ours, php);
    assert_eq!(ours.len(), crate::file::WP_MIME_TYPES.len());
}

/// The golden's files as the rules read them.
fn files(json: &str) -> Vec<Upload> {
    let list: Vec<serde_json::Value> = serde_json::from_str(json).unwrap();
    let list = list.iter().map(|file| Upload {
        name: file["name"].as_str().unwrap().trim().into(),
        size: file["size"].as_i64().unwrap(),
        tmp_name: file["tmp_name"].as_str().unwrap().into(),
        error: file["error"].as_i64().unwrap(),
    });
    list.filter(|file| file.size != 0).collect()
}

#[test]
fn files_are_checked_as_swv_checks_them() {
    let mut checked = 0;
    for f in rows("filerule") {
        let sent = files(&unhex(f[3]));
        let got = match f[1] {
            "file" => accepts(
                &serde_json::from_str::<Vec<String>>(&unhex(f[2])).unwrap(),
                &sent,
            ),
            _ => within(&sent, unhex(f[2]).parse().unwrap()),
        };
        assert_eq!(
            got,
            f[4] == "1",
            "{}: {} {}",
            f[1],
            unhex(f[2]),
            unhex(f[3])
        );
        checked += 1;
    }
    assert_eq!(checked, 104);
}

#[test]
fn files_are_read_from_the_request_as_php_reads_them() {
    let files = Json::parse(
        r#"{"f":{"name":["a.jpg",{"x":"b.png"},null],"size":[1,{"x":2}],"tmp_name":["/t1",{"x":"/t2"}],"error":[0,{"x":0}]},
            "g":{"name":"c.gif","size":3,"tmp_name":"/t3"},"h":{"name":"d","size":"4","tmp_name":"","error":"x"},
            "i":{"name":{"0":"e"},"size":{"0":5},"tmp_name":["/t5"],"error":[4]}}"#,
    )
    .unwrap();
    let names = |field| {
        uploads(&files, field)
            .into_iter()
            .map(|file| file.name)
            .collect::<Vec<String>>()
    };
    assert_eq!(names("f"), ["a.jpg", "b.png"]);
    assert!(names("g").is_empty(), "no error set");
    assert!(names("missing").is_empty());
    assert_eq!(
        uploads(&files, "h"),
        [Upload {
            name: "d".into(),
            size: 4,
            tmp_name: String::new(),
            error: 0
        }]
    );
    assert_eq!(uploads(&files, "i")[0].tmp_name, "/t5");
    let unsized_list =
        Json::parse(r#"{"j":{"name":["x"],"tmp_name":["/t"],"error":[0]}}"#).unwrap();
    assert!(uploads(&unsized_list, "j").is_empty(), "no size set");
    let options = ["filetypes:jpg|png".into(), "limit:2b".into()];
    let json = files.encode();
    assert!(crate::file::passes(&json, "f", &options[..1]));
    assert!(!crate::file::passes(&json, "f", &options), "3 bytes over 2");
    assert!(
        !crate::file::passes(&json, "i", &options[..1]),
        "a file of no suffix"
    );
    assert!(!crate::file::passes(
        &json,
        "f",
        &["limit:99999999999999999999kb".into()]
    ));
    assert!(crate::file::passes("not json", "f", &[]));
}

#[test]
fn schemas_and_refills_of_the_tags_are_php_s() {
    let (_host, forms) = site();
    let mut checked = 0;
    for f in rows("feedback/schema").chain(rows("refill")) {
        let callback: fn(Vec<Value>) -> crate::Answer = match f[0] {
            "refill" => get_refill,
            _ => get_schema,
        };
        let id = forms.iter().find(|(name, _)| name == f[1]).unwrap().1;
        let request = serde_json::json!({ "params": { "id": id.to_string() } });
        let Ok(Value::Json(got)) = callback(vec![Value::Json(request.to_string())]) else {
            panic!("{}: no JSON", f[1]);
        };
        let got: serde_json::Value = serde_json::from_str(&got).unwrap();
        let expected: serde_json::Value = serde_json::from_str(f[3]).unwrap();
        assert_eq!(got, expected, "{} {}", f[0], f[1]);
        checked += 1;
    }
    assert_eq!(checked, 10);
}

#[test]
fn submissions_with_quizzes_and_files_answer_as_php_s() {
    let (host, forms) = site();
    let mut checked = 0;
    for f in rows("case") {
        let id = forms.iter().find(|(key, _)| key == f[1]).unwrap().1;
        let flat = Json::parse(&unhex(f[2])).unwrap();
        let unit_tag = flat.get("_wpcf7_unit_tag").unwrap().string();
        let php: serde_json::Value = serde_json::from_str(&unhex(f[5])).unwrap();
        let signed: Vec<String> = serde_json::from_str(&unhex(f[7])).unwrap();
        let files = unhex(f[3]);
        host.state(|state| {
            for data in &signed {
                let tick: i64 = data.split(", ").next().unwrap().parse().unwrap();
                state.now = tick * 1800;
                let key = format!(
                    "wp_hash{:?}",
                    [Value::from(data.as_str()), Value::from("wpcf7_submission")]
                );
                let hash = php["posted_data_hash"].as_str().unwrap();
                state.values.insert(key, Value::Text(hash.into()));
            }
            state.post = posted(&flat).encode();
            state.files = files.clone();
            state.server = [
                ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
                (
                    "HTTP_USER_AGENT".into(),
                    Some(b"Mozilla/5.0 (golden)".to_vec()),
                ),
            ]
            .into();
            state.mails.clear();
        });
        let request = serde_json::json!({
            "method": "POST",
            "params": { "id": id.to_string(), "_wpcf7_unit_tag": unit_tag },
            "content_type": "multipart/form-data; boundary=x",
        });
        let answer = create_feedback(vec![Value::Json(request.to_string())]);
        let kept = files.contains("%tmp%") && php["status"] != "validation_failed";
        let mails = host.state(|state| state.mails.clone());
        if kept {
            let Ok(Value::Json(got)) = answer else {
                panic!()
            };
            assert!(got.contains("\"status\":501"), "{}: {got}", unhex(f[2]));
            assert!(mails.is_empty());
        } else {
            assert_eq!(
                answer,
                Ok(Value::Json(unhex(f[5]))),
                "{}: {}",
                f[1],
                unhex(f[2])
            );
            let expected: Vec<serde_json::Value> = serde_json::from_str(&unhex(f[6])).unwrap();
            assert_eq!(mails.len(), expected.len(), "{}", unhex(f[2]));
            for (got, php) in mails.iter().zip(&expected) {
                assert_eq!(got.body, php["message"].as_str().unwrap());
            }
        }
        checked += 1;
    }
    assert_eq!(checked, 18);
}

/// A render of a form posted with `post` and these invalid fields, as
/// the form shows it again.
fn posted_render(post: serde_json::Value, invalid: &[&str]) -> Render {
    let mut render = Render::new(BTreeMap::new());
    render.posted = Some(crate::posted::Posted {
        unit_tag: "u".into(),
        status: "validation_failed".into(),
        invalid: invalid
            .iter()
            .map(|name| (String::from(*name), "Wrong.".into(), None))
            .collect(),
        post: Json::parse(&post.to_string()).unwrap(),
        ..Default::default()
    });
    render
}

#[test]
fn invalid_fields_and_what_was_posted_show_as_php_shows_them() {
    let (_host, _) = site();
    let tag = |text: &str| scan(text).remove(0);
    let tip = "<span class=\"wpcf7-not-valid-tip\" aria-hidden=\"true\">Wrong.</span>";
    let post = serde_json::json!({ "q": "x", "f": "", "n": "Ann", "l": ["a", "", "0", "b"], "deep": [["x"]], "e": "" });
    let mut render = posted_render(post, &["q", "f", "e"]);
    let quiz = render.tag(&tag("[quiz q]")).unwrap();
    assert!(
        quiz.contains("class=\"wpcf7-form-control wpcf7-quiz wpcf7-not-valid\""),
        "{quiz}"
    );
    assert!(
        quiz.contains("aria-invalid=\"true\" aria-describedby=\"u-ve-q\""),
        "{quiz}"
    );
    assert!(quiz.ends_with(&format!("{tip}</span>")), "{quiz}");
    let file = render.tag(&tag("[file f]")).unwrap();
    assert!(
        file.contains("wpcf7-file wpcf7-not-valid\"") && file.ends_with(&format!("/>{tip}</span>")),
        "{file}"
    );
    let reflection = |render: &mut Render, text| render.tag(&tag(text));
    assert_eq!(
        reflection(&mut render, "[reflection n \"d\"]").unwrap(),
        "<fieldset data-reflection-of=\"n\" class=\"wpcf7-form-control wpcf7-reflection\"><output name=\"n\" data-default=\"Ann\">Ann</output></fieldset>"
    );
    assert!(
        reflection(&mut render, "[reflection l]").unwrap().contains(
            "\"a\">a</output><output name=\"l\" data-default=\"b\">b</output></fieldset>"
        )
    );
    assert!(
        reflection(&mut render, "[output l]")
            .unwrap()
            .contains("data-default=\"a\"")
    );
    assert!(
        reflection(&mut render, "[reflection e \"d\"]")
            .unwrap()
            .contains("data-default=\"d\">d<"),
        "an invalid field shows its default"
    );
    assert!(
        reflection(&mut render, "[reflection none \"d\"]")
            .unwrap()
            .contains(">d<")
    );
    assert!(
        reflection(&mut render, "[reflection deep]").is_err()
            && reflection(&mut render, "[output deep]").is_err()
    );
}

#[test]
fn what_the_port_cannot_answer_fails() {
    let (host, forms) = site();
    // The submissions' hash, which a refusal does not show.
    host.state(|state| {
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()))
    });
    let id = |key: &str| forms.iter().find(|(name, _)| name == key).unwrap().1;
    let mut render = Render::new(BTreeMap::new());
    let tag = |text: &str| scan(text).remove(0);
    assert!(
        render.tag(&tag("[quiz q \"Q|&amp;\"]")).is_err(),
        "an answer PHP decodes"
    );
    let feedback = |key: &str, post: serde_json::Value| {
        host.state(|state| {
            state.post = post.to_string();
            state.server = [
                ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
                ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
            ]
            .into();
        });
        let request = serde_json::json!({
            "method": "POST",
            "params": { "id": id(key).to_string(), "_wpcf7_unit_tag": "u" },
            "content_type": "multipart/form-data",
        });
        match create_feedback(vec![Value::Json(request.to_string())]) {
            Ok(Value::Json(got)) => got,
            Err(why) => format!("failed: {why}"),
            Ok(other) => panic!("{other:?}"),
        }
    };
    let not_ported = |got: String| got.contains("\"status\":501");
    assert!(
        not_ported(feedback("quizdefault", serde_json::json!({ "q": ["2"] }))),
        "an array answer"
    );
    assert!(not_ported(feedback(
        "quizdefault",
        serde_json::json!({ "q": "2", "_wpcf7_quiz_answer_q": ["h"] })
    )));
    assert!(
        not_ported(feedback("quizdefault", serde_json::json!({ "q": "&amp;" }))),
        "an answer PHP decodes"
    );
    let refill = |key: &str| {
        let request = serde_json::json!({ "params": { "id": id(key).to_string() } });
        get_refill(vec![Value::Json(request.to_string())])
    };
    host.state(|state| state.fails.insert("random.wp-rand"));
    assert!(render.tag(&tag("[quiz q]")).is_err());
    assert!(refill("quiz").is_err());
    assert!(
        feedback("quizdefault", serde_json::json!({ "q": "2" })).starts_with("failed"),
        "no refill"
    );
    host.state(|state| {
        state.fails.clear();
        state.fails.insert("superglobals.files");
    });
    assert!(not_ported(feedback(
        "fileopt",
        serde_json::json!({ "t": "y" })
    )));
    host.state(|state| state.fails.clear());
    let set = |key: &str, meta: &str, value: Value| {
        host.state(|state| {
            state.meta.insert(
                (hyscribe_sdk::ObjectKind::Post, id(key), meta.into()),
                vec![value],
            )
        });
    };
    set(
        "quizdefault",
        "_form",
        Value::Text("[quiz q \"Q|&amp;\"]".into()),
    );
    assert!(refill("quizdefault").is_err(), "an answer PHP decodes");
    set(
        "quizdefault",
        "_form",
        Value::Text("[quiz q \"A|1\"]\n[quiz q \"B|2\"]".into()),
    );
    let got = feedback("quizdefault", serde_json::json!({ "q": "3" }));
    assert_eq!(got.matches("\"field\":\"q\"").count(), 1, "{got}");
    let messages = r#"{"quiz_answer_not_correct":"[_url]","upload_failed_php_error":"[_url]"}"#;
    set("quizdefault", "_messages", Value::Json(messages.into()));
    assert!(not_ported(feedback(
        "quizdefault",
        serde_json::json!({ "q": "3" })
    )));
    set("fileopt", "_messages", Value::Json(messages.into()));
    host.state(|state| {
        state.files = r#"{"f":{"name":"a","size":0,"tmp_name":"","error":1}}"#.into()
    });
    assert!(not_ported(feedback(
        "fileopt",
        serde_json::json!({ "t": "y" })
    )));
    set(
        "fileopt",
        "_form",
        Value::Text("[file f limit:99999999999999999999kb]".into()),
    );
    let request = serde_json::json!({ "params": { "id": id("fileopt").to_string() } });
    let Ok(Value::Json(schema)) = get_schema(vec![Value::Json(request.to_string())]) else {
        panic!()
    };
    assert!(schema.contains("wpcf7_not_ported"), "{schema}");
}
