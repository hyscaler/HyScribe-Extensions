// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPCF7_HTMLFormatter::print()`'s `wp_kses()` of the screens' own markup, attributes
//! rewritten as `wp_kses_hair()` rewrites them; text was escaped already.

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

/// The elements the screens add to the list, with all they keep.
const SCREENS: [(&str, &str); 2] = [
    ("dialog", "id class"),
    ("form", "action method id class disabled data-*"),
];

/// The attributes a screen's element keeps: whether the global ones, and
/// its own; none for an element taken out.
fn allowed(name: &str) -> Option<(bool, &'static str)> {
    let own = |list: &[(&str, &'static str)]| {
        let found = list.iter().find(|(tag, _)| name.eq_ignore_ascii_case(tag));
        found.map(|(_, own)| *own)
    };
    let screen = own(&SCREENS).map(|own| (false, own));
    screen.or_else(|| own(&ALLOWED).map(|own| (true, own)))
}

/// `wpcf7_kses_allowed_html( 'form' )` as `wp_kses()` takes it in JSON.
pub(crate) fn form_html() -> String {
    let tags = ALLOWED.iter().map(|(tag, own)| {
        let atts = GLOBAL.iter().copied().chain(own.split_whitespace());
        let atts: Vec<String> = atts.map(|att| format!("\"{att}\":true")).collect();
        format!("\"{tag}\":{{{}}}", atts.join(","))
    });
    let tags: Vec<String> = tags.collect();
    format!("{{{}}}", tags.join(","))
}

/// `$allowedentitynames` and the character each names, sorted by name.
pub(crate) const ENTITIES: [(&str, char); 253] = [
    ("AElig", '\u{c6}'),
    ("Aacute", '\u{c1}'),
    ("Acirc", '\u{c2}'),
    ("Agrave", '\u{c0}'),
    ("Alpha", '\u{391}'),
    ("Aring", '\u{c5}'),
    ("Atilde", '\u{c3}'),
    ("Auml", '\u{c4}'),
    ("Beta", '\u{392}'),
    ("Ccedil", '\u{c7}'),
    ("Chi", '\u{3a7}'),
    ("Dagger", '\u{2021}'),
    ("Delta", '\u{394}'),
    ("ETH", '\u{d0}'),
    ("Eacute", '\u{c9}'),
    ("Ecirc", '\u{ca}'),
    ("Egrave", '\u{c8}'),
    ("Epsilon", '\u{395}'),
    ("Eta", '\u{397}'),
    ("Euml", '\u{cb}'),
    ("Gamma", '\u{393}'),
    ("Iacute", '\u{cd}'),
    ("Icirc", '\u{ce}'),
    ("Igrave", '\u{cc}'),
    ("Iota", '\u{399}'),
    ("Iuml", '\u{cf}'),
    ("Kappa", '\u{39a}'),
    ("Lambda", '\u{39b}'),
    ("Mu", '\u{39c}'),
    ("Ntilde", '\u{d1}'),
    ("Nu", '\u{39d}'),
    ("OElig", '\u{152}'),
    ("Oacute", '\u{d3}'),
    ("Ocirc", '\u{d4}'),
    ("Ograve", '\u{d2}'),
    ("Omega", '\u{3a9}'),
    ("Omicron", '\u{39f}'),
    ("Oslash", '\u{d8}'),
    ("Otilde", '\u{d5}'),
    ("Ouml", '\u{d6}'),
    ("Phi", '\u{3a6}'),
    ("Pi", '\u{3a0}'),
    ("Prime", '\u{2033}'),
    ("Psi", '\u{3a8}'),
    ("Rho", '\u{3a1}'),
    ("Scaron", '\u{160}'),
    ("Sigma", '\u{3a3}'),
    ("THORN", '\u{de}'),
    ("Tau", '\u{3a4}'),
    ("Theta", '\u{398}'),
    ("Uacute", '\u{da}'),
    ("Ucirc", '\u{db}'),
    ("Ugrave", '\u{d9}'),
    ("Upsilon", '\u{3a5}'),
    ("Uuml", '\u{dc}'),
    ("Xi", '\u{39e}'),
    ("Yacute", '\u{dd}'),
    ("Yuml", '\u{178}'),
    ("Zeta", '\u{396}'),
    ("aacute", '\u{e1}'),
    ("acirc", '\u{e2}'),
    ("acute", '\u{b4}'),
    ("aelig", '\u{e6}'),
    ("agrave", '\u{e0}'),
    ("alefsym", '\u{2135}'),
    ("alpha", '\u{3b1}'),
    ("amp", '\u{26}'),
    ("and", '\u{2227}'),
    ("ang", '\u{2220}'),
    ("apos", '\u{27}'),
    ("aring", '\u{e5}'),
    ("asymp", '\u{2248}'),
    ("atilde", '\u{e3}'),
    ("auml", '\u{e4}'),
    ("bdquo", '\u{201e}'),
    ("beta", '\u{3b2}'),
    ("brvbar", '\u{a6}'),
    ("bull", '\u{2022}'),
    ("cap", '\u{2229}'),
    ("ccedil", '\u{e7}'),
    ("cedil", '\u{b8}'),
    ("cent", '\u{a2}'),
    ("chi", '\u{3c7}'),
    ("circ", '\u{2c6}'),
    ("clubs", '\u{2663}'),
    ("cong", '\u{2245}'),
    ("copy", '\u{a9}'),
    ("crarr", '\u{21b5}'),
    ("cup", '\u{222a}'),
    ("curren", '\u{a4}'),
    ("dArr", '\u{21d3}'),
    ("dagger", '\u{2020}'),
    ("darr", '\u{2193}'),
    ("deg", '\u{b0}'),
    ("delta", '\u{3b4}'),
    ("diams", '\u{2666}'),
    ("divide", '\u{f7}'),
    ("eacute", '\u{e9}'),
    ("ecirc", '\u{ea}'),
    ("egrave", '\u{e8}'),
    ("empty", '\u{2205}'),
    ("emsp", '\u{2003}'),
    ("ensp", '\u{2002}'),
    ("epsilon", '\u{3b5}'),
    ("equiv", '\u{2261}'),
    ("eta", '\u{3b7}'),
    ("eth", '\u{f0}'),
    ("euml", '\u{eb}'),
    ("euro", '\u{20ac}'),
    ("exist", '\u{2203}'),
    ("fnof", '\u{192}'),
    ("forall", '\u{2200}'),
    ("frac12", '\u{bd}'),
    ("frac14", '\u{bc}'),
    ("frac34", '\u{be}'),
    ("frasl", '\u{2044}'),
    ("gamma", '\u{3b3}'),
    ("ge", '\u{2265}'),
    ("gt", '\u{3e}'),
    ("hArr", '\u{21d4}'),
    ("harr", '\u{2194}'),
    ("hearts", '\u{2665}'),
    ("hellip", '\u{2026}'),
    ("iacute", '\u{ed}'),
    ("icirc", '\u{ee}'),
    ("iexcl", '\u{a1}'),
    ("igrave", '\u{ec}'),
    ("image", '\u{2111}'),
    ("infin", '\u{221e}'),
    ("int", '\u{222b}'),
    ("iota", '\u{3b9}'),
    ("iquest", '\u{bf}'),
    ("isin", '\u{2208}'),
    ("iuml", '\u{ef}'),
    ("kappa", '\u{3ba}'),
    ("lArr", '\u{21d0}'),
    ("lambda", '\u{3bb}'),
    ("lang", '\u{27e8}'),
    ("laquo", '\u{ab}'),
    ("larr", '\u{2190}'),
    ("lceil", '\u{2308}'),
    ("ldquo", '\u{201c}'),
    ("le", '\u{2264}'),
    ("lfloor", '\u{230a}'),
    ("lowast", '\u{2217}'),
    ("loz", '\u{25ca}'),
    ("lrm", '\u{200e}'),
    ("lsaquo", '\u{2039}'),
    ("lsquo", '\u{2018}'),
    ("lt", '\u{3c}'),
    ("macr", '\u{af}'),
    ("mdash", '\u{2014}'),
    ("micro", '\u{b5}'),
    ("middot", '\u{b7}'),
    ("minus", '\u{2212}'),
    ("mu", '\u{3bc}'),
    ("nabla", '\u{2207}'),
    ("nbsp", '\u{a0}'),
    ("ndash", '\u{2013}'),
    ("ne", '\u{2260}'),
    ("ni", '\u{220b}'),
    ("not", '\u{ac}'),
    ("notin", '\u{2209}'),
    ("nsub", '\u{2284}'),
    ("ntilde", '\u{f1}'),
    ("nu", '\u{3bd}'),
    ("oacute", '\u{f3}'),
    ("ocirc", '\u{f4}'),
    ("oelig", '\u{153}'),
    ("ograve", '\u{f2}'),
    ("oline", '\u{203e}'),
    ("omega", '\u{3c9}'),
    ("omicron", '\u{3bf}'),
    ("oplus", '\u{2295}'),
    ("or", '\u{2228}'),
    ("ordf", '\u{aa}'),
    ("ordm", '\u{ba}'),
    ("oslash", '\u{f8}'),
    ("otilde", '\u{f5}'),
    ("otimes", '\u{2297}'),
    ("ouml", '\u{f6}'),
    ("para", '\u{b6}'),
    ("part", '\u{2202}'),
    ("permil", '\u{2030}'),
    ("perp", '\u{22a5}'),
    ("phi", '\u{3c6}'),
    ("pi", '\u{3c0}'),
    ("piv", '\u{3d6}'),
    ("plusmn", '\u{b1}'),
    ("pound", '\u{a3}'),
    ("prime", '\u{2032}'),
    ("prod", '\u{220f}'),
    ("prop", '\u{221d}'),
    ("psi", '\u{3c8}'),
    ("quot", '\u{22}'),
    ("rArr", '\u{21d2}'),
    ("radic", '\u{221a}'),
    ("rang", '\u{27e9}'),
    ("raquo", '\u{bb}'),
    ("rarr", '\u{2192}'),
    ("rceil", '\u{2309}'),
    ("rdquo", '\u{201d}'),
    ("real", '\u{211c}'),
    ("reg", '\u{ae}'),
    ("rfloor", '\u{230b}'),
    ("rho", '\u{3c1}'),
    ("rlm", '\u{200f}'),
    ("rsaquo", '\u{203a}'),
    ("rsquo", '\u{2019}'),
    ("sbquo", '\u{201a}'),
    ("scaron", '\u{161}'),
    ("sdot", '\u{22c5}'),
    ("sect", '\u{a7}'),
    ("shy", '\u{ad}'),
    ("sigma", '\u{3c3}'),
    ("sigmaf", '\u{3c2}'),
    ("sim", '\u{223c}'),
    ("spades", '\u{2660}'),
    ("sub", '\u{2282}'),
    ("sube", '\u{2286}'),
    ("sum", '\u{2211}'),
    ("sup", '\u{2283}'),
    ("sup1", '\u{b9}'),
    ("sup2", '\u{b2}'),
    ("sup3", '\u{b3}'),
    ("supe", '\u{2287}'),
    ("szlig", '\u{df}'),
    ("tau", '\u{3c4}'),
    ("there4", '\u{2234}'),
    ("theta", '\u{3b8}'),
    ("thetasym", '\u{3d1}'),
    ("thinsp", '\u{2009}'),
    ("thorn", '\u{fe}'),
    ("tilde", '\u{2dc}'),
    ("times", '\u{d7}'),
    ("trade", '\u{2122}'),
    ("uArr", '\u{21d1}'),
    ("uacute", '\u{fa}'),
    ("uarr", '\u{2191}'),
    ("ucirc", '\u{fb}'),
    ("ugrave", '\u{f9}'),
    ("uml", '\u{a8}'),
    ("upsih", '\u{3d2}'),
    ("upsilon", '\u{3c5}'),
    ("uuml", '\u{fc}'),
    ("weierp", '\u{2118}'),
    ("xi", '\u{3be}'),
    ("yacute", '\u{fd}'),
    ("yen", '\u{a5}'),
    ("yuml", '\u{ff}'),
    ("zeta", '\u{3b6}'),
    ("zwj", '\u{200d}'),
    ("zwnj", '\u{200c}'),
];

/// `wp_kses_uri_attributes()` among those kept.
const URI: [&str; 8] = [
    "href", "action", "cite", "data", "longdesc", "poster", "src", "usemap",
];

fn keeps((global, own): (bool, &str), attr: &str) -> bool {
    let data = attr
        .strip_prefix("data-")
        .is_some_and(|rest| !rest.is_empty() && rest.split('-').all(data_part));
    let listed = |att: &str| att == attr || (data && att == "data-*");
    own.split_whitespace().any(listed) || (global && GLOBAL.iter().any(|att| listed(att)))
}

/// `/^data(?:-[a-z0-9_]+)+$/`'s parts.
fn data_part(part: &str) -> bool {
    !part.is_empty()
        && part
            .bytes()
            .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b == b'_')
}

