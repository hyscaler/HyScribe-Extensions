// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::unhex;

const GOLDEN: &str = include_str!("../../../tests/golden/validator.tsv");

/// The default install's `admin_email`.
const ADMIN: &str = "admin@default-install.test";

/// `wp_strip_all_tags()` of the golden's messages: tags opened by `<` and
/// a character that is not a space taken out, then the text trimmed.
fn strip(text: &str) -> Result<String, String> {
    let mut out = String::new();
    let mut chars = text.chars().peekable();
    while let Some(c) = chars.next() {
        if c == '<' && chars.peek().is_some_and(|next| !next.is_whitespace()) {
            chars.by_ref().find(|c| *c == '>');
            continue;
        }
        out.push(c);
    }
    Ok(trim(&out).into())
}

fn env(home: &str) -> Env<'_> {
    Env {
        admin_email: ADMIN,
        home,
        captcha: false,
        strip_all_tags: &strip,
    }
}

/// A form of the golden's properties.
fn form_of(props: &Json) -> ContactForm {
    let text = |key: &str| props.get(key).map(Json::string).unwrap_or_default();
    let mut form = ContactForm::default();
    form.form = text("form");
    form.additional_settings = text("additional_settings");
    form.mail = props.get("mail").cloned().unwrap_or_default();
    form.mail_2 = props.get("mail_2").cloned().unwrap_or_default();
    form.messages = props.get("messages").cloned().unwrap_or_default();
    form
}

/// The cases PHP checks with what the port refuses.
const REFUSED: [(&str, &str); 2] = [
    (
        "file",
        "the upload_max_filesize check of file fields is not ported",
    ),
    ("attachments-file", "attachment files are not ported"),
];

#[test]
fn forms_validate_as_php_validates_them() {
    let mut seen = 0;
    for line in GOLDEN.lines().filter(|line| line.starts_with("case\t")) {
        let f: Vec<&str> = line.split('\t').collect();
        let (name, home) = (f[1], unhex(f[2]));
        let home = if home.is_empty() {
            "http://127.0.0.1:8081".into()
        } else {
            home
        };
        let form = form_of(&Json::parse(&unhex(f[3])).unwrap());
        let validated = validate(&form, &env(&home));
        if let Some((_, why)) = REFUSED.iter().find(|(held, _)| *held == name) {
            assert_eq!(validated, Err(String::from(*why)), "{name}");
            continue;
        }
        let errors = validated.unwrap();
        let stored = errors
            .stored()
            .map(|json| json.encode())
            .unwrap_or_default();
        assert_eq!(stored, unhex(f[4]), "{name}");
        assert_eq!(errors.messages().unwrap().encode(), unhex(f[5]), "{name}");
        seen += 1;
    }
    assert_eq!(seen, 48);
}

#[test]
fn stored_errors_restore_as_php_restores_them() {
    let mut seen = 0;
    for line in GOLDEN.lines().filter(|line| line.starts_with("restore\t")) {
        let f: Vec<&str> = line.split('\t').collect();
        let errors = Errors::restore(&Json::parse(&unhex(f[2])).unwrap());
        assert_eq!(errors.count().to_string(), f[3], "{}", f[1]);
        assert_eq!(errors.messages().unwrap().encode(), unhex(f[4]), "{}", f[1]);
        seen += 1;
    }
    assert_eq!(seen, 3);
}

