// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import "strings"

// Version is the version of MC4WP the port stands in for.
const Version = "4.15.1"

func pairs(kv ...any) *Array {
	a := NewArray()
	for i := 0; i < len(kv); i += 2 {
		var v Value
		switch x := kv[i+1].(type) {
		case string:
			v = Str(x)
		case int:
			v = IntV(int64(x))
		case bool:
			v = Value{K: Bool, B: x}
		case *Array:
			v = ArrV(x)
		}
		a.Set(kv[i].(string), v)
	}
	return a
}

// DefaultSettings is config/default-settings.php.
func DefaultSettings() *Array {
	return pairs("api_key", "", "debug_log_level", "warning", "email_on_error", "",
		"tracking_pixel_enabled", false, "tracking_pixel_site_id", "", "tracking_pixel_script_url", "")
}

// DefaultFormSettings is config/default-form-settings.php.
func DefaultFormSettings() *Array {
	return pairs("css", 0, "double_optin", 1, "hide_after_success", 0, "lists", NewArray(), "redirect", "",
		"replace_interests", 1, "required_fields", "", "update_existing", 0, "update_only_empty_fields", 0,
		"subscriber_tags", "", "remove_subscriber_tags", "", "email_typo_check", 0)
}

// DefaultMessages is config/default-form-messages.php: each message's text.
func DefaultMessages() *Array {
	return pairs(
		"subscribed", "Thank you, your sign-up request was successful! Please check your email inbox to confirm.",
		"updated", "Thank you, your records have been updated!",
		"unsubscribed", "You were successfully unsubscribed.",
		"not_subscribed", "Given email address is not subscribed.",
		"error", "Oops. Something went wrong. Please try again later.",
		"invalid_email", "Please provide a valid email address.",
		"already_subscribed", "Given email address is already subscribed, thank you!",
		"required_field_missing", "Please fill in the required fields.",
		"no_lists_selected", "Please select at least one list.",
		"spam", "Your submission was marked as spam.",
	)
}

// ArrayMerge is array_merge( $a, $b ): string keys of b replace a's, its
// integer keys are appended and every integer key renumbered.
func ArrayMerge(a, b *Array) *Array {
	out := NewArray()
	for _, src := range []*Array{a, b} {
		for i := 0; i < src.Len(); i++ {
			k, v := src.At(i)
			if k.IsInt {
				out.Append(v)
			} else {
				out.SetKey(k, v)
			}
		}
	}
	return out
}

// Options is mc4wp_get_options(): the stored option over the defaults,
// through the mc4wp_settings filter.
func Options(h Host) *Array {
	stored := h.Call("get_option", Str("mc4wp"))
	merged := ArrayMerge(DefaultSettings(), castArray(stored))
	return castArray(h.Filter("mc4wp_settings", ArrV(merged)))
}

// APIKey is mc4wp_get_api_key(). The MC4WP_API_KEY constant has no
// HyScribe equivalent, so the key is the option's.
func APIKey(h Host) string {
	v, _ := Options(h).Get("api_key")
	return v.String()
}

// castArray is (array) $v: null is empty, a scalar is its one element.
func castArray(v Value) *Array {
	switch v.K {
	case Arr:
		if v.A == nil {
			return NewArray()
		}
		c := v.A.Copy()
		c.Object = false
		return c
	case Null:
		return NewArray()
	}
	a := NewArray()
	a.Append(v)
	return a
}

// Obfuscate is mc4wp_obfuscate_string().
func Obfuscate(s string) string {
	n := len(s)
	if n <= 2 {
		return s
	}
	keep := min(n/3, 4)
	return s[:keep] + strings.Repeat("*", n-keep*2) + s[n-keep:]
}

// SaveSettings is MC4WP_Admin::save_general_settings() for the settings
// the free plugin's page posts, the tracking pixel left off as the port
// does not connect it: the merged option to store.
func SaveSettings(h Host, posted Value) *Array {
	current := Options(h)
	settings := ArrayMerge(current, castArray(posted))
	key, _ := settings.Get("api_key")
	if strings.Contains(key.String(), "*") {
		key, _ = current.Get("api_key")
	}
	settings.Set("api_key", h.Call("sanitize_text_field", Str(key.String())))
	enabled, _ := settings.Get("tracking_pixel_enabled")
	site, _ := settings.Get("tracking_pixel_site_id")
	script, _ := settings.Get("tracking_pixel_script_url")
	// Connecting the pixel is a call the port leaves out: it ends as PHP's
	// failed connection does.
	on := enabled.Truthy() && site.Truthy() && script.Truthy()
	settings.Set("tracking_pixel_enabled", Value{K: Bool, B: on})
	if !on {
		settings.Set("tracking_pixel_site_id", Str(""))
		settings.Set("tracking_pixel_script_url", Str(""))
	}
	was, _ := current.Get("api_key")
	if now, _ := settings.Get("api_key"); now.String() != was.String() || now.K != was.K {
		h.DeleteTransient("mc4wp_mailchimp_lists")
		h.DeleteTransient(ownLists)
	}
	h.Action("mc4wp_save_settings", ArrV(settings), ArrV(current))
	return settings
}
