// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Frontend::output()`: a saved form's markup, from its container to its
//! submit button.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use crate::fields::{self, Ctx, plain};
use crate::json::Json;
use crate::php::{self, Pairs, html_attributes};
use crate::rng::Mt;
use crate::token;

/// `wpforms_settings`, as `wpforms_setting()` reads it.
pub(crate) struct Options(pub(crate) Json);

impl Options {
    /// The setting when it is not empty.
    pub(crate) fn setting(&self, key: &str) -> Option<String> {
        self.0
            .get(key)
            .filter(|value| value.truthy())
            .map(|value| php::stripslashes(&value.string()))
    }

    /// `(int) wpforms_setting( $key, $default )`.
    pub(crate) fn int(&self, key: &str, default: i64) -> i64 {
        self.setting(key).map_or(default, |text| {
            i64::try_from(php::absint(&text)).unwrap_or(0)
        })
    }

    /// The modern render engine, `wpforms_get_render_engine()`.
    pub(crate) fn modern(&self) -> bool {
        self.setting("modern-markup").is_some()
    }
}

/// What a form reads of the page it is on.
pub(crate) struct Page {
    /// `$_SERVER['REQUEST_URI']`.
    pub(crate) request_uri: String,
    /// The home URL's scheme, host and port.
    pub(crate) origin: String,
    /// The queried id on a singular page.
    pub(crate) singular: Option<u64>,
    /// `{page_title}`, none when the title is one this port does not
    /// print.
    pub(crate) title: Option<String>,
    /// `{url_referer}`.
    pub(crate) referer: String,
    /// A logged in user's nonce for the form, none for a visitor.
    pub(crate) nonce: Option<String>,
    /// The id the embed class names, `get_the_ID()`.
    pub(crate) host: u64,
}

/// The time and the key the tokens are made from.
pub(crate) struct Tokens<'a> {
    pub(crate) time: i64,
    pub(crate) key: &'a [u8],
    pub(crate) plugin_url: &'a str,
}

/// A saved form's decoded data.
pub(crate) struct Form {
    pub(crate) data: Json,
}

/// The form's post, what the shortcode asked to show and the request.
pub(crate) struct Env<'a> {
    pub(crate) post: u64,
    pub(crate) title: bool,
    pub(crate) description: bool,
    pub(crate) options: &'a Options,
    pub(crate) page: &'a Page,
    pub(crate) tokens: &'a Tokens<'a>,
}

