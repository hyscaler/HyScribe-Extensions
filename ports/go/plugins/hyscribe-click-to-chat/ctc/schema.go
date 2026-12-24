// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import "strconv"

// node is a node of HT_CTC_Schema's tree: a string leaf with its sanitizer,
// a list of items, or an object of named properties.
type node struct {
	kind     string // "string", "array" or "object"
	sanitize string
	def      *Value
	enum     []string
	props    []prop
	items    *node
}

type prop struct {
	key string
	n   *node
}

// leaf is a string entry: its default, sanitizer and choices, any left out.
func leaf(def any, sanitize string, enum ...string) *node {
	n := &node{kind: "string", sanitize: sanitize, enum: enum}
	if s, ok := def.(string); ok {
		v := Str(s)
		n.def = &v
	}
	return n
}

// plain is an entry with nothing but its key.
func plain() *node { return leaf(nil, "") }

func object(kv ...any) *node {
	n := &node{kind: "object"}
	for i := 0; i < len(kv); i += 2 {
		n.props = append(n.props, prop{kv[i].(string), kv[i+1].(*node)})
	}
	return n
}

// list is a list of items, with its default.
func list(item *node, def *Value) *node { return &node{kind: "array", items: item, def: def} }

// defaultsOf is HT_CTC_Schema::defaults_of(): a node's default, an
// object's with each property's default it does not set; Null for none.
func defaultsOf(n *node) Value {
	var own Value
	if n.def != nil {
		own = *n.def
	}
	if n.kind != "object" || own.K != Null && own.K != Arr || len(n.props) == 0 {
		return own
	}
	out := NewArray()
	if own.K == Arr {
		out = own.A.Copy()
	}
	for _, p := range n.props {
		if v := defaultsOf(p.n); v.K != Null {
			if _, ok := out.Get(p.key); !ok {
				out.Set(p.key, v)
			}
		}
	}
	if out.Len() == 0 && own.K == Null {
		return Value{}
	}
	return ArrV(out)
}

// child is HT_CTC_Schema::child(): the node a key of a value of n takes.
func (n *node) child(key string) *node {
	switch n.kind {
	case "array":
		if key != "" && isAllDigits(key) {
			return n.items
		}
	case "object":
		for _, p := range n.props {
			if p.key == key && key != "" {
				return p.n
			}
		}
	}
	return nil
}

func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// allows is HT_CTC_Schema::allows(): a value one of the leaf's choices.
func (n *node) allows(v string) bool {
	if n.enum == nil {
		return true
	}
	for _, c := range n.enum {
		if c == v {
			return true
		}
	}
	return false
}

// listPaths is HT_CTC_Schema::list_paths(): the paths of every list in the
// tree, `*` for an item.
func listPaths(n *node, prefix []string) [][]string {
	switch n.kind {
	case "array":
		out := [][]string{prefix}
		if n.items != nil {
			out = append(out, listPaths(n.items, append(append([]string{}, prefix...), "*"))...)
		}
		return out
	case "object":
		var out [][]string
		for _, p := range n.props {
			for _, path := range listPaths(p.n, append(append([]string{}, prefix...), p.key)) {
				if !hasPath(out, path) {
					out = append(out, path)
				}
			}
		}
		return out
	}
	return nil
}

func hasPath(paths [][]string, path []string) bool {
	for _, p := range paths {
		if samePath(p, path, false) {
			return true
		}
	}
	return false
}

// samePath compares two paths, `*` in a matching any key where wild.
func samePath(a, b []string, wild bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] && !(wild && a[i] == "*") {
			return false
		}
	}
	return true
}

// isListAt is HT_CTC_Schema::is_list_at().
func isListAt(lists [][]string, path []string) bool {
	for _, l := range lists {
		if samePath(l, path, true) {
			return true
		}
	}
	return false
}

// pageRule is a page's show or hide entry of the display settings.
func pageRule() *node { return leaf(nil, "", "g", "show", "hide") }

const (
	sanEmojiText = "ctc_sanitize_emoji_text"
	sanEmojiArea = "ctc_sanitize_emoji_textarea"
	sanEditor    = "ctc_sanitize_text_editor"
	sanCSS       = "ctc_sanitize_custom_css"
	sanURL       = "ctc_sanitize_url"
	sanNumber    = "ctc_sanitize_whatsapp_number"
	sanSuffix    = "ctc_sanitize_normalize_css_suffix"
	sanTextarea  = "sanitize_textarea_field"
)

