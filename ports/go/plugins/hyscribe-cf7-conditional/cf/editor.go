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

// EscTextarea is esc_textarea() of the text: htmlspecialchars() with
// ENT_QUOTES, empty for text that is not UTF-8.
func EscTextarea(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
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

// PanelID is the Conditional fields panel's ID in Contact Form 7's editor.
const PanelID = "wpcf7cf-conditional-panel"

// PanelCallback is what wpcf7cf_editor_panel_conditional() prints: the
// panel's markup before Contact Form 7's editor puts it in its section.
func PanelCallback(textOnly bool, text string) string {
	checked := ""
	if textOnly {
		checked = "checked"
	}
	return `    <div class="wpcf7cf-inner-container">

		<label class="wpcf7cf-switch" id="wpcf7cf-text-only-switch">
			<span class="label">Text mode</span>
			<span class="switch">
				<input type="checkbox" id="wpcf7cf-text-only-checkbox" name="wpcf7cf-text-only-checkbox" value="text_only" ` + checked + `>
				<span class="slider round"></span>
			</span>
		</label>

		<h2>Conditional fields</h2>

		<div id="wpcf7cf-entries-ui" style="display:none">
			<div id="wpcf7cf-entries">
			</div>
			
			<span id="wpcf7cf-add-button" title="add new rule">+ add new conditional rule</span>

			<div id="wpcf7cf-a-lot-of-conditions" class="wpcf7cf-notice notice-warning" style="display:none;">
				<p>
					<strong>Wow, That&#039;s a lot of conditions!</strong><br>
					You can only add up to 50 conditions using this interface. Please switch to <a href="#" class="wpcf7cf-switch-to-txt-link">Text mode</a> if you want to add more than 50 conditions.				</p>
			</div>

		</div>

        <div id="wpcf7cf-text-entries">
            <div id="wpcf7cf-settings-text-wrap">
                <textarea id="wpcf7cf-settings-text" name="wpcf7cf-settings-text">` + EscTextarea(text) + `</textarea>
                <br>
            </div>
        </div>
    </div>
`
}

// AddPanel is wpcf7cf_add_conditional_panel() of the panels the Contact
// Forms port hands wpcf7_editor_panels, for a user who may edit contact
// forms: the Conditional fields panel added, with its callback's name and,
// as `content`, the markup the callback prints, which the port prints in
// the panel's section.
func AddPanel(panels Value, content string) Value {
	added := NewArray()
	if panels.K == Arr {
		added = panels.A
	}
	panel := NewArray()
	panel.Set("title", Str("Conditional fields"))
	panel.Set("callback", Str("wpcf7cf_editor_panel_conditional"))
	panel.Set("content", Str(content))
	added.Set(PanelID, ArrV(panel))
	return ArrV(added)
}

// SavedConditions is what the plugin's wpcf7_after_save callback at
// priority 8 stores of the editor's form: the posted text parsed, and
// whether there is a text to store. A posted list, where PHP stops with a
// type error, stores nothing.
func SavedConditions(posted *Array) (*Array, bool) {
	text, sent := posted.Get("wpcf7cf-settings-text")
	if !sent || text.K != String {
		return nil, false
	}
	return ParseConditions(text.S), true
}

// The message key wpcf7cf_copy() marks a copy with.
const copiedKey = "wpcf7cf_copied"

// MarkCopy is wpcf7cf_copy() of the copy and the original as the Contact
// Forms port hands them to wpcf7_copy: the copy's messages name the
// original's ID. A copy without properties is left as it is.
func MarkCopy(duplicate, original *Array) {
	props, _ := duplicate.Get("properties")
	if props.K != Arr {
		return
	}
	messages, _ := props.A.Get("messages")
	if messages.K != Arr {
		messages = ArrV(NewArray())
	}
	id, _ := original.Get("id")
	messages.A.Set(copiedKey, id)
	props.A.Set("messages", messages)
}

// CopiedFrom is what wpcf7cf_after_save() reads of a form saved: the
// original its messages name, and whether they name one, as
// `$original_id !== 0` tells.
func CopiedFrom(form *Array) (int64, bool) {
	props, _ := form.Get("properties")
	if props.K != Arr {
		return 0, false
	}
	messages, _ := props.A.Get("messages")
	if messages.K != Arr {
		return 0, false
	}
	id, set := messages.A.Get(copiedKey)
	if !set || id.K == Null || id.K == Int && id.I == 0 {
		return 0, false
	}
	return Intval(id), true
}

// Absint is PHP's absint(): the integer's absolute value, 0 for the
// smallest, which has no positive form.
func Absint(v Value) int64 {
	n := Intval(v)
	if n < 0 {
		n = -n
	}
	return max(n, 0)
}

// EditsForm is whether $_GET is Contact Form 7's editor of a form, as
// wpcf7cf_admin_enqueue_scripts() tells it: a form's or a new one's.
func EditsForm(get *Array) bool {
	page, ok := get.Get("page")
	if !ok || page.K != String {
		return false
	}
	_, post := get.Get("post")
	return page.S == "wpcf7" && post || page.S == "wpcf7-new"
}
