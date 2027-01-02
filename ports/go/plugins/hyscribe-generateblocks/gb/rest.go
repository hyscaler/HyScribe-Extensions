// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"regexp"
	"strconv"
	"strings"
)

// The REST routes the editor's scripts call, under generateblocks/v1.

// Success is GenerateBlocks_Rest::success().
func Success(response V) V { return Map("success", true, "response", response) }

// UpdateSettings is GenerateBlocks_Rest::update_settings(): the option to
// store, whether to store it, and the answer's message. Keys sent as they
// are stored, and keys the option has no default for, are dropped; the rest
// are sanitized over the stored option.
func (e *Env) UpdateSettings(sent, stored V) (V, bool, string) {
	if stored.K == Null || (stored.K == Bool && !Truthy(stored)) {
		stored = NewArray()
	}
	known := e.Host.Apply("generateblocks_option_defaults",
		Map("container_width", 1100, "sync_responsive_previews", true, "disable_google_fonts", true))
	changed := NewArray()
	if sent.K == Arr {
		for _, key := range sent.A.Keys {
			value := sent.Get(key)
			if stored.K == Arr && stored.Isset(key) && Identical(stored.Get(key), value) {
				continue
			}
			if known.K != Arr || !known.Exists(key) {
				continue
			}
			changed.Set(key, e.sanitizeSetting(key, value))
		}
	}
	if changed.Len() == 0 && Empty(sentScalar(sent)) {
		return stored, false, "No changes found."
	}
	if changed.Len() == 0 || stored.K != Arr {
		return stored, false, "Settings saved."
	}
	return Merge(stored, changed), true, "Settings saved."
}

// sentScalar is what empty() reads of settings that are not an array,
// which foreach leaves as they are.
func sentScalar(sent V) V {
	if sent.K == Arr {
		return NewArray()
	}
	return sent
}

// sanitizeSetting is GenerateBlocks_Rest::sanitize_value() of a known key.
func (e *Env) sanitizeSetting(key string, value V) V {
	switch key {
	case "container_width":
		return absint(value)
	case "sync_responsive_previews", "disable_google_fonts", "gb_use_v1_blocks":
		return restBool(value)
	}
	return e.Host.Call("sanitize_text_field", value)
}

// Identical is PHP's ===.
func Identical(a, b V) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case Arr:
		return EncodeJSON(a) == EncodeJSON(b)
	case Str:
		return a.S == b.S
	case Int, Bool:
		return a.I == b.I && Truthy(a) == Truthy(b)
	case Float:
		return a.F == b.F
	}
	return true
}

// Onboarded is what GenerateBlocks_Rest::onboarding() stores in the user's
// generateblocks_onboarding meta: the key sent set to true.
func Onboarded(stored, key V) V {
	if !Truthy(stored) {
		stored = NewArray()
	}
	if stored.K != Arr {
		// PHP cannot add a key to a string or a number: the request fails.
		return none
	}
	out := stored.Copy()
	out.Set(arrayKey(key), B(true))
	return out
}

// arrayKey is the array key PHP makes of a value.
func arrayKey(key V) string {
	switch key.K {
	case Null:
		return ""
	case Bool:
		if Truthy(key) {
			return "1"
		}
		return "0"
	case Float:
		return I(key.Int()).String()
	}
	return key.String()
}

var sizeSuffix = regexp.MustCompile(`-\d+x\d+(\.\w{3,4})$`)

// AttachmentURL is the URL get_attachment_by_url() looks up: a size's
// -300x300 suffix taken off.
func AttachmentURL(url string) string { return sizeSuffix.ReplaceAllString(url, "$1") }

// AttachmentSizes is the sizes part of get_attachment_by_url()'s answer:
// each size whose file is not the full one.
func AttachmentSizes(full string, sizes []string, src func(size string) []string) V {
	out := NewArray()
	for _, size := range sizes {
		s := src(size)
		if s == nil || s[0] == full {
			continue
		}
		out.Set(size, Map("url", s[0], "width", I(numberOf(s[1])), "height", I(numberOf(s[2]))))
	}
	return out
}

func numberOf(s string) int64 { return S(s).Int() }

var (
	bracesPattern = regexp.MustCompile(`\{\{(.*?)\}\}`)
	tagNameSplit  = regexp.MustCompile(`[\s|]`)
)

// TagReplacements is GenerateBlocks_Dynamic_Tags::get_dynamic_tag_replacements():
// each known tag of the content with its value for the editor's preview,
// and its title as the fallback. A user who may not author dynamic data
// gets each tag replaced by nothing. PHP keeps a trusted user's answer in
// the object cache for an hour; it is worked out again here.
func (e *Env) TagReplacements(content, context V, s EditorSite, user int64) V {
	out := NewArray()
	if content.K != Str {
		return out
	}
	postID := int64(0)
	if context.K == Arr {
		postID = absint(context.Get("postId")).Int()
	}
	fallbackID := postID
	trusted := e.canAuthorDynamicData(s)
	titles := map[string]string{}
	for _, t := range decoded(editorTags).Values() {
		titles[t.Get("tag").String()] = t.Get("title").String()
	}
	ctx := &Ctx{PostID: postID}
	for _, m := range bracesPattern.FindAllStringSubmatch(content.S, -1) {
		tag := m[1]
		name := tagNameSplit.Split(tag, 2)[0]
		def := findTag(name)
		if def == nil {
			continue
		}
		original := "{{" + tag + "}}"
		if !trusted {
			out.Push(Map("original", original, "replacement", "", "fallback", titles[name]))
			continue
		}
		if def.kind == "user" {
			fallbackID = user
		}
		full := tag
		id := strconv.FormatInt(fallbackID, 10)
		if !strings.Contains(tag, " ") {
			full = tag + " id:" + id
		} else if !strings.Contains(tag, "id:") {
			full = tag + "|id:" + id
		}
		replaced := e.replaceTags("{{"+full+"}}", &Block{}, NewArray(), ctx)
		out.Push(Map("original", original, "replacement", e.previewReplacement(replaced), "fallback", titles[name]))
	}
	return out
}