/// The characters HTML reads numeric references of U+0080 to U+009F as.
const C1: [(u32, char); 27] = [
    (0x80, '\u{20ac}'),
    (0x82, '\u{201a}'),
    (0x83, '\u{192}'),
    (0x84, '\u{201e}'),
    (0x85, '\u{2026}'),
    (0x86, '\u{2020}'),
    (0x87, '\u{2021}'),
    (0x88, '\u{2c6}'),
    (0x89, '\u{2030}'),
    (0x8a, '\u{160}'),
    (0x8b, '\u{2039}'),
    (0x8c, '\u{152}'),
    (0x8e, '\u{17d}'),
    (0x91, '\u{2018}'),
    (0x92, '\u{2019}'),
    (0x93, '\u{201c}'),
    (0x94, '\u{201d}'),
    (0x95, '\u{2022}'),
    (0x96, '\u{2013}'),
    (0x97, '\u{2014}'),
    (0x98, '\u{2dc}'),
    (0x99, '\u{2122}'),
    (0x9a, '\u{161}'),
    (0x9b, '\u{203a}'),
    (0x9c, '\u{153}'),
    (0x9e, '\u{17e}'),
    (0x9f, '\u{178}'),
];

/// A numeric reference's character, as HTML reads one.
fn numeric(code: Option<u32>) -> char {
    let code = code.unwrap_or(0);
    match C1.iter().find(|(from, _)| *from == code) {
        Some((_, to)) => *to,
        None => char::from_u32(code)
            .filter(|_| code != 0)
            .unwrap_or('\u{fffd}'),
    }
}

