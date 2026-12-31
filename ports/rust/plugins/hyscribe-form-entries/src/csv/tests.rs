// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{Fake, batch_value, hex_bytes, rows, sha256};

/// `fe_csv_cases()`: form and variant.
const CASES: [(u64, &str); 7] = [
    (7001, ""),
    (7002, ""),
    (7002, "semicolon"),
    (7002, "filter"),
    (7002, "underscore"),
    (7003, ""),
    (7004, ""),
];

/// `fe_bcsv_cases()`: form and variant.
const BATCH_CASES: [(u64, &str); 9] = [
    (7101, ""),
    (7101, "semicolon"),
    (7101, "pipe"),
    (7101, "tab"),
    (7101, "filter"),
    (7101, "underscore"),
    (7102, ""),
    (7102, "tab"),
    (7103, ""),
];

/// No end: the whole export in one request.
const WHOLE: Budget = Budget {
    nanos: u64::MAX,
    bytes: u64::MAX,
};

/// One statement a request.
const ONE: Budget = Budget { nanos: 0, bytes: 0 };

fn token(n: u64) -> String {
    format!("{n:032x}")
}

/// Every request of an export of `form` in `budget`, as a browser follows
/// them: the file's name and bytes and the requests it took, or the
/// first request's other answer.
fn follow(fake: &Fake, form: u64, budget: Budget) -> Result<(String, Vec<u8>, usize), Load> {
    let mut answer = export(fake, form, budget);
    let mut requests = 1;
    let token = match &answer {
        Load::Redirect(location) => location.rsplit("&export=").next().unwrap().to_string(),
        _ => String::new(),
    };
    while let Load::Redirect(_) | Load::Show = answer {
        answer = resume(fake, form, &token, budget);
        requests += 1;
    }
    match answer {
        Load::Serve(path, name) => Ok((name, fake.file(&path).unwrap(), requests)),
        other => Err(other),
    }
}

/// The rest of the export `token`, in `budget`: the file.
fn finish(fake: &Fake, form: u64, token: &str, budget: Budget) -> Vec<u8> {
    loop {
        match resume(fake, form, token, budget) {
            Load::Show => continue,
            Load::Serve(path, _) => return fake.file(&path).unwrap(),
            other => panic!("{other:?}"),
        }
    }
}

fn with_variant(mut fake: Fake, variant: &str) -> Fake {
    fake.variant = variant.into();
    fake.delimiter = match variant {
        "semicolon" => ";",
        "pipe" => "|",
        "tab" => "\t",
        _ => ",",
    }
    .into();
    fake
}

fn php_sha(case: usize) -> String {
    rows("batches.tsv", "bcsv")[case][2].clone()
}

#[test]
fn exports_write_what_php_writes() {
    let cases = rows("csv.tsv", "csv");
    assert_eq!(cases.len(), CASES.len());
    for (case, (form, variant)) in cases.iter().zip(CASES) {
        let fake = with_variant(Fake::new(), variant);
        let php = hex_bytes(&case[1]);
        match follow(&fake, form, STEP) {
            Ok((name, body, requests)) => {
                assert_eq!(name, "cfdb7-2026-12-19.csv");
                assert_eq!(requests, 1, "{}", case[0]);
                assert_eq!(
                    String::from_utf8(body).unwrap(),
                    String::from_utf8(php).unwrap(),
                    "{}",
                    case[0]
                );
            }
            Err(Load::Die(message, title, status)) => {
                assert_eq!([b"\0die:".as_slice(), message.as_bytes()].concat(), php);
                assert_eq!((title.as_str(), status), ("", 500));
            }
            Err(other) => panic!("{other:?}"),
        }
    }
}

/// The batch forms' exports against PHP's, byte for byte (the large one of
/// 20,000 entries by its SHA-256): in the requests a real budget takes,
/// one statement a request, and whole in one request.
#[test]
fn batched_exports_write_what_php_writes() {
    let cases = rows("batches.tsv", "bcsv");
    assert_eq!(cases.len(), BATCH_CASES.len());
    for (case, (form, variant)) in cases.iter().zip(BATCH_CASES) {
        let fake = with_variant(Fake::batches(), variant);
        let budgets: &[Budget] = match form {
            7103 => &[STEP],
            _ => &[STEP, ONE, WHOLE],
        };
        for budget in budgets {
            let (_, body, requests) = follow(&fake, form, *budget).unwrap();
            assert_eq!(body.len().to_string(), case[1], "{form} {variant}");
            assert_eq!(sha256(&body), case[2], "{form} {variant}");
            if case[3] != "-" {
                assert_eq!(body, hex_bytes(&case[3]));
            }
            match (form, *budget) {
                (7103, _) => assert!(requests > 6, "{requests}"),
                (7102, ONE) => assert!(requests > 5, "{requests}"),
                (_, WHOLE) => assert_eq!(requests, 1),
                _ => {}
            }
        }
    }
}

