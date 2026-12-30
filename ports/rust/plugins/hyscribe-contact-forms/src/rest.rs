// SPDX-License-Identifier: AGPL-3.0-or-later

//! The REST routes the front end script calls (`includes/rest-api.php`):
//! the feedback route and `submit()` (`includes/contact-form.php`), the
//! form's schema and its refill. A submission the port cannot finish as
//! PHP would answers 501 before it sends anything.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, auth, hooks, rest};

use crate::form::{ContactForm, form_json, tags_json};
use crate::form_tag::is_name;
use crate::json::Json;
use crate::mail::compose;
use crate::submission::{Invalid, Submission, idref, sanitize_unit_tag};
use crate::{Answer, ContactForm7, post_id, why};

/// The namespace.
pub(crate) const NAMESPACE: &str = "contact-form-7/v1";

/// `register_rest_route( 'contact-form-7/v1', '/contact-forms/(?P<id>\d+)/feedback' )`'s path.
pub(crate) const FEEDBACK: &str = "/contact-forms/(?P<id>\\d+)/feedback";

/// `/contact-forms/(?P<id>\d+)/feedback/schema`'s path.
pub(crate) const SCHEMA: &str = "/contact-forms/(?P<id>\\d+)/feedback/schema";

/// `/contact-forms/(?P<id>\d+)/refill`'s path.
pub(crate) const REFILL: &str = "/contact-forms/(?P<id>\\d+)/refill";

/// `__return_true`, the permission callback of the routes the front end
/// calls.
pub(crate) fn anyone(_: Vec<Value>) -> Answer {
    Ok(Value::Bool(true))
}

/// A request parameter as a string, as PHP casts it.
fn param(request: &Json, name: &str) -> String {
    let value = request.get("params").and_then(|params| params.get(name));
    value.map(Json::string).unwrap_or_default()
}

/// `get_invalid_fields()`: each field's `reason` and `idref` by its name.
fn invalid_json(invalid: &[Invalid]) -> Json {
    let fields = invalid.iter().map(|(name, reason, idref)| {
        let idref = idref.as_deref().map_or(Json::Null, Json::text);
        let field = Json::map(Vec::from([
            ("reason", Json::text(reason)),
            ("idref", idref),
        ]));
        (name.clone(), field)
    });
    Json::Map(fields.collect())
}

/// `wpcf7_validate` over the validation's result as `invalid_json()` gives
/// it and the form-tags. An answer that is no object keeps the result;
/// otherwise its fields are the invalid ones, each kept as `invalidate()`
/// keeps it: the form-tag of the name, the first one for an empty name or
/// `0` as PHP's scan filter takes them, the first reason given and the
/// form-tag's own `id` option as its `idref`.
fn filter_validation(submission: &mut Submission<'_>) {
    let given = Value::Json(invalid_json(&submission.invalid).encode());
    let tags = Value::Json(tags_json(submission.tags()).encode());
    let answer = hooks::filter::<ContactForm7>("wpcf7_validate", given, &[tags]);
    let fields = match answer {
        Value::Json(json) => match Json::parse(&json) {
            Some(Json::Map(fields)) => fields,
            Some(Json::List(items)) if items.is_empty() => Vec::new(),
            _ => return,
        },
        _ => return,
    };
    let mut invalid: Vec<Invalid> = Vec::new();
    for (name, field) in fields {
        let tag = match crate::text::trim(&name) {
            "" | "0" => submission.tags().first(),
            name => submission.tag(name),
        };
        let Some(tag) = tag else {
            continue;
        };
        if !is_name(&tag.name) || invalid.iter().any(|(known, ..)| *known == tag.name) {
            continue;
        }
        let reason = field.get("reason").map(Json::string).unwrap_or_default();
        invalid.push((tag.name.clone(), reason, idref(tag)));
    }
    submission.invalid = invalid;
}

