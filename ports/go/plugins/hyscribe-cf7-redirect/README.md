# HyScribe CF7 Redirect: Redirection for Contact Form 7

Drop-in port for Redirection for Contact Form 7 3.2.21 by Themeisle, GPLv3 or later.

HyScribe CF7 Redirect is a HyScribe plugin, written in Go, that ports the redirect and honeypot actions of the WordPress plugin Redirection for Contact Form 7 to the forms of HyScribe Contact Forms, the port of Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Redirection for Contact Form 7 3.2.21, https://wordpress.org/plugins/wpcf7-redirect/
- Pinned archive: https://downloads.wordpress.org/plugin/wpcf7-redirect.3.2.21.zip (SHA-256 d4c405861f4e1ed617b78fb4ccd64dc98745d6c658b1e143f555bffa5d561b65)
- Original author: Themeisle (plugin header), with the contributors codeinwp, themeisle, yuvalsabar and regevlio (readme).
- Original licence: GPLv3 or later. The plugin header and its readme.txt say "License: GPLv3 or later" with the GPL version 3 as the licence URI.
- This port is AGPL-3.0-or-later, which section 13 of the GPL version 3 allows. A package carries the plugin's front end script and stylesheet and its form editor's script, stylesheet and images, its own work under the same licence, the archive's copies of Select2 4.0.13 and the jQuery Validation Plugin 1.19.5 (MIT), which the editor's script needs, and the notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe CF7 Redirect is an independent port. It is not made, endorsed, sponsored or supported by Themeisle or by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the post type `wpcf7r_action` and its meta, the shortcodes, the hooks, the script and style handles `wpcf7-redirect-script` and `wpcf7-redirect-script-frontend`, the `wpcf7r` script object and the settings page slug `wpc7_redirect`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later, and HyScribe Contact Forms 6.2.6-7 or later for the honeypot's fields), matched against PHP Redirection for Contact Form 7 3.2.21 with Contact Form 7 6.2.6 on WordPress 7.2 over 43 recorded cases (29 submissions, 3 form pages and 11 shortcodes) and 28 of the form editor (7 panels, 6 saves and 15 Ajax actions):

- The redirect action, on `wpcf7_before_send_mail` and `wpcf7_feedback_response` as PHP runs it: a form's active actions read from the `wpcf7r_action` posts and their meta in PHP's order, then a page's permalink or an external URL with the form's mail tags replaced, its scheme checked, the submitted fields added as a query (all or the chosen ones, raw or encoded) or posted as a hidden form, the delay, a script to run after and a new tab; the `redirect` entry the front end script reads in the feedback answer.
- The honeypot action: on `wpcf7_contact_form_properties` outside the admin, each active honeypot's random fields (one to four names of three consonant and vowel pairs, drawn once and kept in its `honeypot_names` meta) added to the form as `<p class='name'>[text name]</p>`, with their hiding styles printed in the footer; on `wpcf7_validate`, a submission with one of them filled marked invalid with "Something went wrong", as PHP marks it (the status is `validation_failed`, not spam); and its entry in the feedback answer.
- The form editor's Actions panel (`wpcf7_editor_panels`) as PHP prints it: each redirect and honeypot action's row and fields, the pages list, the mail tags, the conditions tab as the free plugin shows it, the Add Action menu and the template the script reads (`wpcf7_admin_footer`), with the editor's script and styles enqueued on the form screens.
- Adding, copying, deleting and reordering actions through the panel's Ajax actions `wpcf7r_add_action`, `wpcf7r_duplicate_action`, `wpcf7r_delete_action` and `wpcf7r_set_action_menu_order`, and saving their fields with the form (`wpcf7_after_save`), with PHP's nonces (`manage_cf7_redirect`, `wpcf7_redirect_page_metaboxes`), capability checks (`wpcf7_edit_contact_form` and `edit_post`, `delete_post` of each action: PHP lets an editor make and save actions, and refuses an author) and stored layout: a private `wpcf7r_action` post with its meta, its menu order written as `$wpdb->update()` writes it.
- The legacy action types (`send_mail`, `fire_script`, a type in other letter cases) read as PHP reads them, without writing the migrated type back.
- The shortcodes `[get_param]`, `[wpcf7r_posted_param]` and `[qs_date]`.
- The front end script and stylesheet from the verified archive, enqueued where Contact Form 7's script is, with the `wpcf7r` object.
- A settings page, Redirection in the admin menu (`manage_options`), listing each form's actions and their settings.
- Fuzz targets (`go test -fuzz`): `FuzzParseStr`, `FuzzReplaceTags`, `FuzzAllowedScheme`, `FuzzMultiply`, `FuzzJSON`, `FuzzScan` (the form-tag scanner) and `FuzzOrderIDs` (the menu order's list).

## Not ported

- The actions other than the redirect and the honeypot: Send Mail (an HTML mail by default, which the host does not send), Fire Script (only offered with the legacy option), Save Lead and its leads list, the GDPR data erase request and Send to API. Their rows are not drawn in the panel, and adding one, or the migration of the legacy settings, answers 501.
- The paid add-ons and their licence checks, the Themeisle SDK, its survey and feedback screens, the AI features, the debug mode, the admin notices and the migration screens.
- The filters `wpcf7r_manipulate_cf7_response_object` (its argument is the PHP object) and `shortcode_atts_wpcf7-redirect`.
- The redirect of a form posted without Contact Form 7's script (`non_ajax_redirection()` on `wpcf7_submit`, which prints a script setting `window.location` or calling `window.open()` in the head of the page posted back, through the filter `wpcf7_redirect_url`): such a page shows the form's message and stays.

## Waits on the host

- An extension's post of the status `private` is refused (`crates/hyscribe-write/src/posts.rs`, `prepare()`: "an extension's post of a status the extension did not register"; `PostType::serves()` in `posts/registered.rs` allows draft, publish, future and the extension's own statuses, and `register_post_status()` refuses core's `private`). Redirection's actions are private posts, so on HyScribe 0.2.15 adding and copying an action answer 501 (`wpcf7r_add_action`, `wpcf7r_duplicate_action`), and a save keeps an action's post title while its fields are saved. PHP writes them as private posts. Deleting an action works, as a trash is not refused. Actions stored by PHP are read, drawn, deleted, reordered and their fields saved.
- `wp_editor()` is not available to extensions: the panel prints the hidden editor's markup without the stylesheets the first editor of a PHP page prints.
- Contact Forms' allowed markup for a panel is not extendable: the disabled state of the paid actions in the Add Action menu is dropped, so they show without it.
- Posted keys outside the manifest's meta keys are not saved, where PHP saves any field posted for an action.
- `posts.insert` does not take `to_ping`, `comment_status`, `ping_status` or `post_password`, which PHP's copy of an action carries over (Redirection's actions have none of them set).
- The menu order is written with the `[database]` grant `write = ["posts"]`, as there is no host call for `$wpdb->update()` of a post's column.

