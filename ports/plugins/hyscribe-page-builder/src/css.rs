// SPDX-License-Identifier: AGPL-3.0-or-later

//! A page's post CSS file (`uploads/elementor/css/post-<id>.css`) as
//! `Core\Files\CSS\Post` builds it: for each element, the rules of the
//! controls with a global default (`.elementor-widget-<name>`), then those
//! of its own settings (`.elementor-<id> .elementor-element.elementor-element-<id>`),
//! then its children's, gathered by `Stylesheet` under the media queries
//! of the default breakpoints.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::elements::Node;
use crate::php::{Key, NULL, Value, trim};
use crate::registry::{Mode, Registry, Stack};
use crate::settings;
use crate::{Refused, Site};

/// The active kit's globals: its colors and typography by id, and its
/// generic font family.
#[derive(Clone, Debug)]
pub struct Globals {
    /// The colors by id.
    pub colors: Vec<(String, String)>,
    /// The typography settings by id (`typography_font_family` and so on).
    pub typography: Vec<(String, Value)>,
    /// `default_generic_fonts`, written after a global font family.
    pub generic_fonts: String,
    /// `global_image_lightbox`: whether images linked to their file open
    /// in Elementor's lightbox.
    pub lightbox: bool,
    /// `lightbox_title_src` and `lightbox_description_src`: the attachment
    /// field a lightbox shows as its title and description.
    pub lightbox_title_src: &'static str,
    /// See `lightbox_title_src`.
    pub lightbox_description_src: &'static str,
}

impl Globals {
    /// The default kit Elementor's activation makes, unchanged.
    pub fn default_kit() -> Globals {
        let typography = |family: &str, weight: &str| {
            Value::Arr(alloc::vec![
                (Key::from("typography_typography"), Value::from("custom")),
                (Key::from("typography_font_family"), Value::from(family)),
                (Key::from("typography_font_weight"), Value::from(weight)),
            ])
        };
        let ids = ["primary", "secondary", "text", "accent"];
        let colors = ["#6EC1E4", "#54595F", "#7A7A7A", "#61CE70"];
        let fonts = [
            ("Roboto", "600"),
            ("Roboto Slab", "400"),
            ("Roboto", "400"),
            ("Roboto", "500"),
        ];
        Globals {
            colors: ids
                .iter()
                .zip(colors)
                .map(|(id, c)| (String::from(*id), String::from(c)))
                .collect(),
            typography: ids
                .iter()
                .zip(fonts)
                .map(|(id, (f, w))| (String::from(*id), typography(f, w)))
                .collect(),
            generic_fonts: String::from("Sans-serif"),
            lightbox: true,
            lightbox_title_src: "title",
            lightbox_description_src: "description",
        }
    }

    /// The value `data_manager_v2->run( $key )` answers for a global
    /// (`globals/colors?id=primary`), when it has one.
    fn value(&self, key: &str) -> Option<Value> {
        let (kind, id) = key.strip_prefix("globals/")?.split_once("?id=")?;
        match kind {
            "colors" => self
                .colors
                .iter()
                .find(|(i, _)| i == id)
                .map(|(_, c)| Value::from(c.as_str())),
            "typography" => self
                .typography
                .iter()
                .find(|(i, _)| i == id)
                .map(|(_, t)| t.clone()),
            _ => None,
        }
        .filter(|v| !v.is_empty())
    }

