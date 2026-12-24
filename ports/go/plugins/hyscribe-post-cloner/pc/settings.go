// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

// OptionName is the WordPress option that stores the plugin's settings.
const OptionName = "mtphr_post_duplicator_settings"

// VersionOption tracks the installed version.
const VersionOption = "mtphr_postduplicator_version"

// DefaultsJSON is the default settings as JSON, stored on activation.
const DefaultsJSON = `{"mode":"advanced","status":"draft","type":"same","post_author":"current_user","timestamp":"current","title":"Copy","slug":"copy","time_offset":false,"time_offset_days":0,"time_offset_hours":0,"time_offset_minutes":0,"time_offset_seconds":0,"time_offset_direction":"newer","duplicate_other_draft":"enabled","duplicate_other_pending":"enabled","duplicate_other_private":"enabled","duplicate_other_password":"enabled","duplicate_other_future":"enabled","excluded_meta_keys":"","additional_screens":"","single_after_duplication_action":"notice","list_single_after_duplication_action":"notice","list_multiple_after_duplication_action":"notice"}`

// Settings holds the parsed plugin settings from the option.
type Settings struct {
	Mode                               string
	Status                             string
	Type                               string
	PostAuthor                         string
	Timestamp                          string
	TitleSuffix                        string
	SlugSuffix                         string
	TimeOffset                         bool
	TimeOffsetDays                     int
	TimeOffsetHours                    int
	TimeOffsetMinutes                  int
	TimeOffsetSeconds                  int
	TimeOffsetDirection                string
	DuplicateOtherDraft                string
	DuplicateOtherPending              string
	DuplicateOtherPrivate              string
	DuplicateOtherPassword             string
	DuplicateOtherFuture               string
	ExcludedMetaKeys                   string
	AdditionalScreens                  string
	SingleAfterDuplicationAction       string
	ListSingleAfterDuplicationAction   string
	ListMultipleAfterDuplicationAction string
}

// DefaultSettings returns the settings with their default values.
func DefaultSettings() Settings {
	return Settings{
		Mode:                               "advanced",
		Status:                             "draft",
		Type:                               "same",
		PostAuthor:                         "current_user",
		Timestamp:                          "current",
		TitleSuffix:                        "Copy",
		SlugSuffix:                         "copy",
		TimeOffset:                         false,
		TimeOffsetDays:                     0,
		TimeOffsetHours:                    0,
		TimeOffsetMinutes:                  0,
		TimeOffsetSeconds:                  0,
		TimeOffsetDirection:                "newer",
		DuplicateOtherDraft:                "enabled",
		DuplicateOtherPending:              "enabled",
		DuplicateOtherPrivate:              "enabled",
		DuplicateOtherPassword:             "enabled",
		DuplicateOtherFuture:               "enabled",
		ExcludedMetaKeys:                   "",
		AdditionalScreens:                  "",
		SingleAfterDuplicationAction:       "notice",
		ListSingleAfterDuplicationAction:   "notice",
		ListMultipleAfterDuplicationAction: "notice",
	}
}

