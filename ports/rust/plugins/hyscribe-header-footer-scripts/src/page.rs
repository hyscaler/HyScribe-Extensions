// SPDX-License-Identifier: AGPL-3.0-or-later

//! Settings > Header and Footer Scripts: the page `inc/options.php` and
//! `inc/sidebar.php` print, without the Permissions section (README).

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::Value;
use hyscribe_sdk::format::esc_html;

use crate::php;

/// What the page prints of the options it shows, each as stored (none for
/// an option that is not), and `settings_fields()`'s markup.
pub struct Shown<'a> {
    /// `settings_fields( 'header-and-footer-scripts' )`.
    pub fields: &'a str,
    /// The three boxes, head, body and footer.
    pub boxes: [Option<&'a Value>; 3],
    /// Their three priorities.
    pub priorities: [Option<&'a Value>; 3],
    /// `jamify_hfs_clean_on_uninstall`.
    pub clean: Option<&'a Value>,
}

/// `esc_html( get_option( $name ) )`: nothing for none.
fn textarea(stored: Option<&Value>) -> String {
    esc_html(&stored.map(php::string).unwrap_or_default())
}

/// `esc_html( get_option( $name, 10 ) )`.
fn priority(stored: Option<&Value>) -> String {
    stored.map_or_else(|| String::from("10"), |value| esc_html(&php::string(value)))
}

/// `checked( 'yes', get_option( $name ) )`: the two compared as strings.
fn checked(stored: Option<&Value>) -> &'static str {
    match stored.map(php::string).as_deref() {
        Some("yes") => " checked='checked'",
        _ => "",
    }
}

/// The page, as the original prints it.
pub fn page(shown: &Shown<'_>) -> String {
    let [header, body, footer] = shown.boxes.map(textarea);
    let [header_priority, body_priority, footer_priority] = shown.priorities.map(priority);
    let (fields, clean) = (shown.fields, checked(shown.clean));
    format!(
        r##"<div class="wrap">
  <h2>Header and Footer Scripts - Options <a class="add-new-h2" target="_blank" href="https://github.com/anandkumar/header-and-footer-scripts/wiki">Read Tutorial</a></h2>

  <hr />
  <div id="poststuff">
  <div id="post-body" class="metabox-holder columns-2">
    <div id="post-body-content">
      <div class="postbox">
        <div class="inside">
          <form name="dofollow" action="options.php" method="post">

            {fields}
            <h3 class="shfs-labels" for="jamify_hfs_insert_header">Head Scripts (&lt;head&gt;)</h3>
            <p>Scripts entered here will be output in the &lt;head&gt; section.</p>
            <textarea style="width:98%;font-family:monospace;" rows="10" cols="57" id="jamify_hfs_insert_header" name="jamify_hfs_insert_header">{header}</textarea>

            <p><label for="jamify_hfs_insert_header_priority">Priority</label>
            <input type="number" value="{header_priority}" name="jamify_hfs_insert_header_priority" id="jamify_hfs_insert_header_priority" style="width:6em;" /> Default: 10</p><hr />

            <h3 class="shfs-labels" for="jamify_hfs_insert_body">Body Scripts (After &lt;body&gt;)</h3>
            <p>Scripts entered here will be output immediately after the opening &lt;body&gt; tag.</p>
            <textarea style="width:98%;font-family:monospace;" rows="10" cols="57" id="jamify_hfs_insert_body" name="jamify_hfs_insert_body">{body}</textarea>

            <p><label for="jamify_hfs_insert_body_priority">Priority</label>
            <input type="number" value="{body_priority}" name="jamify_hfs_insert_body_priority" id="jamify_hfs_insert_body_priority" style="width:6em;" /> Default: 10</p><hr />

            <h3 class="shfs-labels footerlabel" for="jamify_hfs_insert_footer">Footer Scripts (Before &lt;/body&gt;)</h3>
            <p>Scripts entered here will be output immediately before the closing &lt;/body&gt; tag.</p>
            <textarea style="width:98%;font-family:monospace;" rows="10" cols="57" id="jamify_hfs_insert_footer" name="jamify_hfs_insert_footer">{footer}</textarea>

            <p><label for="jamify_hfs_insert_footer_priority">Priority</label>
            <input type="number" value="{footer_priority}" name="jamify_hfs_insert_footer_priority" id="jamify_hfs_insert_footer_priority" style="width:6em;" /> Default: 10</p><hr />

            <h3 class="shfs-labels">Uninstall Code Cleanup</h3>
            <fieldset>
                <label for="jamify_hfs_clean_on_uninstall">
                    <input type="checkbox" name="jamify_hfs_clean_on_uninstall" id="jamify_hfs_clean_on_uninstall" value="yes" {clean}>
                    Delete all data on uninstall                </label>
            </fieldset>
            <p class="description" style="color: #ea580c; font-weight: bold;">
                Warning: If checked, all saved scripts and settings will be permanently erased when you delete the plugin. This action cannot be undone.            </p>

          <p class="submit">
            <input class="button button-primary" type="submit" name="Submit" value="Save settings" />
          </p>

          </form>
        </div>
    </div>
    </div>

    <div id="postbox-container-1" class="postbox-container">

  <div class="postbox">
    <h3 class="hndle">Need Help?</h3>
    <div class="inside">
      <p>Check the documentation for usage instructions, or ask a question if you need help.</p>
      <p><strong><a href="https://github.com/anandkumar/header-and-footer-scripts/wiki" class="button">Explore Docs and Support</a></strong></p>
    </div>
  </div>

  <div class="postbox">
    <h3 class="hndle">Contribute!</h3>
    <div class="inside">
      <p>Help us to make this plugin even better. Please follow the link to know more and contribute.</p>
      <p><a href="https://github.com/anandkumar/header-and-footer-scripts" class="button">Contribute</a></p>
    </div>
  </div>

  <div class="postbox">
    <h3 class="hndle">Rate 5 Stars</h3>
    <div class="inside">
      <p>Find this plugin useful rate it 5 stars and leave a nice little comment at wordpress.org. I would really appreciate that.</p>
      <p><a href="https://wordpress.org/support/plugin/header-and-footer-scripts/reviews/" class="button">Rate 5 Stars</a></p>
    </div>
  </div>

  <div class="postbox">
    <h3 class="hndle">Join Our Community</h3>
    <div class="inside">
      <p>Join the discussions and share your ideas.</p>
      <p><a href="https://github.com/anandkumar/header-and-footer-scripts/discussions" class="button">Join Discussions</a></p>
    </div>
  </div>

</div>
    </div>
  </div>
</div>
"##
    )
}