    /// `get_selector_global_value()`.
    fn selector_value(&self, control: &Value, key: &str) -> Option<String> {
        let data = self.value(key)?;
        let id = key.split_once("?id=").map_or("", |(_, id)| id);
        let name = control.get("name").as_str().unwrap_or_default();
        let group = control.get("groupType");
        if group.is_empty() {
            return Some(format!(
                "var( --e-global-{}-{id} )",
                control.get("type").to_php_string()
            ));
        }
        let prefix = control.get("groupPrefix").to_php_string();
        let mut property = String::from(name);
        for part in [prefix.as_str(), "_mobile", "_tablet"] {
            if !part.is_empty() {
                property = property.replace(part, "");
            }
        }
        if data.get(&format!("typography_{property}")).is_empty() {
            return None;
        }
        let mut value = format!(
            "var( --e-global-{}-{id}-{} )",
            group.to_php_string(),
            property.replace('_', "-")
        );
        if name == format!("{prefix}font_family") && !self.generic_fonts.is_empty() {
            value.push_str(", ");
            value.push_str(&self.generic_fonts);
        }
        Some(value)
    }
}

/// The post CSS file's text and the fonts its rules name.
#[derive(Clone, Debug, PartialEq)]
pub struct Css {
    /// The file's content.
    pub text: String,
    /// The font families to load (`meta['fonts']`).
    pub fonts: Vec<String>,
}

/// A media query's hash, as `Stylesheet::query_to_hash()` writes it.
fn query_hash(query: &[(&str, String)]) -> String {
    if query.is_empty() {
        return String::from("all");
    }
    query
        .iter()
        .map(|(end, device)| format!("{end}_{device}"))
        .collect::<Vec<_>>()
        .join("-")
}

/// `hash_to_query()` over the default breakpoints: mobile up to 767px,
/// tablet up to 1024px.
fn hash_query(hash: &str) -> Vec<(&str, u32)> {
    hash.split('-')
        .filter(|part| !part.is_empty())
        .filter_map(|part| {
            let (end, device) = part.split_once('_')?;
            let point = match (end, device) {
                ("max", "mobile") => 767,
                ("max", "tablet") => 1024,
                ("min", "mobile") => 320,
                ("min", "tablet") => 768,
                ("min", "desktop") => 1025,
                _ => return None,
            };
            Some((end, point))
        })
        .collect()
}

/// The `uksort()` comparison of two query hashes.
fn order(a: &str, b: &str) -> i64 {
    if a == "all" {
        return -1;
    }
    if b == "all" {
        return 1;
    }
    let (a, b) = (hash_query(a), hash_query(b));
    let point = |q: &[(&str, u32)], end: &str| {
        q.iter()
            .find(|(e, _)| *e == end)
            .map(|(_, p)| i64::from(*p))
    };
    let (a_min, b_min) = (point(&a, "min"), point(&b, "min"));
    if a_min.is_some() != b_min.is_some() {
        return 1;
    }
    if let (Some(a_min), Some(b_min)) = (a_min, b_min) {
        if a_min != b_min {
            return a_min - b_min;
        }
        let a_max = point(&a, "max");
        if a_max.is_some() != point(&b, "max").is_some() {
            return if a_max.is_some() { 1 } else { -1 };
        }
        if a_max.is_none() {
            return 0;
        }
    }
    point(&b, "max").unwrap_or(0) - point(&a, "max").unwrap_or(0)
}

/// The rules of one media query: selectors in order, each with its
/// properties in order.
type Rules = Vec<(String, Vec<(Key, String)>)>;

/// Elementor's `Stylesheet`.
#[derive(Debug, Default)]
struct Stylesheet {
    queries: Vec<(String, Rules)>,
}

