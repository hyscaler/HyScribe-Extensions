// SPDX-License-Identifier: AGPL-3.0-or-later

//! WordPress calls the host does not serve yet, by their WordPress names,
//! made here from the calls it serves so the port is checked against PHP's
//! rows. Not called on a site ([`SERVED`]) until the host makes them itself.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, options, roles};

use crate::json::{Parsed, parse};

/// Whether the host serves these calls.
pub(crate) const SERVED: bool = false;

/// `add_role( $role, $display_name, get_role( $copy_from )->capabilities )`,
/// whose copy the host makes, so the manifest names none of core's capabilities.
pub(crate) fn add_role(role: &str, display_name: &str, copy_from: &str) -> Result<bool, SdkError> {
    let caps = roles::get(copy_from)?.unwrap_or_default();
    let caps: Vec<(&str, bool)> = caps.iter().map(|(cap, on)| (cap.as_str(), *on)).collect();
    roles::add(role, display_name, &caps)
}

/// `get_role( $role )->add_cap( $cap, $grant )` of one of the core
/// capabilities the host lets a plugin give its own roles.
pub(crate) fn add_cap(role: &str, cap: &str, grant: bool) -> Result<bool, SdkError> {
    roles::add_cap(role, cap, grant)
}

/// `get_role( $role )->add_cap( $cap, $grant )` with `copy_from`'s grant of
/// each capability the two share: false for no such role.
pub(crate) fn sync_role(role: &str, copy_from: &str) -> Result<bool, SdkError> {
    let found = roles::get(role).and_then(|held| roles::get(copy_from).map(|from| (held, from)));
    let (Some(held), from) = found? else {
        return Ok(false);
    };
    for (cap, grant) in from.unwrap_or_default() {
        if held.iter().any(|(own, _)| *own == cap) {
            roles::add_cap(role, &cap, grant)?;
        }
    }
    Ok(true)
}

/// `register_uninstall_hook( $file, $callback )` for the file the plugin
/// stands in for: `uninstall_plugins` names its callback.
pub(crate) fn register_uninstall_hook(file: &str, callback: &str) -> Result<(), SdkError> {
    const NAME: &str = "uninstall_plugins";
    // An empty array crosses as `[]`; what is not an array is taken as empty.
    let held = match options::get(NAME)? {
        Some(Value::Json(json)) => parse(&json).unwrap_or(Parsed::Null).entries(),
        _ => Vec::new(),
    };
    let mut held = Parsed::Map(held);
    let callback = Parsed::Str(String::from(callback));
    if held.get(file) == Some(&callback) {
        return Ok(());
    }
    held.set(file, callback);
    options::set(NAME, &Value::Json(held.encode()), None).map(|_| ())
}
