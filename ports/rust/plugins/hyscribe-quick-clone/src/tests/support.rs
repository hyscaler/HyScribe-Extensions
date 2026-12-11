// SPDX-License-Identifier: AGPL-3.0-or-later

//! A stand-in for WordPress that answers from what PHP answered and writes
//! down the calls the port makes, in the form `reference/golden.php` records them.

use std::collections::HashMap;

use hyscribe_sdk::Value;
use serde_json::Value as Json;

use crate::copy::{NewPost, Source, TypeInfo, Wp};
use crate::php::Param;

/// One golden file's rows of a case: kind and JSON text.
pub fn rows<'a>(file: &'a str, case: &str) -> Vec<(&'a str, &'a str)> {
    file.lines()
        .filter_map(|line| {
            let mut parts = line.splitn(3, '\t');
            let (name, kind, json) = (parts.next()?, parts.next()?, parts.next()?);
            (name == case).then_some((kind, json))
        })
        .collect()
}

/// The cases a golden file holds, in order.
pub fn cases(file: &str) -> Vec<&str> {
    let mut out: Vec<&str> = Vec::new();
    for line in file.lines() {
        let name = line.split('\t').next().unwrap_or_default();
        if out.last() != Some(&name) {
            out.push(name);
        }
    }
    out
}

pub fn json(text: &str) -> Json {
    serde_json::from_str(text).unwrap()
}

pub fn param(value: &Json) -> Param {
    match value {
        Json::Null => Param::Unset,
        Json::String(text) => Param::Text(text.clone()),
        Json::Array(items) => Param::List {
            has_items: !items.is_empty(),
        },
        other => panic!("{other}"),
    }
}

pub fn text(value: &Json) -> String {
    value.as_str().unwrap().to_string()
}

fn meta_value(value: &Json) -> Value {
    match value {
        Json::String(text) => Value::Text(text.clone()),
        Json::Number(n) if n.is_i64() => Value::Int(n.as_i64().unwrap()),
        Json::Bool(b) => Value::Bool(*b),
        Json::Null => Value::Null,
        other => Value::Json(other.to_string()),
    }
}

fn value_json(value: &Value) -> String {
    match value {
        Value::Text(text) => serde_json::to_string(text).unwrap(),
        Value::Json(json) => json.clone(),
        Value::Int(n) => n.to_string(),
        Value::Bool(b) => b.to_string(),
        Value::Null => String::from("null"),
        Value::Float(f) => f.to_string(),
    }
}

fn quoted(text: &str) -> String {
    serde_json::to_string(text).unwrap()
}

/// The id `wp_insert_post()` answers, which the golden shows as `%new%`.
pub const NEW: u64 = 700;

/// WordPress as one golden case describes it.
#[derive(Default)]
pub struct Fake {
    pub user: u64,
    pub caps: HashMap<String, bool>,
    pub post: Option<Source>,
    pub kind: Option<TypeInfo>,
    pub types: HashMap<String, TypeInfo>,
    pub taxonomies: Vec<String>,
    pub terms: HashMap<String, Vec<String>>,
    pub meta_keys: Vec<String>,
    pub meta: HashMap<String, Vec<Value>>,
    pub nonce: Option<(String, String, bool)>,
    pub prefixes: Option<Vec<String>>,
    pub insert_error: Option<String>,
    pub insert_zero: bool,
    pub calls: Vec<String>,
}

impl Fake {
    /// Reads a copy case's input rows.
    pub fn load(file: &str, case: &str) -> (Fake, crate::copy::Request, crate::settings::Settings) {
        let mut fake = Fake::default();
        let mut request = None;
        let mut settings = crate::settings::Settings::default();
        for (kind, text) in rows(file, case) {
            let value = json(text);
            match kind {
                "user" => fake.user = value.as_u64().unwrap(),
                "post" if !value.is_null() => {
                    fake.post = Some(Source {
                        author: value["author"].as_u64().unwrap(),
                        comment_status: self::text(&value["comment_status"]),
                        ping_status: self::text(&value["ping_status"]),
                        content: self::text(&value["content"]),
                        excerpt: self::text(&value["excerpt"]),
                        parent: value["parent"].as_u64().unwrap(),
                        password: self::text(&value["password"]),
                        title: self::text(&value["title"]),
                        post_type: self::text(&value["type"]),
                        to_ping: self::text(&value["to_ping"]),
                        menu_order: value["menu_order"].as_i64().unwrap(),
                    })
                }
                "type" if !value.is_null() => {
                    let info = TypeInfo {
                        show_ui: value["show_ui"].as_bool().unwrap(),
                        create_posts: self::text(&value["create"]),
                        publish_posts: self::text(&value["publish"]),
                    };
                    fake.types.insert(self::text(&value["name"]), info.clone());
                    fake.kind = Some(info);
                }
                "taxonomies" => {
                    fake.taxonomies = value.as_array().unwrap().iter().map(self::text).collect()
                }
                "terms" => {
                    let slugs = value[1]
                        .as_array()
                        .unwrap()
                        .iter()
                        .map(self::text)
                        .collect();
                    fake.terms.insert(self::text(&value[0]), slugs);
                }
                "metakeys" => {
                    fake.meta_keys = value.as_array().unwrap().iter().map(self::text).collect()
                }
                "meta" => {
                    let values = value[1]
                        .as_array()
                        .unwrap()
                        .iter()
                        .map(meta_value)
                        .collect();
                    fake.meta.insert(self::text(&value[0]), values);
                }
                "caps" => {
                    for (cap, answer) in value.as_object().unwrap() {
                        fake.caps.insert(cap.clone(), answer.as_bool().unwrap());
                    }
                }
                "option" => {
                    if !value.is_null() && value != Json::Bool(false) {
                        settings = crate::settings::Settings::parse(text);
                    }
                }
                "req" => {
                    fake.nonce = Some((
                        self::text(&value["action"]),
                        self::text(&value["nonce"]),
                        value["nonce_ok"].as_bool().unwrap(),
                    ));
                    request = Some(crate::copy::Request {
                        get_post: param(&value["get"]),
                        post_post: param(&value["post"]),
                        nonce: if value["nonce"] == "" {
                            Param::Unset
                        } else {
                            param(&value["nonce"])
                        },
                    });
                }
                _ => {}
            }
        }
        (fake, request.unwrap(), settings)
    }
}

