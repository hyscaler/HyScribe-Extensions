// SPDX-License-Identifier: AGPL-3.0-or-later

//! A page's elements as Elementor builds them from its data (each
//! element's children by `_get_default_child_type()`), and their markup
//! as `print_element()` prints it: the wrapper of a container, section,
//! column or widget around its content, with PHP's templates' white space.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::attributes::{Attributes, html_tag};
use crate::php::{Key, Value};
use crate::registry::{Mode, Registry, Stack};
use crate::{Refused, Site, Wp, json, settings, widgets};

/// The widgets the port renders.
pub const WIDGETS: [&str; 30] = [
    "heading",
    "text-editor",
    "image",
    "button",
    "spacer",
    "divider",
    "icon",
    "icon-list",
    "icon-box",
    "image-box",
    "html",
    "shortcode",
    "menu-anchor",
    "alert",
    "counter",
    "progress",
    "star-rating",
    "rating",
    "testimonial",
    "social-icons",
    "tabs",
    "accordion",
    "toggle",
    "video",
    "google_maps",
    "text-path",
    "read-more",
    "image-gallery",
    "image-carousel",
    "sidebar",
];

/// One element of a page.
#[derive(Debug)]
pub struct Node<'a> {
    /// `container`, `section`, `column` or the widget's name.
    pub name: &'static str,
    /// Its id, as its class and selectors print it.
    pub id: String,
    /// Its saved settings.
    pub saved: &'a Value,
    /// `isInner`.
    pub inner: bool,
    /// Its children.
    pub children: Vec<Node<'a>>,
}

impl Node<'_> {
    fn widget(&self) -> bool {
        WIDGETS.contains(&self.name)
    }
}

/// Where an element's data sits: at the top of the page or in a parent.
#[derive(Clone, Copy)]
enum Parent {
    Page,
    Section,
    Column,
    Container,
}

fn known(name: &str, names: &[&'static str]) -> Result<&'static str, Refused> {
    names
        .iter()
        .find(|n| **n == name)
        .copied()
        .ok_or_else(|| Refused::new(&format!("the element {name}")))
}

/// The element a data item makes in its parent, `None` for one Elementor
/// leaves out.
fn node<'a>(data: &'a Value, parent: Parent) -> Result<Option<Node<'a>>, Refused> {
    if !matches!(data, Value::Arr(_)) {
        return Err(Refused::new("an element that is not an array"));
    }
    // PHP stops with a fatal error for an element without a type.
    let el_type = data.get("elType");
    let widget_type = data.get("widgetType");
    if !matches!(el_type, Value::Str(_))
        || (el_type.as_str() == Some("widget") && !widget_type.is_set())
    {
        return Err(Refused::new("an element without a type"));
    }
    let el_type = el_type.to_php_string();
    let elements = ["container", "section", "column"];
    let name = match parent {
        Parent::Page if el_type == "widget" => known(&widget_type.to_php_string(), &WIDGETS)?,
        Parent::Page => known(&el_type, &elements)?,
        Parent::Section => "column",
        Parent::Column | Parent::Container if el_type == "section" => "section",
        Parent::Column | Parent::Container if el_type == "container" => "container",
        Parent::Container if el_type == "column" => "column",
        Parent::Column if widget_type.is_empty() => return Ok(None),
        Parent::Container if !widget_type.is_set() => return Ok(None),
        Parent::Column | Parent::Container => known(&widget_type.to_php_string(), &WIDGETS)?,
    };
    let saved = data.get("settings");
    if saved.is_set() && !matches!(saved, Value::Arr(_)) {
        return Err(Refused::new("settings that are not an array"));
    }
    if !saved.get("__dynamic__").is_empty() {
        return Err(Refused::new("dynamic tags"));
    }
    let id = data.get("id");
    if matches!(id, Value::Arr(_)) {
        return Err(Refused::new("an id that is an array"));
    }
    let id = id.to_php_string();
    let child = match name {
        "section" => Parent::Section,
        "column" => Parent::Column,
        "container" => Parent::Container,
        _ if data.get("elements").is_empty() => Parent::Page,
        _ => return Err(Refused::new("a widget with elements in it")),
    };
    let mut children = Vec::new();
    for (_, item) in data.get("elements").entries() {
        if item.truthy() {
            children.extend(node(item, child)?);
        }
    }
    Ok(Some(Node {
        name,
        id,
        saved,
        inner: data.get("isInner").truthy(),
        children,
    }))
}

/// The elements of a page's data, as `do_print_elements()` makes them.
pub fn tree(data: &Value) -> Result<Vec<Node<'_>>, Refused> {
    let mut nodes = Vec::new();
    for (_, item) in data.entries() {
        nodes.extend(node(item, Parent::Page)?);
    }
    Ok(nodes)
}

