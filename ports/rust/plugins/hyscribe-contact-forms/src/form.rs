// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPCF7_ContactForm` (`includes/contact-form.php`): a contact form read
//! from its post and meta, and its markup, `form_html()`.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{ObjectKind, Value, auth, hooks, meta, query};

use crate::escape::esc_url;
use crate::form_tag::{FormTag, Piece, pieces, scan};
use crate::formatter::{
    Formatter, PLACEHOLDER_BLOCK, PLACEHOLDER_INLINE, autop, normalize_start_tag,
};
use crate::json::Json;
use crate::posted::Posted;
use crate::services::Services;
use crate::tags::{Render, reference};
use crate::text::{Att, sanitize_html_class};
use crate::{ContactForm7, VERSION, why};

/// The post type.
pub(crate) const POST_TYPE: &str = "wpcf7_contact_form";

/// A contact form.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct ContactForm {
    /// Its post's id.
    pub id: u64,
    /// Its post's title.
    pub title: String,
    /// `_locale`, as stored.
    pub locale: String,
    /// The `form` property: the template.
    pub form: String,
    /// The `additional_settings` property.
    pub additional_settings: String,
    /// The `mail` property, as stored.
    pub(crate) mail: Json,
    /// The `mail_2` property.
    pub(crate) mail_2: Json,
    /// The `messages` property.
    pub(crate) messages: Json,
}

/// A meta value as `get_post_meta( $id, $key, true )` gives it.
fn single_meta(id: u64, key: &str) -> Result<Option<Value>, String> {
    let values = meta::get(ObjectKind::Post, id, key).map_err(why)?;
    Ok(values.into_iter().next())
}

/// A meta value's text: a string as it is, a number as PHP prints it.
fn meta_text(value: Option<Value>) -> String {
    match value {
        Some(Value::Text(text)) => text,
        Some(Value::Int(n)) => n.to_string(),
        _ => String::new(),
    }
}

impl ContactForm {
    /// `wpcf7_contact_form( $id )`: the contact form of post `id`, none
    /// when it is not one.
    pub fn find(id: u64) -> Result<Option<ContactForm>, String> {
        let post = query::get_post(id).map_err(why)?;
        let Some(post) = post.filter(|post| post.post_type == POST_TYPE) else {
            return Ok(None);
        };
        let keys = [
            "_locale",
            "_form",
            "_additional_settings",
            "_mail",
            "_mail_2",
            "_messages",
        ];
        let values = keys.map(|key| single_meta(post.id, key));
        let values: Vec<Option<Value>> = values.into_iter().collect::<Result<_, _>>()?;
        let mut values = values.into_iter();
        let mut text = || meta_text(values.next().flatten());
        let (locale, form, additional_settings) = (text(), text(), text());
        let mut array = || match values.next().flatten() {
            Some(Value::Json(json)) => Json::parse(&json).unwrap_or(Json::Null),
            _ => Json::Null,
        };
        let mut form = ContactForm {
            id: post.id,
            title: post.title,
            locale,
            form,
            additional_settings,
            mail: array(),
            mail_2: array(),
            messages: array(),
        };
        form.filter_properties();
        Ok(Some(form))
    }

    /// `wpcf7_contact_form_properties` of the form's properties, in PHP's
    /// order, with the form as JSON; the answer read as `(array)` reads it,
    /// a property it lacks left empty.
    fn filter_properties(&mut self) {
        let args = [Value::Json(form_json(self, &scan(&self.form)).encode())];
        let given = Value::Json(self.properties().encode());
        let answer = hooks::filter::<ContactForm7>("wpcf7_contact_form_properties", given, &args);
        let Value::Json(json) = answer else {
            return;
        };
        let answer = Json::parse(&json).unwrap_or(Json::Null);
        let property = |name: &str| answer.get(name).cloned().unwrap_or(Json::Null);
        self.form = property("form").string();
        self.mail = property("mail");
        self.mail_2 = property("mail_2");
        self.messages = property("messages");
        self.additional_settings = property("additional_settings").string();
    }

