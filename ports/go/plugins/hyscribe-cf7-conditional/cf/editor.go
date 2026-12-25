// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// The operators of WPCF7CF_REGEX_CONDITIONS, in the order its alternation
// tries them.
var operators = []string{
	"equals (regex)", "not equals (regex)", "equals", "not equals", "greater than or equals",
	"greater than", "less than or equals", "less than", "is empty", "not empty", "function",
}

// rule is one match of WPCF7CF_REGEX_CONDITIONS: its four groups, empty
// where a group took no part, as preg_match_all() fills them.
type rule struct{ then, field, operator, value string }

// bracketed is `\[([^\]]*?)\]` at s[i:]: the text up to the first `]`, and
// the index after it.
func bracketed(s string, i int) (string, int, bool) {
	if i >= len(s) || s[i] != '[' {
		return "", 0, false
	}
	end := strings.IndexByte(s[i+1:], ']')
	if end < 0 {
		return "", 0, false
	}
	return s[i+1 : i+1+end], i + end + 2, true
}

// conditionAt matches WPCF7CF_REGEX_CONDITIONS at s[i:], as PCRE does: the
// rule and the index after the match.
func conditionAt(s string, i int) (rule, int, bool) {
	var r rule
	j := i
	if strings.HasPrefix(s[i:], "show ") {
		then, end, ok := bracketed(s, i+5)
		if ok && strings.HasPrefix(s[end:], " if ") {
			r.then, j = then, end
		}
	}
	if j == i {
		if !strings.HasPrefix(s[i:], "and") {
			return r, 0, false
		}
		j = i + 3
	}
	if !strings.HasPrefix(s[j:], " if ") {
		return r, 0, false
	}
	field, end, ok := bracketed(s, j+4)
	if !ok || !strings.HasPrefix(s[end:], " ") {
		return r, 0, false
	}
	r.field, j = field, end+1
	for _, op := range operators {
		if strings.HasPrefix(s[j:], op) {
			r.operator, j = op, j+len(op)
			break
		}
	}
	if r.operator == "" {
		return r, 0, false
	}
	// `(?: "(.*)")?`: the line's last quote closes the value.
	if strings.HasPrefix(s[j:], ` "`) {
		line := s[j+2:]
		if nl := strings.IndexByte(line, '\n'); nl >= 0 {
			line = line[:nl]
		}
		if q := strings.LastIndexByte(line, '"'); q >= 0 {
			r.value, j = line[:q], j+2+q+1
		}
	}
	return r, j, true
}

// conditionMatches is preg_match_all( WPCF7CF_REGEX_CONDITIONS, $s ).
func conditionMatches(s string) []rule {
	var found []rule
	for i := 0; i < len(s); {
		r, end, ok := conditionAt(s, i)
		if !ok {
			i++
			continue
		}
		found = append(found, r)
		i = end
	}
	return found
}

// ParseConditions is CF7CF::parse_conditions() of the editor's text: a
// line with no group of its own adds its rule to the condition before it.
func ParseConditions(text string) *Array {
	conditions := NewArray()
	prev := ""
	for _, m := range conditionMatches(text) {
		index := int64(conditions.Len())
		then := m.then
		if then == "" {
			index--
			then = prev
		}
		key := Key{I: index, IsInt: true}
		var entry *Array
		if i := conditions.find(key); i >= 0 {
			entry = conditions.entries[i].val.A
		} else {
			entry = NewArray()
			conditions.SetKey(key, ArrV(entry))
		}
		if m.then != "" {
			entry.Set("then_field", Str(then))
		}
		rules, ok := entry.Get("and_rules")
		if !ok {
			rules = ArrV(NewArray())
			entry.Set("and_rules", rules)
		}
		r := NewArray()
		r.Set("if_field", Str(m.field))
		r.Set("operator", Str(m.operator))
		r.Set("if_value", Str(m.value))
		rules.A.Append(ArrV(r))
		prev = then
	}
	out := NewArray()
	for _, v := range conditions.Values() {
		out.Append(v)
	}
	return out
}

