# Changelog

Every release note of this port carries the credit line below.

## 6.2.6-11 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Other extensions add form-tag generators to the form editor through `hyscribe_wpcf7_tag_generators`, HyScribe's own filter in the place of `WPCF7_TagGenerator::add()` on `wpcf7_admin_init`: it is handed Contact Form 7's 14 generators as JSON (`{id: {title, version, callback}}`) with the form, and an extension adds `{id: {title, version, content}}` with the markup its callback would print into the dialog. Entries are taken as `add()` takes them (the ID trimmed and a `wpcf7_is_name()`, version 1 by default, an ID added again keeping its place, a callback kept only when it is Contact Form 7's for that ID), and each is printed as `print_buttons()` and `print_panels()` print it, Contact Form 7's button markup, `data-taggen` attributes, `<dialog>` and form kept; the added markup goes through the host's `wp_kses()` with the list `print_panels()` uses, as another extension's editor panel does. The editor is unchanged when no extension adds one.
- Matched against PHP Contact Form 7 6.2.6 on WordPress 7.2: the test add-on of `reference/oracle.php` adds a generator of its own, one that is trimmed, one that is no name and Contact Form 7's email field's again under another title, and the editor pages of `admin-addon.tsv` are recorded again with them.
- No new permissions.

## 6.2.6-10 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- `[quiz]` is ported: its question drawn with the host's `wp_rand()`, the answer's hash under the `wpcf7_quiz` scheme, its check with `quiz_answer_not_correct` in the form's order, and the new question in the refill and feedback answers.
- `[count]`, `[reflection]` and `[output]` are ported, with the values a form posted back shows.
- `[file]` and `[file*]` are ported as fields: `accept`, `capture`, the form's `multipart/form-data`, the schema's `requiredfile`, `file` and `maxfilesize` rules over `$_FILES` and a failed upload's message. A submission whose files pass answers 501: HyScribe 0.2.16 cannot keep them in Contact Form 7's random folder or attach them to mail.
- Matched against PHP Contact Form 7 6.2.6 on WordPress 7.2 (`reference/tags-golden.php`), with submissions over HTTP carrying multipart files; `reference/oracle.php` also logs `$_FILES`. New fuzz target `files`.
- New permission: the hash scheme `wpcf7_quiz`.

## 6.2.6-9 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- The Integration page is ported: each service's card as Contact Form 7 shows it, a service's own card with its notices, and the warnings about reCAPTCHA's v2 keys, Constant Contact's removal and reCAPTCHA Enterprise. reCAPTCHA's and Turnstile's setup forms save and reset their keys into the `wpcf7` option as PHP stores them, with their nonces and redirects; the secret key is shown masked and never printed or logged. The setup of Brevo, Stripe and Constant Contact answers 501.
- reCAPTCHA v3 on forms: its scripts and inline settings, the token field and, on `wpcf7_spam`, the check against Google's `siteverify` with `wpcf7_recaptcha_threshold` and `wpcf7_recaptcha_verify_response`, as PHP scores and logs it.
- Cloudflare Turnstile on forms: its scripts, the widget at the form's `[turnstile]` or before its fields, and the check against Cloudflare's `siteverify`.
- Matched against PHP Contact Form 7 6.2.6 on WordPress 7.2 with test keys and a test verify server (`reference/integration-golden.php`, `reference/services-golden.php`). New fuzz target `verify`.
- `reference/integration-browser.sh` checks both services end to end in a headless Chromium on a HyScribe release: the administrator sets them up through the Integration page, the form is sent with passing and failing tokens to a test verify server, and an editor is refused the page.
- New permissions: `[http] hosts` `www.google.com` and `challenges.cloudflare.com`, the `wp_footer` action and `load-contact_page_wpcf7-integration`.