#[test]
fn a_delimiter_of_more_than_one_byte_is_a_fatal_error() {
    let mut fake = Fake::new();
    fake.delimiter = ";;".into();
    assert_eq!(export(&fake, 7002, STEP), admin::fatal());
    fake.delimiter = String::new();
    assert_eq!(export(&fake, 7002, STEP), admin::fatal());
}

#[test]
fn a_newest_entry_that_cannot_be_read_is_a_fatal_error() {
    let fake = Fake::new();
    fake.set_value(109, "s:3:\"abc\";");
    assert_eq!(export(&fake, 7002, STEP), admin::fatal());
}

#[test]
fn a_batch_of_exactly_a_thousand_has_no_empty_heading_after_it() {
    let fake = Fake::new();
    fake.delete(1110);
    let (_, body, _) = follow(&fake, 7003, STEP).unwrap();
    let bom = body.windows(3).filter(|w| *w == [0xEF, 0xBB, 0xBF]).count();
    assert_eq!(bom, 1);
}

#[test]
fn fields_are_quoted_as_fputcsv_quotes_them() {
    let mut out = Vec::new();
    let fields = [
        "a".into(),
        "b c".into(),
        "d\"e".into(),
        "f\tg".into(),
        "h\ri".into(),
        "j|k".into(),
        String::new(),
    ];
    line(&mut out, &fields, b'|');
    assert_eq!(out, b"a|\"b c\"|\"d\"\"e\"|\"f\tg\"|\"h\ri\"|\"j|k\"|\n");
}

#[test]
fn headings_take_out_what_php_takes_out() {
    assert_eq!(heading("form_id"), "Id");
    assert_eq!(heading("form_date"), "Date");
    assert_eq!(heading("your-file_2cfdb7_file"), "File 2");
    assert_eq!(heading("cfdb7_status"), "Status");
}

#[test]
fn only_values_a_spreadsheet_would_run_are_quoted() {
    for start in ["=", "+", "-", "@", ";"] {
        assert_eq!(escape(format!("{start}1")), format!("\"{start}1\""));
    }
    assert_eq!(escape("1=1".into()), "1=1");
}

#[test]
fn a_list_is_joined_and_a_field_named_form_id_wins() {
    let fake = Fake::odd();
    let (_, body, _) = follow(&fake, 7004, STEP).unwrap();
    let body = String::from_utf8(body).unwrap();
    assert_eq!(
        body,
        "\u{feff}Id,Date,Status,Posts,List\nx,\"2026-12-19 10:00:00\",unread,3,\"A, B\"\n"
    );
}

#[test]
fn every_thousand_has_its_own_heading() {
    let fake = Fake::new();
    for n in 0..1000 {
        fake.insert(
            7003,
            &format!("a:1:{{s:4:\"text\";s:1:\"{}\";}}", n % 10),
            "2026-11-20 00:00:00",
        );
    }
    let (_, body, _) = follow(&fake, 7003, STEP).unwrap();
    let bom = body.windows(3).filter(|w| *w == [0xEF, 0xBB, 0xBF]).count();
    assert_eq!(bom, 3);
}

/// The first request of a long export keeps its state and sends the
/// browser on; the next one shows how far it is, with nothing of the
/// entries in the state or the page.
#[test]
fn a_long_export_goes_on_in_the_next_request() {
    let query = "page=cfdb7-list&fid=7103&csv=true&nonce=%25nonce%3Adnonce%25";
    let fake = Fake::batches().at(query);
    let Load::Redirect(location) = export(&fake, 7103, STEP) else {
        panic!("not sent on");
    };
    let token = token(1);
    assert_eq!(
        location,
        format!("/wp-admin/admin.php?{query}&export={token}")
    );
    let state = kept(&fake, &token).unwrap();
    assert_eq!((state.form, state.total, state.user), (7103, 20000, 1));
    assert!(state.written() < state.total);
    let fake = fake.at(&format!("{query}&export={token}"));
    assert_eq!(resume(&fake, 7103, &token, STEP), Load::Show);
    let page = progress(&fake, "cfdb7-list", &token);
    let written = kept(&fake, &token).unwrap().written();
    assert!(
        page.contains(&format!("{written} of 20000 entries written")),
        "{page}"
    );
    assert!(page.contains(&format!(
        "href=\"/wp-admin/admin.php?page=cfdb7-list&amp;fid=7103&amp;csv=true&amp;nonce=%25nonce%3Adnonce%25&amp;export={token}\">Continue"
    )));
    assert!(page.contains("href=\"admin.php?page=cfdb7-list&amp;fid=7103\">Cancel"));
    assert!(page.contains("window.location.replace"));
    assert!(!page.contains("Person"));
    let json = fake.transients.borrow().values().next().unwrap().json();
    assert!(
        !json.contains("Person") && !json.contains("example.test"),
        "{json}"
    );
}