impl Stylesheet {
    /// `add_query_hash()`: the hash added, then the hashes sorted as PHP's
    /// `uksort()` sorts so few (`zend_insert_sort()`), equal ones kept in
    /// their order.
    fn add_query(&mut self, hash: String) -> Result<(), Refused> {
        self.queries.push((hash, Vec::new()));
        let n = self.queries.len();
        if n > 5 {
            return Err(Refused::new("more than five media queries"));
        }
        let hashes: Vec<String> = self.queries.iter().map(|(h, _)| h.clone()).collect();
        let mut place: Vec<usize> = (0..n).collect();
        let greater = |place: &[usize], i: usize, j: usize| {
            let (a, b) = (
                place.get(i).copied().unwrap_or_default(),
                place.get(j).copied().unwrap_or_default(),
            );
            let hash = |at: usize| hashes.get(at).map_or("", String::as_str);
            // Equal ones keep their order, as PHP's stable sort does.
            order(hash(a), hash(b)).cmp(&0).then(a.cmp(&b)).is_gt()
        };
        if n == 2 && greater(&place, 0, 1) {
            place.swap(0, 1);
        }
        if n >= 3 {
            // zend_sort_3()
            if !greater(&place, 0, 1) {
                if greater(&place, 1, 2) {
                    place.swap(1, 2);
                    if greater(&place, 0, 1) {
                        place.swap(0, 1);
                    }
                }
            } else if !greater(&place, 2, 1) {
                place.swap(0, 2);
            } else {
                place.swap(0, 1);
                if greater(&place, 1, 2) {
                    place.swap(1, 2);
                }
            }
            // zend_sort_4() and zend_sort_5(): each later one moved down.
            for last in 3..n {
                let mut at = last;
                while at > 0 && greater(&place, at - 1, at) {
                    place.swap(at - 1, at);
                    at -= 1;
                }
            }
        }
        let mut queries: Vec<Option<(String, Rules)>> = core::mem::take(&mut self.queries)
            .into_iter()
            .map(Some)
            .collect();
        self.queries = place
            .iter()
            .filter_map(|&i| queries.get_mut(i).and_then(Option::take))
            .collect();
        Ok(())
    }

    /// `add_rules( $selector, $style_rules, $query )` with rules as text.
    fn add_rules(
        &mut self,
        selector: &str,
        style: &str,
        query: &[(&str, String)],
    ) -> Result<(), Refused> {
        if query
            .iter()
            .any(|(end, device)| hash_query(&format!("{end}_{device}")).is_empty())
        {
            return Err(Refused::new(
                "a media query of a breakpoint not in the default ones",
            ));
        }
        let hash = query_hash(query);
        if !self.queries.iter().any(|(h, _)| *h == hash) {
            self.add_query(hash.clone())?;
        }
        // A rule without a colon ends the parse, and none of the rules is added.
        let mut ordered: Vec<(Key, String)> = Vec::new();
        let mut parsed = true;
        for rule in trim(style)
            .split(';')
            .filter(|r| !r.is_empty() && *r != "0")
        {
            let Some((property, value)) = rule.split_once(':') else {
                parsed = false;
                break;
            };
            let key = Key::from(trim(property));
            let value = String::from(value.trim_matches([' ', ';']));
            match ordered.iter_mut().find(|(k, _)| *k == key) {
                Some(entry) => entry.1 = value,
                None => ordered.push((key, value)),
            }
        }
        for (_, rules) in self.queries.iter_mut().filter(|(h, _)| *h == hash) {
            if !rules.iter().any(|(s, _)| s == selector) {
                rules.push((String::from(selector), Vec::new()));
            }
            if let (true, Some((_, properties))) =
                (parsed, rules.iter_mut().find(|(s, _)| s == selector))
            {
                let merged = settings::array_merge(&to_value(properties), &to_value(&ordered));
                *properties = merged
                    .entries()
                    .iter()
                    .map(|(k, v)| (k.clone(), v.to_php_string()))
                    .collect();
            }
        }
        Ok(())
    }

    /// `__toString()`.
    fn text(&self) -> String {
        let mut out = String::new();
        for (hash, rules) in &self.queries {
            let mut text = String::new();
            for (selector, properties) in rules {
                let content: String = properties
                    .iter()
                    .filter(|(_, v)| !v.is_empty())
                    .map(|(k, v)| format!("{k}:{v};"))
                    .collect();
                if !content.is_empty() {
                    text.push_str(&format!("{selector}{{{content}}}"));
                }
            }
            if hash != "all" {
                let conditions: Vec<String> = hash_query(hash)
                    .iter()
                    .map(|(end, point)| format!("({end}-width:{point}px)"))
                    .collect();
                text = format!("@media{}{{{text}}}", conditions.join(" and "));
            }
            out.push_str(&text);
        }
        out
    }
}

