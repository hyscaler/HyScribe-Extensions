// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Integration page (`admin/integration.php`) without services: they talk to
//! outside services and are not ported, so Contact Form 7 adds no menu item for it.

use alloc::string::String;

use hyscribe_sdk::format::esc_html;
use hyscribe_sdk::i18n::translate;

use super::kses;
use super::{Here, Site, notices, request};
use crate::formatter::Formatter;
use crate::text::Att;

/// The page; a request whose URL has an argument with brackets is refused.
pub fn page(site: &dyn Site) -> Result<String, String> {
    let here = Here::new(site)?;
    let mut f = Formatter::with(kses::ACTION_FORM);
    let atts = [
        ("class", Att::text("wrap")),
        ("id", Att::text("wpcf7-integration")),
    ];
    f.start("div", &atts);
    f.start("h1", &[]);
    f.append_preformatted(&esc_html(&translate("Integration with External API")));
    f.end_tag("h1");
    f.start("p", &[]);
    let text = translate(
        "You can expand the possibilities of your contact forms by integrating them with external services. For details, see <a href=\"%s\">Integration with external APIs</a>.",
    );
    f.append_preformatted(&text.replace(
        "%s",
        "https://contactform7.com/integration-with-external-apis/",
    ));
    f.end_tag("p");
    let action = request(site, "action");
    f.call(&notices(site, &here, "wpcf7-integration", &action, None));
    Ok(f.print())
}

#[cfg(test)]
mod tests;
