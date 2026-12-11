// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings' reading and the migration's branches, beside the golden
//! rows of `src/tests.rs`.

use super::*;
use crate::Value as Stored;

fn json(text: &str) -> Fields {
    Fields::parse(text).unwrap()
}

#[test]
fn a_stored_option_is_none_only_where_php_reads_false() {
    assert_eq!(stored(None), None);
    assert_eq!(stored(Some(&Stored::Null)), None);
    assert_eq!(stored(Some(&Stored::Bool(false))), None);
    let object = Stored::Json(r#"{"options":"a"}"#.into());
    assert_eq!(stored(Some(&object)), Some(json(r#"{"options":"a"}"#)));
    for other in [
        Stored::Json("[]".into()),
        Stored::Json("{".into()),
        Stored::Text("text".into()),
        Stored::Int(1),
        Stored::Bool(true),
    ] {
        assert_eq!(stored(Some(&other)), Some(Fields::default()), "{other:?}");
    }
}

#[test]
fn a_list_is_empty_for_a_blank_missing_or_non_text_value() {
    let map = json(r#"{"a":"x,,y","b":"","c":"0","d":1}"#);
    assert_eq!(list(&map, "a"), ["x", "", "y"]);
    for key in ["b", "c", "d", "missing"] {
        assert!(list(&map, key).is_empty(), "{key}");
    }
}

#[test]
fn load_fills_the_toolbars_and_missing_options_with_defaults() {
    let loaded = Settings::load(None, None);
    assert_eq!(loaded.user, default_user());
    assert_eq!(loaded.admin, default_admin());
    let loaded = Settings::load(
        Some(json(r#"{"toolbar_1":"0","toolbar_2":"bold"}"#)),
        Some(Fields::default()),
    );
    assert_eq!(
        loaded.user.raw("toolbar_1"),
        default_user().raw("toolbar_1")
    );
    assert_eq!(
        loaded.user.raw("toolbar_classic_block"),
        default_user().raw("toolbar_classic_block")
    );
    assert_eq!(loaded.user.text("toolbar_2").as_deref(), Some("bold"));
    assert!(loaded.admin.is_empty());
}

#[test]
fn the_version_is_the_integer_php_casts() {
    let text = |t: &str| version_of(Some(&Stored::Text(t.into())));
    assert_eq!(version_of(None), 0);
    assert_eq!(version_of(Some(&Stored::Int(4500))), 4500);
    assert_eq!(version_of(Some(&Stored::Bool(true))), 0);
    assert_eq!(text("5100abc"), 5100);
    assert_eq!(text("  -12"), -12);
    assert_eq!(text("+7"), 7);
    assert_eq!(text("-"), 0);
    assert_eq!(text("abc"), 0);
    assert_eq!(text(""), 0);
}

#[test]
fn an_old_version_migrates_over_missing_settings() {
    assert_eq!(migrate(VERSION, None, None), Migration::Current);
    assert_eq!(migrate(0, None, None), Migration::Fresh);
    let Migration::Update { admin, user } = migrate(4500, None, None) else {
        panic!("update");
    };
    assert_eq!(
        user,
        Some(json(r#"{"options":"menubar_block,merge_toolbars"}"#))
    );
    assert_eq!(
        admin,
        Some(json(
            r#"{"options":"hybrid_mode,classic_paragraph_block,table_resize_bars,table_grid,table_tab_navigation,table_advtab"}"#
        ))
    );
    // From 5.2 on, a missing array stays unwritten.
    assert_eq!(
        migrate(51000, None, None),
        Migration::Update {
            admin: None,
            user: None
        }
    );
}
