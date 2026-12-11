// SPDX-License-Identifier: AGPL-3.0-or-later

//! Spectra's selector arrays as PHP builds them (ordered, a key set again
//! keeps its place) and `UAGB_Helper`'s functions that turn them into CSS:
//! `get_css_value()`, `generate_css()`, `get_typography_css()`, and
//! `UAGB_Block_Helper::uag_generate_border_css()`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use serde_json::{Map, Value};

use crate::php::{self, Refused};

/// A block's attributes: the saved ones over the defaults.
pub type Attr = Map<String, Value>;

/// `$attr[ $key ]`: `null` where there is no such key.
pub fn get<'a>(attr: &'a Attr, key: &str) -> &'a Value {
    attr.get(key).unwrap_or(&Value::Null)
}

/// A string value.
pub fn s(text: &str) -> Value {
    Value::String(String::from(text))
}

/// One selector's declarations, a PHP array of property to value.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Decls(Vec<(String, Value)>);

impl Decls {
    /// `$decls[ $property ] = $value`: a property set again keeps its place.
    pub fn set(&mut self, property: &str, value: Value) {
        match self.0.iter_mut().find(|(name, _)| name == property) {
            Some(slot) => slot.1 = value,
            None => self.0.push((String::from(property), value)),
        }
    }

    /// `array_merge( $this, $other )`.
    pub fn merge(&mut self, other: &Decls) {
        for (property, value) in &other.0 {
            self.set(property, value.clone());
        }
    }

    /// The value of a property.
    pub fn get(&self, property: &str) -> Option<&Value> {
        self.0
            .iter()
            .find(|(name, _)| name == property)
            .map(|(_, v)| v)
    }

    /// Declarations from `(property, value)` pairs.
    pub fn of<const N: usize>(pairs: [(&str, Value); N]) -> Decls {
        let mut decls = Decls::default();
        for (property, value) in pairs {
            decls.set(property, value);
        }
        decls
    }

    /// `empty( $decls )`.
    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }
}

/// The selectors of one device: a PHP array of selector to declarations.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Selectors(Vec<(String, Decls)>);

impl Selectors {
    /// `$selectors[ $selector ] = $decls`.
    pub fn set(&mut self, selector: &str, decls: Decls) {
        match self.0.iter_mut().find(|(name, _)| name == selector) {
            Some(slot) => slot.1 = decls,
            None => self.0.push((String::from(selector), decls)),
        }
    }

    /// `$selectors[ $selector ][ $property ] = $value`, the selector made if new.
    pub fn put(&mut self, selector: &str, property: &str, value: Value) {
        match self.0.iter_mut().find(|(name, _)| name == selector) {
            Some((_, own)) => own.set(property, value),
            None => self
                .0
                .push((String::from(selector), Decls::of([(property, value)]))),
        }
    }

    /// `$selectors[ $selector ] = array_merge( $selectors[ $selector ], $decls )`
    /// where `$selector` may be new.
    pub fn merge_into(&mut self, selector: &str, decls: &Decls) {
        match self.0.iter_mut().find(|(name, _)| name == selector) {
            Some((_, own)) => own.merge(decls),
            None => self.0.push((String::from(selector), decls.clone())),
        }
    }

    /// `array_merge( $this, $other )`: a selector in both takes `$other`'s.
    pub fn merge(&mut self, other: &Selectors) {
        for (selector, decls) in &other.0 {
            self.set(selector, decls.clone());
        }
    }

    /// The declarations of a selector.
    pub fn get(&self, selector: &str) -> Option<&Decls> {
        self.0
            .iter()
            .find(|(name, _)| name == selector)
            .map(|(_, d)| d)
    }
}

/// The selectors of the three devices.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Combined {
    /// `desktop`.
    pub desktop: Selectors,
    /// `tablet`.
    pub tablet: Selectors,
    /// `mobile`.
    pub mobile: Selectors,
}

/// The CSS of a block for the three devices, as `generate_all_css()` answers.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct DeviceCss {
    /// `desktop`.
    pub desktop: String,
    /// `tablet`.
    pub tablet: String,
    /// `mobile`.
    pub mobile: String,
}