/// An attribute's value as `get_attribute()` reads it: numeric references
/// and the named ones `esc_attr()` leaves in a value, which end in `;`.
fn decode(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    let mut rest = value;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at + 1..).unwrap_or_default();
        if let Some(number) = after.strip_prefix('#') {
            let (hex, digits) = match number.strip_prefix(['x', 'X']) {
                Some(digits) => (true, digits),
                None => (false, number),
            };
            let radix = if hex { 16 } else { 10 };
            let end = digits
                .find(|c: char| !c.is_digit(radix))
                .unwrap_or(digits.len());
            if end > 0 {
                let text = digits.get(..end).unwrap_or_default();
                out.push(numeric(u32::from_str_radix(text, radix).ok()));
                let tail = digits.get(end..).unwrap_or_default();
                rest = tail.strip_prefix(';').unwrap_or(tail);
                continue;
            }
        }
        let named = after.split_once(';').and_then(|(name, tail)| {
            let found = ENTITIES.binary_search_by(|(held, _)| held.cmp(&name)).ok();
            found
                .and_then(|at| ENTITIES.get(at))
                .map(|(_, c)| (*c, tail))
        });
        match named {
            Some((c, tail)) => {
                out.push(c);
                rest = tail;
            }
            None => {
                out.push('&');
                rest = after;
            }
        }
    }
    out.push_str(rest);
    out
}