/// `urldecode()`.
fn urldecode(text: &str) -> String {
    let mut out: Vec<u8> = Vec::new();
    for (at, part) in text.split('%').enumerate() {
        let digits: Vec<u32> = part
            .chars()
            .take(2)
            .filter_map(|c| c.to_digit(16))
            .collect();
        let kept = match digits.as_slice() {
            [high, low] if at > 0 => {
                out.push(u8::try_from(high * 16 + low).unwrap_or_default());
                part.get(2..).unwrap_or("")
            }
            _ if at > 0 => {
                out.push(b'%');
                part
            }
            _ => part,
        };
        out.extend(
            kept.bytes()
                .map(|byte| if byte == b'+' { b' ' } else { byte }),
        );
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// `urlencode()`.
fn urlencode(text: &str) -> String {
    let mut out = String::new();
    for byte in text.bytes() {
        match byte {
            b'a'..=b'z' | b'A'..=b'Z' | b'0'..=b'9' | b'-' | b'_' | b'.' => {
                out.push(char::from(byte));
            }
            b' ' => out.push('+'),
            other => out.push_str(&format!("%{other:02X}")),
        }
    }
    out
}

/// `remove_query_arg( 'wpforms' )` of a request URI whose query keys are
/// plain names, none for one with brackets, dots or spaces.
pub(crate) fn remove_wpforms_arg(uri: &str) -> Option<String> {
    let (rest, fragment) = match uri.split_once('#') {
        Some((rest, fragment)) => (rest, format!("#{fragment}")),
        None => (uri, String::new()),
    };
    let Some((base, query)) = rest.split_once('?') else {
        return Some(format!("{rest}{fragment}"));
    };
    let mut pairs: Vec<(String, String)> = Vec::new();
    for part in query.split('&').filter(|part| !part.is_empty()) {
        let (key, value) = part.split_once('=').unwrap_or((part, ""));
        let key = urldecode(key);
        if key.contains(['[', ']', '.', ' ', '\0']) {
            return None;
        }
        let value = urldecode(value);
        match pairs.iter_mut().find(|(k, _)| *k == key) {
            Some(pair) => pair.1 = value,
            None => pairs.push((key, value)),
        }
    }
    pairs.retain(|(key, _)| key != "wpforms");
    let built: Vec<String> = pairs
        .iter()
        .map(|(key, value)| {
            let value = urlencode(value);
            if value.is_empty() {
                urlencode(key)
            } else {
                format!("{}={value}", urlencode(key))
            }
        })
        .collect();
    let query = built.join("&");
    let joined = if query.is_empty() {
        base.to_string()
    } else {
        format!("{base}?{query}")
    };
    Some(format!("{joined}{fragment}"))
}

/// The classes of the form's container, `get_container_classes()` and the
/// embed context's.
fn container_classes(form: &Form, o: &Options, page: &Page, post: u64) -> Vec<String> {
    let mut classes = Vec::new();
    if o.int("disable-css", 1) == 1 {
        classes.push("wpforms-container-full".to_string());
    }
    let key = format!("shortcode:{}:{post}", page.host);
    let digest = crate::crypto::hex(&crate::crypto::md5(key.as_bytes()));
    classes.push(format!(
        "wpforms-embed-{}",
        digest.chars().take(8).collect::<String>()
    ));
    let settings = form.data.get("settings");
    if let Some(class) = settings
        .and_then(|s| s.get("form_class"))
        .filter(|c| c.truthy())
    {
        classes.extend(class.string().split(' ').map(String::from));
    }
    classes
}

/// `filter_var( $value, FILTER_VALIDATE_BOOLEAN )`.
pub(crate) fn boolean(value: &str) -> bool {
    matches!(
        php::trim(value).to_ascii_lowercase().as_str(),
        "1" | "true" | "on" | "yes"
    )
}

/// The honeypot field's markup and its inline style, `AntiSpam`.
fn honeypot_field(form_id: &str, id: u64, label: &str) -> String {
    let id_attr = format!("wpforms-{form_id}-field_{id}");
    format!(
        "\t\t<div id=\"{id_attr}-container\"\n\t\t\tclass=\"wpforms-field wpforms-field-text\"\n\t\t\tdata-field-type=\"text\"\n\t\t\tdata-field-id=\"{id}\"\n\t\t\t>\n\t\t\t<label class=\"wpforms-field-label\" for=\"{id_attr}\" >{}</label>\n\t\t\t<input type=\"text\" id=\"{id_attr}\" class=\"wpforms-field-medium\" name=\"wpforms[fields][{id}]\" >\n\t\t</div>\n\t\t",
        esc_html(label)
    )
}

/// `AntiSpam::maybe_insert_honeypot_init_js()`.
fn honeypot_script(forms: &[(String, u64)]) -> String {
    let ids: Vec<String> = forms
        .iter()
        .map(|(form, id)| format!("#wpforms-{form}-field_{id}-container"))
        .collect();
    let ids = esc_attr(&ids.join(","));
    let styles = format!(
        "{ids} {{ position: absolute !important; overflow: hidden !important; display: inline !important; height: 1px !important; width: 1px !important; z-index: -1000 !important; padding: 0 !important; }} {ids} input {{ visibility: hidden; }} #wpforms-conversational-form-page {ids} label {{ counter-increment: none; }}"
    );
    format!(
        "<script>\n\t\t\t\t( function() {{\n\t\t\t\t\tconst style = document.createElement( 'style' );\n\t\t\t\t\tstyle.appendChild( document.createTextNode( '{}' ) );\n\t\t\t\t\tdocument.head.appendChild( style );\n\t\t\t\t\tconst script = document.currentScript;\n\t\t\t\t\tif ( script && script.closest( 'form' ) ) {{\n\t\t\t\t\t\tscript.remove();\n\t\t\t\t\t}}\n\t\t\t\t}} )();\n\t\t\t</script>",
        esc_js(&styles)
    )
}

/// `esc_js()`: the text of a string literal.
fn esc_js(text: &str) -> String {
    let safe = esc_attr(text);
    safe.replace('\\', "\\\\")
        .replace('\'', "\\'")
        .replace("&#039;", "\\&#039;")
        .replace('\r', "")
        .replace('\n', "\\n")
}

/// The honeypot label: up to three random words of the fields' labels, in
/// a random order.
fn honeypot_label(fields: &[(String, &Json)], rng: &mut Mt) -> String {
    let labels: Vec<String> = fields
        .iter()
        .filter_map(|(_, field)| field.get("label").filter(|l| l.truthy()).map(Json::string))
        .collect();
    let joined = labels.join(" ");
    let words: Vec<&str> = joined.split(' ').collect();
    let wanted = words.len().min(3);
    let mut keys = if wanted == 1 {
        alloc::vec![rng.array_rand(words.len())]
    } else {
        rng.array_rand_many(words.len(), wanted)
    };
    rng.shuffle(&mut keys);
    let picked: Vec<&str> = keys
        .iter()
        .filter_map(|key| words.get(*key).copied())
        .collect();
    picked.join(" ")
}

/// `get_honeypot_field_id()`: the first free field id.
fn honeypot_id(fields: &[(String, &Json)]) -> u64 {
    let ids: Vec<u64> = fields.iter().map(|(key, _)| php::absint(key)).collect();
    let max = ids.iter().copied().max().unwrap_or(0);
    (1..=max).find(|id| !ids.contains(id)).unwrap_or(max + 1)
}

/// `Frontend::output()`.
pub(crate) fn output(form: &Form, env: &Env, rng: &mut Mt) -> String {
    let Env {
        post: post_id,
        title,
        description,
        options: o,
        page,
        tokens,
    } = *env;
    let mut honeypots: Vec<(String, u64)> = Vec::new();
    let data_id = form.data.get("id").map(Json::string).unwrap_or_default();
    let form_id = php::absint(&data_id);
    let modern = o.modern();
    let classes = {
        let mut classes = container_classes(form, o, page, post_id);
        if modern {
            classes.push("wpforms-render-modern".into());
        }
        classes
    };
    let container = format!(
        "<div class=\"wpforms-container {}\" id=\"wpforms-{form_id}\">",
        php::sanitize_classes(&classes)
    );
    let fields = form
        .data
        .get("fields")
        .map(Json::entries)
        .unwrap_or_default();
    let themed = form
        .data
        .get("settings")
        .and_then(|s| s.get("themes"))
        .is_some_and(Json::truthy);
    let vars = if modern && o.int("disable-css", 1) == 1 && !themed {
        format!(
            "<style id=\"wpforms-css-vars-{form_id}\">\n\t\t\t\t#wpforms-{form_id} {{\n\t\t\t\t\n\t\t\t}}\n\t\t\t</style>"
        )
    } else {
        String::new()
    };
    if fields.is_empty() {
        return format!("{vars}<!-- WPForms: no fields, form hidden -->");
    }
    let ctx = Ctx {
        form: data_id.clone(),
        modern,
    };
    let settings = form.data.get("settings");
    let setting = |key: &str| settings.and_then(|s| s.get(key));
    let text = |key: &str| setting(key).map(Json::string).unwrap_or_default();
    let on = |key: &str| setting(key).is_some_and(Json::truthy);

    let mut out = format!("{vars}{container}");
    let mut atts = Pairs::new();
    let mut form_classes = alloc::vec!["wpforms-validate".to_string(), "wpforms-form".to_string()];
    if on("ajax_submit") {
        form_classes.push("wpforms-ajax-form".into());
    }
    let action = remove_wpforms_arg(&page.request_uri).unwrap_or_default();
    atts.push(("method".into(), "post".into()));
    atts.push(("enctype".into(), "multipart/form-data".into()));
    atts.push(("action".into(), php::esc_url(&action)));
    atts.push((
        "data-token".into(),
        token::day_token(tokens.time, &data_id, tokens.key),
    ));
    atts.push(("data-token-time".into(), tokens.time.to_string()));
    let datas: Pairs = alloc::vec![("formid".into(), form_id.to_string())];
    out.push_str(&format!(
        "<form {}>",
        html_attributes(
            &format!("wpforms-form-{post_id}"),
            &form_classes,
            &datas,
            &atts
        )
    ));

    if title || description {
        out.push_str("<div class=\"wpforms-head-container\">");
        if title && on("form_title") {
            out.push_str(&format!(
                "<div class=\"wpforms-title\">{}</div>",
                esc_html(&text("form_title"))
            ));
        }
        let form_desc = text("form_desc");
        if description && on("form_desc") && plain(&form_desc) {
            out.push_str(&format!(
                "<div class=\"wpforms-description\">{form_desc}</div>"
            ));
        }
        out.push_str("</div>");
    }
    let noscript = esc_html(&translate(
        "Please enable JavaScript in your browser to complete this form.",
    ));
    if modern {
        out.push_str(&format!(
            "<noscript class=\"wpforms-error-noscript\">{noscript}</noscript><div id=\"wpforms-error-noscript\" style=\"display: none;\">{noscript}</div>"
        ));
    } else {
        out.push_str(&format!(
            "<noscript class=\"wpforms-error-noscript\">{noscript}</noscript>"
        ));
    }

    out.push_str("<div class=\"wpforms-field-container\">");
    let keys: Vec<String> = fields.iter().map(|(key, _)| key.clone()).collect();
    let insert_before = fields
        .get(rng.array_rand_key(&keys))
        .map_or(0, |(key, _)| php::absint(key));
    let mut rendered = 0usize;
    for (_, field) in &fields {
        let Some(markup) = fields::render(&ctx, field) else {
            continue;
        };
        rendered += 1;
        let field_id = php::absint(&field.get("id").map(Json::string).unwrap_or_default());
        if on("antispam_v3") && insert_before != 0 && field_id == insert_before {
            let id = honeypot_id(&fields);
            let label = honeypot_label(&fields, rng);
            honeypots.push((data_id.clone(), id));
            out.push_str(&honeypot_field(&data_id, id, &label));
        }
        out.push_str(&markup);
    }
    if !honeypots.is_empty() {
        out.push_str(&honeypot_script(&honeypots));
    }
    out.push_str("</div><!-- .wpforms-field-container -->");

    if text("honeypot") == "1" {
        let names = ["Name", "Phone", "Comment", "Message", "Email", "Website"];
        let name = names
            .get(rng.array_rand(names.len()))
            .copied()
            .unwrap_or("Name");
        out.push_str(&format!(
            "<div class=\"wpforms-field wpforms-field-hp\"><label for=\"wpforms-{data_id}-field-hp\" class=\"wpforms-field-label\">{name}</label><input type=\"text\" name=\"wpforms[hp]\" id=\"wpforms-{data_id}-field-hp\" class=\"wpforms-field-medium\"></div>"
        ));
    }
    if rendered > 0 {
        out.push_str(&foot(
            form_id,
            &text,
            &on,
            page,
            tokens,
            &setting("ajax_submit").is_some_and(Json::truthy),
        ));
    }
    out.push_str("</form></div>  <!-- .wpforms-container -->");
    out
}

/// `Frontend::foot()`: the hidden inputs and the submit button.
fn foot(
    form_id: u64,
    text: &dyn Fn(&str) -> String,
    on: &dyn Fn(&str) -> bool,
    page: &Page,
    tokens: &Tokens,
    ajax: &bool,
) -> String {
    let submit = if on("submit_text") {
        text("submit_text")
    } else {
        translate("Submit")
    };
    let mut out = String::from("<div class=\"wpforms-submit-container\" >");
    out.push_str(&format!(
        "<input type=\"hidden\" name=\"wpforms[id]\" value=\"{form_id}\">"
    ));
    out.push_str(&format!(
        "<input type=\"hidden\" name=\"wpforms[time_token]\" value=\"{}\">",
        esc_attr(&token::time_token(tokens.time, form_id, tokens.key))
    ));
    if let Some(nonce) = &page.nonce {
        out.push_str(&format!(
            "\t\t\t<input\n\t\t\t\ttype=\"hidden\"\n\t\t\t\tname=\"wpforms[nonce]\"\n\t\t\t\tvalue=\"{}\"\n\t\t\t/>\n\t\t\t",
            esc_attr(nonce)
        ));
    }
    if let Some(title) = &page.title {
        out.push_str(&format!(
            "<input type=\"hidden\" name=\"page_title\" value=\"{}\">",
            esc_attr(title)
        ));
    }
    let url = php::esc_url;
    out.push_str(&format!(
        "<input type=\"hidden\" name=\"page_url\" value=\"{}\">",
        url(&format!("{}{}", page.origin, page.request_uri))
    ));
    out.push_str(&format!(
        "<input type=\"hidden\" name=\"url_referer\" value=\"{}\">",
        url(&page.referer)
    ));
    if let Some(id) = page.singular {
        out.push_str(&format!(
            "<input type=\"hidden\" name=\"page_id\" value=\"{id}\">"
        ));
        out.push_str(&format!(
            "<input type=\"hidden\" name=\"wpforms[post_id]\" value=\"{id}\">"
        ));
    }
    let mut classes = alloc::vec!["wpforms-submit".to_string()];
    let mut datas = Pairs::new();
    if on("submit_text_processing") {
        datas.push(("alt-text".into(), text("submit_text_processing")));
        datas.push(("submit-text".into(), submit.clone()));
    }
    if on("submit_class") {
        classes.extend(
            text("submit_class")
                .split(' ')
                .filter(|c| !php::empty(c))
                .map(String::from),
        );
    }
    let atts: Pairs = alloc::vec![
        ("aria-live".into(), "assertive".into()),
        ("value".into(), "wpforms-submit".into()),
    ];
    out.push_str(&format!(
        "<button type=\"submit\" name=\"wpforms[submit]\" {}>{}</button>",
        html_attributes(
            &format!("wpforms-submit-{form_id}"),
            &classes,
            &datas,
            &atts
        ),
        esc_html(&submit)
    ));
    if *ajax {
        out.push_str(&format!(
            "<img src=\"{}assets/images/submit-spin.svg\" class=\"wpforms-submit-spinner\" style=\"display: none;\" width=\"26\" height=\"26\" alt=\"{}\">",
            esc_attr(tokens.plugin_url),
            esc_attr(&translate("Loading"))
        ));
    }
    out.push_str("</div>");
    out
}

#[cfg(test)]
mod tests;