## 6.2.6-8 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- The contact form editor works in hs-admin: its Form, Mail, Messages and Additional Settings tabs switch, the form-tag generator buttons open their dialogs and insert their tags, and leaving the page with unsaved changes asks first. The port now packages Contact Form 7 6.2.6's compiled admin script and stylesheets from the verified archive, each checked by its own SHA-256 at build time, and enqueues them on `admin_enqueue_scripts` as `wpcf7_admin_enqueue_scripts()` does, only on a screen whose hook suffix names `wpcf7`: the style `contact-form-7-admin` and, on a right to left site, `contact-form-7-admin-rtl`, the script `wpcf7-admin` in the footer after `wp-api-fetch`, `wp-i18n` and `wp-url` with its translations, and the inline `var wpcf7` settings before it, pretty printed as PHP prints them: the REST root and namespace, and on Add New and Edit the form's save, copy and delete nonces and the configuration errors `WPCF7_ConfigValidator` restores from `_config_validation` (entities decoded, through `wpcf7_config_validator_available_error_codes` and `wpcf7_validate_configuration`). The Dashboard also enqueues core's `dashboard` script, as `wpcf7_load_dashboard_page()` does.
- `POST`, `PUT` and `PATCH` on `/contact-form-7/v1/contact-forms/<id>`, which the editor's script sends as a dry run when a field changes, answer as PHP does for the same permission checks (`wpcf7_edit_contact_form` for the form, 401 or 403 `wpcf7_forbidden`, 404 `wpcf7_not_found`) with the form's `id`, `slug`, `title`, `locale` and stored `config_errors`; the answer leaves out `properties`, the posted values are not validated (the stored errors are what PHP answers for an unchanged form), and `context=save` answers 501, as saving goes through the editor's own form.
- Matched against PHP Contact Form 7 6.2.6 on WordPress 7.2 (`reference/admin-scripts-golden.php`): the scripts, styles, translations and inline settings registered, enqueued and printed on the list, Add New, Edit and Dashboard screens for an administrator, an editor and an author, a form with configuration errors, a missing form and a right to left site (16 cases), 11 dry runs and 6 stored error sets read as `restore()` and `collect_error_messages()` read them. `reference/browser.sh` checks the editor in a browser too.
- New permission: the `admin_enqueue_scripts` action.

## 6.2.6-7 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Other extensions add form-tag types, as PHP plugins do with `wpcf7_add_form_tag()`: the filter `hyscribe_wpcf7_form_tag_types` asks once per request, from an empty object, for each type's features (`{"type": {"name-attr": true, ...}}`, or `true` for `name-attr`), each name sanitized as `sanitize_tag_type()` does, a type naming one of Contact Form 7's or one already added left out; the scanner, autop's placeholders, `singular`, the posted data (`selectable-values` through the pipes, `not-for-mail` kept as posted) and the editor's mail-tags read their features as they read Contact Form 7's, and a type with `file-uploading` answers 501 as a file field does. Each form-tag of an added type is printed by `hyscribe_wpcf7_form_tag_html`, a filter of an empty string with the form-tag, the form and its validation tip. These two filters are HyScribe's own, as an extension cannot hand another a callback (hyscaler/HyScribe#109).
- A submission fires `wpcf7_validate_{type}` for each form-tag of an added type with the invalid fields and the form-tag as JSON, read back as `wpcf7_validate` is; `wpcf7_posted_data` of the posted data with the form, whose answer is the data validated, hashed and mailed; and `wpcf7_spam` after the short user agent check, with the submission (its `status` and `spam_log`) and the form as JSON, a true answer refusing the submission as spam, then the `disallowed_keys` check. `wpcf7_refill_response` and `wpcf7_feedback_response` also carry the form as JSON. Matched against PHP Contact Form 7 6.2.6 with a test plugin adding seven types, its form printed (`reference/addon-golden.php`) and seven more submissions: valid, refused by each type's validation, spam by the filter, data changed by the filter, a short user agent with the filter keeping and lifting the spam, and the disallowed list after the filter.
- The submission's posted data leaves out `not-for-mail` form-tags as `setup_posted_data()` does, and the editor reads `not-for-mail` from the types' features.

## 6.2.6-6 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- The Contact Form 7 Dashboard is ported, where the menu's first item said it was not: its heading, the `wpcf7_admin_warnings` and `wpcf7_admin_notices` notices and `#dashboard-widgets-wrap` with the five widgets of `wpcf7_dashboard_widgets()` in `wp_dashboard()`'s four columns, each a postbox as `do_meta_boxes()` prints it with its move and toggle buttons and the `closedpostboxes` and `meta-box-order` nonces. At a Glance counts the contact forms and links to their list, then names the version running; Get Support, Spam Protection and Save Messages print their links. News shows what its Ajax action answers while the site makes no outbound request, `wp_widget_rss_output()`'s RSS error for the feed, in place of the loading text Contact Form 7's admin script replaces: the port fetches no feed and packages no admin script. The menu's first item stays Contact, where PHP's is Dashboard: the host refuses a second page of the parent's slug, `add_submenu_page( 'wpcf7-dashboard', ..., 'wpcf7-dashboard' )`. The widgets show in their registered order for every user, as hs-admin keeps no order, closed or hidden state for an extension's page, and the screen has no Screen Options. Matched against PHP Contact Form 7 6.2.6 on WordPress 7.2 for the administrator, an editor and an author, with forms and with none, with the configuration reminder and without, and the News widget's Ajax answer (`reference/admin-golden.php`).

