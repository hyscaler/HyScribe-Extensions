// SPDX-License-Identifier: AGPL-3.0-or-later

//! The options and post meta the theme reads, each asked of the host once in
//! a front end request, as PHP answers a repeated `get_option()` from its
//! options cache. HyScribe runs each extension read as a database action of
//! its own, and the theme's callbacks read the same settings again and again.
//! Admin, Ajax and cron requests, which may change them, read through.

use alloc::collections::BTreeMap;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{ObjectKind, SdkError, Value, context, meta, options};

#[derive(Clone, PartialEq, Eq, PartialOrd, Ord)]
enum Key {
    Option(String),
    PostMeta(u64, String),
}

#[derive(Clone)]
enum Kept {
    Option(Option<Value>),
    Meta(Vec<Value>),
}

/// Whether this request keeps its reads, decided at the first read.
enum Memo {
    Undecided,
    Off,
    On(BTreeMap<Key, Kept>),
}

// A component instance answers one request on one thread, so the lock is
// never contended; it is held only between host calls, never across one.
#[cfg(not(test))]
static MEMO: spin::Mutex<Memo> = spin::Mutex::new(Memo::Undecided);

#[cfg(not(test))]
fn with<T>(f: impl FnOnce(&mut Memo) -> T) -> T {
    f(&mut MEMO.lock())
}

// Tests share a thread between pages, so a test turns keeping on itself.
#[cfg(test)]
std::thread_local! {
    static MEMO: core::cell::RefCell<Memo> = const { core::cell::RefCell::new(Memo::Off) };
    static ASKED: core::cell::Cell<u32> = const { core::cell::Cell::new(0) };
}

#[cfg(test)]
fn with<T>(f: impl FnOnce(&mut Memo) -> T) -> T {
    MEMO.with(|memo| f(&mut memo.borrow_mut()))
}

/// Starts a request as the component does: keeping undecided.
#[cfg(test)]
pub(crate) fn start() {
    with(|memo| *memo = Memo::Undecided);
    ASKED.with(|asked| asked.set(0));
}

/// The reads asked of the host since [`start`].
#[cfg(test)]
pub(crate) fn asked() -> u32 {
    ASKED.with(core::cell::Cell::get)
}

fn asking() {
    #[cfg(test)]
    ASKED.with(|asked| asked.set(asked.get() + 1));
}

fn keeping() -> bool {
    let decided = with(|memo| match memo {
        Memo::Undecided => None,
        Memo::Off => Some(false),
        Memo::On(_) => Some(true),
    });
    if let Some(on) = decided {
        return on;
    }
    let tags = ["is_admin", "wp_doing_ajax", "wp_doing_cron"];
    let on = !tags.iter().any(|tag| context::is(tag, &[]).unwrap_or(true));
    with(|memo| {
        *memo = if on {
            Memo::On(BTreeMap::new())
        } else {
            Memo::Off
        }
    });
    on
}

fn kept(key: &Key) -> Option<Kept> {
    if !keeping() {
        return None;
    }
    with(|memo| match memo {
        Memo::On(map) => map.get(key).cloned(),
        _ => None,
    })
}

fn keep(key: Key, value: Kept) {
    with(|memo| {
        if let Memo::On(map) = memo {
            map.insert(key, value);
        }
    });
}

/// `get_option( $name )`: none where it is unset.
pub(crate) fn option(name: &str) -> Result<Option<Value>, SdkError> {
    let key = Key::Option(name.to_string());
    if let Some(Kept::Option(value)) = kept(&key) {
        return Ok(value);
    }
    asking();
    let value = options::get(name)?;
    keep(key, Kept::Option(value.clone()));
    Ok(value)
}

/// `update_option( $name, $value, $autoload )`, whose value later reads see.
pub(crate) fn set_option(
    name: &str,
    value: &Value,
    autoload: Option<bool>,
) -> Result<bool, SdkError> {
    with(|memo| {
        if let Memo::On(map) = memo {
            map.remove(&Key::Option(name.to_string()));
        }
    });
    options::set(name, value, autoload)
}

/// `get_post_meta( $id, $key )`: every value of the key.
pub(crate) fn post_meta(id: u64, key: &str) -> Result<Vec<Value>, SdkError> {
    let at = Key::PostMeta(id, key.to_string());
    if let Some(Kept::Meta(values)) = kept(&at) {
        return Ok(values);
    }
    asking();
    let values = meta::get(ObjectKind::Post, id, key)?;
    keep(at, Kept::Meta(values.clone()));
    Ok(values)
}
