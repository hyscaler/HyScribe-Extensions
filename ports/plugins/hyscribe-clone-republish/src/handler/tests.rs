// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::copy::{Refusal, Source, User, clone_plan};
use crate::settings::tests::{settings, site};
use crate::testing::{flag, rows, text};

const GOLDEN: &str = include_str!("../../tests/golden/handler.tsv");

const SOURCE: i64 = 5;
const NEW: u64 = 900;

fn action_of(name: &str) -> Action {
    match name {
        "new_draft" => Action::NewDraft,
        "clone" => Action::Clone,
        _ => Action::Rewrite,
    }
}

/// What the handler answers for a request of the golden file, in the form
/// the oracle prints it.
fn outcome(case: &crate::json::Json) -> String {
    let action = action_of(text(case, "action"));
    let wire = format!("duplicate_post_{}", text(case, "action"));
    let (nonce, kind) = (text(case, "nonce"), text(case, "kind"));
    let id = match kind {
        "missing" => 999_999,
        "negative" => -5,
        _ => SOURCE,
    };
    let id_text = format!("{id}");
    let asked = format!("{id}abc");
    let post_param = id_text.as_str();
    let request = Request {
        can_copy: flag(case.get("caps").unwrap(), "copy_posts"),
        get_post: match kind {
            "no-param" | "action-only" | "post-param" => None,
            "text-id" => Some(asked.as_str()),
            _ => Some(post_param),
        },
        post_post: (kind == "post-param").then_some(post_param),
        action: Some(wire.as_str()),
    };
    let nonce_ok = |name: &str| nonce == "valid" && name == format!("{wire}_{id}");
    let find = |_: i64| {
        (kind != "missing" && kind != "negative").then(|| Original {
            post_type: match kind {
                "page" | "attachment" | "book" => kind.into(),
                _ => "post".into(),
            },
            status: match kind {
                "draft" => "draft".into(),
                "attachment" => "inherit".into(),
                _ => "publish".into(),
            },
            is_rewrite_copy: kind == "rr-copy",
            has_rewrite_copy: kind == "has-copy",
        })
    };
    let approved = match check(action, &request, &nonce_ok, &find) {
        Ok(approved) => approved,
        Err(Stop::BadNonce) => return "die:nonce".into(),
        Err(Stop::Die(message)) => {
            return format!("die:{}", message.replace(&format!(": {id}"), ": {id}"));
        }
    };
    if action != Action::Rewrite {
        let source = Source {
            post_type: approved.post_type.clone(),
            ..Source::default()
        };
        let map = site(&[]);
        if let Err(Refusal::NotEnabled(_)) =
            clone_plan(&settings(&map).unwrap(), &source, "", 0, &User::default())
        {
            let message = clone_plan(&settings(&map).unwrap(), &source, "", 0, &User::default())
                .unwrap_err()
                .message();
            return format!("die:{}", message.unwrap());
        }
    }
    let referer = if kind == "referer-list" {
        Referer::Other
    } else {
        Referer::List
    };
    match redirect(
        action,
        &approved,
        NEW,
        kind == "classic",
        referer,
        "{admin}",
    ) {
        Ok(location) => format!("redirect:{location}")
            .replace(&format!("post={NEW}"), "post={new}")
            .replace("ids=5", "ids={source}"),
        Err(_) => "not followed".into(),
    }
}

#[test]
fn handlers_decide_as_php_does() {
    let mut rows_seen = 0;
    for (name, case) in rows(GOLDEN) {
        let ours = outcome(&case);
        let php = text(&case, "outcome");
        if ours == "not followed" {
            assert!(name == "clone-referer-list", "{name}");
        } else {
            assert_eq!(ours, php, "{name}");
        }
        rows_seen += 1;
    }
    assert_eq!(rows_seen, 93);
}

#[test]
fn creation_failure_has_its_text() {
    assert_eq!(
        CREATION_FAILED,
        "Copy creation failed, could not create a copy."
    );
}

#[test]
fn a_post_type_with_no_name_goes_back_to_the_plain_list() {
    let approved = Approved {
        id: 3,
        post_type: String::new(),
    };
    let location = redirect(Action::Clone, &approved, 9, false, Referer::List, "/a/").unwrap();
    assert_eq!(location, "/a/edit.php?cloned=1&ids=3");
}

#[test]
fn a_request_with_no_post_and_no_matching_action_is_refused() {
    let request = Request {
        can_copy: true,
        get_post: None,
        post_post: None,
        action: None,
    };
    let stop = check(Action::Clone, &request, &|_| true, &|_| None).unwrap_err();
    assert_eq!(stop, die("No post to duplicate has been supplied!"));
}
