// SPDX-License-Identifier: AGPL-3.0-or-later

//! Elementor's controls of each element, recorded from PHP by
//! `reference/controls.php`: those a page renders with, and those its post
//! CSS file is built with. A widget's line gives its own controls before
//! and after the common ones every widget has, which come once.

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::rc::Rc;
use alloc::string::String;
use alloc::vec::Vec;

use crate::json;
use crate::php::Value;

const RENDER: &str = include_str!("registry/render.jsonl");
const CSS: &str = include_str!("registry/css.jsonl");

/// Which controls: a page's or its CSS file's.
#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Mode {
    /// As a front end page renders: no style controls, responsive ones once.
    Render,
    /// As the post CSS file is built: style controls in, one per device.
    Css,
}

/// One element's controls in order, found by name, and a repeater's
/// fields as a stack of their own.
#[derive(Debug, Default)]
pub struct Stack {
    controls: Vec<Value>,
    index: BTreeMap<String, usize>,
    fields: BTreeMap<String, Stack>,
}

impl Stack {
    pub(crate) fn new(controls: Vec<Value>) -> Stack {
        let index = controls
            .iter()
            .enumerate()
            .filter_map(|(n, c)| Some((String::from(c.get("name").as_str()?), n)))
            .collect();
        let fields = controls
            .iter()
            .filter(|c| c.has("fields"))
            .map(|c| {
                (
                    c.get("name").to_php_string(),
                    Stack::new(list(c.get("fields"))),
                )
            })
            .collect();
        Stack {
            controls,
            index,
            fields,
        }
    }

    /// The control of that name.
    pub fn get(&self, name: &str) -> Option<&Value> {
        self.index.get(name).and_then(|&n| self.controls.get(n))
    }

    /// The fields of the repeater of that name.
    pub fn fields(&self, name: &str) -> Option<&Stack> {
        self.fields.get(name)
    }

    /// The controls in order.
    pub fn controls(&self) -> &[Value] {
        &self.controls
    }
}

/// The recorded line of an element, parsed, with the site's assets URL
/// (JSON escaped) in place of the marker the recording put for PHP's.
fn line(mode: Mode, name: &str, assets: &str) -> Option<Value> {
    let text = match mode {
        Mode::Render => RENDER,
        Mode::Css => CSS,
    };
    let head = format!("{{\"name\":\"{name}\",");
    let line = text.lines().find(|line| line.starts_with(&head))?;
    json::decode(&line.replace("%ELEMENTOR_ASSETS_URL%", assets)).ok()
}

fn list(value: &Value) -> Vec<Value> {
    value.entries().iter().map(|(_, c)| c.clone()).collect()
}

/// The stacks of the elements a page has, each parsed once.
#[derive(Debug)]
pub struct Registry {
    mode: Mode,
    assets: String,
    stacks: BTreeMap<String, Rc<Stack>>,
}

impl Registry {
    /// No stack parsed yet; `assets` is `ELEMENTOR_ASSETS_URL`.
    pub fn new(mode: Mode, assets: &str) -> Registry {
        let encoded = json::encode(&Value::Str(String::from(assets))).unwrap_or_default();
        let assets = String::from(
            encoded
                .get(1..encoded.len().saturating_sub(1))
                .unwrap_or_default(),
        );
        Registry {
            mode,
            assets,
            stacks: BTreeMap::new(),
        }
    }

    /// The stack of an element (`container`, `section`, `column`) or a
    /// widget (its name); an empty one for a name not recorded.
    pub fn stack(&mut self, name: &str) -> Rc<Stack> {
        if let Some(stack) = self.stacks.get(name) {
            return stack.clone();
        }
        let found = line(self.mode, name, &self.assets).unwrap_or(Value::Null);
        let mut controls = list(found.get("before"));
        if found.has("before") {
            let common = line(self.mode, "widget", &self.assets).unwrap_or(Value::Null);
            controls.extend(list(common.get("controls")));
        }
        controls.extend(list(found.get("after")));
        controls.extend(list(found.get("controls")));
        let stack = Rc::new(Stack::new(controls));
        self.stacks.insert(String::from(name), stack.clone());
        stack
    }
}

#[cfg(test)]
mod tests;
