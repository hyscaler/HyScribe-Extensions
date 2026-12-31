// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"strconv"
	"strings"
)

// The editor's markup: the Actions panel Contact Form 7's editor shows
// (WPCF7R_Form::init() and its templates), each action's row
// (get_action_row()) and the templates html_fregments() prints in the
// footer, as the free plugin prints them, conditional logic its Pro
// upsell.

// MailTags are WPCF7R_Form::get_mail_tags() of the form being edited:
// Known is false where there is no form, as on an Ajax duplicate, where
// PHP answers null.
type MailTags struct {
	Known bool
	List  []Tag
}

// FormMailTags are the mail tags of a form's template: its form-tags of a
// type and a name.
func FormMailTags(template string) MailTags {
	tags := MailTags{Known: true}
	for _, t := range Scan(template) {
		if strings.Trim(t.Type, " *") != "" && t.Name != "" {
			tags.List = append(tags.List, t)
		}
	}
	return tags
}

// Page is a published page as get_pages() answers it, in its order.
type Page struct {
	ID, Parent int64
	Title      string
}

// Editor is what the markup needs of the request beyond the actions: the
// pages to choose from, a random number for each page menu's ID
// (rand( 0, 1000 )) and the screen.
type Editor struct {
	Pages []Page
	Rand  func(min, max int64) int64
	// Screen is the screen tsdk_utmify() names in the upgrade link: the
	// current screen's ID, admin-ajax in an Ajax action.
	Screen string
}

// PanelHead is the panel's markup before its rows, the nonces given as
// wp_nonce_field() prints them.
type PanelHead struct {
	FormID                     int64
	MetaboxNonce, ActionsNonce string
	Referer, AddonsURL         string
}

// NewFormPanel is save-form.php: the panel of a form not saved yet.
const NewFormPanel = "\n<fieldset>\n\t<div class=\"fields-wrap field-wrap-page-id\">\n\t\t<div class=\"tab-wrap\">\n" +
	"\t\t\t<div class=\"wpcf7r-tab-wrap-inner\">\n\t\t\t\t<div data-tab-inner>\n\t\t\t\t\t<h3>\n" +
	"\t\t\t\t\t\tPlease save your form\t\t\t\t\t</h3>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t</div>\n</fieldset>\n"

func nonceField(name, nonce, referer string) string {
	return `<input type="hidden" id="` + name + `" name="` + name + `" value="` + EscAttr(nonce) + `" />` +
		`<input type="hidden" name="_wp_http_referer" value="` + EscAttr(referer) + `" />`
}

// Panel is settings.php with default-settings.php: the form's actions of
// the default rule, in get_actions()' order, each of a type the port
// draws.
func (e Editor) Panel(head PanelHead, actions []Action, tags MailTags) string {
	var b strings.Builder
	b.WriteString(nonceField("wpcf7_redirect_page_metaboxes_nonce", head.MetaboxNonce, head.Referer))
	b.WriteString("\n<fieldset>\n\t<div class=\"fields-wrap field-wrap-page-id\">\n\t\t<div class=\"tab-wrap\">\n" +
		"\t\t\t<div class=\"wpcf7r-tab-wrap-inner\">\n\t\t\t\t<div data-tab-inner>\n\t\t\t\t\t<div class=\"qs-row\">\n\t\t\t\t\t\t\n" +
		"<div class=\"rcf7-actions-header\">\n\t<h2>\n\t\tSubmission Actions\t</h2>\n\t")
	b.WriteString(strings.Replace(dropdown, "{{form}}", strconv.FormatInt(head.FormID, 10), 1))
	b.WriteString("</div>\n")
	b.WriteString(nonceField("actions-nonce", head.ActionsNonce, head.Referer))
	b.WriteString("<legend>\n\tYou can add actions that will be fired on submission. For details and support check <a href=\"" +
		head.AddonsURL + "\" target=\"_blank\">out our add-ons</a>.</legend>\n\n<div class=\"rcf7-hidden-element\">\n\t" +
		editorArea + "\n</div>\n\n<div class=\"actions-list\">\n\t<div class=\"actions\">\n" +
		"\t\t<table class=\"wp-list-table widefat fixed striped pages\" data-wrapid=\"default\">\n" + tableHead +
		"\t\t\t<tbody id=\"the_list\">\n\t\t\t\t")
	for i, a := range actions {
		b.WriteString(e.Row(a, strconv.Itoa(i+1), tags))
	}
	b.WriteString("\t\t\t</tbody>\n\t\t</table>\n\t</div>\n</div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n" +
		"\t\t</div>\n\t</div>\n</fieldset>\n\n")
	return b.String()
}