- A page style that needs another is not enqueued: the front end stylesheet is registered without PHP's dependency on Contact Form 7's, which is enqueued before it, so the page prints them in PHP's order.
- `do_shortcode()` is not available to extensions: a shortcode in an external URL is left as written.
- The settings page is a top level menu item, where PHP adds it under Contact Form 7's Contact menu: the host refuses a page under another extension's menu ("wpcf7 is not a menu").
- `current_time( 'T', true )` answers UTC where PHP's `gmdate()` prints GMT: `[qs_date]` writes GMT out itself.

## Differences

- A special mail tag (`[_site_url]`, `[_date]` and the others), a `_raw_` or `_format_` tag or a scheme written with entities in an external URL gives no redirect, where PHP replaces it.
- A form's posted price fields that are not numbers keep their value where PHP stops with a type error.
- The panel is printed through HyScribe Contact Forms, which writes its tags' attributes in an order of its own (`id`, `name`, `type`, `value` for the nonce fields) and an ampersand in an attribute as `&#38;`.

## Testing

- `go test -cover ./rd/` runs every golden row against the port's code natively, with the host's answers PHP recorded; `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl` in HyScribe's PHP oracle (see its header), with both plugins active through `reference/oracle.php` and the cases of `reference/cases.php`, then `tests/golden/editor.jsonl` with `reference/editor.php`: the panel in seven states, each save and Ajax action as an administrator, an editor and an author with good and bad nonces, and the posts and meta each leaves.
- `reference/e2e.sh` installs the Contact Forms package and this one into a HyScribe release over the same fixture database, approves their permissions with `hyscribe plugin grants --approve-all`, mail going to `reference/smtp-sink.php`, and compares every submission's feedback answer, the honeypot's fields and the whole form on its page, the shortcodes and the settings page with the goldens.

## Checked in a browser

`reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]` reuses the Contact Forms port's browser check (the `Browser` class of its `reference/browser.py` drives the headless Chromium of HyScribe's pinned screenshot image) for each scenario of `reference/browser.py`, served once by PHP WordPress with Contact Form 7 6.2.6 and Redirection for Contact Form 7 3.2.21 and once by a HyScribe release with the Contact Forms package and this one, each over a fresh fixture database. Each scenario stores the form's redirect action as Redirection stores it, types into the form, sends it, and keeps the page's script and style tags, the feedback answer, the main frame's navigations, the final URL and page, the windows opened, the delay before the redirect, the message and tips shown and the console's errors. An external test site on the same network shows what it was sent. Then, on each side, the form editor's Actions panel as the administrator, in two parts: made, a redirect action added from the Add Action menu, given a title and the Thanks page, copied, the copy deleted, the form saved and sent by a visitor, then a honeypot added, saved and the form sent with its fields left empty and an invalid email; and stored, a redirect, a honeypot and a spare redirect stored as Redirection stores them, the first edited, the spare deleted, the form saved and sent with the honeypot empty and filled. Each part keeps the panel's rows, the Ajax answers, the save's notice, where the visitor's browser went, the form's status, message and tips, the console's errors and the rows each side stored. The script exits 1 when the sides differ beyond the known differences. It takes `CF7_ZIP` and `RED_ZIP` for the pinned archives, HyScribe's `db.sh` variables, `CF7R_BROWSER_NAME` for its containers' names and `HYSCRIBE_SHOTS_IMAGE` for the browser's image.

With HyScribe 0.2.8 and the change that serves an active plugin's public files, released in v0.2.9, PHP and HyScribe match in every scenario with JavaScript, with no console errors on either side:

- To a page: the browser ends on `http://wp.test/?page_id=101`, the Thanks page.
- To a page with the fields as a query: `http://wp.test/?page_id=101&your-name=Ada%20Lovelace&your-email=ada@example.test&your-subject=Engines%20&%20more&your-message=A%20note%20on%20the%20analytical%20engine.`
- To an external URL with a mail tag and two chosen fields, encoded: `http://ext.test/thanks?name=Ada+Lovelace&your-email=ada%40example.test&your-subject=Engines%20%26%20more`.
- Posted to an external URL: the test site receives `POST /pay?sum=5&qty=2` with `sum=10&qty=2&your-name=Ada+Lovelace`.
- In a new tab: `window.open()` is called with `http://wp.test/?page_id=101` and a new page opens there, while the form's page stays with "Thank you for your message. It has been sent."
- With a delay of 2 seconds: the redirect starts 2 seconds after the feedback answer.
- An invalid submission: no redirect, "One or more fields have an error. Please check and try again." and the email field's tip "Please enter an email address."

Without JavaScript the sides differ, as the port leaves out the non-AJAX fallback:

- JavaScript off: both pages posted back show "Thank you for your message. It has been sent."; PHP's head also carries `window.location="http:\/\/wp.test\/?page_id=101&your-name=..."`, which a browser without JavaScript does not run, and HyScribe's page carries none.
- Contact Form 7's script refused, the page's other scripts running: PHP's page posted back sends the browser on to the Thanks page with the fields as a query; HyScribe's stays on the form with its message.

HyScribe 0.2.8 itself answered the plugins' scripts 404, so the form posted back without JavaScript, as in the second case. HyScribe serves an active plugin's public files from v0.2.9 on.

With HyScribe 0.2.15, HyScribe Contact Forms 6.2.6-9 and 3.2.21-1, the scenarios above still match, and the editor's parts differ only where the host and Contact Forms do:

- Made: PHP adds, copies and deletes the action, saves it as "To the thanks page" with the Thanks page, and the visitor's browser lands on `http://wp.test/?page_id=101`; with a honeypot added, an invalid email shows "Please enter an email address." with the honeypot's fields hidden (`transform: scale(0)`). HyScribe answers the Add Action menu's `wpcf7r_add_action` 501, as it refuses the private post (see Waits on the host), so no row is added.
- Stored: on both sides the spare action is deleted (`wpcf7r_delete_action`, its post trashed with the same rows), the redirect's fields and the honeypot's are saved, and a visitor who fills a honeypot field stays on the form with "One or more fields have an error. Please check and try again." and the tip "Something went wrong" under that field. HyScribe keeps the redirect's post title "Redirect", as it refuses to update the private post, where PHP renames it. With the honeypot empty PHP sends the mail and lands on the Thanks page; HyScribe answers the submission 501: the editor shows the form's "Use HTML content type" box ticked on both sides, so the save turns HTML mail on, which PHP sends and HyScribe Contact Forms 6.2.6-9 does not. Over HTTP (`reference/e2e.sh`) the same honeypot sends the mail and answers the redirect, as PHP does.
- The console shows the same errors on both sides, the plugin's own script's `querySelector` of `#.field-wrap-external_url,.field-wrap-page_id`; on HyScribe the 501s above, and on PHP the errors of the Themeisle survey script, which the port leaves out.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
