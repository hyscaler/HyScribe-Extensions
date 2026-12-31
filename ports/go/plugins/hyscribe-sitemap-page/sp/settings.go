// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "strings"

// PageSlug is the settings page slug.
const PageSlug = "wp_sitemap_page"

// NonceName is the nonce action for the settings form. The PHP plugin uses
// WordPress Settings API (settings_fields/register_setting) which handles
// nonces internally. For the Go port we use a manual nonce.
const NonceName = "wsp_settings_save"

// Option names matching the PHP plugin.
const (
	OptPostsByCategory          = "wsp_posts_by_category"
	OptExcludePages             = "wsp_exclude_pages"
	OptExcludeCPTPage           = "wsp_exclude_cpt_page"
	OptExcludeCPTPost           = "wsp_exclude_cpt_post"
	OptExcludeCPTArchive        = "wsp_exclude_cpt_archive"
	OptExcludeCPTAuthor         = "wsp_exclude_cpt_author"
	OptAddNofollow              = "wsp_add_nofollow"
	OptDisplayCopyright         = "wsp_is_display_copyright"
	OptDisplayPostMultipleTime  = "wsp_is_display_post_multiple_time"
	OptExcludePasswordProtected = "wsp_is_exclude_password_protected"
	OptVersionKey               = "wsp_version_key"
)

// Settings holds the parsed settings for the sitemap plugin.
type Settings struct {
	PostsByCategory          string
	ExcludePages             string
	ExcludeCPTPage           bool
	ExcludeCPTPost           bool
	ExcludeCPTArchive        bool
	ExcludeCPTAuthor         bool
	AddNofollow              bool
	DisplayCopyright         bool
	DisplayPostMultipleTime  bool
	ExcludePasswordProtected bool
	ExcludedCPTs             map[string]bool // custom post type name -> excluded
	ExcludedTaxonomies       map[string]bool // taxonomy name -> excluded
}

// DefaultSettings returns the default settings.
func DefaultSettings() Settings {
	return Settings{
		PostsByCategory:    `<a href="{permalink}">{title}</a>`,
		ExcludeCPTArchive:  true,
		ExcludeCPTAuthor:   true,
		ExcludedCPTs:       map[string]bool{},
		ExcludedTaxonomies: map[string]bool{},
	}
}

// ReadSettings reads settings from individual options via the Wp interface.
func ReadSettings(wp Wp) Settings {
	s := Settings{}
	s.PostsByCategory = wp.GetOption(OptPostsByCategory)
	if s.PostsByCategory == "" {
		s.PostsByCategory = `<a href="{permalink}">{title}</a>`
	}
	s.ExcludePages = wp.GetOption(OptExcludePages)
	s.ExcludeCPTPage = wp.GetOption(OptExcludeCPTPage) == "1"
	s.ExcludeCPTPost = wp.GetOption(OptExcludeCPTPost) == "1"
	s.ExcludeCPTArchive = wp.GetOption(OptExcludeCPTArchive) == "1"
	s.ExcludeCPTAuthor = wp.GetOption(OptExcludeCPTAuthor) == "1"
	s.AddNofollow = wp.GetOption(OptAddNofollow) == "1"
	s.DisplayCopyright = wp.GetOption(OptDisplayCopyright) == "1"
	s.DisplayPostMultipleTime = wp.GetOption(OptDisplayPostMultipleTime) == "1"
	s.ExcludePasswordProtected = wp.GetOption(OptExcludePasswordProtected) == "1"
	s.ExcludedCPTs = map[string]bool{}
	s.ExcludedTaxonomies = map[string]bool{}
	return s
}

// SaveSettings reads the form POST data and returns a map of option names to
// values. Returns nil if the form was not submitted.
func SaveSettings(post map[string]string) map[string]string {
	if post["wsp_save"] != "1" {
		return nil
	}
	opts := map[string]string{}
	opts[OptPostsByCategory] = post["wsp_posts_by_category"]
	opts[OptExcludePages] = keepNumericOrComma(post["wsp_exclude_pages"])
	opts[OptAddNofollow] = checkbox(post, "wsp_add_nofollow")
	opts[OptDisplayCopyright] = checkbox(post, "wsp_is_display_copyright")
	opts[OptDisplayPostMultipleTime] = checkbox(post, "wsp_is_display_post_multiple_time")
	opts[OptExcludePasswordProtected] = checkbox(post, "wsp_is_exclude_password_protected")
	opts[OptExcludeCPTPage] = checkbox(post, "wsp_exclude_cpt_page")
	opts[OptExcludeCPTPost] = checkbox(post, "wsp_exclude_cpt_post")
	opts[OptExcludeCPTArchive] = checkbox(post, "wsp_exclude_cpt_archive")
	opts[OptExcludeCPTAuthor] = checkbox(post, "wsp_exclude_cpt_author")
	// Dynamic CPT and taxonomy excludes from the form.
	for k, v := range post {
		if strings.HasPrefix(k, "wsp_exclude_cpt_") && k != "wsp_exclude_cpt_page" &&
			k != "wsp_exclude_cpt_post" && k != "wsp_exclude_cpt_archive" &&
			k != "wsp_exclude_cpt_author" {
			if v == "1" || v == "on" {
				opts[k] = "1"
			} else {
				opts[k] = ""
			}
		}
		if strings.HasPrefix(k, "wsp_exclude_taxonomy_") {
			if v == "1" || v == "on" {
				opts[k] = "1"
			} else {
				opts[k] = ""
			}
		}
	}
	return opts
}

func checkbox(post map[string]string, key string) string {
	if post[key] == "1" || post[key] == "on" {
		return "1"
	}
	return ""
}

// keepNumericOrComma removes any character that is not a digit or comma.
func keepNumericOrComma(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		if (s[i] >= '0' && s[i] <= '9') || s[i] == ',' {
			b = append(b, s[i])
		}
	}
	return string(b)
}

// SettingsLink returns the HTML for the Settings link on the Plugins screen.
func SettingsLink() string {
	return `<a href="options-general.php?page=` + PageSlug + `">Settings</a>`
}
