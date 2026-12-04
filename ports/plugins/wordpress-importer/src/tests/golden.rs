// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against PHP's goldens (reference/golden.sh): for each case of
//! reference/cases.list, what PHP's readers make of the file, and every
//! WordPress call PHP's import made, replayed with PHP's answers.

use std::fs;
use std::path::PathBuf;

use super::support::{self, Replay, dump, sha256};
use crate::import::{self, AuthorForm, Options};
use crate::wxr::{self, Error};

/// Files PHP decodes from the encoding they declare, which the port refuses.
const ENCODINGS: [&str; 2] = ["latin1", "latin1-ascii"];

fn port() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
}

struct Case {
    name: String,
    file: PathBuf,
    fetch: bool,
    form: Option<Vec<AuthorForm>>,
}

fn cases() -> Vec<Case> {
    let list = fs::read_to_string(port().join("reference/cases.list")).unwrap();
    list.lines()
        .filter(|line| !line.starts_with('#'))
        .map(|line| {
            let fields: Vec<&str> = line.split('\t').collect();
            let file = match fields[1].strip_prefix("ttd/") {
                Some(name) => port().join("tests/ttd").join(name),
                None => port().join("reference/corpus").join(fields[1]),
            };
            Case {
                name: fields[0].to_string(),
                file,
                fetch: fields[2] == "1",
                form: (fields[3] != "-").then(|| support::form(fields[3])),
            }
        })
        .collect()
}

/// What the port reads, as PHP's dump prints it.
fn parsed(bytes: &[u8]) -> String {
    match wxr::parse(bytes) {
        Ok(wxr) => format!("simplexml\tok\n{}", dump(&wxr)),
        Err(Error::NotWxr) => "simplexml\tWXR_parse_error\nerror\tWXR_parse_error\n".to_string(),
        Err(e) => format!("refused\t{e:?}\n"),
    }
}

/// Lossy: PHP's fallback reader dumps an invalid UTF-8 file's raw bytes.
fn golden(name: &str) -> String {
    let bytes = fs::read(port().join("tests/golden").join(name)).unwrap();
    String::from_utf8_lossy(&bytes).into_owned()
}

#[test]
fn reads_and_imports_as_php_does() {
    let mut ran = 0;
    for case in cases() {
        let Ok(bytes) = fs::read(&case.file) else {
            assert!(
                case.file.starts_with(port().join("tests/ttd")),
                "{}",
                case.name
            );
            eprintln!("{}: reference/fetch-ttd.sh first", case.name);
            continue;
        };
        let hashed = case.file.starts_with(port().join("tests/ttd"));
        let ours = parsed(&bytes);
        if hashed {
            let sums = golden(&format!("{}.sha256", case.name));
            let want = format!("{}  {}.parse.tsv", sha256(&ours), case.name);
            assert!(
                sums.lines().any(|l| l == want),
                "{}: the reading differs",
                case.name
            );
        } else {
            let php = golden(&format!("{}.parse.tsv", case.name));
            if ENCODINGS.contains(&case.name.as_str()) {
                assert_eq!(ours, "refused\tXml\n", "{}", case.name);
                assert!(php.starts_with("simplexml\tok\n"), "{}: {php}", case.name);
            } else if ours == "refused\tXml\n" {
                let failed =
                    php.starts_with("simplexml\tSimpleXML_parse_error\n") || php == "fatal\n";
                assert!(failed, "{}: {php}", case.name);
            } else {
                assert_eq!(ours, php, "{}", case.name);
            }
        }
        let Some(form) = case.form else {
            ran += 1;
            continue;
        };
        let wxr = wxr::parse(&bytes).unwrap();
        let options = Options {
            fetch_attachments: case.fetch,
            rewrite_urls: false,
            create_users: true,
        };
        let mut replay = if hashed {
            Replay::answers(&golden(&format!("{}.answers.tsv", case.name)))
        } else {
            Replay::calls(&golden(&format!("{}.trace.tsv", case.name)))
        };
        import::import(&mut replay, &wxr, &options, &form).unwrap();
        let trace = replay.finish(&case.name);
        if hashed {
            let sums = golden(&format!("{}.sha256", case.name));
            let want = format!("{}  {}.trace.tsv", sha256(&trace), case.name);
            assert!(
                sums.lines().any(|l| l == want),
                "{}: the calls differ",
                case.name
            );
        }
        ran += 1;
    }
    assert!(ran >= 30, "{ran} cases ran");
}