/// `strtr( $value, $syntax_characters )`.
fn recode(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    for c in value.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '\'' => out.push_str("&apos;"),
            '"' => out.push_str("&quot;"),
            c => out.push(c),
        }
    }
    out
}

/// `wp_allowed_protocols()`.
const PROTOCOLS: [&str; 22] = [
    "http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp",
    "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn",
];

/// `wp_kses_bad_protocol( $url, wp_allowed_protocols() )` of a decoded URL:
/// a scheme not allowed taken off, as often as one is found, at most six times.
fn bad_protocol(url: &str) -> String {
    let mut url = url.replace('\0', "");
    for _ in 0..6 {
        let Some((scheme, rest)) = url.split_once(':') else {
            break;
        };
        if scheme.contains("/?") {
            break;
        }
        let scheme: String = scheme.chars().filter(|c| !c.is_whitespace()).collect();
        let scheme = scheme.to_ascii_lowercase();
        let kept = match PROTOCOLS.contains(&scheme.as_str()) {
            true => format!("{scheme}:{rest}"),
            false => String::from(rest),
        };
        if kept == url {
            break;
        }
        url = kept;
    }
    url
}

fn is_space(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\r' | b'\x0c')
}

/// One start tag's attributes, in order, each with its value if it has one.
fn attributes(text: &str) -> Vec<(String, Option<String>)> {
    let space = |c: char| c.is_ascii() && is_space(c as u8);
    let mut out: Vec<(String, Option<String>)> = Vec::new();
    let mut rest = text;
    loop {
        rest = rest.trim_start_matches(|c: char| space(c) || c == '/');
        let end = rest
            .find(|c: char| space(c) || c == '=' || c == '/')
            .unwrap_or(rest.len());
        let (name, after) = rest.split_at(end);
        if name.is_empty() {
            return out;
        }
        rest = after;
        let mut value = None;
        if let Some(after) = rest.strip_prefix('=') {
            let (found, tail) = match after.strip_prefix(['"', '\'']) {
                Some(inner) => {
                    let quote = after.chars().next().unwrap_or('"');
                    inner.split_once(quote).unwrap_or((inner, ""))
                }
                None => after.split_at(after.find(space).unwrap_or(after.len())),
            };
            value = Some(String::from(found));
            rest = tail;
        }
        let name = name.to_ascii_lowercase();
        if !out.iter().any(|(seen, _)| *seen == name) {
            out.push((name, value));
        }
    }
}

