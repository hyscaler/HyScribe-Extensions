// SPDX-License-Identifier: AGPL-3.0-or-later

//! The lists of elements and attributes the screens' formatters hand the
//! host's `wp_kses()`: `wpcf7_kses_allowed_html()` and what each screen adds.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// `_wp_add_global_attributes()`' attributes, which `wpcf7_kses_allowed_html()`
/// gives most elements the screens print.
const GLOBAL: [&str; 30] = [
    "aria-atomic",
    "aria-checked",
    "aria-controls",
    "aria-current",
    "aria-describedby",
    "aria-details",
    "aria-disabled",
    "aria-expanded",
    "aria-hidden",
    "aria-invalid",
    "aria-label",
    "aria-labelledby",
    "aria-live",
    "aria-relevant",
    "aria-required",
    "aria-selected",
    "class",
    "data-*",
    "dir",
    "hidden",
    "id",
    "inputmode",
    "lang",
    "popover",
    "role",
    "spellcheck",
    "style",
    "tabindex",
    "title",
    "xml:lang",
];

/// `wpcf7_kses_allowed_html( 'form' )`: each element and its attributes
/// beside the [`GLOBAL`] ones, `dialog`'s as WordPress's post list has them.
const ALLOWED: [(&str, &str); 130] = [
    ("a", "href rel rev name target download"),
    ("abbr", ""),
    ("acronym", ""),
    ("address", ""),
    (
        "annotation",
        "displaystyle scriptlevel mathbackground mathcolor mathsize encoding",
    ),
    ("area", "alt coords href nohref shape target"),
    ("article", "align"),
    ("aside", "align"),
    ("audio", "autoplay controls loop muted preload src"),
    ("b", ""),
    ("bdo", ""),
    ("big", ""),
    ("blockquote", "cite"),
    ("br", ""),
    (
        "button",
        "command commandfor disabled name type value popovertarget popovertargetaction aria-haspopup",
    ),
    ("caption", "align"),
    ("cite", ""),
    ("code", ""),
    ("col", "align char charoff span valign width"),
    ("colgroup", "align char charoff span valign width"),
    ("data", "value"),
    ("datalist", ""),
    ("dd", ""),
    ("del", "datetime"),
    ("details", "align open name"),
    ("dfn", ""),
    ("dialog", "closedby open autofocus"),
    ("div", "align"),
    ("dl", ""),
    ("dt", ""),
    ("em", ""),
    ("fieldset", "disabled name"),
    ("figcaption", "align"),
    ("figure", "align"),
    ("font", "color face size"),
    ("footer", "align"),
    ("h1", "align"),
    ("h2", "align"),
    ("h3", "align"),
    ("h4", "align"),
    ("h5", "align"),
    ("h6", "align"),
    ("header", "align"),
    ("hgroup", "align"),
    ("hr", "align noshade size width"),
    ("i", ""),
    (
        "img",
        "alt align border height hspace loading longdesc vspace src usemap width",
    ),
    (
        "input",
        "accept alt autocomplete capture checked disabled list max maxlength min minlength multiple name pattern placeholder readonly required size step type value",
    ),
    ("ins", "datetime cite"),
    ("kbd", ""),
    ("label", "for"),
    ("legend", "align"),
    ("li", "align value"),
    ("main", "align"),
    ("map", "name"),
    ("mark", ""),
    (
        "math",
        "displaystyle scriptlevel mathbackground mathcolor mathsize display",
    ),
    (
        "menclose",
        "displaystyle scriptlevel mathbackground mathcolor mathsize notation",
    ),
    ("menu", "type"),
    (
        "merror",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    ("meter", "high low max min optimum value"),
    (
        "mfrac",
        "displaystyle scriptlevel mathbackground mathcolor mathsize linethickness",
    ),
    (
        "mi",
        "displaystyle scriptlevel mathbackground mathcolor mathsize mathvariant",
    ),
    (
        "mmultiscripts",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mn",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mo",
        "displaystyle scriptlevel mathbackground mathcolor mathsize form fence separator lspace rspace stretchy symmetric maxsize minsize largeop movablelimits",
    ),
    (
        "mover",
        "displaystyle scriptlevel mathbackground mathcolor mathsize accentunder accent",
    ),
    (
        "mpadded",
        "displaystyle scriptlevel mathbackground mathcolor mathsize width height depth lspace voffset",
    ),
    (
        "mphantom",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mprescripts",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mroot",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mrow",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "ms",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mspace",
        "displaystyle scriptlevel mathbackground mathcolor mathsize width height depth",
    ),
    (
        "msqrt",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mstyle",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "msub",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "msubsup",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "msup",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mtable",
        "displaystyle scriptlevel mathbackground mathcolor mathsize columnalign rowspacing columnspacing align rowalign columnlines rowlines frame framespacing width",
    ),
    (
        "mtd",
        "displaystyle scriptlevel mathbackground mathcolor mathsize columnspan rowspan columnalign rowalign",
    ),
    (
        "mtext",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    (
        "mtr",
        "displaystyle scriptlevel mathbackground mathcolor mathsize columnalign rowalign",
    ),
    (
        "munder",
        "displaystyle scriptlevel mathbackground mathcolor mathsize accentunder accent",
    ),
    (
        "munderover",
        "displaystyle scriptlevel mathbackground mathcolor mathsize accentunder accent",
    ),
    ("nav", "align"),
    ("object", "data type"),
    ("ol", "start type reversed"),
    ("optgroup", "disabled label"),
    ("option", "disabled label selected value"),
    ("output", "for name"),
    ("p", "align"),
    ("pre", "width"),
    ("progress", "max value"),
    ("q", "cite"),
    ("rb", ""),
    ("rp", ""),
    ("rt", ""),
    ("rtc", ""),
    ("ruby", ""),
    ("s", ""),
    ("samp", ""),
    ("search", ""),
    ("section", "align"),
    (
        "select",
        "autocomplete disabled multiple name required size",
    ),
    (
        "semantics",
        "displaystyle scriptlevel mathbackground mathcolor mathsize",
    ),
    ("small", ""),
    ("span", "align"),
    ("strike", ""),
    ("strong", ""),
    ("sub", ""),
    ("summary", "align"),
    ("sup", ""),
    (
        "table",
        "align bgcolor border cellpadding cellspacing rules summary width",
    ),
    ("tbody", "align char charoff valign"),
    (
        "td",
        "abbr align axis bgcolor char charoff colspan headers height nowrap rowspan scope valign width",
    ),
    (
        "textarea",
        "autocomplete cols disabled maxlength minlength name placeholder readonly required rows wrap",
    ),
    ("tfoot", "align char charoff valign"),
    (
        "th",
        "abbr align axis bgcolor char charoff colspan headers height nowrap rowspan scope valign width",
    ),
    ("thead", "align char charoff valign"),
    ("time", "datetime"),
    ("title", ""),
    ("tr", "align bgcolor char charoff valign"),
    ("track", "default kind label src srclang"),
    ("tt", ""),
    ("u", ""),
    ("ul", "type"),
    ("var", ""),
    (
        "video",
        "autoplay controls height loop muted playsinline poster preload src width",
    ),
    ("wbr", ""),
];

/// A screen's own elements, which replace the list's as `array_merge()`
/// replaces them: each with all it keeps.
pub(crate) type Screen = &'static [(&'static str, &'static str)];

/// The Contact Forms list's (`admin/contact-forms.php`).
pub(crate) const LIST: Screen = &[("form", "method")];
/// The editor's (`admin/edit-contact-form.php`).
pub(crate) const EDITOR: Screen = &[("form", "method action id class disabled")];
/// The form-tag generator dialogs' (`print_panels()`).
pub(crate) const PANELS: Screen = &[("dialog", "id class"), ("form", "method class data-*")];
/// The Integration and validation pages'.
pub(crate) const ACTION_FORM: Screen = &[("form", "action method")];

/// The attributes the list gives more than `true`, as `wp_kses_allowed_html()`
/// does, in JSON.
const SPECS: [(&str, &str, &str); 3] = [
    ("a", "download", r#"{"valueless":"y"}"#),
    (
        "object",
        "data",
        r#"{"required":true,"value_callback":"_wp_kses_allow_pdf_objects"}"#,
    ),
    (
        "object",
        "type",
        r#"{"required":true,"values":["application/pdf"]}"#,
    ),
];

fn tag(name: &str, atts: impl Iterator<Item = &'static str>) -> String {
    let spec = |att: &str| {
        let found = SPECS
            .iter()
            .find(|(tag, own, _)| (*tag, *own) == (name, att));
        found.map_or("true", |(_, _, spec)| spec)
    };
    let atts: Vec<String> = atts.map(|att| format!("\"{att}\":{}", spec(att))).collect();
    format!("\"{name}\":{{{}}}", atts.join(","))
}

/// `array_merge( wpcf7_kses_allowed_html(), $screen )` as `wp_kses()` takes
/// it in JSON: a screen's element replaces the list's in its place.
pub(crate) fn allowed_html(screen: Screen) -> String {
    let own = |name: &str| screen.iter().find(|(tag, _)| *tag == name);
    let tags = ALLOWED.iter().map(|(name, atts)| match own(name) {
        Some((_, atts)) => tag(name, atts.split_whitespace()),
        None => tag(name, GLOBAL.iter().copied().chain(atts.split_whitespace())),
    });
    let listed = |name: &str| ALLOWED.iter().any(|(tag, _)| *tag == name);
    let added = screen.iter().filter(|(name, _)| !listed(name));
    let added = added.map(|(name, atts)| tag(name, atts.split_whitespace()));
    let tags: Vec<String> = tags.chain(added).collect();
    format!("{{{}}}", tags.join(","))
}

/// `wpcf7_kses_allowed_html( 'form' )` as `wp_kses()` takes it in JSON.
pub(crate) fn form_html() -> String {
    allowed_html(&[])
}

#[cfg(test)]
mod tests;
