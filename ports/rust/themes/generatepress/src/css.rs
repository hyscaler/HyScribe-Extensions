// SPDX-License-Identifier: AGPL-3.0-or-later

//! `GeneratePress_CSS` (`inc/class-css.php`): rules gathered selector by
//! selector into minified CSS, a property left out when its value is empty
//! or the default it is compared with.

use alloc::format;
use alloc::string::String;

use crate::php::Php;

/// The CSS being written.
#[derive(Debug, Default)]
pub struct Css {
    selector: String,
    rules: String,
    output: String,
    media: Option<String>,
    media_output: String,
}

impl Css {
    /// `set_selector()`.
    pub fn sel(&mut self, selector: &str) {
        if !self.selector.is_empty() {
            self.flush_selector();
        }
        self.selector = selector.into();
    }

    /// `add_property( $property, $value )`.
    pub fn prop(&mut self, property: &str, value: Php) {
        self.add(property, value, Php::Bool(false), None);
    }

    /// `add_property( $property, $value, $og_default, $unit )`.
    pub fn add(&mut self, property: &str, value: Php, default: Php, unit: Option<&str>) {
        if property == "font-size" && value == Php::Int(0) {
            return;
        }
        let (mut value, mut default) = (value, default);
        if let Some(unit) = unit.filter(|unit| !unit.is_empty() && *unit != "0")
            && value.is_numeric()
        {
            value = Php::Str(format!("{}{unit}", value.to_php_string()));
            if default != Php::Str(String::new()) {
                default = Php::Str(format!("{}{unit}", default.to_php_string()));
            }
        }
        if (value.empty() && !value.is_numeric()) || default == value {
            return;
        }
        self.rules.push_str(property);
        self.rules.push(':');
        self.rules.push_str(&value.to_php_string());
        self.rules.push(';');
    }

    /// `start_media_query()`.
    pub fn media(&mut self, query: &str) {
        self.set_media(Some(query.into()));
    }

    /// `stop_media_query()`.
    pub fn stop_media(&mut self) {
        self.set_media(None);
    }

    /// The rules so far to the output, then `query`'s rules from here on;
    /// there are media rules only under a media query.
    fn set_media(&mut self, query: Option<String>) {
        self.flush_selector();
        self.flush_media();
        self.media = query;
    }

    fn flush_media(&mut self) {
        if !self.media_output.is_empty() {
            let query = self.media.as_deref().unwrap_or_default();
            self.output
                .push_str(&format!("@media {query}{{{}}}", self.media_output));
            self.media_output.clear();
        }
    }

    fn flush_selector(&mut self) {
        if !self.rules.is_empty() {
            let rule = format!("{}{{{}}}", self.selector, self.rules);
            match self.media.is_some() {
                true => self.media_output.push_str(&rule),
                false => self.output.push_str(&rule),
            }
            self.rules.clear();
        }
    }

    /// `css_output()`.
    pub fn output(mut self) -> String {
        self.flush_selector();
        self.output
    }
}
