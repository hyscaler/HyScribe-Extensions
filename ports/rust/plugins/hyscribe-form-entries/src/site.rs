// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the plugin reads and writes of the request, the site and its
//! `{prefix}db7_forms` table, so that its code runs over the host or over
//! PHP's recorded answers alike.

use alloc::string::String;
use alloc::vec::Vec;

use crate::php::Val;

/// A row of `{prefix}db7_forms`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Entry {
    /// `form_id`.
    pub id: u64,
    /// `form_post_id`, the contact form.
    pub form: u64,
    /// `form_value`, the serialized fields.
    pub value: String,
    /// `form_date`.
    pub date: String,
}

impl Entry {
    /// The fields; an empty array for a value `unserialize()` cannot read.
    pub fn fields(&self) -> Val {
        match Val::unserialize(&self.value) {
            Some(fields @ Val::Arr(_)) => fields,
            _ => Val::Arr(Vec::new()),
        }
    }
}

/// How the entries list sorts: `form_date` or `form_id`, ascending or not.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Order {
    /// By `form_date`.
    pub by_date: bool,
    /// Ascending.
    pub asc: bool,
}

/// The request, the site and the table.
pub trait Site {
    /// `$_GET[ $name ]` when it is a string, unslashed.
    fn get(&self, name: &str) -> Option<String>;
    /// `$_REQUEST[ $name ]` when it is a string, unslashed.
    fn request(&self, name: &str) -> Option<String>;
    /// `$_POST['contact_form']`, the entries a bulk action names.
    fn checked(&self) -> Vec<String>;
    /// `$_SERVER['REQUEST_URI']`.
    fn request_uri(&self) -> String;
    /// `set_url_scheme( 'http://' . $_SERVER['HTTP_HOST'] )`.
    fn origin(&self) -> String;
    /// `wp_create_nonce( $action )`.
    fn nonce(&self, action: &str) -> String;
    /// `wp_verify_nonce( $nonce, $action )`.
    fn verify_nonce(&self, nonce: &str, action: &str) -> bool;
    /// `current_user_can( $capability )`.
    fn can(&self, capability: &str) -> bool;
    /// `get_the_title( $id )`, empty for no such post.
    fn title(&self, id: u64) -> String;
    /// `wp_strip_all_tags( $text )`.
    fn strip_tags(&self, text: &str) -> String;
    /// `esc_url( $url )`.
    fn esc_url(&self, url: &str) -> String;
    /// `wp_upload_dir()['baseurl']`.
    fn uploads_url(&self) -> String;
    /// `sanitize_text_field( $text )`.
    fn sanitize(&self, text: &str) -> String;
    /// `current_time( 'Y-m-d H:i:s' )`.
    fn now(&self) -> String;
    /// `gmdate( $format )`.
    fn gmdate(&self, format: &str) -> String;
    /// `apply_filters( $hook, $value, ...$args )`.
    fn filter(&self, hook: &str, value: Val, args: &[Val]) -> Val;
    /// `do_action( $hook, ...$args )`.
    fn fire(&self, hook: &str, args: &[Val]);
    /// A page of ten contact forms from `offset`, by date ascending, each
    /// with its title, and how many are published.
    fn forms(&self, offset: u64) -> (Vec<(u64, String)>, u64);
    /// The newest entry of a form.
    fn latest(&self, form: u64) -> Option<Entry>;
    /// How many entries a form has, of those whose value is `LIKE` the
    /// pattern when one is given.
    fn count(&self, form: u64, like: Option<&str>) -> u64;
    /// How many entries each of `forms` has, in one statement: a form with
    /// none is left out.
    fn counts(&self, forms: &[u64]) -> Vec<(u64, u64)>;
    /// Up to `limit` entries of a form below the entry `below` and from the
    /// entry `from`, newest first; none when the statement fails.
    fn below(&self, form: u64, below: u64, from: u64, limit: u64) -> Option<Vec<Entry>>;
    /// Up to `limit` entries of a form from `start`, as `count` filters them.
    fn entries(
        &self,
        form: u64,
        like: Option<&str>,
        order: Order,
        start: u64,
        limit: u64,
    ) -> Vec<Entry>;
    /// The entry `id` of any form, or of `form` when one is given.
    fn entry(&self, form: Option<u64>, id: u64) -> Option<Entry>;
    /// `UPDATE ... SET form_value = %s WHERE form_id = %d`.
    fn set_value(&self, id: u64, value: &str);
    /// `$wpdb->delete()` of an entry.
    fn delete(&self, id: u64);
    /// `$wpdb->insert()` of an entry: its `form_id`.
    fn insert(&self, form: u64, value: &str, date: &str) -> u64;
    /// `get_current_user_id()`.
    fn user(&self) -> u64;
    /// `time()`.
    fn time(&self) -> i64;
    /// `hrtime( true )`: nanoseconds of the wall clock, from any start.
    fn hrtime(&self) -> u64;
    /// Sixteen random bytes in hex, a name that holds nothing of the site.
    fn token(&self) -> Option<String>;
    /// `get_transient( $name )`.
    fn transient(&self, name: &str) -> Option<Val>;
    /// `set_transient( $name, $value, $expiration )`: whether it was kept.
    fn set_transient(&self, name: &str, value: &Val, expiration: i64) -> bool;
    /// `delete_transient( $name )`.
    fn delete_transient(&self, name: &str);
    /// The files kept in the export folder: name, size and modification time.
    fn files(&self) -> Vec<(String, u64, u64)>;
    /// `bytes` added to the kept file `path`, or the file started over:
    /// its size after, none when it is refused.
    fn append(&self, path: &str, bytes: &[u8], restart: bool) -> Option<u64>;
    /// Deletes the kept file `path`.
    fn remove(&self, path: &str);
}
