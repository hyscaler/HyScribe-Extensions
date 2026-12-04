// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::Unsupported;
use crate::golden::{bytes, rows};
use crate::regex::RedRegex;

/// PHP's `Red_Regex` over `reference/regex-patterns.list` and generated
/// patterns, `reference/regex-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/regex.tsv");

#[test]
fn matches_and_replaces_as_php() {
    let (mut answered, mut invalid, mut unsupported) = (0, 0, 0);
    for row in rows(GOLDEN) {
        let [
            pattern,
            case,
            subject,
            replacement,
            compiled,
            matched,
            replaced,
        ] = row[..]
        else {
            panic!("{row:?}");
        };
        let (pattern, subject, replacement) = (bytes(pattern), bytes(subject), bytes(replacement));
        let case = case == "1";
        let decoded = crate::php::rawurldecode(&pattern);
        match Regex::redirection(&decoded, case) {
            Err(Error::Unsupported) => {
                unsupported += 1;
                assert!(RedRegex::new(&pattern, case).is_err());
                continue;
            }
            Err(Error::Invalid) => {
                invalid += 1;
                assert_eq!(compiled, "error", "{row:?}");
            }
            Ok(_) => {
                answered += 1;
                assert_eq!(compiled, "ok", "{row:?}");
            }
        }
        let regex = RedRegex::new(&pattern, case).unwrap();
        assert_eq!(regex.is_match(&subject), matched == "1", "{row:?}");
        if matched == "1" {
            let ours = regex.replace(&replacement, &subject);
            assert_eq!(
                ours,
                bytes(replaced),
                "{row:?}: {}",
                String::from_utf8_lossy(&ours)
            );
        }
    }
    eprintln!("regex: {answered} answered, {invalid} invalid, {unsupported} unsupported");
    // Pinned: a pattern moving between the three would go unchecked.
    assert_eq!((answered, invalid, unsupported), (8031, 7677, 1377));
}

#[test]
fn an_invalid_pattern_leaves_the_target() {
    let invalid = RedRegex::new(b"(", false).unwrap();
    assert_eq!(invalid.replace(b"x", b"/a b"), b"/a b");
    assert!(!invalid.is_match(b"("));
    assert_eq!(RedRegex::new(b"(?=a)", false).err(), Some(Unsupported));
}

#[test]
fn bounds_the_program() {
    let literal = |n: usize| vec![b'a'; n];
    assert!(Regex::redirection(&literal(MAX_PROGRAM - 3), false).is_ok());
    for n in [MAX_PROGRAM - 2, MAX_PROGRAM - 1, MAX_PROGRAM + 5] {
        assert_eq!(
            Regex::redirection(&literal(n), false).err(),
            Some(Error::Unsupported)
        );
    }
    for pattern in [
        &b"(?:ab){3000}"[..],
        b"a{0,5000}",
        b"(a|b){5000,}",
        b"[ab]{2,6000}?",
    ] {
        assert_eq!(
            Regex::redirection(pattern, false).err(),
            Some(Error::Unsupported),
            "{pattern:?}"
        );
    }
    let deep = format!("{}a{}", "(".repeat(201), ")".repeat(201));
    assert_eq!(
        Regex::redirection(deep.as_bytes(), false).err(),
        Some(Error::Unsupported)
    );
}

#[test]
fn reads_replacements_as_php() {
    let regex = Regex::redirection(b"(b)(c)?", false).unwrap();
    assert_eq!(
        regex.replace(b"<$1|$2|${1}|${1x|$", b"abc"),
        b"a<b|c|b|${1x|$"
    );
    assert_eq!(regex.replace(b"\\", b"b"), b"\\");
    assert_eq!(regex.replace(b"$3$12\\$1\\\\1", b"b"), b"$1\\1");
}