// Drawn is whether the port draws an action's row: the redirect and the
// honeypot, the free plugin's actions it ports.
func Drawn(a Action) bool {
	c := class(a.Type())
	return c == "redirect" || c == "honeypot"
}

// typeLabel is get_type_label().
func typeLabel(a Action) string {
	if class(a.Type()) == "honeypot" {
		return "Honeypot"
	}
	return "Redirect"
}

// Row is get_action_row(): an action's line and its settings, order the
// number shown, its menu order where empty.
func (e Editor) Row(a Action, order string, tags MailTags) string {
	id := strconv.FormatInt(a.ID, 10)
	if order == "" || order == "0" {
		order = strconv.FormatInt(a.MenuOrder, 10)
	}
	active := "non-active"
	if a.Get("action_status") != "" {
		active = "active"
	}
	r := strings.NewReplacer("{{id}}", id, "{{active}}", active, "{{order}}", EscHTML(order),
		"{{title}}", EscHTML(a.Title), "{{type}}", typeLabel(a), "{{checked}}", checked(a.Get("action_status")))
	var b strings.Builder
	b.WriteString(r.Replace(rowHead))
	prefix := "[actions][" + id + "]"
	b.WriteString("<div class=\"field-wrap field-wrap-post-title\">\n\t<label for=\"wpcf7-redirect-post-title\">\n" +
		"\t\t<strong>Rule Title</strong>\n\t</label>\n\t<input type=\"text\" class=\"wpcf7-redirect-post-title-fields\" " +
		"placeholder=\"Rule title\" name=\"wpcf7-redirect" + prefix + "[post_title]\" value=\"" + EscAttr(a.Title) + "\">\n</div>\n")
	if class(a.Type()) == "honeypot" {
		b.WriteString(notice("general-alert", "field-notice-info", "Notice!", honeypotNotice))
		b.WriteString(checkbox(prefix, fieldDef{name: "action_status", label: statusLabel(a), value: a.Get("action_status"),
			toggleLabel: statusToggle}))
	} else {
		e.redirectFields(&b, a, prefix, tags)
	}
	b.WriteString(checkbox(prefix, fieldDef{name: "conditional_logic_upsell", label: "Enable Conditional Logic",
		value: "on", show: ".conditional-logic-blocks", disabled: true, tooltip: conditionalTooltip, upsell: "Pro"}))
	b.WriteString("\n<div class=\"conditional-logic-blocks rcf7-conditional-upsell active\">\n" + blocksHead +
		"\t\t\t\t\t\t\t" + Group("block_1", "group-0", prefix, tags) + strings.Replace(blocksTail, "{{screen}}", EscAttr(e.Screen), 1))
	b.WriteString("\t\t\t\t</div>\n\t\t\t</td>\n\t\t</tr>\n\t\t")
	return b.String()
}

func statusLabel(a Action) string {
	if a.Get("action_status") == "on" {
		return "Enabled"
	}
	return "Disabled"
}

func hidden(when bool) string {
	if when {
		return "field-hidden"
	}
	return ""
}

