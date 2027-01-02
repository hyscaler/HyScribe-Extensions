// SPDX-License-Identifier: AGPL-3.0-or-later

//! File uploading fields (`modules/file.php`, `includes/file.php`): the
//! file types a field accepts, the files of `$_FILES` as SWV's form data
//! tree reads them, and SWV's `file` rule (`vendor/rocklobsterinc/swv`).

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::json::Json;
use crate::text::strip_ws;

/// `wp_get_mime_types()` of WordPress 7.2, in its order: each extension
/// pattern and its type.
pub(crate) const WP_MIME_TYPES: [(&str, &str); 98] = [
    ("jpg|jpeg|jpe", "image/jpeg"),
    ("gif", "image/gif"),
    ("png", "image/png"),
    ("bmp", "image/bmp"),
    ("tiff|tif", "image/tiff"),
    ("webp", "image/webp"),
    ("avif", "image/avif"),
    ("ico", "image/x-icon"),
    ("heic", "image/heic"),
    ("heif", "image/heif"),
    ("heics", "image/heic-sequence"),
    ("heifs", "image/heif-sequence"),
    ("asf|asx", "video/x-ms-asf"),
    ("wmv", "video/x-ms-wmv"),
    ("wmx", "video/x-ms-wmx"),
    ("wm", "video/x-ms-wm"),
    ("avi", "video/avi"),
    ("divx", "video/divx"),
    ("flv", "video/x-flv"),
    ("mov|qt", "video/quicktime"),
    ("mpeg|mpg|mpe", "video/mpeg"),
    ("mp4|m4v", "video/mp4"),
    ("ogv", "video/ogg"),
    ("webm", "video/webm"),
    ("mkv", "video/x-matroska"),
    ("3gp|3gpp", "video/3gpp"),
    ("3g2|3gp2", "video/3gpp2"),
    ("txt|asc|c|cc|h|srt", "text/plain"),
    ("csv", "text/csv"),
    ("tsv", "text/tab-separated-values"),
    ("ics", "text/calendar"),
    ("rtx", "text/richtext"),
    ("css", "text/css"),
    ("htm|html", "text/html"),
    ("vtt", "text/vtt"),
    ("dfxp", "application/ttaf+xml"),
    ("mp3|m4a|m4b", "audio/mpeg"),
    ("aac", "audio/aac"),
    ("ra|ram", "audio/x-realaudio"),
    ("wav|x-wav", "audio/wav"),
    ("ogg|oga", "audio/ogg"),
    ("flac", "audio/flac"),
    ("mid|midi", "audio/midi"),
    ("wma", "audio/x-ms-wma"),
    ("wax", "audio/x-ms-wax"),
    ("mka", "audio/x-matroska"),
    ("rtf", "application/rtf"),
    ("js", "application/javascript"),
    ("pdf", "application/pdf"),
    ("swf", "application/x-shockwave-flash"),
    ("class", "application/java"),
    ("tar", "application/x-tar"),
    ("zip", "application/zip"),
    ("gz|gzip", "application/x-gzip"),
    ("rar", "application/rar"),
    ("7z", "application/x-7z-compressed"),
    ("exe", "application/x-msdownload"),
    ("psd", "application/octet-stream"),
    ("xcf", "application/octet-stream"),
    ("doc", "application/msword"),
    ("pot|pps|ppt", "application/vnd.ms-powerpoint"),
    ("wri", "application/vnd.ms-write"),
    ("xla|xls|xlt|xlw", "application/vnd.ms-excel"),
    ("mdb", "application/vnd.ms-access"),
    ("mpp", "application/vnd.ms-project"),
    (
        "docx",
        "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    ),
    ("docm", "application/vnd.ms-word.document.macroEnabled.12"),
    (
        "dotx",
        "application/vnd.openxmlformats-officedocument.wordprocessingml.template",
    ),
    ("dotm", "application/vnd.ms-word.template.macroEnabled.12"),
    (
        "xlsx",
        "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    ),
    ("xlsm", "application/vnd.ms-excel.sheet.macroEnabled.12"),
    (
        "xlsb",
        "application/vnd.ms-excel.sheet.binary.macroEnabled.12",
    ),
    (
        "xltx",
        "application/vnd.openxmlformats-officedocument.spreadsheetml.template",
    ),
    ("xltm", "application/vnd.ms-excel.template.macroEnabled.12"),
    ("xlam", "application/vnd.ms-excel.addin.macroEnabled.12"),
    (
        "pptx",
        "application/vnd.openxmlformats-officedocument.presentationml.presentation",
    ),
    (
        "pptm",
        "application/vnd.ms-powerpoint.presentation.macroEnabled.12",
    ),
    (
        "ppsx",
        "application/vnd.openxmlformats-officedocument.presentationml.slideshow",
    ),
    (
        "ppsm",
        "application/vnd.ms-powerpoint.slideshow.macroEnabled.12",
    ),
    (
        "potx",
        "application/vnd.openxmlformats-officedocument.presentationml.template",
    ),
    (
        "potm",
        "application/vnd.ms-powerpoint.template.macroEnabled.12",
    ),
    (
        "ppam",
        "application/vnd.ms-powerpoint.addin.macroEnabled.12",
    ),
    (
        "sldx",
        "application/vnd.openxmlformats-officedocument.presentationml.slide",
    ),
    (
        "sldm",
        "application/vnd.ms-powerpoint.slide.macroEnabled.12",
    ),
    ("onetoc|onetoc2|onetmp|onepkg", "application/onenote"),
    ("oxps", "application/oxps"),
    ("xps", "application/vnd.ms-xpsdocument"),
    ("odt", "application/vnd.oasis.opendocument.text"),
    ("odp", "application/vnd.oasis.opendocument.presentation"),
    ("ods", "application/vnd.oasis.opendocument.spreadsheet"),
    ("odg", "application/vnd.oasis.opendocument.graphics"),
    ("odc", "application/vnd.oasis.opendocument.chart"),
    ("odb", "application/vnd.oasis.opendocument.database"),
    ("odf", "application/vnd.oasis.opendocument.formula"),
    ("wp|wpd", "application/wordperfect"),
    ("key", "application/vnd.apple.keynote"),
    ("numbers", "application/vnd.apple.numbers"),
    ("pages", "application/vnd.apple.pages"),
];

/// `FileRule::MIME_TYPES`: each type and its extensions.
const SWV_MIME_TYPES: [(&str, &[&str]); 99] = [
    ("application/java", &["class"]),
    ("application/javascript", &["js"]),
    ("application/msword", &["doc"]),
    ("application/octet-stream", &["psd", "xcf"]),
    (
        "application/onenote",
        &["onetoc", "onetoc2", "onetmp", "onepkg"],
    ),
    ("application/oxps", &["oxps"]),
    ("application/pdf", &["pdf"]),
    ("application/rar", &["rar"]),
    ("application/rtf", &["rtf"]),
    ("application/ttaf+xml", &["dfxp"]),
    ("application/vnd.apple.keynote", &["key"]),
    ("application/vnd.apple.numbers", &["numbers"]),
    ("application/vnd.apple.pages", &["pages"]),
    ("application/vnd.ms-access", &["mdb"]),
    ("application/vnd.ms-excel", &["xla", "xls", "xlt", "xlw"]),
    ("application/vnd.ms-excel.addin.macroEnabled.12", &["xlam"]),
    (
        "application/vnd.ms-excel.sheet.binary.macroEnabled.12",
        &["xlsb"],
    ),
    ("application/vnd.ms-excel.sheet.macroEnabled.12", &["xlsm"]),
    (
        "application/vnd.ms-excel.template.macroEnabled.12",
        &["xltm"],
    ),
    ("application/vnd.ms-powerpoint", &["pot", "pps", "ppt"]),
    (
        "application/vnd.ms-powerpoint.addin.macroEnabled.12",
        &["ppam"],
    ),
    (
        "application/vnd.ms-powerpoint.presentation.macroEnabled.12",
        &["pptm"],
    ),
    (
        "application/vnd.ms-powerpoint.slide.macroEnabled.12",
        &["sldm"],
    ),
    (
        "application/vnd.ms-powerpoint.slideshow.macroEnabled.12",
        &["ppsm"],
    ),
    (
        "application/vnd.ms-powerpoint.template.macroEnabled.12",
        &["potm"],
    ),
    ("application/vnd.ms-project", &["mpp"]),
    (
        "application/vnd.ms-word.document.macroEnabled.12",
        &["docm"],
    ),
    (
        "application/vnd.ms-word.template.macroEnabled.12",
        &["dotm"],
    ),
    ("application/vnd.ms-write", &["wri"]),
    ("application/vnd.ms-xpsdocument", &["xps"]),
    ("application/vnd.oasis.opendocument.chart", &["odc"]),
    ("application/vnd.oasis.opendocument.database", &["odb"]),
    ("application/vnd.oasis.opendocument.formula", &["odf"]),
    ("application/vnd.oasis.opendocument.graphics", &["odg"]),
    ("application/vnd.oasis.opendocument.presentation", &["odp"]),
    ("application/vnd.oasis.opendocument.spreadsheet", &["ods"]),
    ("application/vnd.oasis.opendocument.text", &["odt"]),
    (
        "application/vnd.openxmlformats-officedocument.presentationml.presentation",
        &["pptx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.presentationml.slide",
        &["sldx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.presentationml.slideshow",
        &["ppsx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.presentationml.template",
        &["potx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        &["xlsx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.spreadsheetml.template",
        &["xltx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
        &["docx"],
    ),
    (
        "application/vnd.openxmlformats-officedocument.wordprocessingml.template",
        &["dotx"],
    ),
    ("application/wordperfect", &["wp", "wpd"]),
    ("application/x-7z-compressed", &["7z"]),
    ("application/x-gzip", &["gz", "gzip"]),
    ("application/x-msdownload", &["exe"]),
    ("application/x-shockwave-flash", &["swf"]),
    ("application/x-tar", &["tar"]),
    ("application/zip", &["zip"]),
    ("audio/3gpp", &["3gp", "3gpp"]),
    ("audio/3gpp2", &["3g2", "3gp2"]),
    ("audio/aac", &["aac"]),
    ("audio/flac", &["flac"]),
    ("audio/midi", &["mid", "midi"]),
    ("audio/mpeg", &["mp3", "m4a", "m4b"]),
    ("audio/ogg", &["ogg", "oga"]),
    ("audio/wav", &["wav", "x-wav"]),
    ("audio/x-matroska", &["mka"]),
    ("audio/x-ms-wax", &["wax"]),
    ("audio/x-ms-wma", &["wma"]),
    ("audio/x-realaudio", &["ra", "ram"]),
    ("image/avif", &["avif"]),
    ("image/bmp", &["bmp"]),
    ("image/gif", &["gif"]),
    ("image/heic", &["heic"]),
    ("image/heic-sequence", &["heic", "heics"]),
    ("image/heif", &["heic", "heif"]),
    ("image/heif-sequence", &["heic", "heifs"]),
    ("image/jpeg", &["jpg", "jpeg", "jpe"]),
    ("image/png", &["png"]),
    ("image/tiff", &["tiff", "tif"]),
    ("image/webp", &["webp"]),
    ("image/x-icon", &["ico"]),
    ("text/calendar", &["ics"]),
    ("text/css", &["css"]),
    ("text/csv", &["csv"]),
    ("text/html", &["htm", "html"]),
    ("text/plain", &["txt", "asc", "c", "cc", "h", "srt"]),
    ("text/richtext", &["rtx"]),
    ("text/tab-separated-values", &["tsv"]),
    ("text/vtt", &["vtt"]),
    ("video/3gpp", &["3gp", "3gpp"]),
    ("video/3gpp2", &["3g2", "3gp2"]),
    ("video/avi", &["avi"]),
    ("video/divx", &["divx"]),
    ("video/mp4", &["mp4", "m4v"]),
    ("video/mpeg", &["mpeg", "mpg", "mpe"]),
    ("video/ogg", &["ogv"]),
    ("video/quicktime", &["mov", "qt"]),
    ("video/webm", &["webm"]),
    ("video/x-flv", &["flv"]),
    ("video/x-matroska", &["mkv"]),
    ("video/x-ms-asf", &["asf", "asx"]),
    ("video/x-ms-wm", &["wm"]),
    ("video/x-ms-wmv", &["wmv"]),
    ("video/x-ms-wmx", &["wmx"]),
];

/// `%^([a-z]+)/([*]|[a-z0-9.+-]+)$%i`: a type's two parts.
fn mime_parts(mime: &str) -> Option<(&str, &str)> {
    let (main, sub) = mime.split_once('/')?;
    let main_ok = !main.is_empty() && main.bytes().all(|b| b.is_ascii_alphabetic());
    let sub_byte = |b: u8| b.is_ascii_alphanumeric() || b".+-".contains(&b);
    let sub_ok = sub == "*" || !sub.is_empty() && sub.bytes().all(sub_byte);
    (main_ok && sub_ok).then_some((main, sub))
}

/// Whether `wpcf7_convert_mime_to_ext( $mime )` of a type that is no
/// `<type>/*` finds an extension: WordPress has the type.
fn wp_knows(mime: &str) -> bool {
    WP_MIME_TYPES.iter().any(|(_, type_)| *type_ == mime)
}

/// `wpcf7_acceptable_filetypes( $types, 'attr' )` of a form-tag's
/// `filetypes` options: the `accept` attribute.
pub(crate) fn acceptable_filetypes(options: &[String]) -> String {
    let mut types: Vec<String> = Vec::new();
    if options.is_empty() {
        types.extend(["audio/*", "video/*", "image/*"].map(String::from));
    } else {
        let pieces = options.iter().flat_map(|option| {
            let lower = option.to_ascii_lowercase();
            let split = lower.split(|c: char| c == '|' || c == ',' || c.is_ascii_whitespace());
            split.map(String::from).collect::<Vec<String>>()
        });
        for piece in pieces {
            if !types.contains(&piece) {
                types.push(piece);
            }
        }
        types.retain(|kind| crate::text::truthy(kind));
    }
    let accepted = types.into_iter().filter_map(|kind| {
        if !kind.contains('/') {
            return Some(format!(".{}", kind.trim_matches('.')));
        }
        if let Some((main, "*")) = mime_parts(&kind) {
            return ["audio", "video", "image"].contains(&main).then_some(kind);
        }
        wp_knows(&kind).then_some(kind)
    });
    accepted.collect::<Vec<String>>().join(",")
}

/// `FileRule::convertMimeToExt( $mime )`.
fn swv_extensions(mime: &str) -> Vec<&'static str> {
    let Some((main, sub)) = mime_parts(mime) else {
        return Vec::new();
    };
    let prefix = format!("{main}/");
    let lists = SWV_MIME_TYPES.iter().filter(|(type_, _)| match sub {
        "*" => type_.starts_with(&prefix),
        _ => *type_ == mime,
    });
    let mut found: Vec<&'static str> = Vec::new();
    for extension in lists.flat_map(|(_, extensions)| extensions.iter()) {
        if !found.contains(extension) {
            found.push(extension);
        }
    }
    found
}

/// `FileRule::validate()`: each file's name has its suffix from the last
/// period, without case, among the extensions the accepted types give.
pub(crate) fn accepts(accept: &[String], files: &[Upload]) -> bool {
    let mut suffixes: Vec<String> = Vec::new();
    for kind in accept {
        let given = kind.strip_prefix('.').is_some_and(|rest| {
            !rest.is_empty() && rest.bytes().all(|b| b.is_ascii_alphanumeric())
        });
        let found: Vec<String> = match given {
            true => Vec::from([kind.clone()]),
            false => swv_extensions(kind)
                .into_iter()
                .map(|extension| format!(".{}", extension.trim_matches([' ', '.'])))
                .collect(),
        };
        for suffix in found.into_iter().map(|suffix| suffix.to_ascii_lowercase()) {
            if !suffixes.contains(&suffix) {
                suffixes.push(suffix);
            }
        }
    }
    files.iter().all(|file| {
        let at = file.name.rfind('.');
        let suffix = at
            .and_then(|at| file.name.get(at..))
            .map(str::to_ascii_lowercase);
        suffix.is_some_and(|suffix| suffixes.contains(&suffix))
    })
}

/// `MaxFilesizeRule::validate()`: the files' sizes together at most `max`.
pub(crate) fn within(files: &[Upload], max: u64) -> bool {
    let total = files.iter().map(|file| file.size).sum::<i64>();
    i64::try_from(max).is_ok_and(|max| total <= max)
}

/// A file of `$_FILES[ $name ]`, one of a list's when the field is one.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub(crate) struct Upload {
    /// `name`.
    pub(crate) name: String,
    /// `(int) size`.
    pub(crate) size: i64,
    /// `tmp_name`.
    pub(crate) tmp_name: String,
    /// `(int) error`.
    pub(crate) error: i64,
}

/// PHP's `(int)` of a size or an error of `$_FILES`, which the host
/// gives as integers: 0 for anything else.
fn int(value: &Json) -> i64 {
    value.string().parse().unwrap_or(0)
}

/// The files of `$_FILES[ $field ]` with each of `name`, `size`,
/// `tmp_name` and `error` set, each list flattened in its order.
pub(crate) fn uploads(files: &Json, field: &str) -> Vec<Upload> {
    let mut out = Vec::new();
    if let Some(file) = files.get(field) {
        let part = |key: &str| file.get(key);
        walk(
            [part("name"), part("size"), part("tmp_name"), part("error")],
            &mut out,
        );
    }
    out
}

/// One level of the parts of a file, `[n]` names nested as PHP nests them.
type Parts<'a> = [Option<&'a Json>; 4];

/// The value at `key`, the `n`th of a list, of a part.
fn child<'a>(part: Option<&'a Json>, key: &str, n: usize) -> Option<&'a Json> {
    match part? {
        Json::List(items) => items.get(n),
        other => other.get(key),
    }
}

fn walk(parts: Parts<'_>, out: &mut Vec<Upload>) {
    let [name, size, tmp_name, error] = parts;
    let nested: Vec<(String, &Json)> = match name {
        Some(Json::Map(entries)) => entries.iter().map(|(key, v)| (key.clone(), v)).collect(),
        Some(Json::List(items)) => items
            .iter()
            .enumerate()
            .map(|(n, v)| (n.to_string(), v))
            .collect(),
        Some(Json::Null) | None => return,
        Some(name) => {
            // `isset()` of each part.
            let set = [size, tmp_name, error].map(|part| part.filter(|part| **part != Json::Null));
            if let [Some(size), Some(tmp_name), Some(error)] = set {
                out.push(Upload {
                    name: name.string(),
                    size: int(size),
                    tmp_name: tmp_name.string(),
                    error: int(error),
                });
            }
            return;
        }
    };
    for (n, (key, name)) in nested.into_iter().enumerate() {
        let at = |part| child(part, &key, n);
        walk([Some(name), at(size), at(tmp_name), at(error)], out);
    }
}

/// `FormDataTree::getAllFiles( $field )`: the files that came with some
/// bytes, their names stripped of whitespace, as SWV's rules read them.
pub(crate) fn sent(files: &Json, field: &str) -> Vec<Upload> {
    let mut sent = uploads(files, field);
    sent.retain(|file| file.size != 0);
    for file in &mut sent {
        file.name = strip_ws(&file.name).into();
        file.tmp_name = strip_ws(&file.tmp_name).into();
    }
    sent
}

/// Whether the files `$_FILES` (as JSON) holds for `field` pass the `file`
/// and `maxfilesize` rules of a file field with these options, as SWV
/// checks them: the file readers of this module end to end, which the
/// `files` fuzz target runs.
pub fn passes(files: &str, field: &str, options: &[String]) -> bool {
    let files = Json::parse(files).unwrap_or_default();
    let tag = crate::form_tag::FormTag {
        options: options.to_vec(),
        ..Default::default()
    };
    let accept = acceptable_filetypes(&tag.get_options("filetypes", crate::form_tag::Pattern::Any));
    let accept: Vec<String> = accept.split(',').map(String::from).collect();
    let sent = sent(&files, field);
    let limit = tag.get_limit_option();
    accepts(&accept, &sent) && limit.is_some_and(|limit| within(&sent, limit))
}