// ParseSettings reads settings from JSON. Fields not present in the JSON
// keep their default values.
func ParseSettings(json string) Settings {
	s := DefaultSettings()
	m := parseJSONObject(json)
	if m == nil {
		return s
	}
	if v, ok := m["mode"]; ok {
		s.Mode = v
	}
	if v, ok := m["status"]; ok {
		s.Status = v
	}
	if v, ok := m["type"]; ok {
		s.Type = v
	}
	if v, ok := m["post_author"]; ok {
		s.PostAuthor = v
	}
	if v, ok := m["timestamp"]; ok {
		s.Timestamp = v
	}
	if v, ok := m["title"]; ok {
		s.TitleSuffix = v
	}
	if v, ok := m["slug"]; ok {
		s.SlugSuffix = v
	}
	if v, ok := m["time_offset"]; ok {
		s.TimeOffset = v == "true" || v == "1"
	}
	if v, ok := m["time_offset_days"]; ok {
		s.TimeOffsetDays = atoi(v)
	}
	if v, ok := m["time_offset_hours"]; ok {
		s.TimeOffsetHours = atoi(v)
	}
	if v, ok := m["time_offset_minutes"]; ok {
		s.TimeOffsetMinutes = atoi(v)
	}
	if v, ok := m["time_offset_seconds"]; ok {
		s.TimeOffsetSeconds = atoi(v)
	}
	if v, ok := m["time_offset_direction"]; ok {
		s.TimeOffsetDirection = v
	}
	if v, ok := m["duplicate_other_draft"]; ok {
		s.DuplicateOtherDraft = v
	}
	if v, ok := m["duplicate_other_pending"]; ok {
		s.DuplicateOtherPending = v
	}
	if v, ok := m["duplicate_other_private"]; ok {
		s.DuplicateOtherPrivate = v
	}
	if v, ok := m["duplicate_other_password"]; ok {
		s.DuplicateOtherPassword = v
	}
	if v, ok := m["duplicate_other_future"]; ok {
		s.DuplicateOtherFuture = v
	}
	if v, ok := m["excluded_meta_keys"]; ok {
		s.ExcludedMetaKeys = v
	}
	if v, ok := m["additional_screens"]; ok {
		s.AdditionalScreens = v
	}
	if v, ok := m["single_after_duplication_action"]; ok {
		s.SingleAfterDuplicationAction = v
	}
	if v, ok := m["list_single_after_duplication_action"]; ok {
		s.ListSingleAfterDuplicationAction = v
	}
	if v, ok := m["list_multiple_after_duplication_action"]; ok {
		s.ListMultipleAfterDuplicationAction = v
	}
	return s
}

// HasStatus reports whether the JSON contains a "status" key, which means
// settings have been stored before and activation should not overwrite them.
func HasStatus(json string) bool {
	m := parseJSONObject(json)
	if m == nil {
		return false
	}
	_, ok := m["status"]
	return ok
}

// ExcludedMetaKeysList returns the list of meta keys that should never be
// duplicated, combining the built-in defaults with the user's setting.
func (s *Settings) ExcludedMetaKeysList() []string {
	defaults := []string{"_elementor_css", "_elementor_element_cache", "_edit_lock"}
	if s.ExcludedMetaKeys == "" {
		return defaults
	}
	for _, line := range splitLines(s.ExcludedMetaKeys) {
		key := trimSpace(line)
		if key != "" {
			defaults = append(defaults, key)
		}
	}
	return defaults
}

// ApplyTitle returns the duplicate's title, applying the suffix from
// settings or the full title override from the request.
func (s *Settings) ApplyTitle(original, fullTitle string) string {
	if fullTitle != "" {
		return fullTitle
	}
	if s.TitleSuffix == "" {
		return original
	}
	return original + " " + s.TitleSuffix
}

// ApplySlug returns the duplicate's slug, applying the suffix from
// settings or the full slug override from the request.
func (s *Settings) ApplySlug(original, fullSlug string) string {
	if fullSlug != "" {
		return fullSlug
	}
	if s.SlugSuffix == "" {
		return original
	}
	return original + "-" + s.SlugSuffix
}

// ApplyStatus returns the post status for the duplicate, considering the
// request override and defaults.
func (s *Settings) ApplyStatus(originalStatus, requestStatus string) string {
	if requestStatus != "" && requestStatus != "same" {
		return requestStatus
	}
	if s.Status == "same" {
		return originalStatus
	}
	if s.Status == "" {
		return "draft"
	}
	return s.Status
}

// ApplyPostType returns the post type for the duplicate.
func (s *Settings) ApplyPostType(originalType, requestType string) string {
	if requestType != "" && requestType != "same" {
		return requestType
	}
	if s.Type == "same" || s.Type == "" {
		return originalType
	}
	return s.Type
}