impl Wp for Fake {
    fn verify_nonce(&mut self, nonce: &str, action: &str) -> bool {
        let (expected_action, expected_nonce, valid) = self.nonce.clone().unwrap();
        assert_eq!(
            (action, nonce),
            (expected_action.as_str(), expected_nonce.as_str())
        );
        valid
    }

    fn create_nonce(&mut self, _action: &str) -> String {
        String::from("%nonce%")
    }

    fn user(&mut self) -> u64 {
        self.user
    }

    fn can(&mut self, cap: &str, post: Option<i64>) -> bool {
        let key = post.map_or_else(|| cap.to_string(), |id| format!("{cap}:{id}"));
        *self
            .caps
            .get(&key)
            .unwrap_or_else(|| panic!("no answer for {key}"))
    }

    fn get_post(&mut self, id: u64) -> Option<Source> {
        assert!(id > 0);
        self.post.clone()
    }

    fn post_type(&mut self, name: &str) -> Option<TypeInfo> {
        self.types.get(name).cloned()
    }

    fn insert_post(&mut self, post: &NewPost) -> Result<u64, String> {
        if let Some(message) = &self.insert_error {
            return Err(message.clone());
        }
        if self.insert_zero {
            return Ok(0);
        }
        self.calls.push(format!(
            "call-insert\t{{\"comment_status\":{},\"ping_status\":{},\"post_author\":{},\"post_content\":{},\"post_excerpt\":{},\"post_parent\":{},\"post_password\":{},\"post_status\":{},\"post_title\":{},\"post_type\":{},\"to_ping\":{},\"menu_order\":{}}}",
            quoted(&post.comment_status),
            quoted(&post.ping_status),
            post.author,
            quoted(&post.content),
            quoted(&post.excerpt),
            post.parent,
            quoted(&post.password),
            quoted(&post.status),
            quoted(&post.title),
            quoted(&post.post_type),
            quoted(&post.to_ping),
            post.menu_order,
        ));
        Ok(NEW)
    }

    fn taxonomies(&mut self, _post_type: &str) -> Vec<String> {
        self.taxonomies.clone()
    }

    fn term_slugs(&mut self, _id: u64, taxonomy: &str) -> Vec<String> {
        self.terms[taxonomy].clone()
    }

    fn set_terms(&mut self, id: u64, slugs: &[String], taxonomy: &str) {
        assert_eq!(id, NEW);
        let slugs: Vec<String> = slugs.iter().map(|s| quoted(s)).collect();
        self.calls.push(format!(
            "call-terms\t[\"%new%\",[{}],{},false]",
            slugs.join(","),
            quoted(taxonomy)
        ));
    }

    fn meta_keys(&mut self, _id: u64) -> Vec<String> {
        self.meta_keys.clone()
    }

    fn meta_values(&mut self, _id: u64, key: &str) -> Vec<Value> {
        self.meta[key].clone()
    }

    fn update_meta(&mut self, id: u64, key: &str, value: &Value) {
        assert_eq!(id, NEW);
        self.calls.push(format!(
            "call-meta\t[\"%new%\",{},{}]",
            quoted(key),
            value_json(value)
        ));
    }

    fn safe_meta_prefixes(&mut self, prefixes: Vec<String>) -> Vec<String> {
        self.prefixes.clone().unwrap_or(prefixes)
    }

    fn admin_url(&mut self, path: &str) -> String {
        format!("http://127.0.0.1:18073/wp-admin/{path}")
    }

    fn esc_url_raw(&mut self, url: &str) -> String {
        String::from(url)
    }

    fn translate(&mut self, text: &str) -> String {
        String::from(text)
    }
}
