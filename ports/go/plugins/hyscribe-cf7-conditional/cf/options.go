// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

// OptionName is the option the settings are kept in, and the settings
// group of its page.
const OptionName = "wpcf7cf_options"

// DefaultSettings are wpcf7cf_get_default_settings() before its filter.
func DefaultSettings() *Array {
	a := NewArray()
	a.Set("animation", Str("yes"))
	a.Set("animation_intime", IntV(200))
	a.Set("animation_outtime", IntV(200))
	a.Set("conditions_ui", Str("normal"))
	a.Set("notice_dismissed", Value{K: Bool})
	a.Set("repeater_remove_button", Str("bottom"))
	return a
}

// arrayMerge is array_merge( $a, $b ): string keys replaced, integer keys
// appended and numbered again.
func arrayMerge(a, b *Array) *Array {
	out := NewArray()
	for _, from := range []*Array{a, b} {
		for i := 0; i < from.Len(); i++ {
			k, v := from.At(i)
			if k.IsInt {
				out.Append(v)
			} else {
				out.SetKey(k, v)
			}
		}
	}
	return out
}

// Settings is wpcf7cf_get_settings(): the defaults with the saved option
// over them; a saved value that is no array counts as none.
func Settings(defaults *Array, saved Value) *Array {
	if saved.K != Arr {
		return arrayMerge(defaults, nil)
	}
	return arrayMerge(defaults, saved.A)
}

// Conditions is CF7CF::getConditions() of the form's wpcf7cf_options meta:
// the legacy format of one rule each read as and_rules.
func Conditions(meta Value) *Array {
	if meta.K != Arr {
		return NewArray()
	}
	first, ok := meta.A.Get("0")
	if !ok || first.K != Arr {
		return meta.A
	}
	if f, ok := first.A.Get("if_field"); !ok || f.K == Null {
		return meta.A
	}
	out := NewArray()
	for i := 0; i < meta.A.Len(); i++ {
		k, option := meta.A.At(i)
		if option.K == Arr {
			rule := NewArray()
			for _, key := range []string{"if_field", "operator", "if_value"} {
				v, _ := option.A.Get(key)
				rule.Set(key, v)
			}
			rules := NewArray()
			rules.Append(ArrV(rule))
			converted := NewArray()
			for j := 0; j < option.A.Len(); j++ {
				converted.SetKey(option.A.At(j))
			}
			converted.Set("and_rules", ArrV(rules))
			for _, key := range []string{"if_field", "operator", "if_value"} {
				converted.Delete(key)
			}
			option = ArrV(converted)
		}
		out.SetKey(k, option)
	}
	return out
}

// HiddenFields is wpcf7cf_form_hidden_fields(): the form's own fields
// with the plugin's after them, its options as JSON.
func HiddenFields(fields *Array, formID int64, conditions, settings *Array) *Array {
	options := NewArray()
	options.Set("form_id", IntV(formID))
	options.Set("conditions", ArrV(conditions))
	shown := NewArray()
	for i := 0; i < settings.Len(); i++ {
		if k, v := settings.At(i); k.IsInt || k.S != "license_key" {
			shown.SetKey(k, v)
		}
	}
	options.Set("settings", ArrV(shown))
	encoded, _ := EncodeJSON(ArrV(options))
	ours := NewArray()
	for _, key := range []string{"_wpcf7cf_hidden_group_fields", "_wpcf7cf_hidden_groups", "_wpcf7cf_visible_groups", "_wpcf7cf_repeaters"} {
		ours.Set(key, Str("[]"))
	}
	ours.Set("_wpcf7cf_steps", Str("{}"))
	ours.Set("_wpcf7cf_options", Str(encoded))
	return arrayMerge(fields, ours)
}