/// `sanitize_text_field( $unit )` for the units Spectra's blocks save
/// (`px`, `em`, `%`, `vh`): anything with other characters is refused.
fn unit_text(unit: &Value) -> Result<String, Refused> {
    let text = match unit {
        Value::Array(_) | Value::Object(_) => String::new(),
        other => php::text(other)?,
    };
    let bytes = text.as_bytes();
    let hex_after = |at: usize| {
        bytes
            .get(at + 1..at + 3)
            .is_some_and(|two| two.iter().all(u8::is_ascii_hexdigit))
    };
    let clean = bytes
        .iter()
        .enumerate()
        .all(|(at, b)| b.is_ascii_alphanumeric() || (*b == b'%' && !hex_after(at)));
    if clean {
        Ok(text)
    } else {
        Err(Refused::new(
            "a unit other than letters, digits and a percent sign",
        ))
    }
}

/// `UAGB_Helper::get_css_value( $value, $unit )`: `''` for what is not
/// numeric, the value itself without a unit, else the value and the unit.
pub fn css_value(value: &Value, unit: &Value) -> Result<Value, Refused> {
    if !php::is_numeric(value) {
        return Ok(s(""));
    }
    let unit = unit_text(unit)?;
    if unit.is_empty() || unit == "0" {
        return Ok(value.clone());
    }
    Ok(Value::String(php::text(value)? + &unit))
}

/// `get_css_value( $attr[ $value ], $attr[ $unit ] )`.
pub fn css_of(attr: &Attr, value: &str, unit: &str) -> Result<Value, Refused> {
    css_value(get(attr, value), get(attr, unit))
}

/// `sanitize_css_value()`: the characters that end a rule taken out.
fn sanitize(value: &Value) -> Result<String, Refused> {
    let text = php::text(value)?;
    Ok(if value.is_string() {
        text.replace(['{', '}', ';', '<', '>'], "")
    } else {
        text
    })
}

/// `UAGB_Helper::generate_css( $selectors, $id )`.
pub fn generate_css(selectors: &Selectors, id: &str) -> Result<String, Refused> {
    let mut out = String::new();
    for (selector, decls) in &selectors.0 {
        let mut css = String::new();
        for (property, value) in &decls.0 {
            if property == "font-family" && value.as_str() == Some("Default") {
                continue;
            }
            let shown = !php::empty(value) || property == "content" || php::is_int_zero(value);
            if !shown {
                continue;
            }
            if property == "font-family" {
                css.push_str(&format!("{property}: \"{}\";", sanitize(value)?));
            } else if let Value::Array(list) = value {
                for item in list {
                    css.push_str(&format!("{property}: {};", sanitize(item)?));
                }
            } else {
                css.push_str(&format!("{property}: {};", sanitize(value)?));
            }
        }
        if !css.is_empty() {
            out.push_str(&format!("{id}{selector}{{{css}}}"));
        }
    }
    Ok(out)
}

/// `UAGB_Helper::generate_all_css( $combined, $id )`.
pub fn generate_all_css(combined: &Combined, id: &str) -> Result<DeviceCss, Refused> {
    Ok(DeviceCss {
        desktop: generate_css(&combined.desktop, id)?,
        tablet: generate_css(&combined.tablet, id)?,
        mobile: generate_css(&combined.mobile, id)?,
    })
}