fn to_value(properties: &[(Key, String)]) -> Value {
    Value::Arr(
        properties
            .iter()
            .map(|(k, v)| (k.clone(), Value::Str(v.clone())))
            .collect(),
    )
}

/// `preg_replace( '/(:)[^;]+(;?)/', '$1' . $value . '$2', $property )`.
fn replace_values(property: &str, value: &str) -> String {
    let mut out = String::new();
    let mut rest = property;
    while let Some(at) = rest.find(':') {
        let (before, from) = rest.split_at(at);
        let after = from.get(1..).unwrap_or_default();
        let end = after.find(';').unwrap_or(after.len());
        out.push_str(before);
        if end == 0 {
            out.push(':');
            rest = after;
            continue;
        }
        out.push(':');
        out.push_str(value);
        rest = after.get(end..).unwrap_or_default();
        if let Some(tail) = rest.strip_prefix(';') {
            out.push(';');
            rest = tail;
        }
    }
    out.push_str(rest);
    out
}

/// One `{{NAME}}` or `{{control.NAME}}` placeholder of a property: where
/// it starts and ends, the other control it reads, and the name.
#[derive(Debug, PartialEq)]
struct Placeholder<'a> {
    start: usize,
    end: usize,
    control: Option<&'a str>,
    name: &'a str,
}

/// The placeholders of a property, as Elementor's pattern finds them; a
/// fallback (`{{A || B}}`), which Elementor's own controls do not write,
/// is refused.
fn placeholders(property: &str) -> Result<Vec<Placeholder<'_>>, Refused> {
    let mut found = Vec::new();
    let mut from = 0;
    while let Some(at) = property.get(from..).and_then(|r| r.find("{{")) {
        let start = from + at;
        from = start + 1;
        let inner_start = start + 2;
        let Some(len) = property.get(inner_start..).and_then(|r| r.find('}')) else {
            break;
        };
        let inner = property
            .get(inner_start..inner_start + len)
            .unwrap_or_default();
        let (control, name) = match inner.split_once('.') {
            Some((control, name)) if !control.is_empty() => (Some(control), name),
            _ => (None, inner),
        };
        if name.contains("||") {
            return Err(Refused::new("a placeholder with a fallback"));
        }
        let end = inner_start + len + 2;
        if name.contains([' ', '|']) || property.get(end - 2..end) != Some("}}") {
            continue;
        }
        found.push(Placeholder {
            start,
            end,
            control,
            name,
        });
        from = end;
    }
    Ok(found)
}

/// A selector's leading device rules (`(tablet)`, `(desktop+)`, at most
/// two) taken off it, and the media query they make.
fn device_rules(selector: &str) -> (&str, Vec<(&'static str, String)>) {
    let mut rest = selector;
    let mut query: Vec<(&'static str, String)> = Vec::new();
    for _ in 0..2 {
        let Some((rule, after)) = rest.strip_prefix('(').and_then(|r| r.split_once(')')) else {
            break;
        };
        if rule.is_empty() {
            break;
        }
        rest = after;
        if rule == "desktop" {
            continue;
        }
        let (device, end) = match rule.strip_suffix('+') {
            Some(device) => (device, "min"),
            None => (rule, "max"),
        };
        match query.iter_mut().find(|(e, _)| *e == end) {
            Some(entry) => entry.1 = String::from(device),
            None => query.push((end, String::from(device))),
        }
    }
    (rest, query)
}

/// One element's controls and settings.
struct Scope<'a> {
    stack: &'a Stack,
    values: &'a Value,
}

/// The file being built.
struct Builder<'a> {
    sheet: Stylesheet,
    fonts: Vec<String>,
    globals: &'a Globals,
}

