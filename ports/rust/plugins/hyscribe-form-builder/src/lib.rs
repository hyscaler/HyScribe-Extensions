// SPDX-License-Identifier: AGPL-3.0-or-later

//! WPForms Lite 2.0.6 ported to HyScribe (ADR 0022): the `[wpforms]`
//! shortcode's forms, from the `wpforms` post type, with the markup of
//! WPForms's classic and modern render engines for the text, textarea,
//! email, name, number, number slider, select, radio and checkbox fields,
//! the honeypot and the tokens, and the form's stylesheet. The builder,
//! the other fields, smart tags, the scripts, submissions, entries and the
//! add-ons are not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::{
    Plugin, SdkError, Value, auth, clock, context, options, query, shortcodes, superglobals,
};

mod assets;
mod crypto;
mod fields;
mod form;
mod json;
mod php;
mod rng;
mod sha256;
mod token;

use form::{Env, Form, Options, Page, Tokens};
use json::Json;

/// `WPFORMS_VERSION`.
pub const VERSION: &str = "2.0.6";

/// The post type of a saved form.
const POST_TYPE: &str = "wpforms";

hyscribe_sdk::callbacks! {
    enum Cb {
        Shortcode => shortcode,
    }
}

type Answer = Result<Value, String>;

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// The shortcode's attributes as `shortcode_parse_atts()` gave them.
fn shortcode_atts(atts: &Value) -> BTreeMap<String, String> {
    let given = match atts {
        Value::Json(json) => Json::parse(json).unwrap_or(Json::Null),
        _ => Json::Null,
    };
    ["id", "title", "description"]
        .iter()
        .map(|key| {
            let value = given.get(key).map(Json::string).unwrap_or_default();
            (String::from(*key), value)
        })
        .collect()
}

/// The first error of the host's answers, so one place reports it.
struct Reads(Option<SdkError>);

impl Reads {
    /// The answer, or the type's default once an error is kept.
    fn get<T: Default>(&mut self, answer: Result<T, SdkError>) -> T {
        answer.unwrap_or_else(|error| {
            self.0.get_or_insert(error);
            T::default()
        })
    }

    /// An option's text, empty when it is not text.
    fn text(&mut self, name: &str) -> String {
        match self.get(options::get(name)) {
            Some(Value::Text(text)) => text,
            _ => String::new(),
        }
    }
}

/// The scheme, host and port of an absolute URL.
fn origin(url: &str) -> String {
    let start = url.find("://").map_or(0, |at| at + 3);
    let end = url
        .get(start..)
        .and_then(|rest| rest.find('/'))
        .map_or(url.len(), |at| start + at);
    url.get(..end).unwrap_or(url).to_string()
}

/// `$_SERVER[ $name ]` as text, empty when the host does not give it.
fn server(name: &str) -> String {
    let held = superglobals::server(name).ok().flatten();
    held.map(|bytes| String::from_utf8_lossy(&bytes).into_owned())
        .unwrap_or_default()
}

/// What a form reads of the page it is on; a referer or a title the host
/// does not give reads as empty.
fn page(reads: &mut Reads, home: &str) -> Page {
    let request_uri = format!("/{}", server("REQUEST_URI").trim_start_matches('/'));
    // The host fails the call where no page renders, as in a post's REST
    // content, where PHP's main query is empty and answers false.
    let singular = match context::is_singular(&[]) {
        Err(SdkError::Failed(_)) => false,
        answer => reads.get(answer),
    };
    let queried = if singular {
        reads.get(context::get_queried_object_id())
    } else {
        0
    };
    let post = query::get_post(queried).ok().flatten().filter(|_| singular);
    let title = match post {
        Some(post) => post.title,
        None => reads.text("blogname"),
    };
    let referer = server("HTTP_REFERER");
    let origin = origin(home);
    let referer = if referer == format!("{origin}{request_uri}") {
        String::new()
    } else {
        referer
    };
    Page {
        request_uri,
        origin,
        singular: (queried != 0).then_some(queried),
        title: fields::plain(&title).then_some(title),
        referer,
        nonce: None,
        // A block template has no global post to read: the queried page's
        // stands in for it, as the post content block's is.
        host: context::get_the_id().ok().flatten().unwrap_or(queried),
    }
}