/// `submit()`'s result, in its order, `invalid_fields` as `invalid_json()`
/// gives them; `wpcf7_submit` fires with the form and it.
pub(crate) fn submit(form: &ContactForm) -> Result<Vec<(String, Json)>, String> {
    let id = Json::Number(form.id.to_string());
    let can = auth::can(
        "wpcf7_submit",
        &[Value::Int(i64::try_from(form.id).unwrap_or(i64::MAX))],
    );
    if form.is_true("subscribers_only") && !can {
        let message = translate("This contact form is available only for logged in users.");
        return Ok(Vec::from([
            ("contact_form_id".into(), id),
            ("status".into(), Json::text("error")),
            ("message".into(), Json::Text(message)),
        ]));
    }
    let mut submission = Submission::new(form)?;
    let contact_form = form_json(form, submission.tags());
    submission.validate()?;
    filter_validation(&mut submission);
    let (status, message) = if !submission.invalid.is_empty() {
        ("validation_failed", "validation_error")
    } else if !submission.accepted() {
        ("acceptance_missing", "accept_terms")
    } else if submission.spam()? {
        ("spam", "spam")
    } else {
        ("", "")
    };
    let (shown, message, hash) = match status {
        "" => {
            let (status, message) = mail_status(mail(form, &submission, &contact_form)?);
            (status, message, submission.posted_data_hash.clone())
        }
        status => (status, message, String::new()),
    };
    let message = submission.message(message)?;
    let crossing = Value::Json(submission_json(&submission, shown, &message)?.encode());
    if status.is_empty() {
        let args = [Value::Json(contact_form.encode()), crossing.clone()];
        hooks::fire::<ContactForm7>(&format!("wpcf7_{shown}"), &args);
    }
    let mut got = Vec::from([
        ("status".into(), Json::text(shown)),
        ("message".into(), Json::Text(message.clone())),
    ]);
    if status == "validation_failed" {
        got.push(("invalid_fields".into(), invalid_json(&submission.invalid)));
    }
    got.push(("posted_data_hash".into(), Json::Text(hash)));
    let given = Value::Json(Json::Map(got.clone()).encode());
    let answer = hooks::filter::<ContactForm7>("wpcf7_submission_result", given, &[crossing]);
    if let Value::Json(json) = answer
        && let Some(Json::Map(filtered)) = Json::parse(&json)
    {
        got = filtered;
    }
    // `$result += get_result()` keeps the form's id.
    got.retain(|(key, _)| key != "contact_form_id");
    let mut result = Vec::from([("contact_form_id".into(), id)]);
    result.extend(got);
    if form.is_true("demo_mode") {
        match result.iter_mut().find(|(key, _)| key == "demo_mode") {
            Some(entry) => entry.1 = Json::Bool(true),
            None => result.push(("demo_mode".into(), Json::Bool(true))),
        }
    }
    let args = [
        Value::Json(contact_form.encode()),
        Value::Json(Json::Map(result.clone()).encode()),
    ];
    hooks::fire::<ContactForm7>("wpcf7_submit", &args);
    Ok(result)
}

/// `before_send_mail()` then `mail()`: whether the mail went. The mails
/// are composed first without the filters, so that one the port cannot
/// compose answers 501 before any hook fires; `wpcf7_skip_mail` starts
/// from the form's demo mode or `skip_mail` setting. Each mail is then
/// composed through the filters where PHP composes it.
fn mail(
    form: &ContactForm,
    submission: &Submission<'_>,
    contact_form: &Json,
) -> Result<bool, String> {
    let composes = || mails(form).try_for_each(|mail| compose(submission, mail, true).map(drop));
    let skip = form.is_true("demo_mode") || form.is_true("skip_mail");
    if !skip {
        composes()?;
    }
    before_send_mail(contact_form, submission);
    let args = [Value::Json(contact_form.encode())];
    let skip = hooks::filter::<ContactForm7>("wpcf7_skip_mail", Value::Bool(skip), &args);
    if crate::assets::truthy(&skip) {
        return Ok(true);
    }
    composes()?;
    let mut mails = mails(form);
    let first = mails.next().unwrap_or(("mail", &form.mail));
    let sent = hyscribe_sdk::mail::send(&compose(submission, first, false)?).map_err(why)?;
    // PHP ignores whether `mail_2` went.
    if let (true, Some(mail_2)) = (sent, mails.next()) {
        let _ignored = hyscribe_sdk::mail::send(&compose(submission, mail_2, false)?);
    }
    Ok(sent)
}

/// The templates `mail()` sends, by name: the mail, then `mail_2` when
/// active.
fn mails(form: &ContactForm) -> impl Iterator<Item = (&'static str, &Json)> {
    let active = form.mail_2.get("active").is_some_and(Json::truthy);
    let mail_2 = active.then_some(("mail_2", &form.mail_2));
    core::iter::once(("mail", &form.mail)).chain(mail_2)
}

/// `before_send_mail()`: `wpcf7_before_send_mail` with the form, `$abort`
/// and the submission as JSON, as PHP's objects cannot cross. `$abort` is
/// passed as false and not read back.
fn before_send_mail(contact_form: &Json, submission: &Submission<'_>) {
    let posted = Json::Map(submission.posted.clone());
    let submission = Json::map(Vec::from([
        ("posted_data", posted),
        ("uploaded_files", Json::Map(Vec::new())),
        ("posted_data_hash", Json::text(&submission.posted_data_hash)),
    ]));
    let args = [
        Value::Json(contact_form.encode()),
        Value::Bool(false),
        Value::Json(submission.encode()),
    ];
    hooks::fire::<ContactForm7>("wpcf7_before_send_mail", &args);
}

/// The submission as JSON for the mail and result hooks, as PHP's object cannot
/// cross; a sent mail's also carries `mail_sent_ng` for an extension failing it.
fn submission_json(
    submission: &Submission<'_>,
    status: &str,
    response: &str,
) -> Result<Json, String> {
    let mut entries = Vec::from([
        ("posted_data", Json::Map(submission.posted.clone())),
        ("uploaded_files", Json::Map(Vec::new())),
        ("posted_data_hash", Json::text(&submission.posted_data_hash)),
        ("status", Json::text(status)),
        ("response", Json::text(response)),
        ("special_mail_tags", crate::mail::special_tags(submission)?),
    ]);
    if status == "mail_sent" {
        let failed = Json::text(&submission.message("mail_sent_ng")?);
        entries.push(("messages", Json::map(Vec::from([("mail_sent_ng", failed)]))));
    }
    Ok(Json::map(entries))
}

