// SPDX-License-Identifier: AGPL-3.0-or-later

//! `tests/golden/admin.tsv` (`reference/admin-golden.php`): its forms, and
//! a [`Site`] answering each recorded case as PHP saw it.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use super::Site;
use super::url::urldecode;
use crate::form::ContactForm;
use crate::json::Json;
use crate::tests::unhex;

const GOLDEN: &str = include_str!("../../tests/golden/admin.tsv");

/// A form of the run: the form, its author's display name, its date, its
/// stored `_config_validation` and its `_hash`.
pub(crate) struct Form {
    pub(crate) form: ContactForm,
    pub(crate) author: String,
    pub(crate) date: String,
    pub(crate) errors: Json,
    pub(crate) hash: String,
}

pub(crate) fn forms() -> Vec<Form> {
    let rows = GOLDEN.lines().filter(|line| line.starts_with("form\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        let props = Json::parse(&unhex(f[6])).unwrap();
        let text = |key: &str| props.get(key).map(Json::string).unwrap_or_default();
        Form {
            form: ContactForm {
                id: f[2].parse().unwrap(),
                title: unhex(f[3]),
                locale: text("locale"),
                form: text("form"),
                additional_settings: text("additional_settings"),
                mail: props.get("mail").unwrap().clone(),
                mail_2: props.get("mail_2").unwrap().clone(),
                messages: props.get("messages").unwrap().clone(),
            },
            author: unhex(f[4]),
            date: f[5].into(),
            errors: props.get("config_validation").unwrap().clone(),
            hash: text("hash"),
        }
    })
    .collect()
}

/// A recorded screen: its name, user, page, query and PHP's answer.
#[derive(Clone)]
pub(crate) struct Case {
    pub(crate) name: String,
    pub(crate) user: u64,
    pub(crate) page: String,
    pub(crate) query: String,
    /// `$_POST` as JSON, of a POST request.
    pub(crate) posted: String,
    pub(crate) post: bool,
    /// The site has `DISALLOW_UNFILTERED_HTML`.
    pub(crate) filtered: bool,
    pub(crate) answer: String,
}

pub(crate) fn pages() -> Vec<Case> {
    let rows = GOLDEN.lines().filter(|line| line.starts_with("page\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        Case {
            name: f[1].into(),
            user: f[2].parse().unwrap(),
            page: f[3].into(),
            query: unhex(f[4]),
            posted: "[]".into(),
            post: false,
            filtered: f[5] == "1",
            answer: unhex(f[6]),
        }
    })
    .collect()
}

/// The menus recorded: each case's name, user and the menu as JSON.
pub(crate) fn menus() -> Vec<(String, u64, Json)> {
    let rows = GOLDEN.lines().filter(|line| line.starts_with("menu\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        (
            f[1].into(),
            f[2].parse().unwrap(),
            Json::parse(&unhex(f[3])).unwrap(),
        )
    })
    .collect()
}

/// The inline scripts recorded after each page, by case.
pub(crate) fn scripts() -> Vec<(String, Json)> {
    let rows = GOLDEN.lines().filter(|line| line.starts_with("script\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        (f[1].into(), Json::parse(&unhex(f[2])).unwrap())
    })
    .collect()
}

/// The recorded saves, copies and deletes.
pub(crate) fn saves() -> Vec<Case> {
    let rows = GOLDEN.lines().filter(|line| line.starts_with("save\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        Case {
            name: f[1].into(),
            user: f[2].parse().unwrap(),
            page: "wpcf7".into(),
            query: unhex(f[3]),
            posted: unhex(f[4]),
            post: true,
            filtered: f[5] == "1",
            answer: unhex(f[6]),
        }
    })
    .collect()
}

/// The case's query with the run's form IDs in place of `%form:<n>%`.
pub(crate) fn fill(text: &str) -> String {
    let mut out = String::from(text);
    for (at, form) in forms().iter().enumerate() {
        out = out.replace(&format!("%form:{at}%"), &form.form.id.to_string());
    }
    out
}

/// The site of a case: the user's role, the request's arguments and the
/// `bulk_validate` option.
pub(crate) struct Golden {
    pub(crate) user: u64,
    pub(crate) uri: String,
    pub(crate) args: Vec<(String, String)>,
    pub(crate) posted: Json,
    pub(crate) post: bool,
    pub(crate) filtered: bool,
    pub(crate) validated: (String, u64),
    /// `admin_url( 'admin.php' )`.
    pub(crate) admin: String,
    /// The nonces handed out, each a token of a nonce's length.
    nonces: core::cell::RefCell<Vec<String>>,
}