/// `UAGB_Helper::get_typography_css( $attr, $slug, $selector, $combined )`.
pub fn typography(
    attr: &Attr,
    slug: &str,
    selector: &str,
    combined: &mut Combined,
) -> Result<(), Refused> {
    let key = |plain: &str, suffix: &str| {
        if slug.is_empty() {
            String::from(plain)
        } else {
            format!("{slug}{suffix}")
        }
    };
    let set = |name: &str| attr.get(name).filter(|v| !v.is_null());
    let or = |name: &str, default: &str| set(name).cloned().unwrap_or_else(|| s(default));
    let family = key("fontFamily", "FontFamily");
    let weight = key("fontWeight", "FontWeight");
    let size = key("fontSize", "FontSize");
    let size_type = key("fontSizeType", "FontSizeType");
    let size_type_tablet = key("fontSizeTypeTablet", "FontSizeTypeTablet");
    let size_type_mobile = key("fontSizeTypeMobile", "FontSizeTypeMobile");
    let line = key("lineHeight", "LineHeight");
    let line_type = key("lineHeightType", "LineHeightType");
    let spacing = key("letterSpacing", "LetterSpacing");
    let spacing_type = key("letterSpacingType", "LetterSpacingType");
    let value_of = |name: &str, type_name: &str| -> Result<Value, Refused> {
        match set(name) {
            Some(v) => css_value(v, get(attr, type_name)),
            None => Ok(s("")),
        }
    };
    let device_type = |own: &str| set(own).unwrap_or_else(|| get(attr, &size_type)).clone();

    let mut desktop = Decls::of([
        ("font-family", get(attr, &family).clone()),
        (
            "text-transform",
            or(&key("fontTransform", "Transform"), "normal"),
        ),
        (
            "text-decoration",
            or(&key("fontDecoration", "Decoration"), "none"),
        ),
        ("font-style", or(&key("fontStyle", "FontStyle"), "normal")),
        ("font-weight", get(attr, &weight).clone()),
        ("font-size", value_of(&size, &size_type)?),
        ("line-height", value_of(&line, &line_type)?),
        ("letter-spacing", value_of(&spacing, &spacing_type)?),
    ]);
    let mut tablet = Decls::of([
        (
            "font-size",
            match set(&format!("{size}Tablet")) {
                Some(v) => css_value(v, &device_type(&size_type_tablet))?,
                None => s(""),
            },
        ),
        (
            "line-height",
            value_of(&format!("{line}Tablet"), &line_type)?,
        ),
        (
            "letter-spacing",
            value_of(&format!("{spacing}Tablet"), &spacing_type)?,
        ),
    ]);
    let mut mobile = Decls::of([
        (
            "font-size",
            match set(&format!("{size}Mobile")) {
                Some(v) => css_value(v, &device_type(&size_type_mobile))?,
                None => s(""),
            },
        ),
        (
            "line-height",
            value_of(&format!("{line}Mobile"), &line_type)?,
        ),
        (
            "letter-spacing",
            value_of(&format!("{spacing}Mobile"), &spacing_type)?,
        ),
    ]);
    for (own, selectors) in [
        (&mut desktop, &mut combined.desktop),
        (&mut tablet, &mut combined.tablet),
        (&mut mobile, &mut combined.mobile),
    ] {
        if let Some(already) = selectors.get(selector) {
            own.merge(&already.clone());
        }
        selectors.set(selector, own.clone());
    }
    Ok(())
}

/// `UAGB_Block_Helper::uag_generate_border_css( $attr, $prefix, $device )`;
/// `device` is `""`, `"Tablet"` or `"Mobile"`.
pub fn border(attr: &Attr, prefix: &str, device: &str) -> Result<Decls, Refused> {
    let style = get(attr, &format!("{prefix}BorderStyle"));
    let mut css = Decls::default();
    if style.as_str() != Some("none") && !php::empty(style) {
        for (side, name) in [
            ("Top", "top"),
            ("Left", "left"),
            ("Right", "right"),
            ("Bottom", "bottom"),
        ] {
            let width = get(attr, &format!("{prefix}Border{side}Width{device}"));
            css.set(&format!("border-{name}-width"), css_value(width, &s("px"))?);
        }
    }
    let unit = attr
        .get(&format!("{prefix}BorderRadiusUnit{device}"))
        .filter(|v| !v.is_null())
        .cloned()
        .unwrap_or_else(|| s("px"));
    for (corner, name) in [
        ("TopLeft", "top-left"),
        ("TopRight", "top-right"),
        ("BottomLeft", "bottom-left"),
        ("BottomRight", "bottom-right"),
    ] {
        let radius = get(attr, &format!("{prefix}Border{corner}Radius{device}"));
        css.set(&format!("border-{name}-radius"), css_value(radius, &unit)?);
    }
    css.set("border-style", style.clone());
    css.set(
        "border-color",
        get(attr, &format!("{prefix}BorderColor")).clone(),
    );
    if style.as_str() == Some("default") {
        return Ok(Decls::default());
    }
    Ok(css)
}

/// `UAGB_Helper::get_css_value( $attr[ $value ], 'px' )`.
pub fn px(attr: &Attr, value: &str) -> Result<Value, Refused> {
    css_value(get(attr, value), &s("px"))
}

/// `! empty( $first ) ? $first : $second`.
pub fn first_set(first: &Value, second: &Value) -> Value {
    if php::empty(first) {
        second.clone()
    } else {
        first.clone()
    }
}