/// An element's settings: `get_settings()` and `get_settings_for_display()`.
pub struct Settings<'a> {
    /// The element's id.
    pub id: &'a str,
    /// Its settings as saved.
    pub saved: &'a Value,
    /// Its stack.
    pub stack: &'a Stack,
    /// `get_settings()`.
    pub raw: Value,
    /// `get_settings_for_display()`.
    pub display: Value,
}

impl Settings<'_> {
    /// A shown setting.
    pub fn get(&self, name: &str) -> &Value {
        self.display.get(name)
    }
}

/// A prefix class's value through its control's `classes_dictionary`.
fn classes_dictionary(control: &Value, value: &Value) -> Result<Value, Refused> {
    let dictionary = control.get("classes_dictionary");
    if !dictionary.is_set() {
        return Ok(value.clone());
    }
    let key = match value {
        Value::Arr(_) => return Err(Refused::new("an array looked up in a classes dictionary")),
        Value::Int(n) => Key::Int(*n),
        Value::Bool(b) => Key::Int(i64::from(*b)),
        Value::Float(_) => return Err(Refused::new("a float looked up in a classes dictionary")),
        other => Key::from(other.to_php_string()),
    };
    let mapped = dictionary
        .entries()
        .iter()
        .find(|(k, v)| *k == key && v.is_set());
    Ok(mapped.map_or_else(|| value.clone(), |(_, v)| v.clone()))
}

/// `Element_Base::add_render_attributes()`: the classes, ids, prefix
/// classes, animation, element id and front end settings of the wrapper.
fn wrapper(node: &Node<'_>, settings: &Settings<'_>) -> Result<Attributes, Refused> {
    let mut attributes = Attributes::default();
    let level = if node.inner { "inner" } else { "top" };
    match node.name {
        "section" => attributes.add(
            "class",
            [
                String::from("elementor-section"),
                format!("elementor-{level}-section"),
            ],
        ),
        "column" => attributes.add(
            "class",
            [
                String::from("elementor-column"),
                format!(
                    "elementor-col-{}",
                    settings.raw.get("_column_size").to_php_string()
                ),
                format!("elementor-{level}-column"),
            ],
        ),
        _ => {}
    }
    let kind = if node.widget() { "widget" } else { node.name };
    attributes.add(
        "class",
        [
            String::from("elementor-element"),
            format!("elementor-element-{}", node.id),
        ],
    );
    attributes.add("data-id", [node.id.as_str()]);
    attributes.add("data-element_type", [kind]);
    attributes.add("data-e-type", [kind]);
    let mut classes = Vec::new();
    for (key, value) in settings.display.entries() {
        let Some(control) = settings.stack.get(&key.to_string()) else {
            continue;
        };
        let Value::Str(prefix) = control.get("prefix_class") else {
            continue;
        };
        let value = classes_dictionary(control, value)?;
        if !value.is_empty() || value.identical(&"0".into()) {
            classes.push(format!("{prefix}{}", value.to_php_string()));
        }
    }
    attributes.add("class", classes);
    let animated = |name: &str| {
        let value = settings.get(name);
        !value.is_empty() && !value.identical(&"none".into())
    };
    if animated("_animation") || animated("animation") {
        attributes.add("class", ["elementor-invisible"]);
    }
    let element_id = settings.get("_element_id");
    if !element_id.is_empty() {
        attributes.add("id", [crate::php::trim(&element_id.to_php_string())]);
    }
    let frontend = settings::frontend(&settings.display, settings.stack);
    if !frontend.is_empty() {
        let encoded = json::encode(&frontend)
            .ok_or_else(|| Refused::new("front end settings JSON cannot encode"))?;
        attributes.add("data-settings", [encoded]);
    }
    if node.name == "container" {
        attributes.add(
            "class",
            ["e-con", if node.inner { "e-child" } else { "e-parent" }],
        );
    }
    if node.widget() {
        attributes.add(
            "class",
            [
                String::from("elementor-widget"),
                format!("elementor-widget-{}", node.name),
            ],
        );
        let skin = settings.raw.get("_skin");
        let skin = if skin.is_empty() {
            String::from("default")
        } else {
            skin.to_php_string()
        };
        attributes.add("data-widget_type", [format!("{}.{skin}", node.name)]);
    }
    Ok(attributes)
}

/// The page's elements printed.
pub struct Printer<'a> {
    site: &'a Site<'a>,
    wp: &'a dyn Wp,
    registry: Registry,
}