/// The status and message of a submission whose mail was sent or not.
fn mail_status(sent: bool) -> (&'static str, &'static str) {
    match sent {
        true => ("mail_sent", "mail_sent_ok"),
        false => ("mail_failed", "mail_sent_ng"),
    }
}

/// The response's `invalid_fields` of the result's.
fn invalid_fields(fields: &[(String, Json)], unit_tag: &str) -> Json {
    let fields = fields.iter().map(|(name, field)| {
        Json::map(Vec::from([
            ("field", Json::text(name)),
            ("message", field.get("reason").cloned().unwrap_or_default()),
            ("idref", field.get("idref").cloned().unwrap_or_default()),
            ("error_id", Json::Text(format!("{unit_tag}-ve-{name}"))),
        ]))
    });
    Json::List(fields.collect())
}

/// The request a route's callback is given.
fn request_of(args: &[Value]) -> Json {
    match args.first() {
        Some(Value::Json(json)) => Json::parse(json).unwrap_or(Json::Null),
        _ => Json::Null,
    }
}

/// The form of the request's `id`, or the route's 404.
fn requested_form(request: &Json) -> Result<Result<ContactForm, Value>, String> {
    let id = post_id(&param(request, "id"));
    let found = if id == 0 {
        None
    } else {
        ContactForm::find(id)?
    };
    Ok(found.ok_or_else(|| {
        let message = translate("The requested contact form was not found.");
        rest::error("wpcf7_not_found", &message, 404)
    }))
}

/// `WPCF7_REST_Controller::get_schema()`: the form's schema, or 501 for a
/// form-tag whose rules are not ported.
pub(crate) fn get_schema(args: Vec<Value>) -> Answer {
    let form = match requested_form(&request_of(&args))? {
        Ok(form) => form,
        Err(missing) => return Ok(missing),
    };
    match crate::submission::schema(&form) {
        Ok(schema) => Ok(Value::Json(schema.encode())),
        Err(_) => {
            let message = "This Contact Form 7 schema is not ported yet.";
            Ok(rest::error("wpcf7_not_ported", message, 501))
        }
    }
}

/// `WPCF7_REST_Controller::get_refill()`: what `wpcf7_refill_response`
/// answers for an empty array, which the quiz and CAPTCHA modules fill;
/// they are not ported. The deprecated `wpcf7_ajax_onload`, whose answer
/// PHP drops, is not fired.
pub(crate) fn get_refill(args: Vec<Value>) -> Answer {
    if let Err(missing) = requested_form(&request_of(&args))? {
        return Ok(missing);
    }
    let empty = Value::Json("[]".into());
    Ok(hooks::filter::<ContactForm7>(
        "wpcf7_refill_response",
        empty,
        &[],
    ))
}

/// `WPCF7_REST_Controller::create_feedback()`.
pub(crate) fn create_feedback(args: Vec<Value>) -> Answer {
    let request = request_of(&args);
    let content_type = request
        .get("content_type")
        .map(Json::string)
        .unwrap_or_default();
    if !content_type.starts_with("multipart/form-data") {
        let message = translate("The request payload format is not supported.");
        return Ok(rest::error("wpcf7_unsupported_media_type", &message, 415));
    }
    let form = match requested_form(&request)? {
        Ok(form) => form,
        Err(missing) => return Ok(missing),
    };
    let unit_tag = sanitize_unit_tag(&param(&request, "_wpcf7_unit_tag"));
    if unit_tag.is_empty() {
        let message = translate("There is no valid unit tag.");
        return Ok(rest::error("wpcf7_unit_tag_not_found", &message, 400));
    }
    let Ok(result) = submit(&form) else {
        let message = "This Contact Form 7 submission is not ported yet.";
        return Ok(rest::error("wpcf7_not_ported", message, 501));
    };
    let mut response = result.clone();
    response.push(("into".into(), Json::Text(format!("#{unit_tag}"))));
    if !response.iter().any(|(key, _)| key == "invalid_fields") {
        response.push(("invalid_fields".into(), Json::List(Vec::new())));
    }
    for (key, value) in &mut response {
        if let ("invalid_fields", Json::Map(fields)) = (key.as_str(), &*value) {
            *value = invalid_fields(fields, &unit_tag);
        }
    }
    let args = [Value::Json(Json::Map(result).encode())];
    let response = Value::Json(Json::Map(response).encode());
    Ok(hooks::filter::<ContactForm7>(
        "wpcf7_feedback_response",
        response,
        &args,
    ))
}

#[cfg(test)]
pub(crate) mod tests;
