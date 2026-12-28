// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `generate_settings` and `generate_spacing_settings` options over
//! their defaults, as `wp_parse_args()` merges them: a stored key wins,
//! even when its value is null.

use alloc::string::String;
use alloc::vec::Vec;

use crate::defaults::{COLORS, D, FONTS, GLOBAL_COLORS, MAIN, SPACING, SPACING_COMPAT};
use crate::php::Php;

/// The stored options and whether the site is right to left.
#[derive(Clone, Debug, Default)]
pub struct Settings {
    /// `get_option( 'generate_settings' )`.
    pub stored: Php,
    /// `get_option( 'generate_spacing_settings' )`.
    pub spacing: Php,
    /// `is_rtl()`.
    pub rtl: bool,
    /// The global colours' names, translated: (`Contrast`, `Contrast %s`, `Base`, `Base %s`, `Accent`).
    pub color_names: Option<[String; 5]>,
    /// The `<font>_category` theme mods the legacy typography reads.
    pub font_categories: Vec<(String, String)>,
}

/// No stored option: the defaults alone.
static NONE: Php = Php::Null;

/// One of the default sets merged with what is stored.
pub struct Merged<'a> {
    stored: &'a Php,
    defaults: &'static [(&'static str, D)],
    /// Defaults a filter adds after the theme's own.
    added: &'static [(&'static str, D)],
    settings: &'a Settings,
}

impl Merged<'_> {
    /// `$settings[ $key ]`: null for a key in neither.
    pub fn get(&self, key: &str) -> Php {
        if let Php::Arr(members) = self.stored
            && let Some((_, value)) = members.iter().find(|(name, _)| name == key)
        {
            return value.clone();
        }
        self.default(key).unwrap_or(Php::Null)
    }

    /// The default of `key`, if the set has one.
    pub fn default(&self, key: &str) -> Option<Php> {
        let mut all = self.defaults.iter().chain(self.added);
        let (_, default) = all.find(|(name, _)| *name == key)?;
        Some(self.settings.value(*default))
    }

    /// `absint( $settings[ $key ] )`.
    pub fn absint(&self, key: &str) -> Php {
        self.get(key).absint()
    }

    /// `floatval( $settings[ $key ] )`.
    pub fn floatval(&self, key: &str) -> Php {
        Php::Float(self.get(key).floatval())
    }
}

impl Settings {
    fn value(&self, default: D) -> Php {
        match default {
            D::S(text) => Php::Str(text.into()),
            D::B(b) => Php::Bool(b),
            D::Rtl(rtl, ltr) => Php::Str(if self.rtl { rtl } else { ltr }.into()),
            D::Empty => Php::Arr(Vec::new()),
            D::Colors => self.global_colors(),
        }
    }

    fn global_colors(&self) -> Php {
        let name = |at: usize| {
            let (english, number, _, _) = GLOBAL_COLORS.get(at).copied().unwrap_or_default();
            let names = self.color_names.as_ref();
            let format = match english {
                "Contrast" => names.map(|n| &n[0]),
                "Contrast %s" => names.map(|n| &n[1]),
                "Base" => names.map(|n| &n[2]),
                "Base %s" => names.map(|n| &n[3]),
                _ => names.map(|n| &n[4]),
            };
            let format = format.map_or(english, String::as_str);
            format.replacen("%s", number, 1)
        };
        Php::Arr(
            GLOBAL_COLORS
                .iter()
                .enumerate()
                .map(|(at, (_, _, slug, color))| {
                    let color = Php::Arr(alloc::vec![
                        ("name".into(), Php::Str(name(at))),
                        ("slug".into(), Php::Str((*slug).into())),
                        ("color".into(), Php::Str((*color).into())),
                    ]);
                    (alloc::format!("{at}"), color)
                })
                .collect(),
        )
    }

    /// `generate_settings` over `generate_get_defaults()`.
    pub fn main(&self) -> Merged<'_> {
        self.merged(&self.stored, &MAIN)
    }

    /// `generate_settings` over `generate_get_color_defaults()`.
    pub fn colors(&self) -> Merged<'_> {
        self.merged(&self.stored, &COLORS)
    }

    /// `generate_settings` over `generate_get_default_fonts()`.
    pub fn fonts(&self) -> Merged<'_> {
        self.merged(&self.stored, &FONTS)
    }

    /// `generate_spacing_settings` over `generate_spacing_get_defaults()`.
    pub fn spacing(&self) -> Merged<'_> {
        Merged {
            added: &SPACING_COMPAT,
            ..self.merged(&self.spacing, &SPACING)
        }
    }

    fn merged<'a>(&'a self, stored: &'a Php, defaults: &'static [(&'static str, D)]) -> Merged<'a> {
        Merged {
            stored,
            defaults,
            added: &[],
            settings: self,
        }
    }

    /// `generate_get_default_fonts( false )`.
    pub fn font_defaults(&self) -> Merged<'_> {
        self.merged(&NONE, &FONTS)
    }

    /// `generate_spacing_get_defaults( false )`.
    pub fn spacing_defaults(&self) -> Merged<'_> {
        self.merged(&NONE, &SPACING)
    }

    /// `generate_get_option( $option )`, of an option with a default, as
    /// every one the theme reads has.
    pub fn option(&self, name: &str) -> Php {
        self.main().get(name)
    }

    /// `generate_get_option( $option )` as a string.
    pub fn text(&self, name: &str) -> String {
        self.option(name).to_php_string()
    }

    /// `'value' === generate_get_option( $option )`.
    pub fn is(&self, name: &str, value: &str) -> bool {
        self.option(name) == Php::Str(value.into())
    }

    /// `generate_is_using_flexbox()`.
    pub fn flexbox(&self) -> bool {
        self.is("structure", "flexbox")
    }
}