impl<'a> Printer<'a> {
    /// A printer for a page of the site.
    pub fn new(site: &'a Site<'a>, wp: &'a dyn Wp) -> Printer<'a> {
        Printer {
            site,
            wp,
            registry: Registry::new(Mode::Render, site.assets_url),
        }
    }

    /// `print_element()`.
    pub fn element(&mut self, node: &Node<'_>) -> Result<String, Refused> {
        let stack = self.registry.stack(node.name);
        let (raw, display) = settings::for_display(&stack, node.saved)?;
        self.print(
            node,
            &Settings {
                id: &node.id,
                saved: node.saved,
                stack: &stack,
                raw,
                display,
            },
        )
    }

    fn print(&mut self, node: &Node<'_>, settings: &Settings<'_>) -> Result<String, Refused> {
        if node.widget() {
            let content = widgets::render(node.name, settings, self.site, self.wp)?;
            if content.is_empty() {
                return Ok(String::new());
            }
            let attributes = wrapper(node, settings)?;
            return Ok(format!(
                "\t\t<div {}>\n\t\t\t\t\t{content}\t\t\t\t</div>\n\t\t",
                attributes.render(self.wp)
            ));
        }
        let mut content = String::new();
        for child in &node.children {
            content.push_str(&self.element(child)?);
        }
        let mut attributes = wrapper(node, settings)?;
        Ok(match node.name {
            "container" => self.container(settings, &mut attributes, &content)?,
            "section" => self.section(settings, &attributes, &content)?,
            _ => self.column(node, settings, &attributes, &content),
        })
    }

    fn container(
        &self,
        settings: &Settings<'_>,
        attributes: &mut Attributes,
        content: &str,
    ) -> Result<String, Refused> {
        let link = settings.get("link");
        if !link.get("url").is_empty() {
            attributes.link(link, self.wp)?;
        }
        background(settings)?;
        let tag = wrapper_tag(settings, "div");
        let boxed = settings.get("content_width").as_str() == Some("boxed");
        let (open, close) = if boxed {
            (
                "\t\t\t<div class=\"e-con-inner\">\n\t\t",
                "\t\t\t</div>\n\t\t",
            )
        } else {
            ("", "")
        };
        Ok(format!(
            "<{tag} {}>\n\t\t{open}{content}{close}\t\t</{tag}>\n\t\t",
            attributes.render(self.wp)
        ))
    }

    fn section(
        &self,
        settings: &Settings<'_>,
        attributes: &Attributes,
        content: &str,
    ) -> Result<String, Refused> {
        background(settings)?;
        let tag = wrapper_tag(settings, "section");
        let overlay = if overlay(settings) {
            "\t\t\t\t<div class=\"elementor-background-overlay\"></div>\n\t\t\t\t"
        } else {
            ""
        };
        let gap = self.wp.esc_attr(&settings.get("gap").to_php_string());
        Ok(format!(
            "\t\t<{tag} {}>\n\t\t\t{overlay}\t\t\t<div class=\"elementor-container elementor-column-gap-{gap}\">\n\t\t\t{content}\t\t\t</div>\n\t\t</{tag}>\n\t\t",
            attributes.render(self.wp)
        ))
    }

    fn column(
        &self,
        node: &Node<'_>,
        settings: &Settings<'_>,
        attributes: &Attributes,
        content: &str,
    ) -> String {
        let tag = wrapper_tag(settings, "div");
        let mut wrap = Attributes::default();
        wrap.add("class", ["elementor-widget-wrap"]);
        if !node.children.is_empty() {
            wrap.add("class", ["elementor-element-populated"]);
        }
        let overlay = if overlay(settings) {
            "\t\t\t<div class=\"elementor-background-overlay\"></div>\n\t\t"
        } else {
            ""
        };
        format!(
            "\t\t<{tag} {}>\n\t\t\t<div {}>\n\t\t{overlay}\t\t{content}\t\t\t</div>\n\t\t</{tag}>\n\t\t",
            attributes.render(self.wp),
            wrap.render(self.wp)
        )
    }
}

/// The element's `html_tag` setting, its default when empty, validated.
fn wrapper_tag(settings: &Settings<'_>, default: &str) -> String {
    let tag = settings.raw.get("html_tag");
    if tag.is_empty() {
        html_tag(&Value::from(default))
    } else {
        html_tag(tag)
    }
}

/// A video background or shape divider, which the port does not print.
fn background(settings: &Settings<'_>) -> Result<(), Refused> {
    let video = settings.get("background_background").as_str() == Some("video");
    if video && settings.get("background_video_link").truthy() {
        return Err(Refused::new("a video background"));
    }
    if settings.get("shape_divider_top").truthy() || settings.get("shape_divider_bottom").truthy() {
        return Err(Refused::new("a shape divider"));
    }
    Ok(())
}

/// Whether a section or column has a background overlay.
fn overlay(settings: &Settings<'_>) -> bool {
    [
        "background_overlay_background",
        "background_overlay_hover_background",
    ]
    .iter()
    .any(|name| matches!(settings.get(name).as_str(), Some("classic" | "gradient")))
}

#[cfg(test)]
mod tests;