/// Patterns the corpus does not reach, with what PCRE2 says of each:
/// refused (`Invalid`) or compiled (`Unsupported` here).
#[test]
fn classifies_the_rest_of_the_syntax() {
    let invalid = [
        &b"a{70000,}"[..],
        b"a{1,70000}",
        b"(?P<1a>x)",
        b"(?'1a'x)",
        b"[\\Qab",
        b"[a-",
        b"[a-[]",
        b"[a-\\i]",
        b"[a\\",
        b"[\\B]",
        b"[\\R]",
        b"\\oa",
        b"[[:x:]]",
        b"[a-[:x:]]",
        b"[[:x",
        b"a\\1",
    ];
    for pattern in invalid {
        assert_eq!(
            Regex::redirection(pattern, false).err(),
            Some(Error::Invalid),
            "{pattern:?}"
        );
    }
    let unsupported = [
        &b"(?<abcdefghijklmnopqrstuvwxyzabcdefg>x)"[..],
        b"(?<a-b>x)",
        b"[a-\\Qbc\\E]",
        b"[a-\\Q",
        b"[a-\\E]",
        b"[a-\\A]",
        b"[[:alpha]]",
        b"\\N{2}",
        b"\\12",
        b"\\x{4g}",
        b"\\o{12",
    ];
    for pattern in unsupported {
        assert_eq!(
            Regex::redirection(pattern, false).err(),
            Some(Error::Unsupported),
            "{pattern:?}"
        );
    }
    let classes: [(&[u8], &[u8], &[u8]); 12] = [
        (b"[!-[]+", b"x!A[", b"!A["),
        (b"[\\1x]+", b"a\x01x", b"\x01x"),
        (b"[[:alnum:]]+", b"-a1-", b"a1"),
        (b"[[:space:]]+", b"a \x0bb", b" \x0b"),
        (b"[[:punct:]]+", b"a!-b", b"!-"),
        (b"[[:print:]]+", b"\x01a b\x7f", b"a b"),
        (b"[[:graph:]]+", b" a! ", b"a!"),
        (b"[[:cntrl:]]+", b"a\x01\x7fb", b"\x01\x7f"),
        (b"[[:blank:]]+", b"a \tb", b" \t"),
        (b"[[:ascii:]]+", b"\xffab\xff", b"ab"),
        (b"[[:xdigit:]]+", b"xaF9g", b"aF9"),
        (b"[[:^xdigit:]]+", b"axyz9", b"xyz"),
    ];
    for (pattern, subject, found) in classes {
        let regex = Regex::redirection(pattern, false).unwrap();
        let mut marked = b"<".to_vec();
        marked.extend_from_slice(found);
        marked.push(b'>');
        let replaced = regex.replace(b"<$0>", subject);
        assert!(
            replaced
                .windows(marked.len())
                .any(|w| w == marked.as_slice()),
            "{pattern:?}"
        );
    }
}

#[test]
fn finds_matches_after_failed_starts() {
    let regex = Regex::redirection(b"\\bb", false).unwrap();
    assert!(regex.is_match(b"a b"));
    assert!(!regex.is_match(b"ab"));
}

#[test]
fn runs_hostile_patterns_in_linear_time() {
    // Each would backtrack exponentially; the VM keeps one thread a state.
    let mut subject = vec![b'a'; 20_000];
    subject.push(b'!');
    for pattern in [&b"(a|a)*b"[..], b"(a+)+b", b"(?:a|aa)+$"] {
        let regex = Regex::redirection(pattern, false).unwrap();
        assert!(!regex.is_match(&subject), "{pattern:?}");
        assert_eq!(regex.replace(b"x", &subject), subject);
    }
}

#[test]
fn reads_two_digit_references() {
    let regex = Regex::redirection(b"(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)(k)(l)", false).unwrap();
    assert_eq!(
        regex.replace(b"$12-${11}-\\10-$13", b"abcdefghijkl"),
        b"l-k-j-"
    );
}

#[test]
fn ends_a_range_at_a_quoted_byte() {
    let regex = Regex::redirection(b"^[a-\\Qc\\E]x", false).unwrap();
    assert!(regex.is_match(b"bx"));
    assert!(!regex.is_match(b"Qx"));
}