// display is the display settings' block; listed sets the defaults of the
// page and category lists, which only the chat's have. Custom post types
// would add their keys: the host does not list them (get_post_types()).
func display(listed bool) *node {
	var lists any
	if listed {
		lists = ""
	}
	return object("global_display", leaf("show", "", "show", "hide"),
		"home", pageRule(), "posts", pageRule(), "pages", pageRule(), "archive", pageRule(),
		"category", pageRule(), "page_404", pageRule(), "woo_product", pageRule(), "woo_shop", pageRule(),
		"woo_cart", pageRule(), "woo_checkout", pageRule(), "woo_order_received", pageRule(),
		"woo_account", pageRule(),
		"list_hideon_pages", leaf(lists, ""), "list_hideon_cat", leaf(lists, ""),
		"list_showon_pages", leaf(lists, ""), "list_showon_cat", leaf(lists, ""))
}

// placement is the style and position keys the chat, group and share
// share, with their own defaults.
func placement(style, side1, side1Value, side2, side2Value, mobileSide1, mobileSide2, mobileValue string) []any {
	return []any{
		"style_desktop", leaf(style, ""),
		"position_type", plain(),
		"side_1", leaf(side1, "", "top", "bottom"),
		"side_1_value", leaf(side1Value, sanSuffix),
		"side_2", leaf(side2, "", "left", "right"),
		"side_2_value", leaf(side2Value, sanSuffix),
		"same_settings", leaf("1", ""),
		"style_mobile", leaf("2", ""),
		"position_type_mobile", plain(),
		"mobile_side_1", leaf(mobileSide1, "", "top", "bottom"),
		"mobile_side_1_value", leaf(mobileValue, sanSuffix),
		"mobile_side_2", leaf(mobileSide2, "", "left", "right"),
		"mobile_side_2_value", leaf(mobileValue, sanSuffix),
		"select_styles_issue", plain(),
	}
}

func params(rows ...string) *node {
	def := NewArray()
	for i := 0; i < len(rows); i += 2 {
		row := NewArray()
		row.Set("key", Str(rows[i]))
		row.Set("value", Str(rows[i+1]))
		def.Append(ArrV(row))
	}
	v := ArrV(def)
	return list(object("key", plain(), "value", plain()), &v)
}

func shown() []any {
	return []any{
		"display_desktop", leaf("show", "", "show", "hide"),
		"display_mobile", leaf("show", "", "show", "hide"),
	}
}

func cta(def string, enum ...string) []any {
	if len(enum) == 0 {
		enum = []string{"hover", "show", "hide"}
	}
	return []any{"cta_type", leaf(def, "", enum...)}
}

var styles = []string{"1", "2", "3", "3_1", "4", "5", "7", "7_1", "8", "99"}

// groups are the settings groups, HT_CTC_Settings_Data::get_group_names(),
// in order.
var groups = []string{"ht_ctc_chat_options", "ht_ctc_othersettings", "ht_ctc_code_blocks",
	"ht_ctc_greetings_options", "ht_ctc_greetings_1", "ht_ctc_greetings_2", "ht_ctc_greetings_settings",
	"ht_ctc_admin_settings", "ht_ctc_s1", "ht_ctc_s2", "ht_ctc_s3", "ht_ctc_s3_1", "ht_ctc_s4", "ht_ctc_s5",
	"ht_ctc_s6", "ht_ctc_s7", "ht_ctc_s7_1", "ht_ctc_s8", "ht_ctc_s99", "ht_ctc_cs_options",
	"ht_ctc_woo_options", "ht_ctc_group", "ht_ctc_share"}

var schemas = map[string]func() *node{}

