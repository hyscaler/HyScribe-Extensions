// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, pages};

#[test]
fn the_shell_is_php_s_up_to_its_services() {
    let case = pages()
        .into_iter()
        .find(|case| case.name == "integration")
        .unwrap();
    let printed = page(&Golden::new(&case)).unwrap();
    let shell = printed.strip_suffix("\n</div>").unwrap();
    let services = case.answer.find("<div class=\"card\"").unwrap();
    assert_eq!(shell, case.answer.get(..services).unwrap());
}