// previewReplacement is sanitize_preview_replacement(): markup through
// wp_kses_post(), as the port's meta tags filter it (README).
func (e *Env) previewReplacement(r string) string {
	if !strings.ContainsAny(r, "<>") {
		return r
	}
	return e.Host.Call("wp_kses_post", S(r)).String()
}

// canUseQueryBlocks is user_can_use_query_blocks().
func (e *Env) canUseQueryBlocks(s EditorSite) bool {
	c := e.Host.Apply("generateblocks_query_block_capability", S(""))
	if c.K == Str && c.S != "" {
		return s.Can(c.S)
	}
	return e.canAuthorDynamicData(s)
}

// orNull is PHP's $v ?? $fallback.
func orNull(v, fallback V) V {
	if v.K == Null {
		return fallback
	}
	return v
}

func scalar(v V) bool { return v.K != Null && v.K != Arr }

// EditorQueryArgs are the WP_Query arguments of GenerateBlocks_Query_Utils::get_wp_query()
// for the request's parameters. A user who may not use Query blocks gets
// the latest posts whatever was sent.
func (e *Env) EditorQueryArgs(p V, s EditorSite) V {
	args := p.Get("args")
	if args.K != Arr {
		args = NewArray()
	}
	pv := orNull(orNull(args.Get("paged"), p.Get("page")), I(1))
	page := int64(1)
	if scalar(pv) {
		page = pv.Int()
	}
	if page < 1 {
		page = 1
	}
	attrs := orNull(p.Get("attributes"), NewArray())
	context := orNull(p.Get("context"), NewArray())
	queryType := orNull(p.Get("queryType"), S("WP_Query"))
	current := Map("post_id", p.Get("postId"), "author_id", p.Get("authorId"))
	if !e.canUseQueryBlocks(s) {
		args = Map("post_type", "post", "post_status", "publish", "ignore_sticky_posts", true, "no_found_rows", true)
		page, attrs, context, queryType = 1, NewArray(), NewArray(), S("WP_Query")
		current = Map("post_id", none, "author_id", none)
	}
	args = e.Host.Apply("generateblocks_rest_get_wp_query_args", args, Map("page", I(page), "attributes", attrs,
		"context", context, "current", current, "query_type", queryType))
	if args.K != Arr {
		args = NewArray()
	}
	limit := e.editorPostsCap()
	perPage := args.Get("posts_per_page")
	if perPage.K == Null {
		perPage = orNull(e.Host.Call("get_option", S("posts_per_page")), I(10))
	}
	if !scalar(perPage) || !perPage.IsNumeric() || perPage.Int() < 1 || perPage.Int() > limit {
		perPage = I(limit)
	}
	args.Set("posts_per_page", I(perPage.Int()))
	return e.queryArgs(args, page, attrs, current)
}

// QueryPost is a post of the answer's posts, as PHP's WP_Post encodes
// without its password, GUID and filtered content, and without its
// content and excerpt for a user who may not read them. Protected is
// whether it has a password, which PHP's editor request never has the
// cookie for.
type QueryPost struct {
	Post
	Date, Modified, CommentStatus, CommentCount, MimeType string
	Protected, CanRead, CanEdit                           bool
}

// QueryAnswer is the editor's part of the WP_Query PHP answers: its posts,
// their count, the total found and the pages. PHP's other properties (the
// query variables, its SQL) are not answered (README).
func QueryAnswer(f *Found, posts []QueryPost, user int64) V {
	list := NewArray()
	for _, p := range posts {
		o := Map("ID", I(p.ID), "post_author", strconv.FormatInt(p.Author, 10), "post_date", p.Date,
			"post_date_gmt", p.DateGMT)
		hidden := !p.CanRead || p.Protected && !(p.CanEdit || user == p.Author)
		if !hidden {
			o.Set("post_content", S(p.Content))
		}
		o.Set("post_title", S(p.Title))
		if !hidden {
			o.Set("post_excerpt", S(p.Excerpt))
		}
		o.Set("post_status", S(p.Status))
		o.Set("comment_status", S(p.CommentStatus))
		o.Set("post_name", S(p.Name))
		o.Set("post_modified", S(p.Modified))
		o.Set("post_modified_gmt", S(p.ModifiedGMT))
		o.Set("post_parent", I(p.Parent))
		o.Set("menu_order", I(p.MenuOrder))
		o.Set("post_type", S(p.Type))
		o.Set("post_mime_type", S(p.MimeType))
		o.Set("comment_count", S(p.CommentCount))
		o.Set("filter", S("raw"))
		list.Push(o)
	}
	return Map("posts", list, "post_count", I(int64(len(posts))), "found_posts", I(f.Total),
		"max_num_pages", I(f.MaxPages))
}