/// Statements go on below the last entry read, so entries that come after
/// the export starts are not in it.
#[test]
fn entries_added_after_the_start_are_left_out() {
    let fake = Fake::batches();
    let Load::Redirect(_) = export(&fake, 7103, STEP) else {
        panic!("not sent on");
    };
    let value = batch_value("large", 1, 1).serialize();
    fake.insert(7103, &value, "2027-01-01 00:00:00");
    let body = finish(&fake, 7103, &token(1), STEP);
    assert_eq!(sha256(&body), php_sha(8));
}

/// A request that wrote and then stopped before keeping the state leaves
/// a file longer than the state says: the export starts over.
#[test]
fn a_file_longer_than_its_state_starts_the_export_over() {
    let fake = Fake::batches();
    let Load::Redirect(_) = export(&fake, 7102, ONE) else {
        panic!("not sent on");
    };
    let token = token(1);
    assert_eq!(resume(&fake, 7102, &token, ONE), Load::Show);
    fake.append(&path(&token), b"left by a request that stopped", false);
    assert_eq!(resume(&fake, 7102, &token, ONE), Load::Show);
    assert_eq!(kept(&fake, &token).unwrap().written(), 0);
    assert_eq!(sha256(&finish(&fake, 7102, &token, WHOLE)), php_sha(6));
}

/// An export nobody takes further is removed when another starts an hour
/// later; a newer one is kept.
#[test]
fn a_cancelled_export_is_removed_an_hour_later() {
    let fake = Fake::batches();
    let Load::Redirect(_) = export(&fake, 7103, STEP) else {
        panic!("not sent on");
    };
    let first = path(&token(1));
    fake.clock.set(fake.clock.get() + 3599);
    let Load::Redirect(_) = export(&fake, 7103, STEP) else {
        panic!("not sent on");
    };
    assert!(fake.file(&first).is_some());
    fake.clock.set(fake.clock.get() + 1);
    follow(&fake, 7001, STEP).unwrap();
    assert!(fake.file(&first).is_none());
    assert!(fake.file(&path(&token(2))).is_some());
}

#[test]
fn a_finished_export_is_sent_once() {
    let fake = Fake::batches();
    let Load::Serve(path, name) = export(&fake, 7101, STEP) else {
        panic!("not sent");
    };
    assert_eq!(
        (path.as_str(), name.as_str()),
        (
            "cfdb7_exports/00000000000000000000000000000001.csv",
            "cfdb7-2026-12-19.csv"
        )
    );
    assert!(fake.transients.borrow().is_empty());
    assert_eq!(resume(&fake, 7101, &token(1), STEP), expired());
}

/// Another user's export, another form's, a token that is not one and a
/// state that is not an export's are not taken further.
#[test]
fn only_the_users_own_export_of_the_form_goes_on() {
    let mut fake = Fake::batches();
    let Load::Redirect(_) = export(&fake, 7102, ONE) else {
        panic!("not sent on");
    };
    let token = token(1);
    assert_eq!(resume(&fake, 7101, &token, ONE), expired());
    for other in ["", "../x", &"A".repeat(32), &"0".repeat(31)] {
        assert_eq!(resume(&fake, 7102, other, STEP), expired());
    }
    let name = format!("cfdb7_export_{token}");
    let state = fake.transients.borrow().get(&name).cloned().unwrap();
    let mut other = state.clone();
    other.set("token", Val::str(&"f".repeat(32)));
    fake.transients.borrow_mut().insert(name.clone(), other);
    assert_eq!(resume(&fake, 7102, &token, STEP), expired());
    fake.transients
        .borrow_mut()
        .insert(name.clone(), Val::str("x"));
    assert_eq!(resume(&fake, 7102, &token, STEP), expired());
    fake.transients.borrow_mut().insert(name, state);
    fake.user = 2;
    assert_eq!(resume(&fake, 7102, &token, STEP), expired());
    assert!(progress(&fake, "cfdb7-list", &token).contains("finished or expired"));
    fake.user = 1;
    assert_eq!(resume(&fake, 7102, &token, ONE), Load::Show);
}

