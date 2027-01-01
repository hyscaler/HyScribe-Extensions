// SPDX-License-Identifier: AGPL-3.0-or-later

//! `tests/golden/admin.tsv` (`reference/admin-golden.php`): its forms, and
//! a [`Site`] answering each recorded case as PHP saw it; `admin-addon.tsv`
//! (`reference/admin-addon-golden.php`), the same screens with the test
//! add-on of `reference/oracle.php` on the admin's hooks;
//! `admin-scripts.tsv` (`reference/admin-scripts-golden.php`), the
//! screens' scripts and styles and the editor's REST dry runs.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use super::url::urldecode;
use super::{Kses, Site};
use crate::form::ContactForm;
use crate::json::Json;
use crate::tests::unhex;

const GOLDEN: &str = include_str!("../../tests/golden/admin.tsv");
const ADDON: &str = include_str!("../../tests/golden/admin-addon.tsv");
const SCRIPTS: &str = include_str!("../../tests/golden/admin-scripts.tsv");
const INTEGRATION: &str = include_str!("../../tests/golden/integration.tsv");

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
    forms_of(GOLDEN)
}

/// The forms of the run with the test add-on, the same but for their
/// hashes, which a save dates.
pub(crate) fn addon_forms() -> Vec<Form> {
    forms_of(ADDON)
}

/// The forms of the scripts' run.
pub(crate) fn scripts_forms() -> Vec<Form> {
    forms_of(SCRIPTS)
}

/// The scripts' rows of a kind (`case`, `registered`, `rest` and the
/// others), their fields after it.
pub(crate) fn scripts_rows(kind: &str) -> Vec<Vec<&'static str>> {
    let rows = SCRIPTS
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    rows.filter(|f| f[0] == kind)
        .map(|f| f[1..].to_vec())
        .collect()
}

/// The scripts' run's forms in a test host, as user `user` (the
/// administrator, an editor, an author, a contributor or a visitor) sees
/// the site: each form's post, its slug as PHP's answers give it, its meta
/// and the user's capabilities, which the plugin maps its own to.
pub(crate) fn seed_scripts(state: &mut hyscribe_sdk::test::State, user: u64) {
    use hyscribe_sdk::{ObjectKind, Value};
    let slugs: Vec<(u64, String)> = scripts_rows("rest")
        .into_iter()
        .filter(|f| f[5] == "200")
        .map(|f| {
            let answer = Json::parse(&unhex(f[6])).unwrap();
            let id = answer.get("id").unwrap().string().parse().unwrap();
            (id, answer.get("slug").unwrap().string())
        })
        .collect();
    for Form { form, errors, .. } in scripts_forms() {
        let slug = slugs.iter().find(|(id, _)| *id == form.id);
        state.posts.push(hyscribe_sdk::query::Post {
            id: form.id,
            post_type: crate::form::POST_TYPE.into(),
            status: "publish".into(),
            title: form.title.clone(),
            name: slug.map(|(_, slug)| slug.clone()).unwrap_or_default(),
            ..Default::default()
        });
        let mut meta = Vec::from([
            ("_locale", Value::Text(form.locale.clone())),
            ("_form", Value::Text(form.form.clone())),
            (
                "_additional_settings",
                Value::Text(form.additional_settings.clone()),
            ),
            ("_mail", Value::Json(form.mail.encode())),
            ("_mail_2", Value::Json(form.mail_2.encode())),
            ("_messages", Value::Json(form.messages.encode())),
        ]);
        if errors.truthy() {
            meta.push(("_config_validation", Value::Json(errors.encode())));
        }
        for (key, value) in meta {
            let key = (ObjectKind::Post, form.id, String::from(key));
            state.meta.insert(key, Vec::from([value]));
        }
    }
    let caps: &[&str] = match user {
        1 => &[
            "publish_pages",
            "edit_posts",
            "manage_options",
            "unfiltered_html",
        ],
        801 => &["publish_pages", "edit_posts", "unfiltered_html"],
        802 | 803 => &["edit_posts"],
        _ => &[],
    };
    state.caps = caps.iter().map(|cap| String::from(*cap)).collect();
    state.user = user;
}