    /// `get_properties()`, in PHP's order, a property never set an empty
    /// array.
    pub(crate) fn properties(&self) -> Json {
        let array = |json: &Json| match json {
            Json::Null => Json::List(Vec::new()),
            json => json.clone(),
        };
        Json::map(Vec::from([
            ("form", Json::text(&self.form)),
            ("mail", array(&self.mail)),
            ("mail_2", array(&self.mail_2)),
            ("messages", array(&self.messages)),
            ("additional_settings", Json::text(&self.additional_settings)),
        ]))
    }

    /// `set_properties( $properties )` of an answer: each of the five
    /// properties it holds replaces the form's, any other key is left out.
    pub(crate) fn set_properties(&mut self, properties: &Json) {
        let given = |name: &str| properties.get(name).cloned();
        if let Some(form) = given("form") {
            self.form = form.string();
        }
        if let Some(mail) = given("mail") {
            self.mail = mail;
        }
        if let Some(mail_2) = given("mail_2") {
            self.mail_2 = mail_2;
        }
        if let Some(messages) = given("messages") {
            self.messages = messages;
        }
        if let Some(settings) = given("additional_settings") {
            self.additional_settings = settings.string();
        }
    }

    /// The first form `query` finds, as `WPCF7_ContactForm::find()` with
    /// `posts_per_page` 1 runs it.
    fn first(var: (&str, &str)) -> Result<Option<ContactForm>, String> {
        let found = query::Query::new()
            .var("post_status", "\"any\"")
            .var("posts_per_page", "1")
            .var("offset", "0")
            .var("orderby", "\"ID\"")
            .var("order", "\"ASC\"")
            .var(var.0, var.1)
            .var("post_type", &hyscribe_sdk::json::string(POST_TYPE))
            .posts()
            .map_err(why)?;
        match found.posts.first() {
            Some(post) => ContactForm::find(post.id),
            None => Ok(None),
        }
    }

    /// `wpcf7_get_contact_form_by_hash( $hash )`.
    pub(crate) fn by_hash(hash: &str) -> Result<Option<ContactForm>, String> {
        let hex = hash
            .bytes()
            .all(|b| b.is_ascii_digit() || (b'a'..=b'f').contains(&b));
        if hash.len() < 7 || !hex {
            return Ok(None);
        }
        let value = hyscribe_sdk::json::string(&format!("^{hash}"));
        let clause = format!(r#"[{{"key":"_hash","compare":"REGEXP","value":{value}}}]"#);
        ContactForm::first(("meta_query", &clause))
    }

    /// `wpcf7_get_contact_form_by_title( $title )`.
    pub(crate) fn by_title(title: &str) -> Result<Option<ContactForm>, String> {
        if title.is_empty() {
            return Ok(None);
        }
        ContactForm::first(("title", &hyscribe_sdk::json::string(title)))
    }

    /// `locale()`: the stored locale when `wpcf7_is_valid_locale()`.
    pub(crate) fn locale(&self) -> &str {
        if valid_locale(&self.locale) {
            &self.locale
        } else {
            ""
        }
    }

    /// `additional_setting( $name )`'s first value.
    fn pref(&self, name: &str) -> Option<&str> {
        self.additional_settings.split('\n').find_map(|line| {
            let (key, value) = line.split_once(':')?;
            let key = key.trim_end_matches([' ', '\t']);
            let named =
                !key.is_empty() && key.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'_');
            (named && key == name).then(|| crate::text::trim(value))
        })
    }

    /// `is_true( $name )`.
    pub(crate) fn is_true(&self, name: &str) -> bool {
        self.pref(name)
            .is_some_and(|value| ["on", "true", "1"].contains(&value))
    }
}

