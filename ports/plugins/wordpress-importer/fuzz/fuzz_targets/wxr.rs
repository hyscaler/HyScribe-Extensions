// SPDX-License-Identifier: AGPL-3.0-or-later

//! The WXR reader takes any upload and ends without panicking, within its
//! bounds; what it reads is imported over a site that answers every lookup
//! with nothing found and every insert with a new ID.

#![no_main]

use hyscribe_plugin_wordpress_importer::import::{
    self, AuthorForm, CommentData, MenuItem, NewCategory, NewUser, Options, PostData, Sideloaded,
    Site, TermArgs,
};
use hyscribe_plugin_wordpress_importer::value::Value;
use hyscribe_plugin_wordpress_importer::wxr;
use libfuzzer_sys::fuzz_target;

struct Empty(u64);

impl Empty {
    fn next(&mut self) -> Option<u64> {
        self.0 += 1;
        Some(self.0)
    }
}

impl Site for Empty {
    fn sanitize_user(&mut self, username: &str) -> String {
        username.to_string()
    }
    fn get_userdata(&mut self, _: i64) -> Option<u64> {
        None
    }
    fn wp_create_user(&mut self, _: &str) -> Option<u64> {
        self.next()
    }
    fn wp_insert_user(&mut self, _: &NewUser) -> Option<u64> {
        self.next()
    }
    fn get_current_user_id(&mut self) -> u64 {
        1
    }
    fn term_exists(&mut self, _: &str, _: &str) -> Option<u64> {
        None
    }
    fn category_exists(&mut self, _: &str) -> Option<u64> {
        None
    }
    fn wp_insert_category(&mut self, _: &NewCategory) -> Option<u64> {
        self.next()
    }
    fn wp_insert_term(&mut self, _: &str, _: &str, _: &TermArgs) -> Option<u64> {
        self.next()
    }
    fn add_term_meta(&mut self, _: u64, _: &str, value: &Value) {
        let _ = value.serialize();
    }
    fn post_type_exists(&mut self, _: &str) -> bool {
        true
    }
    fn post_exists(&mut self, _: &str, _: &str, _: &str) -> u64 {
        0
    }
    fn get_post_type(&mut self, _: u64) -> Option<String> {
        None
    }
    fn wp_insert_post(&mut self, _: &PostData) -> Option<u64> {
        self.next()
    }
    fn esc_url(&mut self, url: &str) -> String {
        url.to_string()
    }
    fn sideload(&mut self, _: &PostData, _: &str, url: &str) -> Option<Sideloaded> {
        let id = self.next()?;
        Some(Sideloaded {
            id,
            url: format!("{url}-{id}"),
            mime: "image/png".to_string(),
        })
    }
    fn stick_post(&mut self, _: u64) {}
    fn wp_set_post_terms(&mut self, _: u64, _: &[u64], _: &str) {}
    fn comment_exists(&mut self, _: &str, _: &str) -> bool {
        false
    }
    fn wp_insert_comment(&mut self, _: &CommentData) -> Option<u64> {
        self.next()
    }
    fn add_comment_meta(&mut self, _: u64, _: &str, value: &Value) {
        let _ = value.serialize();
    }
    fn add_post_meta(&mut self, _: u64, _: &str, value: &Value) {
        let _ = value.serialize();
    }
    fn update_post_meta(&mut self, _: u64, _: &str, _: &Value) {}
    fn wp_update_nav_menu_item(&mut self, _: u64, _: &MenuItem) -> Option<u64> {
        self.next()
    }
    fn set_post_parent(&mut self, _: u64, _: u64) {}
    fn replace_url(&mut self, _: &str, _: &str) {}
}

fuzz_target!(|data: &[u8]| {
    if let Ok(wxr) = wxr::parse(data) {
        let options = Options {
            fetch_attachments: true,
            rewrite_urls: false,
            create_users: true,
        };
        let form: Vec<AuthorForm> = wxr
            .authors
            .iter()
            .map(|a| AuthorForm {
                login: a.login.clone(),
                user_map: String::new(),
                user_new: String::new(),
            })
            .collect();
        let _ = import::import(&mut Empty(0), &wxr, &options, &form);
    }
});