#[test]
fn what_is_not_ported_is_refused() {
    let mut captcha = env("http://site.test");
    captcha.captcha = true;
    let mut form = form_of(&Json::Null);
    form.mail = Json::map(Vec::from([("recipient", Json::text("a@site.test"))]));
    let refused = Err(String::from("reCAPTCHA and Turnstile are not ported"));
    assert_eq!(validate(&form, &captcha), refused);
    form.form = "[select to data:countries]".into();
    form.mail = Json::map(Vec::from([("subject", Json::text("[to]"))]));
    let refused = Err(String::from("data: options are not ported"));
    assert_eq!(validate(&form, &captcha), refused);
    let half = Err(String::from(
        "the value \"\u{ff71}\" needs PHP's canonicalization",
    ));
    form.form = "[select to \"\u{ff71}\"]".into();
    assert_eq!(validate(&form, &captcha), half);
    let mut form = form_of(&Json::Null);
    form.messages = Json::text("x");
    let not_array = Err(String::from(
        "messages that are not an array are not ported",
    ));
    assert_eq!(validate(&form, &env("")), not_array);
    form.messages = Json::map(Vec::from([("spam", Json::Number("1".into()))]));
    let not_text = Err(String::from(
        "the message spam that is not text is not ported",
    ));
    assert_eq!(validate(&form, &env("")), not_text);
    form.messages = Json::Null;
    assert_eq!(validate(&form, &env("")), Ok(Errors::default()));
    let failing = |_: &str| Err(String::from("wp_strip_all_tags failed"));
    let mut failed = env("");
    failed.strip_all_tags = &failing;
    form.messages = Json::map(Vec::from([("spam", Json::text("x"))]));
    assert_eq!(
        validate(&form, &failed),
        Err("wp_strip_all_tags failed".into())
    );
}

#[test]
fn stored_links_and_entities_not_ported_are_refused() {
    let stored = |args: &str| {
        let json = format!("{{\"s\":[{{\"code\":\"maybe_empty\",\"args\":{args}}}]}}");
        Errors::restore(&Json::parse(&json).unwrap()).messages()
    };
    let link = Err(String::from("the stored link \"x\" is not ported"));
    assert_eq!(stored("{\"message\":\"m\",\"link\":\"x\"}"), link);
    let named = Err(String::from(
        "html_entity_decode() of &hellip; is not ported",
    ));
    assert_eq!(stored("{\"message\":\"a&hellip;\"}"), named);
    let kept = "[{\"message\":\"a&#x;&#12x;&;\",\"link\":\"\"}]";
    let messages = stored("{\"message\":\"a&#x;&#12x;&;\",\"link\":\"\"}").unwrap();
    assert_eq!(messages.get("s").unwrap().encode(), kept);
    let params = stored("{\"message\":\"%a%\",\"params\":\"x\"}").unwrap();
    assert!(params.encode().contains("\"message\":\"%a%\""));
}

#[test]
fn mailboxes_are_read_as_cf7_reads_them() {
    assert_eq!(
        mailbox_list("a@b.test, \"x\" <c@d.test>"),
        Some(Vec::from(["a@b.test".into(), "c@d.test".into()]))
    );
    assert_eq!(mailbox_list("\"a, b <x@y.test>"), None);
    let quoted = mailbox_list("'q\" <a@b.test>");
    assert_eq!(quoted, Some(Vec::from(["a@b.test".into()])));
    assert_eq!(mailbox_list(" , "), Some(Vec::new()));
    assert!(not_mailboxes(""));
    for (email, valid) in [
        ("a@b.co", true),
        ("a@b.c", false),
        ("@ab.test", false),
        ("a b@c.test", false),
        ("a@b..test", false),
        ("a@.b.test", false),
        ("a@test", false),
        ("a@-b.test", false),
        ("a@b_c.test", false),
        ("a@b.test.", false),
    ] {
        assert_eq!(is_email(email), valid, "{email}");
    }
    assert!(in_domain("x@Mail.Example.test", "mail.example.TEST"));
    assert!(!in_domain("bad", "example.test"));
}

#[test]
fn labels_are_found_as_the_pattern_finds_them() {
    assert_eq!(
        labels("<label>a</label><label\n x>b</label>"),
        Vec::from(["a", "b"])
    );
    assert_eq!(labels("<label></label>c</label>"), Vec::from(["</label>c"]));
    assert_eq!(labels("<label x></label><label>"), Vec::<&str>::new());
    assert_eq!(labels("<labelx>a</label><label>"), Vec::<&str>::new());
}

#[test]
fn mail_tags_give_their_fields_names() {
    assert_eq!(field_name("_raw_ a.b "), "a_b");
    assert_eq!(field_name("_format_d"), "d");
    assert_eq!(field_name("_raw__format_x"), "_format_x");
    assert_eq!(field_name("_raw_"), "_raw_");
}

#[test]
fn any_text_validates() {
    assert_eq!(validate_text("[text a]", "x"), Ok(9));
    let refused = Err(String::from("attachment files are not ported"));
    assert_eq!(validate_text("", "[a]\nb"), refused);
}