/// The form as other extensions get it in place of PHP's object: its
/// `id` (`null` for one not saved yet, as `id()` answers), `title`,
/// `locale` and `form_tags`.
pub(crate) fn form_json(form: &ContactForm, tags: &[FormTag]) -> Json {
    Json::map(form_entries(form, tags_json(tags)))
}

/// The form as the hooks HyScribe adds hand it to other extensions
/// (`hyscribe_wpcf7_form_tag_html`, and `wpcf7_posted_data`, `wpcf7_spam`,
/// `wpcf7_refill_response` and `wpcf7_feedback_response`, where PHP's
/// extensions read `WPCF7_ContactForm::get_current()`): as [`form_json`],
/// each form-tag in full as [`tag_json`] gives it.
pub(crate) fn full_form_json(form: &ContactForm, tags: &[FormTag]) -> Json {
    let tags = Json::List(tags.iter().map(tag_json).collect());
    Json::map(form_entries(form, tags))
}

fn form_entries(form: &ContactForm, tags: Json) -> Vec<(&'static str, Json)> {
    let id = match form.id {
        0 => Json::Null,
        id => Json::Number(id.to_string()),
    };
    Vec::from([
        ("id", id),
        ("title", Json::text(&form.title)),
        ("locale", Json::text(form.locale())),
        ("form_tags", tags),
    ])
}

/// The form as the admin's hooks hand it to other extensions: as
/// [`form_json`], with its `properties` as `get_properties()` answers them.
pub(crate) fn admin_json(form: &ContactForm) -> Json {
    let mut entries = form_entries(form, tags_json(&scan(&form.form)));
    entries.push(("properties", form.properties()));
    Json::map(entries)
}

/// A form-tag in full, as `WPCF7_FormTag` has it: its `type`,
/// `basetype`, `name`, `options`, `raw_values`, `values`, `labels`,
/// `attr` and `content`.
pub(crate) fn tag_json(tag: &FormTag) -> Json {
    let texts = |items: &[String]| Json::List(items.iter().map(|item| Json::text(item)).collect());
    Json::map(Vec::from([
        ("type", Json::text(&tag.kind)),
        ("basetype", Json::text(&tag.basetype)),
        ("name", Json::text(&tag.name)),
        ("options", texts(&tag.options)),
        ("raw_values", texts(&tag.raw_values)),
        ("values", texts(&tag.values)),
        ("labels", texts(&tag.labels)),
        ("attr", Json::text(&tag.attr)),
        ("content", Json::text(&tag.content)),
    ]))
}

/// Form-tags as other extensions get them: each one's `type`, `basetype`
/// and `name`.
pub(crate) fn tags_json(tags: &[FormTag]) -> Json {
    let tags = tags.iter().map(|tag| {
        Json::map(Vec::from([
            ("type", Json::text(&tag.kind)),
            ("basetype", Json::text(&tag.basetype)),
            ("name", Json::text(&tag.name)),
        ]))
    });
    Json::List(tags.collect())
}

/// `wpcf7_is_valid_locale( $locale )`.
pub(crate) fn valid_locale(locale: &str) -> bool {
    let (language, region) = locale.split_once('_').unwrap_or((locale, ""));
    let language_ok =
        (2..=3).contains(&language.len()) && language.bytes().all(|b| b.is_ascii_lowercase());
    let region_ok = !locale.contains('_')
        || region.len() >= 2 && region.bytes().all(|b| b.is_ascii_alphabetic() || b == b'_');
    language_ok && region_ok
}

/// What `form_html()` reads of the page it prints in.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Page {
    /// `wpcf7_get_request_uri()`.
    pub request_uri: String,
    /// `home_url()`.
    pub home: String,
    /// The `html_type` option.
    pub html_type: String,
    /// `get_the_ID()` when `in_the_loop()`.
    pub in_loop: Option<u64>,
    /// `is_rtl()`, the direction of a form without a locale.
    pub rtl: bool,
}

