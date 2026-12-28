// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import (
	"path"
	"slices"
	"strings"

	"ascent/asc"
	"ascent/internal/hyscribe/sdk/attachments"
	"ascent/internal/hyscribe/sdk/dates"
	"ascent/internal/hyscribe/sdk/meta"
	"ascent/internal/hyscribe/sdk/options"
	"ascent/internal/hyscribe/sdk/query"
	"ascent/internal/hyscribe/sdk/template"
	"ascent/internal/hyscribe/sdk/types"
	"go.bytecodealliance.org/cm"
)

// unserved is whether a template tag failed as one the host does not serve.
func unserved(e types.SdkError) bool {
	s := e.Failed()
	return s != nil && *s == "not served by this host yet"
}

func arg(args []asc.V, i int) asc.V {
	if i < len(args) {
		return args[i]
	}
	return asc.V{}
}

// elsewhere answers a template tag a host does not serve through the SDK's
// other interfaces, as WordPress computes it; ok is false where none does.
func elsewhere(name string, args []asc.V) (v asc.V, ok bool, err error) {
	switch name {
	case "get_posts":
		q := arg(args, 0)
		if !q.Get("fields").Is("ids") {
			return asc.V{}, false, nil
		}
		// get_posts() is a WP_Query with these set; the IDs are read from its posts.
		q = q.Copy()
		q.Unset("fields")
		q.Set("ignore_sticky_posts", asc.B(true))
		q.Set("no_found_rows", asc.B(true))
		r := query.Posts(asc.EncodeJSON(q))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		out := asc.NewArray()
		for _, p := range r.OK().Posts.Slice() {
			out.Push(asc.I(int64(p.ID)))
		}
		return out, true, nil
	case "get_post_thumbnail_id":
		r := attachments.ThumbnailID(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		return asc.I(int64(*r.OK())), true, nil
	case "wp_get_attachment_image":
		attr := arg(args, 3)
		if !attr.IsArray() {
			attr = asc.NewArray()
		}
		r := attachments.Image(uint64(max(arg(args, 0).Int(), 0)), toWIT(orDefault(arg(args, 1), asc.S("thumbnail"))), asc.EncodeJSON(attr))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		return asc.S(*r.OK()), true, nil
	case "date_i18n":
		ts := cm.None[int64]()
		if t := arg(args, 1); asc.Truthy(t) {
			ts = cm.Some(t.Int())
		}
		r := dates.DateI18n(arg(args, 0).String(), ts, asc.Truthy(arg(args, 2)))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_time":
		format := arg(args, 0)
		if asc.Empty(format) {
			format = optionText("time_format")
		}
		r := template.Get("get_post_time", list([]asc.V{format}))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_permalink", "get_the_title":
		// Of the global post, the form without arguments the host serves.
		if len(args) == 1 && args[0].K != asc.Null && postID(args[0]) == postID(asc.V{}) {
			r := template.Get(name, list(nil))
			if e := r.Err(); e != nil {
				return asc.V{}, true, Why(*e)
			}
			return from(*r.OK()), true, nil
		}
		return asc.V{}, false, nil
	case "has_post_thumbnail":
		// Of the global post, the form without arguments the host serves.
		if postID(arg(args, 0)) == postID(asc.V{}) {
			r := template.Conditional(name, list(nil))
			if e := r.Err(); e != nil {
				return asc.V{}, true, Why(*e)
			}
			return asc.B(*r.OK()), true, nil
		}
		return asc.V{}, false, nil
	case "get_custom_logo":
		// Whether there is a logo, which is all the theme reads of it; the_custom_logo() prints it.
		r := template.Conditional("has_custom_logo", list(nil))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		return asc.B(*r.OK()), true, nil
	case "has_excerpt":
		p, err := post(arg(args, 0))
		if err != nil {
			return asc.V{}, true, err
		}
		return asc.B(p != nil && p.Excerpt != ""), true, nil
	case "wp_get_attachment_url":
		r := attachments.URL(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		if u := r.OK().Some(); u != nil {
			return asc.S(*u), true, nil
		}
		return asc.B(false), true, nil
	case "wp_get_attachment_metadata":
		r := attachments.Metadata(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return asc.V{}, true, Why(*e)
		}
		if m := r.OK().Some(); m != nil {
			v, _ := asc.DecodeJSON(*m)
			return v, true, nil
		}
		return asc.B(false), true, nil
	case "wp_attachment_is_image":
		// An attached file of an image type: read here from its URL's extension.
		id := postID(arg(args, 0))
		file := meta.Get(types.ObjectKindPost, id, "_wp_attached_file")
		u := attachments.URL(id)
		if file.OK() == nil || len(file.OK().Slice()) == 0 || u.OK() == nil || u.OK().Some() == nil {
			return asc.B(false), true, nil
		}
		_, ext, _ := strings.Cut(strings.ToLower(path.Ext(*u.OK().Some())), ".")
		return asc.B(slices.Contains([]string{"jpg", "jpeg", "jpe", "gif", "png", "webp", "avif", "heic"}, ext)), true, nil
	case "wp_get_post_parent_id":
		p, err := post(arg(args, 0))
		if p == nil || err != nil {
			return asc.B(false), true, err
		}
		return asc.I(int64(p.Parent)), true, nil
	case "get_custom_header":
		// The theme's custom header: the size it registers, or that of the chosen image.
		data := optionText("theme_mods_ascent").Get("header_image_data")
		header := asc.Map("url", "", "thumbnail_url", "", "width", 1920, "height", 300, "video", "")
		for _, k := range []string{"url", "thumbnail_url", "width", "height"} {
			if data.Isset(k) {
				header.Set(k, data.Get(k))
			}
		}
		return header, true, nil
	case "get_header_image":
		// get_header_image() of a header image chosen or the theme's default; a random one is not known here.
		mods := optionText("theme_mods_ascent")
		image := mods.Get("header_image")
		switch {
		case image.Is("remove-header"):
			return asc.B(false), true, nil
		case strings.HasPrefix(image.String(), "random-"):
			return asc.V{}, false, nil
		case image.K == asc.Null:
			image = mods.At("ascent_theme_options", "asc_default_banner_image")
			if !asc.Truthy(image) {
				uri := template.Get("get_template_directory_uri", list(nil))
				if uri.OK() == nil {
					return asc.V{}, false, nil
				}
				image = asc.S(strings.TrimRight(from(*uri.OK()).String(), "/") + "/assets/images/banner.jpg")
			}
		}
		// set_url_scheme() of the request's scheme.
		scheme := "http://"
		if r := template.Conditional("is_ssl", list(nil)); r.OK() != nil && *r.OK() {
			scheme = "https://"
		}
		if u := image.String(); strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "//") {
			_, rest, _ := strings.Cut(u, "//")
			image = asc.S(scheme + rest)
		}
		return image, true, nil
	case "display_header_text":
		// The theme's custom header keeps header text and names no default colour.
		color := optionText("theme_mods_ascent").Get("header_textcolor")
		return asc.B(color.String() != "blank"), true, nil
	}
	return asc.V{}, false, nil
}

func orDefault(v, def asc.V) asc.V {
	if v.K == asc.Null {
		return def
	}
	return v
}

// post is the stored post of an ID, the global post for none.
func post(id asc.V) (*query.Post, error) {
	r := query.GetPost(postID(id))
	if e := r.Err(); e != nil {
		return nil, Why(*e)
	}
	return r.OK().Some(), nil
}

// postID is a tag's post argument, the current post where none is given.
func postID(v asc.V) uint64 {
	if v.K == asc.Null {
		if r := template.Get("get_the_ID", list(nil)); r.OK() != nil {
			v = from(*r.OK())
		}
	}
	return uint64(max(v.Int(), 0))
}

func optionText(name string) asc.V {
	if r := options.Get(name); r.OK() != nil {
		if some := r.OK().Some(); some != nil {
			return from(*some)
		}
	}
	return asc.S("")
}