func (e Editor) redirectFields(b *strings.Builder, a Action, prefix string, tags MailTags) {
	external := a.Get("use_external_url") != ""
	selectively := a.Get("http_build_query_selectively") != ""
	b.WriteString(checkbox(prefix, fieldDef{name: "use_external_url", label: "Use custom URL",
		show: ".field-wrap-external_url,.field-wrap-page_id", value: a.Get("use_external_url")}))
	b.WriteString(e.pageSelect(prefix, hidden(external), a.Get("page_id")))
	b.WriteString(text(prefix, fieldDef{name: "external_url", class: hidden(!external), label: "Use external URL",
		placeholder: "Use external URL", tooltip: externalTooltip, value: a.Get("external_url"),
		footer: "<div>" + mailTagsBox(tags, false) + "</div><div class=\"wpcf7-redirect-butify-wrap\"></div>"}))
	b.WriteString(checkbox(prefix, fieldDef{name: "redirect_as_x_form_encoded_url",
		label: "Redirect as X-WWW-FORM-URLENCODED (Form Post)", value: a.Get("redirect_as_x_form_encoded_url")}))
	b.WriteString(checkbox(prefix, fieldDef{name: "open_in_new_tab", label: "Open page in a new tab",
		show: ".field-wrap-open_in_new_tab_notice", value: a.Get("open_in_new_tab")}))
	b.WriteString(notice("open_in_new_tab_notice", noticeClass(a.Get("open_in_new_tab") != ""),
		"<strong>Notice!</strong>", "This option might not work as expected, since browsers often block popup windows. This option depends on the browser settings."))
	b.WriteString(checkbox(prefix, fieldDef{name: "http_build_query", label: "Pass all the fields from the form as URL query parameters",
		show: ".field-wrap-get_param_shortcode", value: a.Get("http_build_query")}))
	b.WriteString(checkbox(prefix, fieldDef{name: "http_build_query_selectively",
		label: "Pass specific fields from the form as URL query parameters",
		show:  ".field-wrap-http_build_query_selectively_fields,.field-wrap-get_param_shortcode",
		value: a.Get("http_build_query_selectively")}))
	b.WriteString(checkbox(prefix, fieldDef{name: "url_encode", label: "Encode passed query parameters", value: a.Get("url_encode")}))
	b.WriteString(text(prefix, fieldDef{name: "http_build_query_selectively_fields", class: hidden(!selectively),
		label: "Fields to pass as URL query parameters, separated by commas:", value: a.Get("http_build_query_selectively_fields"),
		footer: "<div>" + mailTagsBox(tags, true) + "</div><div class=\"wpcf7-redirect-butify-wrap\"></div>"}))
	b.WriteString(notice("get_param_shortcode", noticeClass(selectively), "<strong>[get_param]!</strong>",
		"You can use this tag on the target page to collect the data transferred: [get_param param=\"your-name\"]"))
	b.WriteString(numberField(prefix, fieldDef{name: "delay_redirect_seconds", label: "How many seconds to delay",
		placeholder: "Number of seconds", value: a.Get("delay_redirect_seconds")}))
	b.WriteString(checkbox(prefix, fieldDef{name: "action_status", label: statusLabel(a), show: ".field-wrap-disable_default_email",
		toggleLabel: statusToggle, value: a.Get("action_status")}))
	b.WriteString(notice("disable_default_email", noticeClass(a.Get("action_status") != ""), "<strong>Notice!</strong>",
		"Redirection will always be the last action regardless of the actions order."))
}

func noticeClass(shown bool) string {
	if shown {
		return "field-notice-info"
	}
	return "field-hidden field-notice-info"
}

// fieldDef is a field's settings as get_action_fields() gives them.
type fieldDef struct {
	name, class, label, placeholder, value, show, toggleLabel, tooltip, upsell, footer string
	disabled                                                                           bool
}

// checked is checked( $value, 'on' ).
func checked(value string) string {
	if value == "on" {
		return " checked='checked'"
	}
	return ""
}

// tooltip is cf7r_tooltip(), the tip already as wp_kses_post() leaves it.
func tooltip(tip string) string {
	if tip == "" {
		return ""
	}
	return "<i class=\"dashicons dashicons-editor-help qs-tooltip\"><span class=\"qs-tooltip-inner\">" + tip + "</span></i>"
}