fn forms_of(golden: &str) -> Vec<Form> {
    let rows = golden.lines().filter(|line| line.starts_with("form\t"));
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
pub(crate) struct Case {
    pub(crate) name: String,
    pub(crate) user: u64,
    pub(crate) page: String,
    pub(crate) query: String,
    /// `$_POST` as JSON.
    pub(crate) posted: String,
    /// The site has `DISALLOW_UNFILTERED_HTML`.
    pub(crate) filtered: bool,
    pub(crate) answer: String,
    /// The hooks the test add-on logged, one JSON entry a line, for a case
    /// with the add-on.
    pub(crate) hooks: Option<String>,
}

pub(crate) fn pages() -> Vec<Case> {
    pages_of(GOLDEN)
}

/// The screens with the test add-on.
pub(crate) fn addon_pages() -> Vec<Case> {
    pages_of(ADDON)
}

fn pages_of(golden: &str) -> Vec<Case> {
    let rows = golden.lines().filter(|line| line.starts_with("page\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        Case {
            name: f[1].into(),
            user: f[2].parse().unwrap(),
            page: f[3].into(),
            query: unhex(f[4]),
            posted: "[]".into(),
            filtered: f[5] == "1",
            answer: unhex(f[6]),
            hooks: f.get(7).map(|hooks| unhex(hooks)),
        }
    })
    .collect()
}

/// What the dashboard's News widget answers by Ajax.
pub(crate) fn news() -> String {
    let row = GOLDEN.lines().find_map(|line| line.strip_prefix("news\t"));
    unhex(row.unwrap_or_default())
}

/// The recorded saves, copies and deletes.
pub(crate) fn saves() -> Vec<Case> {
    saves_of(GOLDEN)
}

/// The saves and copies with the test add-on.
pub(crate) fn addon_saves() -> Vec<Case> {
    saves_of(ADDON)
}

fn saves_of(golden: &str) -> Vec<Case> {
    let rows = golden.lines().filter(|line| line.starts_with("save\t"));
    rows.map(|line| {
        let f: Vec<&str> = line.split('\t').collect();
        Case {
            name: f[1].into(),
            user: f[2].parse().unwrap(),
            page: "wpcf7".into(),
            query: unhex(f[3]),
            posted: unhex(f[4]),
            filtered: f[5] == "1",
            answer: unhex(f[6]),
            hooks: f.get(7).map(|hooks| unhex(hooks)),
        }
    })
    .collect()
}

/// `integration.tsv` (`reference/integration-golden.php`): its screens and
/// saves, each with the `wpcf7` option it was recorded over.
pub(crate) fn integration() -> Vec<(Case, Json)> {
    let state = |name: &str| {
        let rows = INTEGRATION
            .lines()
            .filter_map(|line| line.strip_prefix("state\t"));
        let found = rows
            .filter_map(|row| row.split_once('\t'))
            .find(|(held, _)| *held == name);
        Json::parse(&unhex(found.unwrap().1)).unwrap()
    };
    let rows = INTEGRATION
        .lines()
        .map(|line| line.split('\t').collect::<Vec<&str>>());
    let cases = rows.filter_map(|f| {
        let (page, query, posted) = match f[0] {
            "page" => (f[3].into(), unhex(f[4]), "[]".into()),
            "save" => (String::from("wpcf7-integration"), unhex(f[3]), unhex(f[4])),
            _ => return None,
        };
        let case = Case {
            name: f[1].into(),
            user: f[2].parse().unwrap(),
            page,
            query,
            posted,
            filtered: f[5] == "1",
            answer: unhex(f[6]),
            hooks: None,
        };
        Some((case, state(f[7])))
    });
    cases.collect()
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
    pub(crate) filtered: bool,
    pub(crate) validated: (String, u64),
    /// `admin_url( 'admin.php' )`.
    pub(crate) admin: String,
    /// The nonces handed out, each a token of a nonce's length.
    nonces: core::cell::RefCell<Vec<String>>,
    /// Whether the test add-on is on the admin's hooks.
    pub(crate) addon: bool,
    /// What the add-on logged, each entry as `wp_json_encode()` writes it.
    pub(crate) log: core::cell::RefCell<Vec<String>>,
    /// What another extension answers `wpcf7_copy`, in place of the add-on.
    pub(crate) copy_answer: Option<String>,
    /// What another extension answers `hyscribe_wpcf7_tag_generators`, in
    /// place of the add-on.
    pub(crate) generators_answer: Option<String>,
    /// The services of the case's `wpcf7` option.
    pub(crate) services: crate::services::Services,
}