impl Golden {
    /// `printed` with each nonce handed out shown as the golden masks it.
    pub(crate) fn masked(&self, printed: &str) -> String {
        let mut out = String::from(printed);
        for (at, action) in self.nonces.borrow().iter().enumerate() {
            out = out.replace(&format!("n{at:09}"), &format!("%nonce:{action}%"));
        }
        out
    }

    pub(crate) fn new(case: &Case) -> Golden {
        let query = fill(&match case.query.as_str() {
            "" => format!("page={}", case.page),
            query => format!("page={}&{query}", case.page),
        });
        let args = query.split('&').map(|pair| {
            let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
            (urldecode(name), urldecode(value))
        });
        let validated = match case.name.contains("validated") {
            true => ("6.2.6".into(), 1),
            false => (String::new(), 0),
        };
        Golden {
            user: case.user,
            uri: format!("/wp-admin/admin.php?{query}"),
            args: args.collect(),
            posted: Json::parse(&fill(&case.posted)).unwrap(),
            post: case.post,
            filtered: case.filtered,
            validated,
            nonces: Default::default(),
            admin: "http://127.0.0.1:8081/wp-admin/admin.php".into(),
        }
    }
}

impl Site for Golden {
    fn can(&self, cap: &str, _: Option<u64>) -> bool {
        let editor = [1, 801].contains(&self.user);
        match cap {
            "unfiltered_html" => editor && !self.filtered,
            _ => editor,
        }
    }
    fn nonce(&self, action: &str) -> String {
        let mut nonces = self.nonces.borrow_mut();
        nonces.push(action.into());
        format!("n{:09}", nonces.len() - 1)
    }
    fn page_url(&self, slug: &str) -> String {
        format!("{}?page={slug}", self.admin)
    }
    fn request_uri(&self) -> String {
        self.uri.clone()
    }
    fn origin(&self) -> String {
        "http://127.0.0.1:8081".into()
    }
    fn arg(&self, name: &str) -> Option<String> {
        match self.posted.get(name) {
            Some(Json::Text(text)) => Some(text.clone()),
            Some(_) => None,
            None => self
                .args
                .iter()
                .rev()
                .find(|(held, _)| held == name)
                .map(|(_, value)| value.clone()),
        }
    }
    fn get(&self) -> String {
        let mut get: Vec<(String, Json)> = Vec::new();
        for (name, value) in &self.args {
            match name.strip_suffix("[]") {
                Some(name) => match get.iter_mut().find(|(held, _)| held == name) {
                    Some((_, Json::List(items))) => items.push(Json::Text(value.clone())),
                    _ => get.push((
                        name.into(),
                        Json::List(Vec::from([Json::Text(value.clone())])),
                    )),
                },
                None => get.push((name.clone(), Json::Text(value.clone()))),
            }
        }
        Json::Map(get).encode()
    }
    fn post(&self) -> String {
        self.posted.encode()
    }
    fn verify_nonce(&self, nonce: &str, action: &str) -> bool {
        nonce == format!("%nonce:{action}%")
    }
    fn strip_all_tags(&self, text: &str, _: bool) -> Result<String, String> {
        if text == "%fail%" {
            return Err("wp_strip_all_tags failed".into());
        }
        let mut out = String::new();
        let mut rest = text;
        while let Some(at) = rest.find('<') {
            out.push_str(rest.get(..at).unwrap());
            rest = rest
                .get(at..)
                .unwrap()
                .split_once('>')
                .map_or("", |(_, after)| after);
        }
        out.push_str(rest);
        Ok(out.trim().into())
    }
    fn locale(&self) -> String {
        "en_US".into()
    }
    fn bulk_validate(&self) -> (String, u64) {
        self.validated.clone()
    }
    fn method(&self) -> String {
        String::from(if self.post { "POST" } else { "GET" })
    }
    fn site(&self) -> [String; 2] {
        [
            "admin@default-install.test".into(),
            "http://127.0.0.1:8081".into(),
        ]
    }
    fn captcha(&self) -> bool {
        false
    }
    fn rest_url(&self, path: &str) -> Result<String, String> {
        Ok(format!(
            "http://127.0.0.1:8081/index.php?rest_route=/{path}"
        ))
    }
}

/// `port` is `php`, or the test fails showing where they part.
pub(crate) fn same(port: &str, php: &str, name: &str) {
    let at = port
        .bytes()
        .zip(php.bytes())
        .position(|(a, b)| a != b)
        .unwrap_or(port.len().min(php.len()));
    let around = |text: &str| {
        let bytes = text.as_bytes();
        let part = bytes.get(at.saturating_sub(120)..(at + 120).min(bytes.len()));
        String::from_utf8_lossy(part.unwrap_or_default()).into_owned()
    };
    assert_eq!((name, at, around(port)), (name, at, around(php)));
    assert_eq!(port, php, "{name}");
}