/// A shortcode attribute, empty when missing.
fn att<'a>(atts: &'a BTreeMap<String, String>, name: &str) -> &'a str {
    atts.get(name).map_or("", String::as_str)
}

/// `preg_replace( '/[^A-Za-z0-9:._-]/', '', $text )`.
fn html_name(text: &str) -> String {
    let ok = |c: &char| c.is_ascii_alphanumeric() || ":._-".contains(*c);
    text.chars().filter(ok).collect()
}

/// `form_html( $options )`: the form's markup, or why the port cannot
/// print it. `found` counts the forms given a unit tag, as
/// `WPCF7_ContactForm::$found_items` does.
pub fn form_html(
    form: &ContactForm,
    atts: &BTreeMap<String, String>,
    page: &Page,
    found: &mut u32,
) -> Result<String, String> {
    if att(atts, "output") == "raw_form" {
        return Ok(format!(
            "<pre class=\"wpcf7-raw-form\"><code>{}</code></pre>",
            esc_html(&form.form)
        ));
    }
    if form.is_true("subscribers_only") && !auth::can("wpcf7_submit", &[Value::Int(form.id as i64)])
    {
        let notice = translate("This contact form is available only for logged in users.");
        return Ok(format!(
            "<p class=\"wpcf7-subscribers-only\">{}</p>",
            esc_html(&notice)
        ));
    }
    let services = crate::services::Services::read()?;
    *found += 1;
    let unit_tag = match page.in_loop {
        Some(post) => format!("wpcf7-f{}-p{post}-o{found}", form.id),
        None => format!("wpcf7-f{}-o{found}", form.id),
    };
    let action = page.request_uri.split('#').next().unwrap_or_default();
    let action = format!("{action}#{unit_tag}");
    if action.starts_with("//") || !action.starts_with('/') && !action.starts_with(&page.home) {
        let error = esc_html(&translate("Error:"));
        let message = esc_html(&translate("Invalid action URL is detected."));
        return Ok(format!(
            "<p class=\"wpcf7-invalid-action-url\"><strong>{error}</strong> {message}</p>"
        ));
    }
    let lang = form.locale.replace('_', "-");
    let lang = short_lang(&lang).unwrap_or(&lang).to_string();
    let lang_name = if page.html_type == "text/html" {
        "lang"
    } else {
        "xml:lang"
    };
    let rtl = match form.locale.as_str() {
        "" => page.rtl,
        locale => ["ar", "ary", "azb", "fa_IR", "haz", "he_IL", "ps", "ug_CN"].contains(&locale),
    };
    let div = [
        ("class", Att::text("wpcf7 no-js")),
        ("id", Att::text(&unit_tag)),
        (lang_name, Att::Text(lang)),
        ("dir", Att::text(if rtl { "rtl" } else { "ltr" })),
        ("data-wpcf7-id", Att::Text(form.id.to_string())),
    ];
    let posted = Posted::of(&unit_tag)?;
    let mut html = format!("\n<div {}>", crate::text::format_atts(&div));
    html.push_str(&screen_reader_response(posted.as_ref()));
    let status = posted.as_ref().map_or("init".into(), Posted::status_class);
    let mut class = format!("wpcf7-form {status}");
    let html_class = att(atts, "html_class");
    if !html_class.is_empty() {
        class.push(' ');
        class.push_str(html_class);
    }
    if form.is_true("demo_mode") {
        class.push_str(" demo");
    }
    let mut classes: Vec<String> = Vec::new();
    for name in class.split(' ').map(sanitize_html_class) {
        if crate::text::truthy(&name) && !classes.contains(&name) {
            classes.push(name);
        }
    }
    let mut class = classes.join(" ");
    if form.is_true("acceptance_as_validation") {
        class.push_str(" wpcf7-acceptance-as-validation");
    }
    let (id, name) = (
        html_name(att(atts, "html_id")),
        html_name(att(atts, "html_name")),
    );
    let title = att(atts, "html_title");
    let title = if title.is_empty() {
        translate("Contact form")
    } else {
        title.into()
    };
    let some = |text: String| Att::of(Some(text).filter(|text| !text.is_empty()));
    let tags = scan(&form.form);
    // `wpcf7_file_form_enctype_filter()` on `wpcf7_form_enctype`.
    let uploads = tags
        .iter()
        .any(|tag| crate::form_tag::supports(&tag.kind, crate::form_tag::Feature::FileUploading));
    let enctype = uploads.then(|| "multipart/form-data".to_string());
    let form_atts = [
        ("action", Att::Text(esc_url(&action))),
        ("method", Att::text("post")),
        ("class", some(class)),
        ("id", some(id)),
        ("name", some(name)),
        ("aria-label", Att::Text(title)),
        ("enctype", Att::of(enctype)),
        ("novalidate", Att::On),
        ("data-status", Att::Text(status)),
    ];
    html.push_str(&format!(
        "<form {}>\n",
        crate::text::format_atts(&form_atts)
    ));
    html.push_str(&hidden_fields(form, &unit_tag, page, &services));
    let mut render = Render::new(atts.clone());
    render.posted = posted;
    render.form = full_form_json(form, &tags);
    render.services = services;
    render.tags = tags.clone();
    let elements = replace_all_form_tags(&form.form, &mut render)?;
    // `wpcf7_turnstile_prepend_widget()` on `wpcf7_form_elements`.
    if let (Some(keys), false) = (
        &render.services.turnstile,
        tags.iter().any(|tag| tag.kind == "turnstile"),
    ) {
        let tag = FormTag {
            kind: "turnstile".into(),
            basetype: "turnstile".into(),
            ..FormTag::default()
        };
        html.push_str(&crate::services::turnstile_widget(keys, &tag));
        html.push_str("\n\n");
    }
    html.push_str(&elements);
    if render.responses == 0 {
        html.push_str(&render.response());
    }
    html.push_str("\n</form>\n</div>\n");
    Ok(html)
}

