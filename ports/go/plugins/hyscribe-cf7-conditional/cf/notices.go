// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

// CF7MaxVersion is WPCF7CF_CF7_MAX_VERSION, the Contact Form 7 version the
// original is tested with.
const CF7MaxVersion = "6.2.7"

const (
	pluginName = `<strong>Conditional Fields for Contact Form 7</strong>`
	cf7Zip     = `https://downloads.wordpress.org/plugin/contact-form-7.` + CF7MaxVersion + `.zip`
	updateID   = "update-cf7-" + CF7MaxVersion
)

// Notices is the original's admin_notices callback, for a user who may
// update plugins or not and Contact Form 7 active or not: without it the
// notice to install it, and with it, as HyScribe Contact Forms ports
// Contact Form 7 6.2.6, older than CF7MaxVersion, the notice to update it
// until it is dismissed. nonce is the notices' dismiss nonce.
func Notices(canUpdate, cf7 bool, settings *Array, nonce string) string {
	if !canUpdate {
		return ""
	}
	if !cf7 {
		return "\t\t\t\t<div class=\"wpcf7cf-admin-notice notice notice-warning\" data-notice-id=\"install-cf7\">\n" +
			"\t\t\t\t\t<p>\n\t\t\t\t\t\t" + pluginName + ` depends on Contact Form 7. Please install <a target="_blank" href="` +
			cf7Zip + "\">Contact Form 7</a>.\t\t\t\t\t</p>\n\t\t\t\t</div>\n\t\t\t"
	}
	if dismissed, _ := settings.Get("notice_dismissed_" + updateID); dismissed.Truthy() {
		return ""
	}
	return "\t\t\t<div class=\"wpcf7cf-admin-notice notice notice-warning is-dismissible\" data-notice-id=\"" + updateID +
		`" data-nonce="` + EscAttr(nonce) + "\">\n\t\t\t\t<p>\n\t\t\t\t\t" + pluginName +
		` is fully compatible and tested with Contact Form 7 version ` + CF7MaxVersion + `.<br>` +
		`Compatibility with other versions of CF7 is not guaranteed, so please install <a target="_blank" href="` +
		cf7Zip + `">CF7 version ` + CF7MaxVersion + "</a>.\t\t\t\t</p>\n\t\t\t</div>\n\t\t"
}
