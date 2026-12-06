// SPDX-License-Identifier: AGPL-3.0-or-later

//! The checks of the New Draft, Clone and Rewrite and Republish link
//! handlers, in the order `Link_Handler` makes them, and the redirect each
//! sends after the copy is made.

use alloc::format;
use alloc::string::String;

use crate::php::{Unserved, int_of_text};

/// The three actions behind the links.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Action {
    /// `duplicate_post_new_draft`.
    NewDraft,
    /// `duplicate_post_clone`.
    Clone,
    /// `duplicate_post_rewrite`.
    Rewrite,
}

impl Action {
    /// The `action` the link carries, also the start of its nonce's name.
    pub fn name(self) -> &'static str {
        match self {
            Action::NewDraft => "duplicate_post_new_draft",
            Action::Clone => "duplicate_post_clone",
            Action::Rewrite => "duplicate_post_rewrite",
        }
    }
}

/// The request as the handler reads it.
#[derive(Clone, Copy, Debug, Default)]
pub struct Request<'a> {
    /// `current_user_can( 'copy_posts' )`.
    pub can_copy: bool,
    /// `$_GET['post']`, unslashed.
    pub get_post: Option<&'a str>,
    /// `$_POST['post']`, unslashed.
    pub post_post: Option<&'a str>,
    /// `$_REQUEST['action']`.
    pub action: Option<&'a str>,
}

/// What the handler knows of the original once it finds it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Original {
    /// `post_type`.
    pub post_type: String,
    /// `post_status`.
    pub status: String,
    /// `_dp_is_rewrite_republish_copy` is 1.
    pub is_rewrite_copy: bool,
    /// `_dp_has_rewrite_republish_copy` is not empty.
    pub has_rewrite_copy: bool,
}

/// How a handler ends without a copy.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Stop {
    /// `wp_die()` with this text, as `esc_html()` leaves it.
    Die(String),
    /// `check_admin_referer()` failed: the link has expired.
    BadNonce,
}

/// The original to copy once every check has passed.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Approved {
    /// The original's id.
    pub id: i64,
    /// Its type.
    pub post_type: String,
}

fn die(text: &str) -> Stop {
    Stop::Die(text.into())
}

/// The checks of one handler: capability, the post asked for, the nonce
/// of that post, the post's existence and its state. `nonce_ok` is
/// `check_admin_referer()` of the action name and id; `find` is `get_post()`.
pub fn check(
    action: Action,
    request: &Request,
    nonce_ok: &dyn Fn(&str) -> bool,
    find: &dyn Fn(i64) -> Option<Original>,
) -> Result<Approved, Stop> {
    if !request.can_copy {
        return Err(die("Current user is not allowed to copy posts."));
    }
    if request.get_post.is_none()
        && request.post_post.is_none()
        && request.action != Some(action.name())
    {
        return Err(die("No post to duplicate has been supplied!"));
    }
    let asked = request.get_post.or(request.post_post).unwrap_or("0");
    let id = int_of_text(asked);
    if !nonce_ok(&format!("{}_{id}", action.name())) {
        return Err(Stop::BadNonce);
    }
    let Some(original) = find(id) else {
        return Err(Stop::Die(format!(
            "Copy creation failed, could not find original: {id}"
        )));
    };
    match action {
        Action::NewDraft | Action::Clone if original.is_rewrite_copy => {
            return Err(die(
                "You cannot create a copy of a post which is intended for Rewrite &amp; Republish.",
            ));
        }
        Action::Rewrite
            if original.status != "publish"
                || original.is_rewrite_copy
                || original.has_rewrite_copy =>
        {
            return Err(die(
                "You cannot create a copy for Rewrite &amp; Republish if the original is not published or if it already has a copy.",
            ));
        }
        _ => {}
    }
    Ok(Approved {
        id,
        post_type: original.post_type,
    })
}

/// The text `wp_die()` is given when the copy cannot be made.
pub const CREATION_FAILED: &str = "Copy creation failed, could not create a copy.";

/// The referer the Clone handler goes back to.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Referer {
    /// None, or an editor screen (`post.php`, `post-new.php`): the list.
    List,
    /// Any other, whose query arguments the handler rewrites.
    Other,
}

/// The `Location` of the redirect after the copy `new_id`. `admin` is
/// `admin_url()`, ending in a slash.
pub fn redirect(
    action: Action,
    approved: &Approved,
    new_id: u64,
    classic: bool,
    referer: Referer,
    admin: &str,
) -> Result<String, Unserved> {
    let ids = approved.id;
    let editor = format!(
        "{admin}post.php?action=edit&post={new_id}{}",
        if classic { "&classic-editor" } else { "" }
    );
    Ok(match action {
        Action::NewDraft => format!("{editor}&cloned=1&ids={ids}"),
        Action::Rewrite => format!("{editor}&rewriting=1&ids={ids}"),
        Action::Clone => {
            if referer == Referer::Other {
                return Err(Unserved("a referer to send the browser back to"));
            }
            let back = match approved.post_type.as_str() {
                "attachment" => format!("{admin}upload.php?"),
                "" => format!("{admin}edit.php?"),
                post_type => format!("{admin}edit.php?post_type={post_type}&"),
            };
            format!("{back}cloned=1&ids={ids}")
        }
    })
}

#[cfg(test)]
mod tests;