/// `UAGB_Block_Helper::uag_generate_deprecated_border_css()`: the border of
/// a block from its older single width, radius, colour and style attributes.
pub fn deprecated_border(
    current: &Decls,
    (width, radius, color, style): (&Value, &Value, &Value, &Value),
) -> Result<Decls, Refused> {
    let mut out = Decls::default();
    let current_style = current.get("border-style").filter(|style| !style.is_null());
    if current.is_empty() || current_style.is_none_or(|style| style.as_str() == Some("default")) {
        return Ok(out);
    }
    let numeric_or_empty = |v: &Value| if php::is_numeric(v) { v.clone() } else { s("") };
    let (width, radius) = (numeric_or_empty(width), numeric_or_empty(radius));
    let own_or = |property: &str, fallback: &Value| -> Result<Value, Refused> {
        match current.get(property) {
            Some(v) if !php::empty(v) || php::is_int_zero(v) => Ok(v.clone()),
            _ => css_value(fallback, &s("px")),
        }
    };
    for side in ["top", "left", "right", "bottom"] {
        let property = format!("border-{side}-width");
        out.set(&property, own_or(&property, &width)?);
    }
    for corner in ["top-left", "top-right", "bottom-left", "bottom-right"] {
        let property = format!("border-{corner}-radius");
        out.set(&property, own_or(&property, &radius)?);
    }
    let kept = |property: &str, fallback: &Value| match current.get(property) {
        Some(v) if !php::empty(v) => v.clone(),
        _ => fallback.clone(),
    };
    out.set("border-color", kept("border-color", color));
    out.set("border-style", kept("border-style", style));
    Ok(out)
}

/// `UAGB_Block_Helper::generate_shadow_css()` with its default units.
pub fn shadow(
    (horizontal, vertical, blur, spread): (&Value, &Value, &Value, &Value),
    color: &Value,
    position: &Value,
    alt_color: &Value,
) -> Result<String, Refused> {
    if php::empty(color) && php::empty(alt_color) {
        return Ok(String::new());
    }
    let unit = s("px");
    let part = |value: &Value| -> Result<(Value, String), Refused> {
        let shown = css_value(value, &unit)?;
        let shown = if shown == s("") {
            Value::from(0)
        } else {
            shown
        };
        // With a unit, `css_value` has already written the number out.
        let text = php::text(&shown).unwrap_or_default();
        Ok((shown, text))
    };
    let (horizontal, vertical, blur, spread) = (
        part(horizontal)?,
        part(vertical)?,
        part(blur)?,
        part(spread)?,
    );
    if [&horizontal, &vertical, &blur, &spread]
        .iter()
        .all(|(value, _)| php::is_int_zero(value))
    {
        return Ok(String::new());
    }
    let mut out = format!("{} {} {}", horizontal.1, vertical.1, blur.1);
    if !php::empty(&spread.0) {
        out.push(' ');
        out.push_str(&spread.1);
    }
    out.push(' ');
    out.push_str(&php::text(&first_set(color, alt_color))?);
    // `isset` is true for the default 'outset' only where the key is absent.
    let position = if position.is_null() {
        s("outset")
    } else {
        position.clone()
    };
    if position.as_str() != Some("outset") {
        out.push(' ');
        out.push_str(&php::text(&position)?);
    }
    Ok(out)
}

/// The gradient `UAGB_Block_Helper::uag_get_background_obj()` builds for a
/// background object of type `gradient`.
pub struct Gradient<'a> {
    /// `gradientValue`.
    pub value: &'a Value,
    /// `gradientColor1` and `gradientColor2`.
    pub colors: (&'a Value, &'a Value),
    /// `gradientType`.
    pub kind: &'a Value,
    /// `gradientLocation1`, `gradientLocation2` and `gradientAngle`.
    pub place: (&'a Value, &'a Value, &'a Value),
    /// `selectGradient`.
    pub select: &'a Value,
}

/// `uag_get_background_obj()` for a gradient: `background` and `background-clip`.
pub fn gradient_background(gradient: &Gradient<'_>) -> Result<Decls, Refused> {
    let (first, second) = gradient.colors;
    let (at1, at2, angle) = gradient.place;
    let kind = gradient.kind.as_str();
    let css = match (gradient.select.as_str(), kind) {
        (Some("basic"), _) => php::text(gradient.value)?,
        (Some("advanced"), Some("linear")) => format!(
            "linear-gradient({}deg, {} {}%, {} {}%)",
            php::text(angle)?,
            php::text(first)?,
            php::text(at1)?,
            php::text(second)?,
            php::text(at2)?
        ),
        (Some("advanced"), Some("radial")) => format!(
            "radial-gradient( at center center, {} {}%, {} {}%)",
            php::text(first)?,
            php::text(at1)?,
            php::text(second)?,
            php::text(at2)?
        ),
        _ => String::new(),
    };
    Ok(Decls::of([
        ("background", Value::String(css + ";")),
        ("background-clip", s("padding-box")),
    ]))
}

#[cfg(test)]
mod tests;