/// `screen_reader_response()`: the response and a link to each invalid
/// field's tip when posted.
fn screen_reader_response(posted: Option<&Posted>) -> String {
    let (response, items) = match posted {
        Some(posted) => {
            let items = posted.invalid.iter().map(|(name, reason, idref)| {
                let mut item = esc_html(reason);
                if let Some(idref) = idref {
                    item = format!("<a href=\"#{}\">{item}</a>", esc_attr(idref));
                }
                let id = esc_attr(&reference(&posted.unit_tag, name));
                format!("<li id=\"{id}\">{item}</li>")
            });
            (esc_html(&posted.response), items.collect::<Vec<String>>())
        }
        None => (String::new(), Vec::new()),
    };
    format!(
        "\n<div class=\"screen-reader-response\"><p role=\"status\" aria-live=\"polite\" aria-atomic=\"true\">{response}</p> <ul>{}</ul></div>\n",
        items.join("\n")
    )
}

/// `/^([a-z]+-[a-z]+)-/i` of a language tag: its first two parts.
fn short_lang(lang: &str) -> Option<&str> {
    let (first, rest) = lang.split_once('-')?;
    let (second, _) = rest.split_once('-')?;
    let letters = |part: &str| !part.is_empty() && part.bytes().all(|b| b.is_ascii_alphabetic());
    let kept = lang.get(..first.len() + 1 + second.len());
    kept.filter(|_| letters(first) && letters(second))
}