/// `Frontend::shortcode()`: the form's markup, nothing for one that is
/// missing or not published.
fn shortcode(args: Vec<Value>) -> Answer {
    let atts = shortcode_atts(args.first().unwrap_or(&Value::Null));
    let id = php::absint(atts.get("id").map_or("", String::as_str));
    let Some(post) = query::get_post(id)
        .map_err(why)?
        .filter(|post| post.post_type == POST_TYPE && post.status == "publish")
    else {
        return Ok(Value::Text(String::new()));
    };
    let Some(data) = Json::parse(&post.content).map(Json::unslash) else {
        return Ok(Value::Text(String::new()));
    };
    let form = Form { data };
    let flag = |name: &str| atts.get(name).is_some_and(|value| form::boolean(value));
    let mut reads = Reads(None);
    let home = reads.get(context::home_url(""));
    let mut page = page(&mut reads, &home);
    let options = Options(match reads.get(options::get("wpforms_settings")) {
        Some(Value::Json(json)) => Json::parse(&json).unwrap_or(Json::Null),
        _ => Json::Null,
    });
    let key = crypto::base64_decode(&reads.text("wpforms_crypto_secret_key")).unwrap_or_default();
    let time = reads.get(clock::time());
    if let Some(error) = reads.0 {
        return Err(why(error));
    }
    if auth::current_user() != 0 {
        page.nonce = Some(auth::create_nonce(&format!("wpforms::form_{}", post.id)));
    }
    let plugin_url = format!(
        "{}/wp-content/plugins/wpforms-lite/",
        home.trim_end_matches('/')
    );
    let tokens = Tokens {
        time,
        key: &key,
        plugin_url: &plugin_url,
    };
    let mut rng = rng::Mt::new(time as u32);
    let env = Env {
        post: post.id,
        title: flag("title"),
        description: flag("description"),
        options: &options,
        page: &page,
        tokens: &tokens,
    };
    let html = form::output(&form, &env, &mut rng);
    assets::enqueue(options.int("disable-css", 1), options.modern()).map_err(why)?;
    Ok(Value::Text(html))
}

/// A form's markup from its saved JSON as a visitor on the front page
/// would get it, none for JSON that is not a form; the fuzz target's way in.
pub fn form_markup(content: &str, modern: bool, seed: u32) -> Option<String> {
    let data = Json::parse(content)?.unslash();
    let form = Form { data };
    let page = Page {
        request_uri: "/".into(),
        origin: "http://site.test".into(),
        singular: None,
        title: None,
        referer: String::new(),
        nonce: None,
        host: 0,
    };
    let settings = if modern {
        vec![("modern-markup".into(), Json::Text("1".into()))]
    } else {
        Vec::new()
    };
    let options = Options(Json::Map(settings));
    let tokens = Tokens {
        time: 0,
        key: b"key",
        plugin_url: "http://site.test/",
    };
    let env = Env {
        post: 1,
        title: true,
        description: true,
        options: &options,
        page: &page,
        tokens: &tokens,
    };
    Some(form::output(&form, &env, &mut rng::Mt::new(seed)))
}

/// The plugin.
pub struct FormBuilder;

impl Plugin for FormBuilder {
    fn init() -> Result<(), String> {
        let done = [
            hyscribe_sdk::content::register_post_type(
                POST_TYPE,
                r#"{"public":false,"rewrite":false,"query_var":false,"supports":["title","author"]}"#,
            ),
            shortcodes::register("wpforms", Cb::Shortcode),
        ];
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map(|_| ())
            .map_err(why)
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::FormBuilder);
}

#[cfg(test)]
mod tests;