## 6.2.6-5 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Other extensions act on a sent or failed mail through the hooks Contact Form 7 fires there: `wpcf7_mail_sent` or `wpcf7_mail_failed` with the form as JSON and the submission as JSON, where PHP has `WPCF7_Submission::get_instance()`: its `posted_data`, `uploaded_files` and `posted_data_hash`, its `status` and `response`, and `special_mail_tags`, what `wpcf7_special_mail_tags` answers for each special mail-tag the port answers (the post and logged in user tags are left out where they are not ported), and for a sent mail `messages` with the form's `mail_sent_ng` message as `message()` filters it, which an extension failing the submission shows. Then `wpcf7_submission_result` filters the result before `submit()` adds the form's id, with the same submission, its answer taken as `+=` takes it, so an extension that fails a submission after its mail, as CF7 to Webhook does, changes the status and message the front end shows. An answer that is not an array keeps the result, where PHP stops with a type error. Matched against PHP Contact Form 7 6.2.6 with the test add-on on the three hooks over 32 submissions, two of them changing the result.

## 6.2.6-4 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- The admin screens' markup goes through the host's `wp_kses()`, which sanitizes as WordPress 7.2 does (attributes in order, `&#39;`, the 7.2 `style` properties), with the list each formatter hands `wp_kses()` in PHP: `wpcf7_kses_allowed_html()` and what the screen adds. The port's own `wp_kses()` is gone. An editor page asks the host 81 times, once for each formatter as PHP prints them, so the manifest raises `[limits] call_ms` to 300 and `request_ms` to 1000. The admin goldens are recorded on WordPress 7.2, each page as PHP makes it before `wp_kses()`, and the five lists are matched against PHP; to match them the screens print their links and form actions as `esc_url()` prints them (`&#038;`) and the list table as `WP_List_Table` prints it (its quotes, spacing and `aria-sort`).

## 6.2.6-3 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Other extensions add to the form screens through the hooks Contact Form 7 fires there for other plugins: `wpcf7_editor_panels` of the editor's panels with the form as JSON (a panel as `{title, callback}` naming one of Contact Form 7's four, or `{title, content}` with the markup its callback prints, which goes through the formatter as PHP's output does), `wpcf7_admin_footer` after the tag generator dialogs, fired as a filter of the markup printed so far, `wpcf7_copy` of a form's copy with the original, and `wpcf7_after_create` or `wpcf7_after_update`, then `wpcf7_after_save`, after each save and copy. Add Contact Form's template is titled "Untitled", as PHP titles it. Matched against PHP Contact Form 7 6.2.6 with the test add-on on the six hooks (`reference/admin-addon-golden.php`, 4 editor pages and 4 saves and copies).
- The formatter's `wp_kses()` takes out control characters and keeps a `style` attribute as `safecss_filter_attr()` keeps it, as PHP does for the markup another extension's panel prints (30 PHP cases).

## 6.2.6-2 (Unreleased)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Other extensions change a form through the filters Contact Form 7 applies for other plugins, each fired where PHP fires it: `wpcf7_contact_form_properties` of the form's properties (`form`, `mail`, `mail_2`, `messages`, `additional_settings`, in PHP's order) with the form as JSON, wherever a form is read (the shortcode, the feedback, schema and refill routes and a submission without JavaScript), its answer read as `(array)` reads it; `wpcf7_form_hidden_fields` of an empty array where a form is printed, its fields added after the form's own as `+=` adds them, each value printed as `wpcf7_format_atts()` takes it; `wpcf7_mail_tag_replaced` of each mail-tag's replacement with the submitted value, `false` for `$html` and the mail-tag as JSON (`tag_name`, `field_name`), in a mail and in a message; and `wpcf7_mail_components` of a mail's components with the form and the mail (`name`) as JSON. A mail is now composed through them after `wpcf7_skip_mail`, `mail_2` only once the mail went, as PHP composes them; a first pass without the filters still answers 501 before any hook fires for a mail the port cannot compose. Matched against PHP Contact Form 7 6.2.6 with the test add-on on the four hooks, over the shortcode (`reference/addon-golden.php`) and five more submissions.