/// `form_hidden_fields()`: with `subscribers_only` the nonce is active.
fn hidden_fields(form: &ContactForm, unit_tag: &str, page: &Page, services: &Services) -> String {
    let mut fields = Vec::from([
        ("_wpcf7", form.id.to_string()),
        ("_wpcf7_version", VERSION.into()),
        ("_wpcf7_locale", form.locale().into()),
        ("_wpcf7_unit_tag", unit_tag.into()),
        (
            "_wpcf7_container_post",
            page.in_loop.unwrap_or(0).to_string(),
        ),
        ("_wpcf7_posted_data_hash", String::new()),
    ]);
    if form.is_true("subscribers_only") && auth::current_user() != 0 {
        fields.push(("_wpnonce", auth::create_nonce("wp_rest")));
    }
    let mut fields: Vec<(String, Att)> = fields
        .into_iter()
        .map(|(name, value)| (name.into(), Att::Text(value)))
        .collect();
    let mut filtered = filtered_hidden_fields();
    // `wpcf7_recaptcha_add_hidden_fields()` at 100: `array_merge()`.
    if services.recaptcha.is_some() {
        let name = "_wpcf7_recaptcha_response";
        match filtered.iter_mut().find(|(held, _)| held == name) {
            Some(field) => field.1 = Att::Text(String::new()),
            None => filtered.push((name.into(), Att::Text(String::new()))),
        }
    }
    for (name, value) in filtered {
        if !fields.iter().any(|(held, _)| *held == name) {
            fields.push((name, value));
        }
    }
    let mut formatter = Formatter::new();
    formatter.append_start_tag(
        "fieldset",
        &[("class", Att::text("hidden-fields-container"))],
        "",
    );
    for (name, value) in fields {
        let atts = [
            ("type", Att::text("hidden")),
            ("name", Att::Text(name)),
            ("value", value),
        ];
        formatter.append_start_tag("input", &atts, "");
    }
    formatter.output() + "\n"
}

/// What `wpcf7_form_hidden_fields` adds to an empty array, each value as
/// `wpcf7_format_atts()` takes it: a list's keys are its indexes.
fn filtered_hidden_fields() -> Vec<(String, Att)> {
    let empty = Value::Json("[]".into());
    let answer = hooks::filter::<ContactForm7>("wpcf7_form_hidden_fields", empty, &[]);
    let Value::Json(json) = answer else {
        return Vec::new();
    };
    let entries = match Json::parse(&json) {
        Some(Json::Map(entries)) => entries,
        Some(Json::List(items)) => items
            .into_iter()
            .enumerate()
            .map(|(n, item)| (n.to_string(), item))
            .collect(),
        _ => Vec::new(),
    };
    let att = |value: Json| match value {
        Json::Text(text) | Json::Number(text) => Att::Text(text),
        Json::Bool(true) => Att::On,
        _ => Att::Off,
    };
    let fields = entries.into_iter().map(|(name, value)| (name, att(value)));
    fields.collect()
}

/// `replace_all_form_tags()`: the template through `wpcf7_autop()`, its
/// form-tags kept aside, then each form-tag replaced by its markup.
fn replace_all_form_tags(form: &str, render: &mut Render) -> Result<String, String> {
    let mut held = String::with_capacity(form.len());
    let mut kept: Vec<(String, String)> = Vec::new();
    for piece in crate::form_tag::matches(form) {
        match piece {
            (text, None) => held.push_str(text),
            (whole, Some(block)) => {
                let name = if block {
                    PLACEHOLDER_BLOCK
                } else {
                    PLACEHOLDER_INLINE
                };
                let (placeholder, _) =
                    normalize_start_tag(&format!("<{name} id=\"tag-{}\" />", kept.len()));
                held.push_str(&placeholder);
                kept.push((placeholder, whole.into()));
            }
        }
    }
    let mut formatted = autop(&held);
    for (placeholder, whole) in kept {
        formatted = formatted.replace(&placeholder, &whole);
    }
    let mut out = String::with_capacity(formatted.len());
    for piece in pieces(&formatted) {
        match piece {
            Piece::Text(text) => out.push_str(text),
            Piece::Tag { before, tag, after } => {
                out.push_str(before);
                out.push_str(&render.tag(&tag)?);
                out.push_str(after);
            }
        }
    }
    Ok(out)
}

#[cfg(test)]
mod tests;