impl Golden {
    /// `printed` with each nonce handed out shown as the golden masks it,
    /// and without the C0 controls `wp_kses()` takes out before the golden
    /// reads the markup.
    pub(crate) fn masked(&self, printed: &str) -> String {
        let control =
            |c: char| matches!(c, '\u{1}'..='\u{8}' | '\u{b}' | '\u{c}' | '\u{e}'..='\u{1f}');
        let mut out = printed.replace(control, "");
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
        let validated =
            match case.name.starts_with("list-validated") || case.name == "dashboard-validated" {
                true => ("6.2.6".into(), 1),
                false => (String::new(), 0),
            };
        Golden {
            user: case.user,
            uri: format!("/wp-admin/admin.php?{query}"),
            args: args.collect(),
            posted: Json::parse(&fill(&case.posted)).unwrap(),
            filtered: case.filtered,
            validated,
            nonces: Default::default(),
            admin: "http://127.0.0.1:8081/wp-admin/admin.php".into(),
            addon: case.hooks.is_some(),
            log: Default::default(),
            copy_answer: None,
            generators_answer: None,
            services: Default::default(),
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
        let origin = self.admin.split("/wp-admin/").next();
        origin.unwrap_or_default().into()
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
    fn strip_all_tags(&self, text: &str) -> Result<String, String> {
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
    /// The host's `wp_kses()` of the recorded forms, as WordPress 7.2's: only
    /// their script goes, with what it holds, and CRLF reads as LF.
    fn kses(&self, html: &str, context: Kses) -> Result<String, String> {
        if html == "%fail%" {
            return Err(format!("{context:?} failed"));
        }
        Ok(html.replace("<script>x</script>", "").replace("\r\n", "\n"))
    }
    fn locale(&self) -> String {
        "en_US".into()
    }
    fn bulk_validate(&self) -> (String, u64) {
        self.validated.clone()
    }
    /// The test add-on's `wpcf7_editor_panels`: two panels of its own and
    /// one whose ID is no name.
    fn editor_panels(&self, panels: String, form: String) -> String {
        if !self.addon {
            return panels;
        }
        self.logged("wpcf7_editor_panels", &[&panels]);
        let (form, panels) = (Json::parse(&form).unwrap(), Json::parse(&panels).unwrap());
        let mut entries = match panels {
            Json::Map(entries) => entries,
            _ => Vec::new(),
        };
        let panel = |title: &str, key: &str, value: Json| {
            Json::map(Vec::from([("title", Json::text(title)), (key, value)]))
        };
        let content = Json::Text(addon_panel(&form));
        entries.extend([
            (
                "addon-panel".into(),
                panel("Add-on <b>&</b>", "content", content.clone()),
            ),
            ("9 not a name".into(), panel("Dropped", "content", content)),
            (
                "addon-missing".into(),
                panel(
                    "No callback",
                    "callback",
                    Json::text("cf7_golden_no_such_function"),
                ),
            ),
        ]);
        Json::Map(entries).encode()
    }
    /// The test add-on's generators, added on `wpcf7_admin_init` after
    /// Contact Form 7's: one of its own, Contact Form 7's email field's under
    /// another title, one whose ID is trimmed and one whose ID is no name.
    fn tag_generators(&self, generators: String, form: String) -> String {
        if let Some(answer) = &self.generators_answer {
            return answer.clone();
        }
        if !self.addon {
            return generators;
        }
        let title = Json::parse(&form).unwrap().get("title").unwrap().string();
        let generator = |title: &str, key: &str, value: Json| {
            let entry = [
                ("title", Json::text(title)),
                ("version", Json::text("2")),
                (key, value),
            ];
            Json::map(Vec::from(entry))
        };
        let markup = |id: &str| Json::Text(addon_generator(&title, id));
        let added = [
            (
                "addon-gen".into(),
                generator("Add-on <b>&</b>", "content", markup("addon-gen")),
            ),
            (
                "email".into(),
                generator(
                    "Email <i>",
                    "callback",
                    Json::text("wpcf7_tag_generator_text"),
                ),
            ),
            (
                " addon-trimmed ".into(),
                generator("Trimmed", "content", markup("addon-trimmed")),
            ),
            (
                "9 not a name".into(),
                generator("Dropped", "content", markup("9 not a name")),
            ),
        ];
        // Contact Form 7's 14, then the add-on's after them.
        let added = Json::Map(Vec::from(added)).encode();
        let held = generators.strip_suffix('}').unwrap();
        format!("{held},{}", added.strip_prefix('{').unwrap())
    }
    /// The test add-on's `wpcf7_admin_footer`.
    fn admin_footer(&self, form: String) -> String {
        if !self.addon {
            return String::new();
        }
        self.logged("wpcf7_admin_footer", &[&form]);
        let title = Json::parse(&form).unwrap().get("title").unwrap().string();
        format!(
            "<div id=\"addon-footer\" data-title=\"{}\"></div>",
            hyscribe_sdk::format::esc_attr(&title)
        )
    }
    /// The test add-on's `wpcf7_copy`: a message naming the original and a
    /// property `set_properties()` leaves out.
    fn copy(&self, new: String, original: String) -> String {
        if let Some(answer) = &self.copy_answer {
            return answer.clone();
        }
        if !self.addon {
            return new;
        }
        self.logged("wpcf7_copy", &[&new, &original]);
        // The add-on's messages with its own after them, and a property
        // set_properties() leaves out; the rest of the copy as it was.
        let id = Json::parse(&original).unwrap().get("id").unwrap().encode();
        let copy = Json::parse(&new).unwrap();
        let messages = copy.get("properties").unwrap().get("messages").unwrap();
        let held = messages.encode();
        let held = held.strip_suffix('}').unwrap();
        let messages = Json::parse(&format!("{held},\"addon_copied\":{id}}}")).unwrap();
        let properties = Json::map(Vec::from([
            ("messages", messages),
            ("addon_unknown", Json::text("kept out")),
        ]));
        Json::map(Vec::from([("properties", properties)])).encode()
    }
    fn services(&self) -> crate::services::Services {
        self.services.clone()
    }
}

impl Golden {
    /// The add-on's log entry of `hook` with its arguments, each JSON.
    pub(crate) fn logged(&self, hook: &str, args: &[&str]) {
        let args = args.iter().map(|arg| Json::parse(arg).unwrap());
        let entry = core::iter::once(Json::text(hook)).chain(args);
        self.log
            .borrow_mut()
            .push(Json::List(entry.collect()).encode());
    }
}

/// What the test add-on's generator prints in the dialog of `id` for a form
/// titled `title`.
fn addon_generator(title: &str, id: &str) -> String {
    use hyscribe_sdk::format::{esc_attr, esc_html};
    format!(
        "<header class=\"description-box\">\n\t<h3>Add-on &amp; {}</h3>\n</header>\n<div class=\"control-box\">\n\t<input type=\"text\" data-tag-part=\"name\" aria-label=\"{}\" onclick=\"x()\" />\n</div>\n<footer class=\"insert-box\"><input type=\"text\" data-tag-part=\"tag\" readonly /></footer>\n",
        esc_html(title),
        esc_attr(&format!("tag-generator-panel-{id}")),
    )
}

/// What the test add-on's panel prints for `form`.
fn addon_panel(form: &Json) -> String {
    use hyscribe_sdk::format::{esc_attr, esc_html};
    let field = |key: &str| form.get(key).map(Json::string).unwrap_or_default();
    format!(
        "<div class=\"addon-panel\" data-form='{}'>\n<h2>Add-on &amp; {}</h2>\n<input type=checkbox name=\"addon-field\" value=\"1\" checked>\n<textarea name=\"addon-text\">{}</textarea><br>\n<span style=\"color: red;\" onclick=\"x()\">x</span></div>",
        esc_attr(&field("id")),
        esc_html(&field("title")),
        crate::escape::esc_textarea("a'b \"q\"\r\n<b> & \u{0}\u{1}"),
    )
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
