// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{bytes, escape, rows};

/// PHP's URL models, `reference/url-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/url.tsv");

fn flags(name: &str) -> Flags {
    let modes = ["exactorder", "exact", "ignore", "pass"];
    let mode = modes
        .into_iter()
        .find(|mode| name.starts_with(mode))
        .unwrap();
    let rest = name.strip_prefix(mode).unwrap();
    let mut json = Map::new();
    json.insert("flag_query".into(), Value::String(mode.into()));
    json.insert("flag_case".into(), Value::Bool(rest.contains('c')));
    json.insert("flag_trailing".into(), Value::Bool(rest.contains('t')));
    let mut flags = Flags::default();
    flags.set(&json);
    flags
}

#[test]
fn reads_urls_as_php() {
    let (mut urls, mut matches, mut targets, mut unsupported) = (0, 0, 0, 0);
    for row in rows(GOLDEN) {
        match row[0] {
            "url" => {
                let url = bytes(row[1]);
                let path = Path::new(&url);
                assert_eq!(escape(path.get()), row[2], "{row:?}");
                assert_eq!(escape(&path.without_trailing_slash()), row[3], "{row:?}");
                assert_eq!(escape(&match_url(&url)), row[4], "{row:?}");
                match match_url_with_params(&url) {
                    Ok(with) => assert_eq!(escape(&with), row[5], "{row:?}"),
                    Err(Unsupported) => unsupported += 1,
                }
                let request = Request::new(&url);
                assert_eq!(escape(&request.original), row[6], "{row:?}");
                assert_eq!(escape(&request.decoded), row[7], "{row:?}");
                assert_eq!(request.is_valid(), row[8] == "1");
                urls += 1;
            }
            "match" => {
                let found = is_match(&bytes(row[1]), &bytes(row[2]), &flags(row[3]));
                assert_eq!(found, row[4] == "1", "{row:?}");
                matches += 1;
            }
            _ => {
                match add_to_target(&bytes(row[1]), &bytes(row[2]), &flags(row[3])) {
                    Ok(target) => assert_eq!(escape(&target), row[4], "{row:?}"),
                    Err(Unsupported) => unsupported += 1,
                }
                targets += 1;
            }
        }
    }
    eprintln!("url: {urls} urls, {matches} matches, {targets} targets, {unsupported} unsupported");
    assert_eq!(
        (urls, matches, targets, unsupported),
        (1561, 6056, 6028, 254)
    );
}

#[test]
fn protects_the_rest_api() {
    let request = Request::new(b"/wp-json/wp/v2/posts");
    assert!(request.is_protected(b"http://example.org/wp-json/"));
    assert!(!request.is_protected(b"http://example.org/index.php?rest_route=/"));
    assert!(!request.is_protected(b"http://example.org"));
    assert!(
        Request::new(b"/index.php?rest_route=/x")
            .is_protected(b"https://example.org/index.php?rest_route=/#x")
    );
}

#[test]
fn leaves_unknown_fragments_unanswered() {
    let mut query = Array::default();
    query.set(Key::of(b"a"), Val::Str(b"1".to_vec()));
    assert_eq!(build_url(b"page#x", &query), Err(Unsupported));
    assert_eq!(build_url(b"http://h:80/#x", &query), Err(Unsupported));
    assert_eq!(
        build_url(b"/p#x\x01", &query),
        Ok(b"/p#x\x01?a=1#x_".to_vec())
    );
    assert_eq!(
        build_url(b"https://h.test/p?b#", &query),
        Ok(b"https://h.test/p?b&a=1#".to_vec())
    );
}

#[test]
fn keeps_flags_without_values() {
    let mut flags = Flags {
        query: QueryMode::Pass,
        case: true,
        trailing: true,
        regex: false,
    };
    flags.set(&Map::new());
    assert_eq!(flags.query, QueryMode::Pass);
    let mut json = Map::new();
    json.insert("flag_query".into(), Value::String("other".into()));
    json.insert("flag_regex".into(), Value::Bool(false));
    flags.set(&json);
    assert_eq!((flags.query, flags.regex), (QueryMode::Pass, false));
}
