// SPDX-License-Identifier: AGPL-3.0-or-later

//! The REST routes the front end and admin scripts call
//! (`includes/rest-api.php`): the feedback route and `submit()`
//! (`includes/contact-form.php`), the form's schema and its refill, and
//! the edit of a form the editor sends as a dry run. A submission the port
//! cannot finish as PHP would answers 501 before it sends anything.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, auth, hooks, query, rest};

use crate::form::{ContactForm, form_json, full_form_json, tag_json, tags_json};
use crate::form_tag::{FormTag, is_builtin, is_name, scan};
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

/// `/contact-forms/(?P<id>\d+)`'s path.
pub(crate) const FORM: &str = "/contact-forms/(?P<id>\\d+)";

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
    let tags = Value::Json(tags_json(submission.tags()).encode());
    validation_filter(submission, "wpcf7_validate", tags);
}

/// `wpcf7_validate_{$type}` of each form-tag that uploads no file, in the
/// form's order: the quiz's own check, and for a type another extension
/// adds the filter with the form-tag as JSON, each answer read as
/// `wpcf7_validate`'s is. A type of another that uploads files is not
/// submitted.
fn filter_tag_validation(submission: &mut Submission<'_>) -> Result<(), String> {
    let tags: Vec<FormTag> = submission.tags().to_vec();
    for tag in &tags {
        if tag.kind == "quiz" {
            submission.quiz(tag)?;
        } else if !is_builtin(&tag.kind) {
            let hook = format!("wpcf7_validate_{}", tag.kind);
            validation_filter(submission, &hook, Value::Json(tag_json(tag).encode()));
        }
    }
    Ok(())
}