// numericZero is `$key == 0` of a string key under PHP 8: a numeric
// string, whitespace around it allowed, whose value is zero.
func numericZero(s string) bool {
	t := strings.Trim(s, " \t\n\r\v\f")
	i, digits := 0, 0
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		i++
	}
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i, digits = i+1, digits+1
	}
	if i < len(t) && t[i] == '.' {
		for i++; i < len(t) && t[i] >= '0' && t[i] <= '9'; i++ {
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		j := i + 1
		if j < len(t) && (t[j] == '+' || t[j] == '-') {
			j++
		}
		if j < len(t) && t[j] >= '0' && t[j] <= '9' {
			for i = j; i < len(t) && t[i] >= '0' && t[i] <= '9'; i++ {
			}
		}
	}
	if i != len(t) {
		return false
	}
	f, _ := strconv.ParseFloat(t, 64)
	return f == 0
}

// field is `$a[$key]` of a value that may be no array, as a string.
func field(v Value, key string) string {
	if v.K != Arr {
		return ""
	}
	f, _ := v.A.Get(key)
	return f.String()
}

// SerializeConditions is CF7CF::serializeConditions(): each condition's
// first rule on its line, the others under it.
func SerializeConditions(conditions *Array) string {
	var lines []string
	for _, entry := range conditions.Values() {
		then := field(entry, "then_field")
		var rules Value
		if entry.K == Arr {
			rules, _ = entry.A.Get("and_rules")
		}
		if rules.K != Arr {
			continue
		}
		indent := strings.Repeat(" ", len(then)+4)
		for i := 0; i < rules.A.Len(); i++ {
			k, rule := rules.A.At(i)
			text := "if [" + field(rule, "if_field") + "] " + field(rule, "operator") + ` "` + field(rule, "if_value") + `"`
			if k.IsInt && k.I == 0 || !k.IsInt && numericZero(k.S) {
				lines = append(lines, "show ["+then+"] "+text)
			} else {
				lines = append(lines, indent+"and "+text)
			}
		}
	}
	return strings.Join(lines, "\n")
}