impl Builder<'_> {
    /// `get_style_control_value()`.
    fn style_value(&self, control: &Value, values: &Value) -> Result<Option<Value>, Refused> {
        let name = control.get("name").to_php_string();
        let global = values.get("__globals__").get(&name);
        if !global.is_empty() {
            return Ok(self
                .globals
                .selector_value(control, &global.to_php_string())
                .map(Value::Str));
        }
        let mut value = values.get(&name).clone();
        let dictionary = control.get("selectors_dictionary");
        if dictionary.is_set() {
            let key = match &value {
                Value::Arr(_) => {
                    return Err(Refused::new("an array looked up in a selectors dictionary"));
                }
                Value::Int(n) => Key::Int(*n),
                Value::Float(f) => Key::Int(*f as i64),
                Value::Bool(b) => Key::Int(i64::from(*b)),
                other => Key::from(other.to_php_string()),
            };
            if let Some((_, mapped)) = dictionary
                .entries()
                .iter()
                .find(|(k, v)| *k == key && v.is_set())
            {
                value = mapped.clone();
            }
        }
        Ok((value.is_numeric() || !value.is_empty()).then_some(value))
    }

    /// `get_control_global_default_value()`, the kit's colors and
    /// typography being on.
    fn global_default(&self, control: &Value) -> Option<String> {
        let key = control.get("global").get("default");
        let typography = control.get("groupType").as_str() == Some("typography");
        if key.is_empty() || !(typography || control.get("type").as_str() == Some("color")) {
            return None;
        }
        self.globals.selector_value(control, &key.to_php_string())
    }

    /// `parse_property_placeholder()` with the control's `get_style_value()`.
    fn placeholder(
        &mut self,
        control: &Value,
        value: &Value,
        scope: &Scope<'_>,
        found: &Placeholder<'_>,
    ) -> Result<String, Refused> {
        let (mut control, mut value) = (control, value.clone());
        if let Some(other) = found.control {
            let responsive = !control.get("responsive").is_empty()
                && scope
                    .stack
                    .get(other)
                    .is_some_and(|c| !c.get("responsive").is_empty());
            let suffix = if responsive {
                settings::device_suffix(control)
            } else {
                String::new()
            };
            control = scope
                .stack
                .get(&format!("{other}{suffix}"))
                .or_else(|| scope.stack.get(other))
                .unwrap_or(&NULL);
            value = self
                .style_value(control, scope.values)?
                .unwrap_or(Value::Null);
        }
        if value.is_empty() && !value.identical(&"0".into()) && !value.identical(&Value::Int(0)) {
            value = self.global_default(control).map_or(Value::Null, Value::Str);
        }
        let kind = control.get("type").to_php_string();
        if let (Value::Str(font), "font") = (&value, kind.as_str())
            && !self.fonts.contains(font)
        {
            self.fonts.push(font.clone());
        }
        let (multiple, units) = settings::multiple(&kind);
        let default = control.get("default");
        let styled = if multiple {
            if kind == "media" && found.name == "URL" && !value.get("id").is_empty() {
                return Err(Refused::new("a background image from the media library"));
            }
            if let Value::Str(_) = value {
                return Err(Refused::new("an offset read from a string value"));
            }
            let part = value.get(&found.name.to_lowercase()).clone();
            if units && found.name == "UNIT" && part.identical(&"custom".into()) {
                Value::from("__EMPTY__")
            } else {
                part
            }
        } else if found.name == "DEFAULT" {
            default.clone()
        } else {
            settings::coerce(&kind, value, default)
        };
        Ok(styled.to_php_string())
    }

    /// `add_control_rules()`: `own` for an element's own settings, with
    /// its value; otherwise only the globals given are written.
    fn control_rules(
        &mut self,
        control: &Value,
        scope: &Scope<'_>,
        globals: &Value,
        wrapper: &[(&str, &str)],
        own: bool,
    ) -> Result<(), Refused> {
        let selectors = control.get("selectors");
        if selectors.is_empty() {
            return Ok(());
        }
        let group = control.get("groupType");
        let global_name = if group.is_empty() {
            control.get("name").to_php_string()
        } else {
            format!(
                "{}{}",
                control.get("groupPrefix").to_php_string(),
                group.to_php_string()
            )
        };
        let global_key = globals.get("__globals__").get(&global_name);
        let global_key = (!global_key.is_empty()).then(|| global_key.to_php_string());
        let value = match (&global_key, own) {
            (None, true) => match self.style_value(control, scope.values)? {
                Some(value) => value,
                None => return Ok(()),
            },
            (None, false) => return Ok(()),
            (Some(_), _) => Value::Null,
        };
        for (selector, property) in selectors.entries() {
            let mut property = property.to_php_string();
            let output = if let Some(key) = &global_key {
                self.globals
                    .selector_value(control, key)
                    .map(|global| replace_values(&property, &global))
                    .unwrap_or_default()
            } else {
                let dictionary = control.get("unit_selectors_dictionary");
                if dictionary.is_set() {
                    if !matches!(value, Value::Arr(_)) {
                        return Err(Refused::new("a unit read from a value without one"));
                    }
                    let unit = value.get("unit").to_php_string();
                    if dictionary.has(&unit) {
                        property = dictionary.get(&unit).to_php_string();
                    }
                }
                let mut text = String::new();
                let mut last = 0;
                for found in placeholders(&property)? {
                    text.push_str(property.get(last..found.start).unwrap_or_default());
                    last = found.end;
                    if found.control.is_some_and(|c| scope.stack.get(c).is_none()) {
                        continue;
                    }
                    let parsed = self.placeholder(control, &value, scope, &found)?;
                    if parsed.is_empty() {
                        // Elementor throws, and the control's later selectors go unwritten.
                        return Ok(());
                    }
                    text.push_str(if parsed == "__EMPTY__" { "" } else { &parsed });
                }
                text.push_str(property.get(last..).unwrap_or_default());
                text
            };
            if output.is_empty() {
                continue;
            }
            let selector = selector.to_string();
            let (selector, mut query) = device_rules(&selector);
            let responsive = control.get("responsive");
            if query.is_empty() {
                for (end, device) in responsive.entries() {
                    let (end, device) = (end.to_string(), device.to_php_string());
                    if end == "min" || (end == "max" && device != "desktop") {
                        query.push((if end == "min" { "min" } else { "max" }, device));
                    }
                }
            }
            let selector = wrapper
                .iter()
                .fold(String::from(selector), |s, (from, to)| s.replace(from, to));
            self.sheet.add_rules(&selector, &output, &query)?;
        }
        Ok(())
    }

    /// `render_styles()` of an element and, after it, its children.
    fn element(
        &mut self,
        node: &Node<'_>,
        registry: &mut Registry,
        post: u64,
    ) -> Result<(), Refused> {
        let stack = &*registry.stack(node.name);
        let settings = settings::init(stack, node.saved)?;
        let mut globals = Value::Arr(Vec::new());
        let mut defaults = Value::Arr(Vec::new());
        let mut global_controls = Vec::new();
        for control in stack.controls() {
            let group = control.get("groupType");
            let global_control = if group.is_empty() {
                control
            } else {
                stack
                    .get(&format!(
                        "{}{}",
                        control.get("groupPrefix").to_php_string(),
                        group.to_php_string()
                    ))
                    .unwrap_or(&NULL)
            };
            let default = global_control.get("global").get("default");
            if !control.get("global").get("default").is_empty() {
                defaults.set(&control.get("name").to_php_string(), default.clone());
            }
            if !default.is_empty() {
                global_controls.push(control);
            }
        }
        globals.set("__globals__", defaults);
        let widget = format!(".elementor-widget-{}", node.name);
        let scope = Scope {
            stack,
            values: &settings,
        };
        // The globals' rules cannot fail (they read no placeholder), so
        // their result is chained rather than checked.
        let written = global_controls.into_iter().try_for_each(|control| {
            self.control_rules(
                control,
                &scope,
                &globals,
                &[("{{WRAPPER}}", &widget)],
                false,
            )
        });
        written
            .and_then(|()| self.own_rules(node, &scope, post))
            .and_then(|()| {
                node.children
                    .iter()
                    .try_for_each(|child| self.element(child, registry, post))
            })
    }

    /// The rules of an element's own settings, for its shown controls; a
    /// control with a global shows as set to `global`.
    fn own_rules(&mut self, node: &Node<'_>, scope: &Scope<'_>, post: u64) -> Result<(), Refused> {
        let unique = format!(
            ".elementor-{post} .elementor-element.elementor-element-{}",
            node.id
        );
        let wrapper = [("{{ID}}", node.id.as_str()), ("{{WRAPPER}}", &unique)];
        self.stack_rules(scope, &wrapper)
    }

    /// `add_controls_stack_style_rules()` over a stack's style controls, a
    /// repeater's items' rules in its place, `{{CURRENT_ITEM}}` their class.
    fn stack_rules(&mut self, scope: &Scope<'_>, wrapper: &[(&str, &str)]) -> Result<(), Refused> {
        let mut shown = scope.values.clone();
        for control in scope.stack.controls() {
            let name = control.get("name").to_php_string();
            if control.get("global").get("active").truthy()
                && !scope.values.get("__globals__").get(&name).is_empty()
            {
                shown.set(&name, Value::from("global"));
            }
        }
        for control in scope.stack.controls() {
            let name = control.get("name").to_php_string();
            let fields = scope.stack.fields(&name);
            let selectors = !control.get("selectors").is_empty();
            if !(selectors || fields.is_some()) || !settings::visible(control, &shown, scope.stack)?
            {
                continue;
            }
            if let Some(fields) = fields {
                for (_, item) in scope.values.get(&name).entries() {
                    let class = format!(
                        ".elementor-repeater-item-{}",
                        item.get("_id").to_php_string()
                    );
                    let mut inner = wrapper.to_vec();
                    inner.push(("{{CURRENT_ITEM}}", &class));
                    let item_scope = Scope {
                        stack: fields,
                        values: item,
                    };
                    self.stack_rules(&item_scope, &inner)?;
                }
            }
            if selectors {
                self.control_rules(control, scope, scope.values, wrapper, true)?;
            }
        }
        Ok(())
    }
}

/// The post CSS file of a page's elements, `None` when it has no rules
/// (Elementor then writes no file).
pub fn post_css(site: &Site<'_>, nodes: &[Node<'_>]) -> Result<Option<Css>, Refused> {
    let mut builder = Builder {
        sheet: Stylesheet::default(),
        fonts: Vec::new(),
        globals: site.globals,
    };
    let mut registry = Registry::new(Mode::Css, site.assets_url);
    for node in nodes {
        builder.element(node, &mut registry, site.post_id)?;
    }
    let text = sanitize(&builder.sheet.text());
    Ok((!text.is_empty()).then_some(Css {
        text,
        fonts: builder.fonts,
    }))
}

/// `sanitize_inline_css_output()`: `</style`, in any case, as `<\/style`.
fn sanitize(css: &str) -> String {
    let mut out = String::new();
    let mut rest = css;
    while let Some(at) = rest.find("</") {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let word = from.get(2..7).filter(|w| w.eq_ignore_ascii_case("style"));
        match word {
            Some(word) => {
                out.push_str("<\\/");
                out.push_str(word);
                rest = from.get(7..).unwrap_or_default();
            }
            None => {
                out.push_str("</");
                rest = from.get(2..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    out
}

#[cfg(test)]
mod tests;