#[test]
fn an_export_that_cannot_be_kept_ends_in_an_error() {
    let mut fake = Fake::batches();
    fake.no_token = true;
    assert_eq!(export(&fake, 7101, STEP), broken());
    fake.no_token = false;
    fake.appends.set(0);
    assert_eq!(export(&fake, 7101, STEP), broken());
    fake.appends.set(u64::MAX);
    fake.refuse_transients = true;
    assert_eq!(export(&fake, 7103, STEP), broken());
}

/// Each append the export makes may be refused: the size check, the
/// start over, a heading and a batch's lines.
#[test]
fn a_file_that_cannot_be_written_ends_the_export() {
    for (allowed, stopped) in [(0, false), (1, false), (2, false), (3, false), (1, true)] {
        let fake = Fake::batches();
        let mut export = start(&fake, 7101).unwrap();
        if stopped {
            fake.append(&path(&export.token), b"x", false);
        }
        fake.appends.set(allowed);
        let answer = loop {
            if let Err(answer) = run(&fake, &mut export, ONE) {
                break answer;
            }
        };
        assert_eq!(answer, broken());
    }
}

/// A statement that fails is tried again with half the rows; one row that
/// cannot be read ends the export.
#[test]
fn a_statement_too_large_is_halved() {
    let fake = Fake::batches();
    fake.too_large.set(7);
    let (_, body, _) = follow(&fake, 7102, WHOLE).unwrap();
    assert_eq!(sha256(&body), php_sha(6));
    let fake = Fake::batches();
    fake.failing.set(100);
    assert_eq!(export(&fake, 7102, STEP), broken());
    let fake = Fake::batches();
    let Load::Redirect(_) = export(&fake, 7102, ONE) else {
        panic!("not sent on");
    };
    let token = token(1);
    while matches!(kept(&fake, &token).unwrap().phase, Phase::Scan { .. }) {
        assert_eq!(resume(&fake, 7102, &token, ONE), Load::Show);
    }
    fake.failing.set(100);
    assert_eq!(resume(&fake, 7102, &token, ONE), broken());
}

#[test]
fn the_state_reads_back_as_kept() {
    let fake = Fake::batches();
    let mut export = start(&fake, 7101).unwrap();
    let kept =
        |export: &Export| Export::from_val(&Val::parse_json(&export.to_val().json()).unwrap());
    assert_eq!(kept(&export).as_ref(), Some(&export));
    while matches!(export.phase, Phase::Scan { .. }) {
        run(&fake, &mut export, ONE).unwrap();
    }
    assert_eq!(kept(&export).as_ref(), Some(&export));
    export.user = u64::MAX;
    let mut val = export.to_val();
    assert_eq!(val.get("user"), Some(&Val::Int(i64::MAX)));
    val.set("phase", Val::str("other"));
    assert_eq!(Export::from_val(&val), None);
    val.set("phase", Val::str("write"));
    assert!(Export::from_val(&val).is_some());
    val.set("keys", Val::Arr(php::list(vec![Val::Null])));
    assert_eq!(Export::from_val(&val), None);
    val.set("keys", Val::Arr(Vec::new()));
    val.set("form", Val::str("7101"));
    assert_eq!(Export::from_val(&val), None);
    assert_eq!(Export::from_val(&Val::Null), None);
}

#[test]
fn a_state_missing_any_field_is_not_kept() {
    let fake = Fake::batches();
    let mut export = start(&fake, 7101).unwrap();
    let without = |val: &Val, name: &str| {
        let entries = val.entries().iter().filter(|(key, _)| key.text() != name);
        Val::Arr(entries.cloned().collect())
    };
    for phase in ["scan", "write"] {
        if phase == "write" {
            while matches!(export.phase, Phase::Scan { .. }) {
                run(&fake, &mut export, ONE).unwrap();
            }
        }
        let val = export.to_val();
        assert!(Export::from_val(&val).is_some());
        for (name, _) in val.entries() {
            let name = name.text();
            assert_eq!(
                Export::from_val(&without(&val, &name)),
                None,
                "{phase} {name}"
            );
        }
        let mut wide = val.clone();
        wide.set("delimiter", Val::Int(256));
        assert_eq!(Export::from_val(&wide), None);
    }
}

#[test]
fn progress_counts_the_lines_written() {
    let fake = Fake::batches();
    let mut export = start(&fake, 7101).unwrap();
    assert_eq!(export.written(), 0);
    run(&fake, &mut export, ONE).unwrap();
    let Phase::Write { written, .. } = &mut export.phase else {
        panic!("{:?}", export.phase);
    };
    assert_eq!(*written, 0);
    *written = 5;
    assert_eq!(export.written(), 5);
}