// checkbox is field-checkbox.php.
func checkbox(prefix string, f fieldDef) string {
	var b strings.Builder
	b.WriteString("\n<div\n\tclass=\"field-wrap field-wrap-" + f.name + " " + EscAttr(f.class) + " wpcf7r-checkbox\"\n" +
		"\tdata-toggle=\"" + EscAttr(f.show) + "\"\n>\n\t<label>\n\t\t<input\n\t\t\ttype=\"checkbox\"\n" +
		"\t\t\tclass=\"wpcf7-redirect-" + f.name + "-fields\"\n\t\t\t")
	if !f.disabled {
		b.WriteString("\t\t\t\tname=\"wpcf7-redirect" + prefix + "[" + f.name + "]\"\n\t\t\t")
	}
	b.WriteString("\t\t\t" + checked(f.value) + "\t\t\tdata-toggle-label=\"" + EscAttr(f.toggleLabel) + "\"\n\t\t\t")
	off := ""
	if f.disabled {
		b.WriteString(" disabled='disabled'")
		off = "wpcf7r-on-off-button--disabled"
	}
	b.WriteString("\t\t/>\n\t\t<span class=\"wpcf7r-on-off-button " + off + "\">\n\t\t\t<span class=\"wpcf7r-toggle-button\"></span>\n" +
		"\t\t</span>\n\t\t<strong class=\"checkbox-label\">\n\t\t\t" + f.label + "\t\t</strong>\n\t\t" + tooltip(f.tooltip) + "\t\t")
	if f.upsell != "" {
		b.WriteString("\t\t\t<span class=\"wpcf7r-label-upsell\">\n\t\t\t\t" + EscHTML(f.upsell) + "\t\t\t</span>\n\t\t")
	}
	b.WriteString("\t</label>\n</div>\n")
	return b.String()
}

// notice is field-notice.php.
func notice(name, class, label, subTitle string) string {
	return "<div\n\tclass=\"" + EscAttr("field-wrap field-wrap-"+name+" "+class+" ") + "\"\n>\n\t<div class=\"field-notice\">\n" +
		"\t\t<strong>\n\t\t\t" + label + "\t\t</strong>\n\t\t" + subTitle + "\t</div>\n</div>\n"
}

// text is field-text.php, of a field without a subtitle.
func text(prefix string, f fieldDef) string {
	return "<div class=\"field-wrap field-wrap-" + f.name + " " + EscAttr(f.class) + "\">\n\t" +
		"\t\t<label for=\"wpcf7-redirect-" + f.name + "\">\n\t\t\t<strong>" + EscHTML(f.label) + "</strong>\n\t\t\t" +
		tooltip(f.tooltip) + "\t\t</label>\n\t\n\t\n\t<input type=\"text\" class=\"wpcf7-redirect-" + f.name + "-fields \" " +
		"placeholder=\"" + EscAttr(f.placeholder) + "\" name=\"wpcf7-redirect" + prefix + "[" + f.name + "]\" value=\"" +
		EscAttr(f.value) + "\" >\n\n\t<div class=\"field-footer\">\n\t\t" + f.footer + "\t</div>\n</div>\n"
}

// numberField is field-number.php, of a field without a subtitle.
func numberField(prefix string, f fieldDef) string {
	return "\n<div class=\"field-wrap field-wrap-" + f.name + " " + EscAttr(f.class) + "\">\n\t" +
		"\t\t<label for=\"wpcf7-redirect-" + f.name + "\">\n\t\t\t<strong>" + EscHTML(f.label) + "</strong>\n\t\t\t" +
		tooltip(f.tooltip) + "\t\t</label>\n\t\t\t<input type=\"number\" \n\t\tclass=\"wpcf7-redirect-" + f.name + "-fields\" \n" +
		"\t\tplaceholder=\"" + EscAttr(f.placeholder) + "\" \n\t\tname=\"wpcf7-redirect" + prefix + "[" + f.name + "]\" \n" +
		"\t\tvalue=\"" + EscAttr(f.value) + "\" \n\t\t\t>\n\t<div class=\"field-footer\">\n\t\t\t</div>\n</div>\n"
}

