// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

// panelTemplate is admin/webhook-panel-html.php of CF7 to Webhook 5.3.1 as
// it prints, its fixed text rendered and each PHP block that varies a {{mark}}.
const panelTemplate = `{{if:donate}}
    <p class="donation-alert">
        <strong>Give your support!</strong>
        You can <a href="https://www.paypal.com/donate?campaign_id=9AA82JCSNWNFS" target="_blank">make a donation</a> or <a href="https://wordpress.org/support/plugin/cf7-to-zapier/reviews/#new-post" target="_blank">leave a review</a>.    </p>

{{end}}
<h1 class="ctz-section-title" class="ctz-section-title">Webhook</h1>

<fieldset>
    <legend>
        <p>In these options you can activate or deactivate Webhook integration.</p>
        <p>To integrate you should insert your webhook URL below. For example, into Zapier you can create a trigger using &quot;Webhooks&quot; app and choose &quot;Catch Hook&quot; option.</p>
    </legend>

    <table class="form-table">
        <tbody>
            <tr>
                <th scope="row">
                    <label>
                        Integrate                    </label>
                </th>
                <td>
                    <p>
                        <label for="ctz-webhook-activate">
                            {{checkbox:activate}}                            Send to Webhook                        </label>
                    </p>
                </td>
            </tr>
            <tr>
                <th scope="row">
                    <label>
                        Webhook URL                    </label>
                </th>
                <td>
                    <p>
                        <label for="ctz-webhook-hook_url">
                            {{textarea:hook_url}}                        </label>
                    </p>
                    {{if:nourl}}                        <p class="description" style="color: #D00;">
                            You should insert webhook URL here to finish configuration.                        </p>
                    {{else}}                        <p class="description">
                            You can add multiple webhook: one per line<br>And use placeholders to be replaced by form data: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">[your-field]</span>                        </p>
                    {{end}}                </td>
            </tr>
        </tbody>
    </table>
</fieldset>

<h1 class="ctz-section-title">Settings</h1>

<fieldset>
    <table class="form-table">
        <tbody>
            <tr>
                <th scope="row">
                    <label>
                        Send Mail                    </label>
                </th>
                <td>
                    <p>
                        <label for="ctz-webhook-send_mail">
                            {{checkbox:send_mail}}                            Send CF7 mail as usually                        </label>
                    </p>
                </td>
            </tr>
            <tr>
                <th scope="row">
                    <label>
                        Template                    </label>
                </th>
                <td>
                    <p>
                        <label for="ctz-webhook-template">
                            <select id="ctz-webhook-template" class="ctz-template-select"><option value="" selected></option></select>
                            <p class="description">You can choose a template from community to update your header/body settings.</p>
                        </label>
                    </p>
                </td>
            </tr>
        </tbody>
    </table>
</fieldset>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Files</h2>
            <p class="description">Define how you want to send files.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <fieldset>
            <table class="form-table">
                <tbody>
                    <tr>
                        <th scope="row">
                            <label>
                                Send content                            </label>
                        </th>
                        <td>
                            <p>
                                <label for="ctz-webhook-files_send_content">
                                    {{checkbox:files_send_content}}                                    Check to send file content insted of a link                                </label>
                            </p>
                        </td>
                    </tr>
                </tbody>
            </table>
        </fieldset>

        <p class="description ctz-mt3">More options for files in &quot;Media&quot;, under Advanced settings.</p>
    </div>
</div>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Special Mail Tags</h2>
            <p class="description">When you need more information.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <fieldset>
            <legend>
                You can add <a href="https://contactform7.com/special-mail-tags/" target="_blank">Special Mail Tags</a> or <a href="https://contactform7.com/selectable-recipient-with-pipes/" target="_blank">value before pipe on selectables</a> to the data sent to webhook.            </legend>

            <label for="ctz-special_mail_tags">
                {{textarea:special_mail_tags}}            </label>
            <p class="description">Insert Special Tags like in mail body: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">[_post_title]</span><br>Or add a second word to pass as key to Webhook: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">[_post_title title]</span></p>
        </fieldset>
    </div>
</div>

<h1 class="ctz-section-title">Advanced settings</h1>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Method</h2>
            <p class="description">When you are not making a POST.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <p class="description"><strong class="ctz-color-red">BE CAREFUL!</strong> If you select GET, we will send your data as &quot;query params&quot; (if your body is not a valid JSON we will trigger a error).</p>

        <fieldset>
            <table class="form-table">
                <tbody>
                    <tr>
                        <th scope="row">
                            <label>
                                Method                            </label>
                        </th>
                        <td>
                            <p>
                                <label for="ctz-custom_method">
                                    {{select:custom_method}}                                    <p class="description">Choose a HTTP method. In general, you should not change this.</p>
                                </label>
                            </p>
                        </td>
                    </tr>
                </tbody>
            </table>
        </fieldset>

    </div>
</div>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Headers</h2>
            <p class="description">When you need authentication/authorization.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <p class="description ctz-mb3"><strong class="ctz-color-red">BE CAREFUL!</strong> This can break your integration (check spaces and colons).</p>

        <fieldset>
            <legend>
                You can add <a href="https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers" target="_blank">HTTP Headers</a> to your webhook request. This also supports <a href="https://contactform7.com/special-mail-tags/" target="_blank">Special Mail Tags</a>.            </legend>

            <label for="ctz-custom_headers">
                {{textarea:custom_headers}}            </label>
            <p class="description">One header by line, separated by colon. Example: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">Authorization: Bearer 99999999999999999999</span><br>You can also use mail tags in header values: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">X-User-Email: [your-email]</span><br>Special mail tags are replaced without need to be added on body: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">X-Client-IP: [_remote_ip]</span></p>
        </fieldset>
    </div>
</div>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Body</h2>
            <p class="description">When you need customize your request.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <p class="description"><strong class="ctz-color-red">BE CAREFUL!</strong> This can break your integration (check your quotes).</p>
        <p class="description ctz-mb3"><strong>REMEMBER:</strong> You can change field name with webhook config: <span style="font-family: monospace; font-size: 12px; font-weight: bold;">[email* your_email webhook:email]</span></p>

        <p class="description">To create your own body, you can replace values like in mail body (case sensitive).</p>
        <p class="description">You should provide your own &quot;quotes&quot; for strings/text (use only the mail tag without quotes for &quot;checkbox&quot; and &quot;acceptance&quot; fields).</p>
        <p class="description">For example:</p>
        <pre>{
    "composed-message": "Sir [your-name] from [your-city].",
    "text-field": "[your-name]",
    "checkbox-field": [your-checkbox],
    "radio-field": "[your-choice]"
}</pre>

        <p class="description ctz-mt3">Enter your custom body:</p>
        <fieldset>
            <label for="ctz-custom_body">
                {{textarea:custom_body}}            </label>
        </fieldset>

        <fieldset class="ctz-mt3">
            <legend>
                {{v:legend}}            </legend>
            <pre id="ctz-webhook-preview">{{v:preview}}</pre>
            <p class="description">This is just a example of field names and will not reflect data or customizations.</p>
        </fieldset>
    </div>
</div>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Media</h2>
            <p class="description">When you need to keep uploaded files.</p>
        </div>
    </div>

    <div class="ctz-accordion-content">
        <fieldset>
            <table class="form-table">
                <tbody>
                    <tr>
                        <th scope="row">
                            <label>
                                Add to Library                            </label>
                        </th>
                        <td>
                            <p>
                                <label for="ctz-webhook-add_to_library">
                                    {{checkbox:add_to_library}}                                    Check to add files to library                                </label>
                            </p>
                            <p class="description">Files are added as private media (only administrators and editors see them in the library), even when sending file content. Their URLs are public (but hard to guess), like the links sent to the webhook. <a href="https://cf7-to-webhook.valney.dev/docs/features/media-library" target="_blank" rel="noopener">Read more</a></p>
                        </td>
                    </tr>
                    <tr class="ctz-row-notice">
                        <td colspan="2">
                            <p class="description"><strong class="ctz-color-red">BE CAREFUL!</strong> The options below delete files, including media library items, and can break the links sent to the webhook.</p>
                            {{if:notadmin}}                            <p class="description">Only administrators can delete files.</p>
                            {{end}}                        </td>
                    </tr>
                    <tr>
                        <th scope="row">
                            <label for="ctz-webhook-delete_files_after">
                                Delete after                            </label>
                        </th>
                        <td>
                            <p>
                                {{number:delete_files_after}}                                days                            </p>
                            <p class="description">Files older than this are deleted once a day. Use 0 to keep them.</p>
                        </td>
                    </tr>
                    {{if:id}}                    <tr>
                        <th scope="row">
                            <label>
                                Delete files                            </label>
                        </th>
                        <td>
                            <p>
                                <button type="button" class="button ctz-button-destructive" id="ctz-webhook-delete-uploads" data-form-id="{{v:id}}" data-nonce="{{v:nonce}}" {{v:disabled}}>Delete all files</button>
                            </p>
                            <p class="description" id="ctz-webhook-uploads-summary">{{v:summary}}</p>
                        </td>
                    </tr>
                    {{end}}                </tbody>
            </table>
        </fieldset>
    </div>
</div>

<div class="ctz-accordion-wrapper">
    <div class="ctz-accordion-trigger">
        <div>
            <h2>Errors</h2>
            <p class="description">How we handle errors.</p>
        </div>
    </div>

    <div class="ctz-accordion-content ctz-b0">
        <fieldset>
            <table class="form-table">
                <tbody>
                    <tr>
                        <th scope="row">
                            <label>
                                Notification                            </label>
                        </th>
                        <td>
                            <p>
                                <label for="ctz-webhook-error_mails">
                                    {{text:error_mails}}                                </label>
                            </p>
                            <p class="description">
                                One or more emails (separated by comma) to be notified on webhook error.                            </p>
                        </td>
                    </tr>
                    <tr>
                        <th scope="row">
                            <label>
                                Success Codes                            </label>
                        </th>
                        <td>
                            <p>
                                <label for="ctz-webhook-accepted_statuses">
                                    {{text:accepted_statuses}}                                </label>
                            </p>
                            <p class="description">
                                <a href="https://developer.mozilla.org/en-US/docs/Web/HTTP/Status" target="_blank">HTTP codes</a> (separated by comma) to be considered success. Other codes will trigger a error notification.                            </p>
                        </td>
                    </tr>
                </tbody>
            </table>
        </fieldset>
    </div>
</div>

<h1 class="ctz-section-title">Help</h1>

<p class="description ctz-pb3">
    Check the <a href="https://cf7-to-webhook.valney.dev/docs" target="_blank" rel="noopener">website</a> or <a href="https://wordpress.org/support/plugin/cf7-to-zapier/#new-topic-0" target="_blank" rel="noopener">ask a question</a>.</p>
`