func init() {
	join := func(parts ...[]any) []any {
		var out []any
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	schemas["ht_ctc_chat_options"] = func() *node {
		return object(join([]any{
			"cc", leaf("", ""), "num", leaf("", ""),
			"number", leaf("", sanNumber),
			"pre_filled", leaf("", sanEmojiArea),
			"call_to_action", leaf("WhatsApp us", sanEmojiText),
		}, placement("2", "bottom", "15px", "right", "15px", "bottom", "right", "10px"), []any{
			"url_target_d", leaf(nil, "", "_blank", "popup", "_self"),
			"url_structure_d", leaf(nil, "", "default", "web", "custom_url"),
			"custom_url_d", plain(),
			"url_structure_m", leaf(nil, "", "default", "wa_colon", "custom_url"),
			"custom_url_m", plain(),
		}, shown(), []any{"display", display(true)})...)
	}
	schemas["ht_ctc_othersettings"] = func() *node {
		return object(
			"amp", leaf("1", ""), "an_delay", leaf("0", ""), "an_itr", leaf("1", ""),
			"an_type", leaf("no-animation", "", "no-animation", "bounce", "flash", "pulse", "heartBeat", "flip", "tada"),
			"analytics", leaf(nil, "", "all", "session"),
			"aria", plain(),
			"chat_load_hook", leaf(nil, "", "wp_footer", "get_footer", "wp_head"),
			"chat_wrapper_tag", leaf(nil, "", "", "button", "a"),
			"delete_options", plain(), "disable_page_level_settings", plain(), "disable_tinymce", plain(),
			"enable_group", plain(), "enable_share", plain(),
			"fb_pixel", leaf("1", ""), "g_an", leaf("ga4", ""), "g_an_event_name", leaf("click to chat", ""),
			"gtm", leaf("1", ""), "gtm_event_name", leaf("Click to Chat", ""),
			"js_load", leaf(nil, "", "", "defer", "async"),
			"no-intl", plain(), "notification_badge", plain(), "notification_bg_color", plain(),
			"notification_border_color", plain(), "notification_count", plain(),
			"notification_text_color", plain(), "notification_time", plain(),
			"pixel_custom_event_name", leaf("Click to Chat by HoliThemes", ""),
			"pixel_event_type", leaf("trackCustom", "", "trackCustom", "track"),
			"pixel_standard_event_name", leaf("Lead", "", "Lead", "Contact", "Purchase", "Schedule", "Subscribe", "ViewContent"),
			"hook_url", leaf(nil, sanURL),
			"webhook_format", leaf(nil, "", "json", "string"),
			"show_effect", leaf("corner", "", "no-show-effects", "center", "corner"),
			"zindex", plain(),
			"g_an_params", params("number", "{number}", "title", "{title}", "url", "{url}"),
			"gtm_params", params("type", "chat", "number", "{number}", "title", "{title}", "url", "{url}", "ref", "dataLayer push"),
			"pixel_params", params("Category", "Click to Chat for WhatsApp", "ID", "{number}", "Title", "{title}", "URL", "{url}"),
			"hook_v", list(plain(), nil),
		)
	}
	schemas["ht_ctc_code_blocks"] = func() *node { return object("custom_css", leaf(nil, sanCSS)) }
	schemas["ht_ctc_greetings_options"] = func() *node {
		return object(
			"greetings_template", leaf("no", ""),
			"header_content", leaf(`<p><span style="color: #ffffff;font-size: 17px;font-weight:500;">{site}</span></p><p><span style="color: #ffffff;font-size: 12px;">Typically replies within minutes</span></p>`, sanEditor),
			"g_header_image", leaf(nil, sanURL),
			"g_header_online_status_color", leaf("#06e376", ""),
			"g_header_offline_status_color", plain(),
			"g_header_online_status", leaf("1", ""),
			"g_device", leaf("all", ""),
			"g_init", leaf("default", ""),
			"main_content", leaf(`<span style="font-size:14px;">Any questions related to {title}?</span>`, sanEditor),
			"bottom_content", leaf(`<p style="text-align: center;"><span style="font-size: 12px;">Online | Privacy policy</span></p>`, sanEditor),
			"call_to_action", leaf("WhatsApp Us", sanEmojiText),
		)
	}
	schemas["ht_ctc_greetings_1"] = func() *node {
		return object("header_bg_color", leaf("#075e54", ""), "main_bg_color", leaf("#ece5dd", ""),
			"message_box_bg_color", leaf("#dcf8c6", ""), "main_bg_image", leaf("1", ""),
			"cta_style", leaf("7_1", "", "1", "7_1"))
	}
	schemas["ht_ctc_greetings_2"] = func() *node { return object("bg_color", leaf("#ffffff", "")) }
	schemas["ht_ctc_greetings_settings"] = func() *node {
		return object("is_opt_in", plain(), "opt_in", leaf("Accept Privacy Policy", sanEditor),
			"g_device", leaf(nil, "", "all", "desktop", "mobile"),
			"g_position", leaf(nil, "", "next", "modal"),
			"g_size", leaf("m", "", "s", "m", "l"),
			"g_init", leaf(nil, "", "default", "open", "close"),
			"g_first_setup", leaf(Version, ""))
	}
	schemas["ht_ctc_admin_settings"] = func() *node {
		return object("theme", leaf("light", "", "light", "dark", "system"), "auto_save", plain(), "admin_ui", plain())
	}
	schemas["ht_ctc_s1"] = func() *node {
		return object("s1_text_color", leaf("", ""), "s1_bg_color", leaf("", ""), "s1_add_icon", leaf("1", ""),
			"s1_icon_color", leaf("#25d366", ""), "s1_icon_size", leaf("16px", sanSuffix), "s1_m_fullwidth", plain())
	}
	ctaColors := func(text, bg, size string) []any {
		return []any{"cta_textcolor", leaf(text, ""), "cta_bgcolor", leaf(bg, ""), "cta_font_size", leaf(size, sanSuffix)}
	}
	schemas["ht_ctc_s2"] = func() *node {
		return object(join([]any{"s2_img_size", leaf("50px", sanSuffix)}, cta("hover"), ctaColors("#ffffff", "#25D366", "15px"))...)
	}
	schemas["ht_ctc_s3"] = func() *node {
		return object(join([]any{"s3_img_size", leaf("50px", sanSuffix)}, cta("hover"), ctaColors("#ffffff", "#25d366", "13px"))...)
	}
	schemas["ht_ctc_s3_1"] = func() *node {
		return object(join([]any{
			"s3_img_size", leaf("36px", sanSuffix), "s3_padding", leaf("16px", sanSuffix),
			"s3_bg_color", leaf("#25D366", ""), "s3_bg_color_hover", leaf("#25D366", ""),
			"s3_box_shadow", leaf("1", ""), "s3_box_shadow_hover", leaf("1", ""),
		}, cta("hover"), ctaColors("#ffffff", "#25d366", "15px"))...)
	}
	schemas["ht_ctc_s4"] = func() *node {
		return object("s4_text_color", leaf("#7f7d7d", ""), "s4_bg_color", leaf("#e4e4e4", ""),
			"s4_img_position", leaf("left", "", "left", "right"), "s4_img_url", leaf("", sanURL),
			"s4_img_size", leaf("32px", sanSuffix))
	}
	schemas["ht_ctc_s5"] = func() *node {
		return object("s5_line_1", leaf("", ""), "s5_line_2", leaf("We will respond as soon as possible", ""),
			"s5_line_1_color", leaf("#000000", ""), "s5_line_2_color", leaf("#000000", ""),
			"s5_background_color", leaf("#ffffff", ""), "s5_border_color", leaf("#dddddd", ""),
			"s5_img", leaf("", sanURL), "s5_img_height", leaf("70px", sanSuffix), "s5_img_width", leaf("70px", sanSuffix),
			"s5_content_height", leaf("70px", sanSuffix), "s5_content_width", leaf("270px", sanSuffix),
			"s5_img_position", leaf("right", "", "left", "right"))
	}
	decoration := []string{"", "initial", "underline", "overline", "line-through", "inherit"}
	schemas["ht_ctc_s6"] = func() *node {
		return object("s6_txt_color", leaf("", ""), "s6_txt_color_on_hover", leaf("", ""),
			"s6_txt_decoration", leaf("", "", decoration...), "s6_txt_decoration_on_hover", leaf("", "", decoration...))
	}
	schemas["ht_ctc_s7"] = func() *node {
		return object(join([]any{
			"s7_icon_size", leaf("20px", sanSuffix), "s7_icon_color", leaf("#ffffff", ""),
			"s7_icon_color_hover", leaf("#f4f4f4", ""), "s7_border_size", leaf("12px", sanSuffix),
			"s7_border_color", leaf("#25D366", ""), "s7_border_color_hover", leaf("#25d366", ""),
			"s7_border_radius", leaf("50%", sanSuffix),
		}, cta("hover"), []any{"cta_textcolor", leaf("#ffffff", ""), "cta_bgcolor", leaf("#25d366", ""),
			"cta_font_size", leaf(nil, sanSuffix)})...)
	}
	schemas["ht_ctc_s7_1"] = func() *node {
		return object(join([]any{
			"s7_icon_size", leaf("20px", sanSuffix), "s7_icon_color", leaf("#ffffff", ""),
			"s7_icon_color_hover", leaf("#f4f4f4", ""), "s7_border_size", leaf("12px", sanSuffix),
			"s7_bgcolor", leaf("#25D366", ""), "s7_bgcolor_hover", leaf("#00d34d", ""),
		}, cta("hover", "hover", "show"), []any{"cta_font_size", leaf(nil, sanSuffix)})...)
	}
	schemas["ht_ctc_s8"] = func() *node {
		return object("s8_txt_color", leaf("#ffffff", ""), "s8_txt_color_on_hover", leaf("#ffffff", ""),
			"s8_bg_color", leaf("#26a69a", ""), "s8_bg_color_on_hover", leaf("#26a69a", ""),
			"s8_icon_color", leaf("#ffffff", ""), "s8_icon_color_on_hover", leaf("#ffffff", ""),
			"s8_icon_position", leaf("left", "", "left", "right", "hide"),
			"s8_text_size", leaf("16px", sanSuffix), "s8_icon_size", leaf("16px", sanSuffix),
			"s8_btn_size", leaf("btn", "", "btn", "btn-large"), "s8_m_fullwidth", plain())
	}
	schemas["ht_ctc_s99"] = func() *node {
		return object("s99_dekstop_img_url", leaf("", sanURL), "s99_mobile_img_url", leaf("", sanURL),
			"s99_desktop_img_height", leaf("50px", sanSuffix), "s99_desktop_img_width", leaf("", sanSuffix),
			"s99_mobile_img_height", leaf("50px", sanSuffix), "s99_mobile_img_width", leaf("", sanSuffix))
	}
	schemas["ht_ctc_cs_options"] = func() *node {
		return object("count", leaf("1", ""), "display_allstyles", leaf("", ""))
	}
	positions := []string{"select", "woocommerce_before_main_content", "woocommerce_before_single_product",
		"woocommerce_before_single_product_summary", "woocommerce_single_product_summary",
		"woocommerce_before_add_to_cart_form", "woocommerce_before_add_to_cart_button",
		"woocommerce_after_add_to_cart_button", "woocommerce_after_add_to_cart_form",
		"woocommerce_after_single_product", "woocommerce_after_single_product_summary"}
	margins := func(prefix string) []any {
		var out []any
		for _, side := range []string{"top", "bottom", "left", "right"} {
			out = append(out, prefix+"_margin_"+side, leaf(nil, sanSuffix))
		}
		return out
	}
	schemas["ht_ctc_woo_options"] = func() *node {
		return object(join([]any{
			"woo_pre_filled", leaf("", sanTextarea), "woo_call_to_action", leaf("", ""),
			"woo_position", leaf(nil, "", positions...), "woo_style", leaf(nil, "", styles...),
			"woo_single_layout_cart_btn", plain(), "woo_single_position_center", plain(),
			"woo_single_block_type", leaf(nil, "", "block", "inline", "inline-block"),
		}, margins("woo_single"), []any{
			"woo_shop_add_whatsapp", plain(), "woo_shop_pre_filled", leaf(nil, sanTextarea),
			"woo_shop_call_to_action", plain(), "woo_shop_style", leaf(nil, "", styles...),
			"woo_shop_layout_cart_btn", plain(), "woo_shop_position_center", plain(),
		}, margins("woo_shop"))...)
	}
	schemas["ht_ctc_group"] = func() *node {
		return object(join([]any{
			"group_id", leaf("", ""), "call_to_action", leaf("WhatsApp Group", sanEmojiText),
		}, placement("4", "bottom", "10px", "left", "10px", "bottom", "left", "10px"), shown(),
			[]any{"display", display(false)})...)
	}
	schemas["ht_ctc_share"] = func() *node {
		return object(join([]any{
			"share_text", leaf("Checkout this Awesome page {{url}}", ""), "webandapi", plain(),
			"call_to_action", leaf("WhatsApp Share", sanEmojiText),
		}, placement("1", "top", "10px", "right", "10px", "top", "right", "10px"), shown(),
			[]any{"display", display(false)})...)
	}
}

// schema is HT_CTC_Settings_Data::get_schema() of a group, nil for one
// that is not a settings group.
func schema(group string) *node {
	if f, ok := schemas[group]; ok {
		return f()
	}
	return nil
}

// isGroup is whether a name is a settings group.
func isGroup(name string) bool {
	_, ok := schemas[name]
	return ok
}

// itoa is strconv.Itoa, for the index of a list's item.
func itoa(i int) string { return strconv.Itoa(i) }