// EscTextarea is esc_textarea() of the text as Contact Form 7's editor
// prints it through its formatter: empty for text that is not UTF-8, a
// NUL as U+FFFD, the other control characters but tab, line feed and
// delete left out, a carriage return as `&#xD;`, and `&`, `<`, `>`, `"`
// and `'` as entities.
func EscTextarea(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == 0:
			b.WriteString("\uFFFD")
		case c == '\r':
			b.WriteString("&#xD;")
		case c == '\t' || c == '\n':
			b.WriteByte(c)
		case c < 0x20:
		case c == '&':
			b.WriteString("&amp;")
		case c == '<':
			b.WriteString("&lt;")
		case c == '>':
			b.WriteString("&gt;")
		case c == '"':
			b.WriteString("&quot;")
		case c == '\'':
			b.WriteString("&#39;")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// TextOnly is whether the settings open the editor in text mode.
func TextOnly(settings *Array) bool {
	ui, _ := settings.Get("conditions_ui")
	return ui.K == String && ui.S == "text_only"
}

// Panel is the Conditional fields panel, wpcf7cf_editor_panel_conditional(),
// as Contact Form 7's editor prints it in its section.
func Panel(textOnly bool, text string) string {
	checked := ""
	if textOnly {
		checked = "checked "
	}
	return `<section aria-labelledby="wpcf7cf-conditional-panel-tab" class="contact-form-editor-panel" id="wpcf7cf-conditional-panel" role="tabpanel" tabindex="0">
    <div class="wpcf7cf-inner-container">

		<label class="wpcf7cf-switch" id="wpcf7cf-text-only-switch">
			<span class="label">Text mode</span>
			<span class="switch">
				<input ` + checked + `id="wpcf7cf-text-only-checkbox" name="wpcf7cf-text-only-checkbox" type="checkbox" value="text_only">
				<span class="slider round"></span>
			</span>
		</label>

		<h2>Conditional fields</h2>

		<div id="wpcf7cf-entries-ui" style="display:none">
			<div id="wpcf7cf-entries">
			</div>
			
			<span id="wpcf7cf-add-button" title="add new rule">+ add new conditional rule</span>

			<div class="wpcf7cf-notice notice-warning" id="wpcf7cf-a-lot-of-conditions" style="display:none">
				<p>
					<strong>Wow, That&#39;s a lot of conditions!</strong><br>
					You can only add up to 50 conditions using this interface. Please switch to <a class="wpcf7cf-switch-to-txt-link" href="#">Text mode</a> if you want to add more than 50 conditions.				</p>
			</div>

		</div>

        <div id="wpcf7cf-text-entries">
            <div id="wpcf7cf-settings-text-wrap">
                <textarea id="wpcf7cf-settings-text" name="wpcf7cf-settings-text">` + EscTextarea(text) + `</textarea>
                <br>
            </div>
        </div>
    </div>
</section>`
}

// FormRow is a contact form as the editor's list shows it: its title, how
// many conditions it has and its link, empty where the user may not edit
// it.
type FormRow struct {
	Title      string
	Conditions int
	Link       string
}

// Heading is the editor's title.
const Heading = "Conditional fields"

// FormsList is the editor's page without a form: the contact forms, each
// linked to its conditions.
func FormsList(rows []FormRow) string {
	var b strings.Builder
	b.WriteString(`<div class="wrap"><h1 class="wp-heading-inline">` + Heading + `</h1>` +
		`<p>Choose a contact form to edit the conditions that show and hide its groups.</p>` +
		`<table class="wp-list-table widefat fixed striped table-view-list"><thead><tr>` +
		`<th scope="col" class="manage-column column-title column-primary">Title</th>` +
		`<th scope="col" class="manage-column">Conditions</th></tr></thead><tbody id="the-list">`)
	if len(rows) == 0 {
		b.WriteString(`<tr class="no-items"><td class="colspanchange" colspan="2">No contact forms found.</td></tr>`)
	}
	for _, r := range rows {
		title := EscHTML(r.Title)
		if title == "" {
			title = "(no title)"
		}
		if r.Link != "" {
			title = `<a class="row-title" href="` + EscAttr(r.Link) + `">` + title + `</a>`
		}
		b.WriteString(`<tr><td class="title column-title column-primary"><strong>` + title + `</strong></td><td>` +
			strconv.Itoa(r.Conditions) + `</td></tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

// Editor is what the editor's page prints for a form: the form's
// template, hidden, for the original's script to read the fields and
// groups from, the panel, the nonce and the save button.
type Editor struct {
	Title, Template, Text, Action, Back, Nonce string
	TextOnly, Saved                            bool
}

// NonceAction is the editor's nonce action for a form.
func NonceAction(id int64) string { return "wpcf7cf-save-conditions_" + strconv.FormatInt(id, 10) }

// Page is the editor's page of one form.
func (e Editor) Page() string {
	notice := ""
	if e.Saved {
		notice = `<div id="message" class="notice notice-success is-dismissible"><p>Conditions saved.</p></div>`
	}
	return `<div class="wrap"><h1 class="wp-heading-inline">` + Heading + `</h1>` + notice +
		`<p>Contact form: <strong>` + EscHTML(e.Title) + `</strong> <a href="` + EscAttr(e.Back) + `">All contact forms</a></p>` +
		`<form method="post" action="` + EscAttr(e.Action) + `" id="wpcf7-admin-form-element">` +
		`<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + EscAttr(e.Nonce) + `" />` +
		`<textarea id="wpcf7-form" hidden readonly>` + EscTextarea(e.Template) + `</textarea>` +
		`<div id="contact-form-editor">` + Panel(e.TextOnly, e.Text) + `</div>` +
		`<p class="submit"><input type="submit" name="wpcf7cf-save" id="submit" class="button button-primary" value="Save" /></p>` +
		`</form></div>`
}