// pageSelect is field-page-select.php over wp_dropdown_pages().
func (e Editor) pageSelect(prefix, class, value string) string {
	id := "page_id-" + strconv.FormatInt(e.Rand(0, 1000), 10)
	return "\n<div class=\"field-wrap field-wrap-page_id " + EscAttr(class) + "\">\n\t<label for=\"wpcf7-redirect-page_id\">\n" +
		"\t\t<strong>Select a page</strong>\n\t</label>\n\t" +
		DropdownPages(e.Pages, "wpcf7-redirect"+prefix+"[page_id]", id, "wpcf7-redirect-page_id-fields", "Select a page", value) +
		"</div>\n"
}

// DropdownPages is wp_dropdown_pages() of every published page, a menu
// with an empty option first; nothing where there is no page.
func DropdownPages(pages []Page, name, id, class, none, selected string) string {
	if len(pages) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<select name='" + EscAttr(name) + "' class='" + EscAttr(class) + "' id='" + EscAttr(id) + "'>\n")
	b.WriteString("\t<option value=\"\">" + none + "</option>\n")
	for _, p := range pageTree(pages) {
		pid := strconv.FormatInt(p.page.ID, 10)
		b.WriteString("\t<option class=\"level-" + strconv.Itoa(p.depth) + "\" value=\"" + pid + "\"")
		if looseEqual(p.page.ID, selected) {
			b.WriteString(` selected="selected"`)
		}
		title := p.page.Title
		if title == "" {
			title = "#" + pid + " (no title)"
		}
		b.WriteString(">" + strings.Repeat("&nbsp;", p.depth*3) + EscHTML(title) + "</option>\n")
	}
	b.WriteString("</select>\n")
	return b.String()
}

type placed struct {
	page  Page
	depth int
}

// pageTree is Walker::walk() of the pages at no depth limit: each top
// level page followed by its children, then those left, the orphans, at
// the top level without their children, by their parents' order. Where no
// page is at the top level, the first page's siblings are.
func pageTree(pages []Page) []placed {
	root := int64(0)
	for _, p := range pages {
		if p.Parent == 0 {
			root = -1
			break
		}
	}
	if root == 0 && len(pages) > 0 {
		root = pages[0].Parent
	} else {
		root = 0
	}
	children := map[int64][]Page{}
	var top []Page
	var parents []int64
	for _, p := range pages {
		if p.Parent == root {
			top = append(top, p)
			continue
		}
		if _, ok := children[p.Parent]; !ok {
			parents = append(parents, p.Parent)
		}
		children[p.Parent] = append(children[p.Parent], p)
	}
	var out []placed
	seen := map[int64]bool{}
	var walk func(p Page, depth int)
	walk = func(p Page, depth int) {
		seen[p.ID] = true
		out = append(out, placed{p, depth})
		list := children[p.ID]
		delete(children, p.ID)
		for _, c := range list {
			walk(c, depth+1)
		}
	}
	for _, p := range top {
		walk(p, 0)
	}
	for _, parent := range parents {
		for _, p := range children[parent] {
			if !seen[p.ID] {
				seen[p.ID] = true
				out = append(out, placed{p, 0})
			}
		}
	}
	return out
}

// looseEqual is $id == $selected, an integer against a text as PHP 8
// compares them.
func looseEqual(id int64, s string) bool {
	if v, ok := number(Trim(s)); ok {
		return toFloat(v) == float64(id)
	}
	return s == strconv.FormatInt(id, 10)
}