## 6.2.6-1 (2026-12-27)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Asks for less: `admin_email` and `disallowed_keys` are read only, which the update asks to approve again.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- The contact form screens work in hs-admin: Contact Forms, Add Contact Form and Edit Contact Form save, copy and delete forms (one or in bulk) in their `load-` action, with Contact Form 7's nonces, capability checks, messages and redirects. A template and mail bodies saved by a user without `unfiltered_html` are filtered as `wpcf7_kses()` filters them. What cannot be finished, the configuration validation among it, ends with an error page. The screens' own script and stylesheet are not packaged. The list's search is not served, as the host does not search by text, and says so. Contact Form 7's dashboard is not ported: the menu's first item says so and links to the forms. A new form takes the site's language, not the language of a user who chose their own, which HyScribe does not tell a screen.
- New permissions, which an administrator approves on update: writing its own contact forms on hs-admin screens (`post_writes = ["admin"]`), and `[roles] capabilities = ["wpcf7_*"]`, with which Contact Form 7's own capabilities are mapped to WordPress's as it maps them: without it no one sees the Contact menu. It writes no role, and the sensitive hook `map_meta_cap` is no longer asked for. `[users] profiles` reads the display names the list's Author column shows; the list works without it.
- The shortcode prints its form in a post's rendered content over the REST API, where it left the form out for want of a page.
- Forms with `number` and `range` fields are submitted, with and without JavaScript, and served by the schema route: a number, the smallest and the largest allowed, 0 to 100 for a range that sets none.
- The front end script loads as Contact Form 7 loads it: `swv`, then `contact-form-7` after `wp-i18n` and `swv`, with its translations and the inline `var wpcf7` settings naming the REST root, then the stylesheet, its RTL one registered, through the `wpcf7_load_js` and `wpcf7_load_css` filters and the `wpcf7_enqueue_scripts` and `wpcf7_enqueue_styles` actions. The HTML5 date fallback and its jQuery UI theme follow `wpcf7_support_html5_fallback`. Matched against PHP's registered, enqueued and printed tags.
- The schema route (`/contact-forms/<id>/feedback/schema`, the SWV rules of the ported form-tags, 501 for a form with others) and the refill route (`/contact-forms/<id>/refill`, through `wpcf7_refill_response`), which the script reads, are served.
- A form posted without JavaScript is submitted on `parse_request`, as `wpcf7_control_init()` submits it, and the page shows it as PHP does: its status class, response, screen reader list, tips through `wpcf7_validation_error`, `aria-invalid` and `aria-describedby`, and the values posted until the mail is sent. A form the port cannot submit answers 501 before anything is sent.
- `reference/browser.sh` checks the form in a headless Chromium against PHP WordPress: submissions with and without JavaScript, valid and with errors.
- Two builds with the same `SOURCE_DATE_EPOCH` make the same package: `build.sh` dates every file it zips.
- A valid submission fires `wpcf7_before_send_mail` before its mail is sent, as Contact Form 7 does, so other plugins (HyScribe Form Entries) can act on it. PHP's objects cannot cross to another extension, so its three arguments are plain values: the form as JSON (`id`, `title`, `locale` and `form_tags`, each with its `type`, `basetype` and `name`), `$abort` as `false`, which is not read back, and the submission as JSON (`posted_data`, `uploaded_files`, empty as file fields are not ported, and `posted_data_hash`). The mails are composed before the hook fires.
- Other extensions can change a submission through the hooks Contact Form 7 fires for other plugins, each with the form as JSON as above: the `wpcf7_validate` filter of the invalid fields (`{name: {reason, idref}}`) with the form-tags, whose answer is read as `invalidate()` reads it (a field of the form, the first reason kept); `wpcf7_skip_mail` with the form, starting from the demo mode or `skip_mail` setting, and honoured; the `wpcf7_submit` action with the form and the result, as PHP's result array; and the `wpcf7_feedback_response` filter of the response with the result, so another extension can add keys to the JSON the front end receives. A mail skipped is no longer composed, so a mail the port cannot compose answers 501 only when it would be sent. Matched against PHP Contact Form 7 6.2.6 with a test add-on on the four hooks.
- The shortcode prints its form on a block theme's page: where the host cannot say whether the page is in the loop (a block template has none), the form is printed as outside it, in place of failing.

## 6.2.6 (2026-12-06)

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

- Ports Contact Form 7 6.2.6 to HyScribe's extension runtime under the name HyScribe Contact Forms (`hyscribe-contact-forms`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.
