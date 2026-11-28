// SPDX-License-Identifier: AGPL-3.0-or-later

//! The REST feedback route (`includes/rest-api.php`): a submission's
//! checks before `submit()`. The submission itself, its validation, spam
//! checks and mail, is not ported: it answers 501 past those checks.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, rest};
use serde_json::Value as Json;

use crate::form::ContactForm;
use crate::{Answer, post_id};

/// The namespace.
pub(crate) const NAMESPACE: &str = "contact-form-7/v1";

/// `register_rest_route( 'contact-form-7/v1', '/contact-forms/(?P<id>\d+)/feedback' )`'s path.
pub(crate) const FEEDBACK: &str = "/contact-forms/(?P<id>\\d+)/feedback";

/// `__return_true`, the feedback route's permission callback.
pub(crate) fn anyone(_: Vec<Value>) -> Answer {
    Ok(Value::Bool(true))
}

/// A request parameter as a string, as PHP casts it.
fn param(request: &Json, name: &str) -> String {
    match request.get("params").and_then(|params| params.get(name)) {
        Some(Json::String(text)) => text.clone(),
        Some(Json::Number(n)) => n.to_string(),
        _ => String::new(),
    }
}

/// `wpcf7_sanitize_unit_tag( $tag )`.
fn sanitize_unit_tag(tag: &str) -> String {
    let ok = |c: &char| c.is_ascii_alphanumeric() || *c == '_' || *c == '-';
    tag.chars().filter(ok).collect()
}

/// `WPCF7_REST_Controller::create_feedback()`.
pub(crate) fn create_feedback(args: Vec<Value>) -> Answer {
    let request = match args.first() {
        Some(Value::Json(json)) => serde_json::from_str(json).unwrap_or_default(),
        _ => Json::Null,
    };
    let content_type = request
        .get("content_type")
        .and_then(Json::as_str)
        .unwrap_or_default();
    if !content_type.starts_with("multipart/form-data") {
        let message = translate("The request payload format is not supported.");
        return Ok(rest::error("wpcf7_unsupported_media_type", &message, 415));
    }
    let id = post_id(&param(&request, "id"));
    let found = if id == 0 {
        None
    } else {
        ContactForm::find(id)?
    };
    if found.is_none() {
        let message = translate("The requested contact form was not found.");
        return Ok(rest::error("wpcf7_not_found", &message, 404));
    }
    if sanitize_unit_tag(&param(&request, "_wpcf7_unit_tag")).is_empty() {
        let message = translate("There is no valid unit tag.");
        return Ok(rest::error("wpcf7_unit_tag_not_found", &message, 400));
    }
    let message = "Contact Form 7's submissions are not ported yet.";
    Ok(rest::error("wpcf7_not_ported", message, 501))
}

#[cfg(test)]
mod tests;
