// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import (
	"strconv"
	"strings"

	"go.bytecodealliance.org/cm"
	"oceanwp/internal/hyscribe/sdk/attachments"
	"oceanwp/internal/hyscribe/sdk/dates"
	"oceanwp/internal/hyscribe/sdk/meta"
	"oceanwp/internal/hyscribe/sdk/options"
	"oceanwp/internal/hyscribe/sdk/query"
	"oceanwp/internal/hyscribe/sdk/template"
	"oceanwp/internal/hyscribe/sdk/types"
	"oceanwp/owp"
)

// unserved is whether a template tag failed as one the host does not serve.
func unserved(e types.SdkError) bool {
	s := e.Failed()
	return s != nil && *s == "not served by this host yet"
}

func arg(args []owp.V, i int) owp.V {
	if i < len(args) {
		return args[i]
	}
	return owp.V{}
}

// elsewhere answers a template tag a host does not serve through the SDK's
// other interfaces, as WordPress computes it; ok is false where none does.
func elsewhere(name string, args []owp.V) (v owp.V, ok bool, err error) {
	switch name {
	case "get_post_meta", "get_term_meta":
		kind := types.ObjectKindPost
		if name == "get_term_meta" {
			kind = types.ObjectKindTerm
		}
		r := meta.Get(kind, uint64(max(arg(args, 0).Int(), 0)), arg(args, 1).String())
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		values := r.OK().Slice()
		if owp.Truthy(arg(args, 2)) {
			if len(values) == 0 {
				return owp.S(""), true, nil
			}
			return from(values[0]), true, nil
		}
		out := owp.NewArray()
		for _, value := range values {
			out.Push(from(value))
		}
		return out, true, nil
	case "get_posts":
		q := arg(args, 0)
		if !q.Get("fields").Is("ids") {
			return owp.V{}, false, nil
		}
		// get_posts() is a WP_Query with these set; the IDs are read from its posts.
		q = q.Copy()
		q.Unset("fields")
		q.Set("ignore_sticky_posts", owp.B(true))
		q.Set("no_found_rows", owp.B(true))
		r := query.Posts(owp.EncodeJSON(q))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		out := owp.NewArray()
		for _, p := range r.OK().Posts.Slice() {
			out.Push(owp.I(int64(p.ID)))
		}
		return out, true, nil
	case "found_posts":
		// The main query's found_posts, asked of a search page: the same search as a query of its own.
		search := template.Get("get_search_query", list([]owp.V{owp.B(false)}))
		if search.OK() == nil {
			return owp.V{}, false, nil
		}
		// The host refuses "any": the post types a visitor's search reads, those not excluded from search.
		q := owp.Map("s", from(*search.OK()), "post_type", owp.List("post", "page", "attachment"), "posts_per_page", 1)
		r := query.Posts(owp.EncodeJSON(q))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return owp.I(int64(r.OK().Total)), true, nil
	case "shortcode_tags":
		// No interface lists the registered shortcodes: the port leaves shortcodes in excerpts unstripped.
		return owp.NewArray(), true, nil
	case "get_post_thumbnail_id":
		r := attachments.ThumbnailID(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return owp.I(int64(*r.OK())), true, nil
	case "wp_get_attachment_image":
		attr := arg(args, 3)
		if !attr.IsArray() {
			attr = owp.NewArray()
		}
		r := attachments.Image(uint64(max(arg(args, 0).Int(), 0)), toWIT(orDefault(arg(args, 1), owp.S("thumbnail"))), owp.EncodeJSON(attr))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return owp.S(*r.OK()), true, nil
	case "date_i18n":
		ts := cm.None[int64]()
		if t := arg(args, 1); owp.Truthy(t) {
			ts = cm.Some(t.Int())
		}
		r := dates.DateI18n(arg(args, 0).String(), ts, owp.Truthy(arg(args, 2)))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_time":
		format := arg(args, 0)
		if owp.Empty(format) {
			format = optionText("time_format")
		}
		r := template.Get("get_post_time", list([]owp.V{format}))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_modified_time", "get_the_modified_date":
		r := query.GetPost(postID(owp.V{}))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		p := r.OK().Some()
		if p == nil {
			return owp.B(false), true, nil
		}
		ts := unix(p.ModifiedGmt)
		format := arg(args, 0)
		if owp.Empty(format) {
			format = optionText(map[bool]string{true: "time_format", false: "date_format"}[name == "get_the_modified_time"])
		}
		if format.Is("U") {
			return owp.I(ts), true, nil
		}
		d := dates.WpDate(format.String(), cm.Some(ts))
		if e := d.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return owp.S(*d.OK()), true, nil
	case "get_post_mime_type":
		r := template.Get("get_post_field", list([]owp.V{owp.S("post_mime_type"), arg(args, 0)}))
		if e := r.Err(); e != nil {
			return owp.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_permalink", "get_the_title", "get_post_type":
		// Of the global post, the form without arguments the host serves.
		if len(args) == 1 && args[0].K != owp.Null && postID(args[0]) == postID(owp.V{}) {
			r := template.Get(name, list(nil))
			if e := r.Err(); e != nil {
				return owp.V{}, true, Why(*e)
			}
			return from(*r.OK()), true, nil
		}
		if name == "get_post_type" {
			p, err := post(arg(args, 0))
			if p == nil || err != nil {
				return owp.B(false), true, err
			}
			return owp.S(p.PostType), true, nil
		}
	case "get_post_field":
		// The fields of a post as stored.
		field := strings.TrimPrefix(arg(args, 0).String(), "post_")
		context := arg(args, 2)
		p, err := post(arg(args, 1))
		if p == nil || err != nil {
			return owp.S(""), true, err
		}
		switch field {
		case "author":
			return owp.I(int64(p.Author)), true, nil
		case "parent":
			return owp.I(int64(p.Parent)), true, nil
		case "menu_order":
			return owp.I(int64(p.MenuOrder)), true, nil
		case "ID", "id":
			return owp.I(int64(p.ID)), true, nil
		}
		// The display context applies only the field's own filter, which core leaves empty.
		if c := context.String(); c == "raw" || c == "display" || context.K == owp.Null {
			switch field {
			case "type":
				return owp.S(p.PostType), true, nil
			case "status":
				return owp.S(p.Status), true, nil
			case "name":
				return owp.S(p.Name), true, nil
			case "title":
				return owp.S(p.Title), true, nil
			case "content":
				return owp.S(p.Content), true, nil
			case "excerpt":
				return owp.S(p.Excerpt), true, nil
			}
		}
	case "has_excerpt":
		p, err := post(arg(args, 0))
		if err != nil {
			return owp.V{}, true, err
		}
		return owp.B(p != nil && p.Excerpt != ""), true, nil
	case "the_category":
		// the_category( $separator, $parents ) echoes get_the_category_list() of the
		// global post; a $parents other than "multiple" or "single" names none.
		if parents := strings.ToLower(arg(args, 1).String()); len(args) <= 2 && parents != "multiple" && parents != "single" {
			r := template.Get("get_the_category_list", list(args[:min(len(args), 1)]))
			if e := r.Err(); e != nil {
				return owp.V{}, true, Why(*e)
			}
			return from(*r.OK()), true, nil
		}
	case "get_header_textcolor":
		// The theme's custom header names no default colour.
		return owp.S(optionText("theme_mods_oceanwp").Get("header_textcolor").String()), true, nil
	case "has_header_image", "has_header_video":
		// Only the answer for no header image or video set is known here.
		mods := optionText("theme_mods_oceanwp")
		image := mods.Get("header_image").String()
		if name == "has_header_image" && (image == "" || image == "remove-header") {
			return owp.B(false), true, nil
		}
		if name == "has_header_video" && owp.Empty(mods.Get("header_video")) && owp.Empty(mods.Get("external_header_video")) {
			return owp.B(false), true, nil
		}
	case "display_header_text":
		// The theme's custom header keeps header text and names no default colour.
		color := optionText("theme_mods_oceanwp").Get("header_textcolor")
		return owp.B(color.String() != "blank"), true, nil
	case "do_shortcode":
		// Text with no opening bracket holds no shortcode.
		if text := arg(args, 0).String(); !strings.Contains(text, "[") {
			return owp.S(text), true, nil
		}
	case "wpautop":
		if text, ok := oneParagraph(arg(args, 0).String()); ok {
			return owp.S(text), true, nil
		}
	}
	return owp.V{}, false, nil
}

// inline are the elements wpautop() leaves inside a paragraph untouched.
var inline = map[string]bool{"a": true, "span": true, "strong": true, "em": true, "b": true, "i": true, "code": true, "small": true, "abbr": true}

// oneParagraph is wpautop() of one line holding only inline elements, which
// it wraps in a paragraph; ok is false for any other text.
func oneParagraph(text string) (string, bool) {
	if strings.Trim(text, " \t\n\r\x00\x0b") == "" {
		return "", true
	}
	if strings.ContainsAny(text, "\n\r") {
		return "", false
	}
	for rest := text; ; {
		i := strings.IndexByte(rest, '<')
		if i < 0 {
			break
		}
		rest = strings.TrimPrefix(rest[i+1:], "/")
		end := strings.IndexAny(rest, " >/")
		if end <= 0 || !inline[strings.ToLower(rest[:end])] {
			return "", false
		}
	}
	return "<p>" + text + "</p>\n", true
}

func orDefault(v, def owp.V) owp.V {
	if v.K == owp.Null {
		return def
	}
	return v
}

// postID is a tag's post argument, the current post where none is given.
// post is the stored post of an ID, the global post for none.
func post(id owp.V) (*query.Post, error) {
	r := query.GetPost(postID(id))
	if e := r.Err(); e != nil {
		return nil, Why(*e)
	}
	return r.OK().Some(), nil
}

func postID(v owp.V) uint64 {
	if v.K == owp.Null {
		if r := template.Get("get_the_ID", list(nil)); r.OK() != nil {
			v = from(*r.OK())
		}
	}
	return uint64(max(v.Int(), 0))
}

func optionText(name string) owp.V {
	if r := options.Get(name); r.OK() != nil {
		if some := r.OK().Some(); some != nil {
			return from(*some)
		}
	}
	return owp.S("")
}

// unix is the timestamp of a GMT date as MySQL stores it, "Y-m-d H:i:s".
func unix(date string) int64 {
	n := func(from, to int) int64 {
		if to > len(date) {
			return 0
		}
		v, _ := strconv.ParseInt(date[from:to], 10, 64)
		return v
	}
	y, m, d := n(0, 4), n(5, 7), n(8, 10)
	if m <= 2 {
		y--
		m += 12
	}
	era := y / 400
	yoe := y - era*400
	doy := (153*(m-3)+2)/5 + d - 1
	days := era*146097 + yoe*365 + yoe/4 - yoe/100 + doy - 719468
	return days*86400 + n(11, 13)*3600 + n(14, 16)*60 + n(17, 19)
}
