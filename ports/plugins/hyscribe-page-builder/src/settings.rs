// SPDX-License-Identifier: AGPL-3.0-or-later

//! An element's settings as `Controls_Stack` makes them: the saved ones
//! with each control's value filled in (`get_init_settings()`), those of
//! hidden controls nulled (`get_active_settings()`), whether a control is
//! shown (`is_control_visible()` and `Conditions::check()`), and the ones
//! the front end reads (`get_frontend_settings()`).

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::Refused;
use crate::php::{Key, Value};
use crate::registry::Stack;

/// Whether a control type's value is an array merged over its default
/// (`Control_Base_Multiple`), and whether it keeps a unit
/// (`Control_Base_Units`).
pub fn multiple(kind: &str) -> (bool, bool) {
    let units = matches!(kind, "slider" | "dimensions" | "gaps");
    (
        units
            || matches!(
                kind,
                "image_dimensions" | "box_shadow" | "text_shadow" | "media" | "icons" | "url"
            ),
        units,
    )
}

/// `array_merge( $a, $b )`: string keys replaced in place, integer keys
/// renumbered after.
pub fn array_merge(a: &Value, b: &Value) -> Value {
    let mut out: Vec<(Key, Value)> = Vec::new();
    let mut next = 0;
    for (key, value) in a.entries().iter().chain(b.entries()) {
        match key {
            Key::Int(_) => {
                out.push((Key::Int(next), value.clone()));
                next += 1;
            }
            Key::Str(_) => match out.iter_mut().find(|(k, _)| k == key) {
                Some(entry) => entry.1 = value.clone(),
                None => out.push((key.clone(), value.clone())),
            },
        }
    }
    Value::Arr(out)
}

/// A control's value from the saved settings (`get_value()`).
fn value(control: &Value, saved: &Value) -> Value {
    let default = control.get("default");
    let given = saved.get(control.get("name").as_str().unwrap_or_default());
    let kind = control.get("type").as_str().unwrap_or_default();
    if multiple(kind).0 {
        let mut merged = match given {
            Value::Arr(_) => array_merge(default, given),
            _ => default.clone(),
        };
        let size = merged.get("size").clone();
        // Old slider values of a gaps control.
        if kind == "gaps"
            && size.is_set()
            && !size.identical(&"".into())
            && merged.get("column").identical(&"".into())
        {
            merged.set("column", Value::Str(size.to_php_string()));
            merged.set("row", Value::Str(size.to_php_string()));
        }
        return merged;
    }
    let value = if given.is_set() {
        given.clone()
    } else {
        default.clone()
    };
    coerce(kind, value, default)
}

/// A number control's value as `Control_Number` gives it: kept when
/// unset, empty or numeric, else its default, or empty when it has none.
pub fn coerce(kind: &str, value: Value, default: &Value) -> Value {
    if kind != "number" || !value.is_set() || value.identical(&"".into()) || value.is_numeric() {
        return value;
    }
    if default.is_empty() {
        Value::from("")
    } else {
        default.clone()
    }
}

/// `get_init_settings()`: the saved settings, then each control's value
/// in the stack's order; a repeater's items each with their fields' values
/// (`Control_Repeater::get_value()`).
pub fn init(stack: &Stack, saved: &Value) -> Result<Value, Refused> {
    let mut settings = saved.clone();
    for control in stack.controls() {
        let name = control.get("name").as_str().unwrap_or_default();
        let mut value = value(control, saved);
        if let Some(fields) = stack.fields(name)
            && !value.is_empty()
        {
            if !matches!(value, Value::Arr(_)) {
                return Err(Refused::new("a repeater that is not an array"));
            }
            let mut items = Vec::new();
            for (key, item) in value.entries() {
                if !matches!(item, Value::Arr(_)) {
                    return Err(Refused::new("a repeater item that is not an array"));
                }
                if !item.get("__dynamic__").is_empty() {
                    return Err(Refused::new("dynamic tags"));
                }
                items.push((key.clone(), init(fields, item)?));
            }
            value = Value::Arr(items);
        }
        settings.set(name, value);
    }
    Ok(settings)
}

/// `get_responsive_control_device_suffix()`.
pub fn device_suffix(control: &Value) -> String {
    let responsive = control.get("responsive");
    let device = [responsive.get("max"), responsive.get("min")]
        .into_iter()
        .find(|d| !d.is_empty());
    match device.and_then(Value::as_str) {
        None | Some("desktop") => String::new(),
        Some(device) => format!("_{device}"),
    }
}

/// `in_array( $needle, $haystack, true )`.
fn contains(haystack: &Value, needle: &Value) -> bool {
    haystack.entries().iter().any(|(_, v)| v.identical(needle))
}