// mailTagsBox is get_formatted_mail_tags( $clean ): false, printed as
// nothing, where there is no form.
func mailTagsBox(tags MailTags, clean bool) string {
	if !tags.Known {
		return ""
	}
	var list strings.Builder
	for _, t := range tags.List {
		if clean {
			list.WriteString("<span class='mailtag code'>" + t.Name + ", </span>")
		} else {
			list.WriteString("<span class='mailtag code'>[" + t.Name + "]</span>")
		}
	}
	return "\n\t\t<div class=\"mail-tags-wrapper\">\n\t\t\t<div class=\"mail-tags-title\" data-toggle=\".mail-tags-wrapper-inner\">\n" +
		"\t\t\t\t<strong>Available mail tags</strong> <span class=\"dashicons dashicons-arrow-down\"></span>\n\t\t\t</div>\n" +
		"\t\t\t<div class=\"mail-tags-wrapper-inner field-hidden\">\n\t\t\t\t" + list.String() +
		"\t\t\t\t<div class=\"special-mail-tags\">\n\t\t\t\t\t<br />\n\t\t\t\t\t<div>\n\t\t\t\t\t\t<small>\n" +
		"\t\t\t\t\t\t\tThese tags are available only inside the loop as described by the plugin author\t\t\t\t\t\t</small>\n" +
		"\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t\t"
}

// selectTypes are the form-tag types a condition offers the values of.
var selectTypes = map[string]bool{"select*": true, "radio*": true, "checkbox*": true, "select": true, "radio": true, "checkbox": true}

// ConditionRow is WPCF7R_Html::get_conditional_row_template() of an empty
// condition, disabled as in the free plugin.
func ConditionRow(block, group, row, prefix string, tags MailTags, required bool) string {
	name := "wpcf7-redirect" + EscAttr(prefix) + "[blocks][" + EscAttr(block) + "][groups][" + EscAttr(group) + "][" + EscAttr(row) + "]"
	req := ""
	if required {
		req = "required"
	}
	var b strings.Builder
	b.WriteString("\t\t<tr class=\"row-template\">\n\t\t\t<td>\n\t\t\t\t<select\n\t\t\t\t\tclass=\"wpcf7r-fields\"\n" +
		"\t\t\t\t\tname=\"" + name + "[if]\" " + req + "\t\t\t\t\t disabled='disabled'\t\t\t\t>\n" +
		"\t\t\t\t\t<option\n\t\t\t\t\t\tvalue=\"\"  selected='selected'\t\t\t\t\t>\n\t\t\t\t\t\tSelect\t\t\t\t\t</option>\n\t\t\t\t\t")
	for _, t := range tags.List {
		b.WriteString("\t\t\t\t\t\t\t<option\n\t\t\t\t\t\t\t\tvalue=\"" + EscAttr(t.Name) + "\"\n\t\t\t\t\t\t\t\t\t\t\t\t\t\t\t>\n" +
			"\t\t\t\t\t\t\t\t" + EscHTML(t.Name) + "\t\t\t\t\t\t\t</option>\n\t\t\t\t\t\t\t")
	}
	b.WriteString("\t\t\t\t</select>\n\t\t\t</td>\n\t\t\t<td>\n\t\t\t\t<select\n\t\t\t\t\tclass=\"compare-options\"\n" +
		"\t\t\t\t\tname=\"" + name + "[condition]\" " + req + "\t\t\t\t\t disabled='disabled'\t\t\t\t>\n" + compareOptions +
		"\t\t\t</td>\n\t\t\t<td colspan=\"2\">\n\t\t\t\t")
	for _, t := range tags.List {
		b.WriteString("\t\t\t\t\t\t")
		if selectTypes[t.Type] {
			b.WriteString("\t\t\t\t\t\t\t\t\t\t\t\t\t\t<select class=\"group_row_value group_row_value_select\" style=\"display:none;\" data-rel=\"" +
				EscAttr(t.Name) + "\">\n\t\t\t\t\t\t\t\t<option value=\"\"  selected='selected' > \n" +
				"\t\t\t\t\t\t\t\t\tSelect\t\t\t\t\t\t\t\t</option>\n\t\t\t\t\t\t\t\t")
			for _, raw := range t.RawValues {
				parts := strings.Split(raw, "|")
				value := parts[0]
				if len(parts) > 1 && truthy(parts[1]) {
					value = parts[1]
				}
				chosen := ""
				if value == "" {
					chosen = " selected='selected'"
				}
				b.WriteString("\t\t\t\t\t\t\t\t\t<option value=\"" + EscAttr(value) + "\"\n\t\t\t\t\t\t\t\t\t\t" + chosen +
					"\t\t\t\t\t\t\t\t\t>\n\t\t\t\t\t\t\t\t\t\t" + EscHTML(parts[0]) + "\t\t\t\t\t\t\t\t\t</option>\n\t\t\t\t\t\t\t\t")
			}
			b.WriteString("\t\t\t\t\t\t\t</select>\n\t\t\t\t\t\t")
		}
		b.WriteString("\t\t\t\t\t\t")
	}
	b.WriteString("\t\t\t\t<input\n\t\t\t\t\ttype=\"text\"\n\t\t\t\t\tclass=\"group_row_value wpcf7-redirect-value\" name=\"" + name + "[value]\"\n" + rowTail)
	return b.String()
}

