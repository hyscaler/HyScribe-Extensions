// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "strconv"

// RowAction returns the "Duplicate" link for a post's row actions on the
// admin list screen, or "" when the user may not duplicate this post.
// Matches PHP's add_row_action().
func RowAction(wp Wp, settings *Settings, post *Post) string {
	if !UserCanDuplicate(wp, post, settings) {
		return ""
	}
	typeObj := wp.GetPostTypeObject(post.PostType)
	if typeObj == nil {
		return ""
	}
	label := "Duplicate " + post.PostType
	if typeObj.Name != "" {
		label = "Duplicate " + typeObj.Name
	}
	return `<a href="` + quickDuplicateURL(wp, post.ID) + `">` + EscHTML(label) + `</a>`
}

// quickDuplicateURL builds the PHP fallback URL for one-click duplication:
// admin_post.php?action=mtphr_quick_duplicate&post={id}&_wpnonce={nonce}
func quickDuplicateURL(wp Wp, postID int64) string {
	_ = wp // nonce creation would go here when wired
	return "admin-post.php?action=mtphr_quick_duplicate&amp;post=" + strconv.FormatInt(postID, 10)
}

// SettingsLink returns the HTML for the "Settings" link on the Plugins
// screen, as PHP's add_plugin_settings_link() does.
func SettingsLink() string {
	return `<a href="options-general.php?page=mtphr_post_duplicator">Settings</a>`
}