/// `is_control_visible()`.
pub fn visible(control: &Value, values: &Value, stack: &Stack) -> Result<bool, Refused> {
    let conditions = control.get("conditions");
    if !conditions.is_empty() && !check(conditions, values)? {
        return Ok(false);
    }
    for (key, expected) in control.get("condition").entries() {
        let key = key.to_string();
        let (key, negative) = match key.strip_suffix('!') {
            Some(key) => (key, true),
            None => (key.as_str(), false),
        };
        let (pure, sub) = match key.strip_suffix(']').and_then(|k| k.split_once('[')) {
            Some((pure, sub)) => (pure, Some(sub)),
            None => (key, None),
        };
        if !values.get(pure).is_set() {
            return Ok(false);
        }
        let responsive = stack
            .get(pure)
            .is_some_and(|c| !c.get("responsive").is_empty());
        let mut name = String::from(pure);
        let mut instance = values.get(pure);
        if responsive {
            name.push_str(&device_suffix(control));
            if values.get(&name).is_set() {
                instance = values.get(&name);
            }
        }
        if let (Some(sub), Value::Arr(_)) = (sub, instance) {
            if !instance.has(sub) {
                return Ok(false);
            }
            instance = instance.get(sub);
        }
        if !instance.truthy() {
            let mut parent = stack.get(&name).map(|c| c.get("parent"));
            while let Some(Value::Str(at)) = parent {
                instance = values.get(at);
                if instance.truthy() {
                    if !matches!(instance, Value::Arr(_)) {
                        break;
                    }
                    if let Some(sub) = sub.filter(|sub| instance.has(sub)) {
                        instance = instance.get(sub);
                        if !instance.identical(&"".into()) {
                            break;
                        }
                    }
                }
                parent = stack.get(at).map(|c| c.get("parent"));
            }
        }
        let found = if matches!(expected, Value::Arr(_)) && !expected.is_empty() {
            contains(expected, instance)
        } else if matches!(instance, Value::Arr(_)) && !instance.is_empty() {
            contains(instance, expected)
        } else {
            instance.identical(expected)
        };
        if negative == found {
            return Ok(false);
        }
    }
    Ok(true)
}

/// `Conditions::check()`, for the operators Elementor's controls use.
fn check(conditions: &Value, values: &Value) -> Result<bool, Refused> {
    let or = conditions.get("relation").as_str() == Some("or");
    for (_, term) in conditions.get("terms").entries() {
        let result = if !term.get("terms").is_empty() {
            check(term, values)?
        } else {
            let name = term.get("name").as_str().unwrap_or_default();
            let (pure, sub) = match name.strip_suffix(']').and_then(|n| n.split_once('[')) {
                Some((pure, sub)) => (pure, Some(sub)),
                None => (name, None),
            };
            let mut value = values.get(pure);
            if let Some(sub) = sub {
                if matches!(value, Value::Str(_)) {
                    return Err(Refused::new("a condition reads an offset of a string"));
                }
                value = value.get(sub);
            }
            let expected = term.get("value");
            match term.get("operator").as_str().unwrap_or_default() {
                "!=" => !value.loose_eq(expected),
                "!==" => !value.identical(expected),
                ">" => value.compare(expected) == Some(core::cmp::Ordering::Greater),
                other @ ("==" | "in" | "!in" | "contains" | "!contains" | "<" | "<=" | ">=") => {
                    return Err(Refused::new(&format!("the condition operator {other}")));
                }
                // Any other operator compares strictly, as `Conditions::compare()`'s default.
                _ => value.identical(expected),
            }
        };
        if or && result {
            return Ok(true);
        }
        if !or && !result {
            return Ok(false);
        }
    }
    Ok(!or)
}

/// `get_active_settings()`: the settings of hidden controls nulled, in a
/// repeater's items too.
pub fn active(settings: &Value, stack: &Stack) -> Result<Value, Refused> {
    let mut out = Vec::new();
    for (key, value) in settings.entries() {
        let name = key.to_string();
        let shown = match stack.get(&name) {
            Some(control) => visible(control, settings, stack)?,
            None => true,
        };
        let value = match (shown, stack.fields(&name)) {
            (false, _) => Value::Null,
            (true, Some(fields)) if matches!(value, Value::Arr(_)) => {
                let mut items = Vec::new();
                for (index, item) in value.entries() {
                    items.push((index.clone(), active(item, fields)?));
                }
                Value::Arr(items)
            }
            (true, _) => value.clone(),
        };
        out.push((key.clone(), value));
    }
    Ok(Value::Arr(out))
}

/// `get_settings()` and `get_settings_for_display()` of saved settings.
pub fn for_display(stack: &Stack, saved: &Value) -> Result<(Value, Value), Refused> {
    let raw = init(stack, saved)?;
    let display = active(&raw, stack)?;
    Ok((raw, display))
}

/// `get_frontend_settings()`: the shown settings of the controls marked
/// `frontend_available`, but for those null or empty.
pub fn frontend(display: &Value, stack: &Stack) -> Value {
    let entries = display
        .entries()
        .iter()
        .filter(|(key, value)| {
            stack
                .get(&key.to_string())
                .is_some_and(|c| c.get("frontend_available").truthy())
                && value.is_set()
                && !value.identical(&"".into())
        })
        .cloned()
        .collect();
    Value::Arr(entries)
}

#[cfg(test)]
pub(crate) mod tests;
