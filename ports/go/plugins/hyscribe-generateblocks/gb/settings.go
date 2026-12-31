// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import "strings"

// The settings GenerateBlocks 2.5.2 keeps in the generateblocks option, as
// the server drawn Settings screen shows them and as
// GenerateBlocks_Rest::update_settings() saves them.

// SettingsPage is the Settings screen's markup: the 2.5.2 React screen's
// fields and wording as a core settings form. action is options.php's URL
// and hidden what settings_fields() prints.
func (e *Env) SettingsPage(action, hidden string) string {
	var b strings.Builder
	b.WriteString(`<div class="wrap">
<h1>Settings</h1>
`)
	// options.php sends a save back with settings-updated.
	if e.Host.GetParam("settings-updated").K != Null {
		b.WriteString(`<div id="setting-error-settings_updated" class="notice notice-success settings-error"><p><strong>Settings saved.</strong></p></div>
`)
	}
	b.WriteString(`<p><strong>Configure how GenerateBlocks works on this site.</strong><br />Set the defaults your blocks use across this site.</p>
<form method="post" action="`)
	b.WriteString(EscHTML(action))
	b.WriteString(`">
`)
	b.WriteString(hidden)
	if Truthy(e.Host.Apply("generateblocks_should_set_container_width", B(true))) {
		b.WriteString(`
<h2>Layout</h2>
<p>Set the default maximum width available to GenerateBlocks containers.</p>
<table class="form-table" role="presentation">
<tr>
<th scope="row"><label for="gb-settings-container-width">Global max-width</label></th>
<td>`)
		// GeneratePress's width is shown and not sent, so a save keeps the
		// stored one.
		name, value, help := ` name="generateblocks[container_width]"`, e.Option("container_width"), "The global max-width value you can use in your blocks."
		if e.generatePress() && Truthy(e.Host.Apply("generateblocks_use_customizer_container_width", B(true))) {
			name, value, help = ` disabled="disabled"`, e.generateWidth(), "The global max-width is set by GeneratePress in the Customizer."
		}
		b.WriteString(`<input type="number" id="gb-settings-container-width" class="small-text" aria-describedby="gb-settings-container-width-help"` +
			name + ` value="` + EscHTML(value.String()) + `" /> px
<p class="description" id="gb-settings-container-width-help">` + help + `</p></td>
</tr>
</table>`)
	}
	b.WriteString(`
<h2>Version 1 blocks</h2>
<p>These settings apply when version 1 blocks are enabled.</p>
<table class="form-table" role="presentation">`)
	e.checkbox(&b, "sync_responsive_previews", "gb-settings-sync-responsive-previews", "Sync responsive previews",
		"Sync GenerateBlocks responsive controls with the editor previews. HyScribe's editor does not use this setting yet (hyscaler/HyScribe#71).")
	e.checkbox(&b, "disable_google_fonts", "gb-settings-disable-google-fonts", "Disable Google Fonts",
		"Prevent Google Fonts from loading and remove them from font family lists. HyScribe GenerateBlocks loads no Google Fonts, and HyScribe's editor does not use this setting yet (hyscaler/HyScribe#71).")
	b.WriteString(`
</table>
<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes" /></p>
</form>
</div>`)
	return b.String()
}

// checkbox is a setting's row. The hidden field sends the key when the box
// is not checked.
func (e *Env) checkbox(b *strings.Builder, key, id, label, help string) {
	checked := ""
	if Truthy(e.Option(key)) {
		checked = ` checked="checked"`
	}
	name := "generateblocks[" + key + "]"
	b.WriteString(`
<tr>
<th scope="row">` + label + `</th>
<td><fieldset><legend class="screen-reader-text"><span>` + label + `</span></legend>
<input type="hidden" name="` + name + `" value="0" />
<label for="` + id + `"><input type="checkbox" id="` + id + `" name="` + name + `" value="1" aria-describedby="` + id + `-help"` + checked + ` /> ` + label + `</label>
<p class="description" id="` + id + `-help">` + help + `</p>
</fieldset></td>
</tr>`)
}

// SanitizeSettings is what update_settings() stores for the settings sent:
// the stored option with each known key sent sanitized over it. Keys it
// does not know are not taken from input, and those stored are kept.
func SanitizeSettings(input, stored V) V {
	out := NewArray()
	if stored.K == Arr {
		out = stored.Copy()
	}
	if input.K != Arr {
		return out
	}
	for _, key := range input.A.Keys {
		value := input.Get(key)
		// A string sent as it is stored is left as it is.
		if old := out.Get(key); old.K == Str && value.K == Str && old.S == value.S {
			continue
		}
		switch key {
		case "container_width":
			out.Set(key, absint(value))
		case "sync_responsive_previews", "disable_google_fonts":
			out.Set(key, restBool(value))
		}
	}
	return out
}

// restBool is rest_sanitize_boolean().
func restBool(v V) V {
	if v.K == Str {
		if s := strings.ToLower(v.S); s == "false" || s == "0" {
			return B(false)
		}
	}
	return B(Truthy(v))
}