/// `wp_kses_attr()` of one start tag, `<` and `>` left out.
fn start_tag(tag: &str) -> String {
    let name_end = tag
        .find(|c: char| !c.is_ascii_alphanumeric())
        .unwrap_or(tag.len());
    let name = tag.get(..name_end).unwrap_or_default();
    let Some((global, own)) = allowed(name) else {
        return String::new();
    };
    let rest = tag.get(name_end..).unwrap_or_default();
    let trimmed = rest.trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
    let (attrs, slash) = match trimmed.strip_suffix('/') {
        Some(attrs) => {
            let kept = attrs.trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
            (kept, rest.get(kept.len()..).unwrap_or_default())
        }
        None => (rest, ""),
    };
    let mut out = format!("<{name}");
    for (attr, value) in attributes(attrs) {
        if !keeps((global, own), &attr) {
            continue;
        }
        match value {
            None => {
                out.push(' ');
                out.push_str(&attr);
            }
            Some(value) => {
                let mut value = decode(&value);
                if URI.contains(&attr.as_str()) {
                    value = bad_protocol(&value);
                }
                out.push_str(&format!(" {attr}=\"{}\"", recode(&value)));
            }
        }
    }
    out.push_str(slash);
    out.push('>');
    out
}

/// The markup `print()` echoes.
pub fn kses(html: &str) -> String {
    let mut out = String::with_capacity(html.len());
    let mut rest = html;
    while let Some(at) = rest.find('<') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let tag = rest.get(at + 1..).unwrap_or_default();
        let end = tag.find('>').unwrap_or(tag.len());
        let inner = tag.get(..end).unwrap_or_default();
        match inner.strip_prefix('/') {
            Some(name) => {
                let name = name.trim_matches(|c: char| c.is_ascii() && is_space(c as u8));
                if allowed(name).is_some() {
                    out.push_str(&format!("</{name}>"));
                }
            }
            None => out.push_str(&start_tag(inner)),
        }
        rest = tag.get(end + 1..).unwrap_or_default();
    }
    out.push_str(rest);
    out
}

#[cfg(test)]
mod tests;