// Group is WPCF7R_Html::group_display() of a group of one empty
// condition.
func Group(block, group, prefix string, tags MailTags) string {
	return "<div class=\"wpcfr-rule-group group-" + EscAttr(group) + "\" data-group-id=\"" + EscAttr(group) + "\">\n" +
		"\t\t\t\t\t<div class=\"group-title title-or\">\n\t\t\t\t\t\t<h3>OR</h3>\n\t\t\t\t\t</div>" + groupRowsStart +
		ConditionRow(block, group, "0", prefix, tags, false) + "</tbody></table></div></div>"
}

// BlockTitle is block-title.php of the footer's new block.
const BlockTitle = "\n<div class=\"block-title \" data-rel=\"new_block\">\n\t\t<span class=\"dashicons dashicons-edit\"></span>\n" +
	"\t<span class=\"dashicons dashicons-yes show-on-edit\" data-rel=\"new_block\"></span>\n" +
	"\t<span class=\"dashicons dashicons-no show-on-edit\" data-rel=\"new_block\"></span>\n" +
	"\t<span class=\"dashicons dashicons-minus show-on-edit remove-block\"></span>\n\t<input\n\t\ttype=\"text\"\n" +
	"\t\tname=\"wpcf7-redirect[actions][action_id][blocks][new_block][block_title]\"\n\t\tvalue=\"New Block\"\n" +
	"\t\tdata-original=\"New Block\"\n\t\treadonly=\"readonly\"\n\t>\n</div>\n"

// Footer is html_fregments(): the templates the editor's script adds
// conditions from, and the mail tags as JSON, where a form was read (a
// new form's mail tags are a text asking to save it).
func Footer(tags MailTags) string {
	const prefix = "[actions][action_id]"
	var b strings.Builder
	b.WriteString(`<script>var wpcfr_template = {"row_html":` + jsonText(ConditionRow("new_block", "new_group", "new_row", prefix, tags, true)) +
		`,"group_html":` + jsonText(Group("new_block", "new_group", prefix, tags)) +
		`,"block_html":` + jsonText(Group("block_1", "group-0", prefix, tags)) +
		`,"block_title_html":` + jsonText(BlockTitle) + `,"mail_tags":`)
	if !tags.Known {
		b.WriteString(jsonText("You need to save your form"))
	} else {
		b.WriteString("[")
		for i, t := range tags.List {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(tagJSON(t))
		}
		b.WriteString("]")
	}
	b.WriteString("}</script>")
	return b.String()
}

func jsonText(s string) string {
	out, _ := EncodeJSON(Str(s))
	return out
}

func jsonList(items []string) string {
	a := NewArray()
	for _, s := range items {
		a.Append(Str(s))
	}
	out, _ := EncodeJSON(ArrV(a))
	return out
}

// tagJSON is a WPCF7_FormTag as wp_json_encode() writes it, its pipes an
// object of private properties.
func tagJSON(t Tag) string {
	return `{"type":` + jsonText(t.Type) + `,"basetype":` + jsonText(t.Basetype) + `,"raw_name":` + jsonText(t.RawName) +
		`,"name":` + jsonText(t.Name) + `,"options":` + jsonList(t.Options) + `,"raw_values":` + jsonList(t.RawValues) +
		`,"values":` + jsonList(t.Values) + `,"pipes":{},"labels":` + jsonList(t.Values) + `,"attr":"","content":""}`
}