/// A filter of the validation's result as `invalid_json()` gives it with
/// `arg`, its answer read as `invalidate()` reads it.
fn validation_filter(submission: &mut Submission<'_>, hook: &str, arg: Value) {
    let given = Value::Json(invalid_json(&submission.invalid).encode());
    let answer = hooks::filter::<ContactForm7>(hook, given, &[arg]);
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
    filter_tag_validation(&mut submission)?;
    filter_validation(&mut submission);
    let (status, message) = if !submission.invalid.is_empty() {
        ("validation_failed", "validation_error")
    } else if !submission.accepted() {
        ("acceptance_missing", "accept_terms")
    } else if spam(&submission)? {
        ("spam", "spam")
    } else if submission.unship()? {
        ("validation_failed", "validation_error")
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

/// `spam()`: a short user agent, then `wpcf7_spam` with the submission
/// as JSON, its `spam_log` what `add_spam_log()` logged so far, and the
/// form as JSON, its answer taken as PHP's `if` takes it; last the
/// disallowed list, which Contact Form 7 checks on `wpcf7_spam` after
/// the filters other plugins add as they load. reCAPTCHA's check and then
/// Turnstile's run first, at 9, each where nothing marked the submission
/// spam before it. The nonce is checked only for `subscribers_only`,
/// whose submitters `submit()` let through and this skips, as PHP returns
/// before the filter.
pub(crate) fn spam(submission: &Submission<'_>) -> Result<bool, String> {
    if submission.form.is_true("subscribers_only") {
        return Ok(false);
    }
    let short = submission.meta.user_agent.len() < 2;
    let mut log = Vec::new();
    if short {
        let reason = translate("User-Agent string is unnaturally short.");
        log.push(Json::map(Vec::from([
            ("agent", Json::text("wpcf7")),
            ("reason", Json::Text(reason)),
        ])));
    } else {
        let services = crate::services::Services::read()?;
        let token = |name: &str| match submission.post.get(name) {
            Some(Json::Text(text)) => {
                String::from(crate::text::strip_ws(&crate::admin::no_null(text)))
            }
            _ => String::new(),
        };
        let (recaptcha, turnstile) = (&services.recaptcha, &services.turnstile);
        let recaptcha = recaptcha.as_ref().and_then(|keys| {
            crate::services::recaptcha_spam(keys, &token("_wpcf7_recaptcha_response"))
        });
        let entry = recaptcha.or_else(|| {
            let keys = turnstile.as_ref()?;
            crate::services::turnstile_spam(keys, &token("_wpcf7_turnstile_response"))
        });
        log.extend(entry);
    }
    let marked = !log.is_empty();
    let mut crossing = submission_entries(submission, "init", "")?;
    crossing.push(("spam_log", Json::List(log)));
    let form = full_form_json(submission.form, submission.tags());
    let args = [
        Value::Json(Json::map(crossing).encode()),
        Value::Json(form.encode()),
    ];
    let spam = hooks::filter::<ContactForm7>("wpcf7_spam", Value::Bool(marked), &args);
    Ok(crate::assets::truthy(&spam) || submission.disallowed()?)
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
    submission_entries(submission, status, response).map(Json::map)
}

/// [`submission_json`]'s entries.
fn submission_entries(
    submission: &Submission<'_>,
    status: &str,
    response: &str,
) -> Result<Vec<(&'static str, Json)>, String> {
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
    Ok(entries)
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
/// answers for an empty array, the quiz module's refill first, as at its
/// priority 10, with the form as JSON as PHP's filters read the current
/// form. The deprecated `wpcf7_ajax_onload`, whose answer PHP drops, is
/// not fired.
pub(crate) fn get_refill(args: Vec<Value>) -> Answer {
    let form = match requested_form(&request_of(&args))? {
        Ok(form) => form,
        Err(missing) => return Ok(missing),
    };
    let tags = scan(&form.form);
    let items = match quiz_refill(&tags)? {
        Some(quiz) => Json::map(Vec::from([("quiz", quiz)])),
        None => Json::List(Vec::new()),
    };
    let form = Value::Json(full_form_json(&form, &tags).encode());
    Ok(hooks::filter::<ContactForm7>(
        "wpcf7_refill_response",
        Value::Json(items.encode()),
        &[form],
    ))
}

/// `wpcf7_quiz_ajax_refill()`'s `quiz` item: each quiz of the form by name,
/// a question and its answer's hash drawn again, none without a quiz.
fn quiz_refill(tags: &[FormTag]) -> Result<Option<Json>, String> {
    let mut refill: Vec<(String, Json)> = Vec::new();
    for tag in tags.iter().filter(|tag| tag.kind == "quiz") {
        let pairs = crate::tags::quiz_pairs(tag);
        let (question, answer) = pairs
            .get(crate::tags::draw(pairs.len())?)
            .cloned()
            .unwrap_or_default();
        let item = Json::List(Vec::from([
            Json::Text(question),
            Json::Text(crate::tags::quiz_hash(&answer)?),
        ]));
        match refill.iter_mut().find(|(name, _)| *name == tag.name) {
            Some(entry) => entry.1 = item,
            None => refill.push((tag.name.clone(), item)),
        }
    }
    Ok((!refill.is_empty()).then_some(Json::Map(refill)))
}

/// `WPCF7_REST_Controller::create_feedback()`: the response through
/// `wpcf7_feedback_response` with the result and, as PHP's filters read
/// the current form, the form as JSON, the quiz module's refill added
/// first, as at its priority 10.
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
    let tags = scan(&form.form);
    if let Some(quiz) = quiz_refill(&tags)? {
        response.push(("quiz".into(), quiz));
    }
    let full = full_form_json(&form, &tags);
    let args = [
        Value::Json(Json::Map(result).encode()),
        Value::Json(full.encode()),
    ];
    let response = Value::Json(Json::Map(response).encode());
    Ok(hooks::filter::<ContactForm7>(
        "wpcf7_feedback_response",
        response,
        &args,
    ))
}

/// The permission callback of `/contact-forms/<id>`'s edit:
/// `wpcf7_edit_contact_form` of the ID, else `wpcf7_forbidden` with
/// `rest_authorization_required_code()`.
pub(crate) fn can_edit(args: Vec<Value>) -> Answer {
    let id = post_id(&param(&request_of(&args), "id"));
    let id = Value::Int(i64::try_from(id).unwrap_or(i64::MAX));
    if auth::can("wpcf7_edit_contact_form", &[id]) {
        return Ok(Value::Bool(true));
    }
    let status = if auth::current_user() == 0 { 401 } else { 403 };
    let message = translate("You are not allowed to access the requested contact form.");
    Ok(rest::error("wpcf7_forbidden", &message, status))
}

/// `WPCF7_REST_Controller::update_contact_form()` of a context that does
/// not save, as the editor's `dry-run`: the form's `id`, `slug`, `title`,
/// `locale` and `config_errors`, the errors it keeps (the validator is not
/// ported, so a changed field is not validated again), without
/// `properties`. A `save` answers 501 before anything is written.
pub(crate) fn update_contact_form(args: Vec<Value>) -> Answer {
    let request = request_of(&args);
    let form = match requested_form(&request)? {
        Ok(form) => form,
        Err(missing) => return Ok(missing),
    };
    if param(&request, "context") == "save" {
        let message = "Saving a contact form through the REST API is not ported yet.";
        return Ok(rest::error("wpcf7_not_ported", message, 501));
    }
    // The post was read for the form just now.
    let post = query::get_post(form.id).ok().flatten();
    let slug = post.map(|post| post.name).unwrap_or_default();
    let errors = match crate::admin::config::validates() {
        true => {
            let json = form_json(&form, &scan(&form.form));
            crate::admin::config::messages(&crate::admin::config::stored(form.id), &json)
        }
        false => Json::List(Vec::new()),
    };
    let response = Json::map(Vec::from([
        ("id", Json::Number(form.id.to_string())),
        ("slug", Json::Text(slug)),
        ("title", Json::Text(form.title.clone())),
        ("locale", Json::text(form.locale())),
        ("config_errors", errors),
    ]));
    Ok(Value::Json(response.encode()))
}

#[cfg(test)]
pub(crate) mod tests;
