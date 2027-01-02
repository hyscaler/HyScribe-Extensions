// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import (
	"astra/ast"
	"astra/internal/hyscribe/sdk/attachments"
	"astra/internal/hyscribe/sdk/dates"
	"astra/internal/hyscribe/sdk/meta"
	"astra/internal/hyscribe/sdk/options"
	"astra/internal/hyscribe/sdk/query"
	"astra/internal/hyscribe/sdk/template"
	"astra/internal/hyscribe/sdk/types"
	"go.bytecodealliance.org/cm"
)

// unserved is whether a template tag failed as one the host does not serve.
func unserved(e types.SdkError) bool {
	s := e.Failed()
	return s != nil && *s == "not served by this host yet"
}

func arg(args []ast.V, i int) ast.V {
	if i < len(args) {
		return args[i]
	}
	return ast.V{}
}

// elsewhere answers a template tag a host does not serve through the SDK's
// other interfaces, as WordPress computes it; ok is false where none does.
func elsewhere(name string, args []ast.V) (v ast.V, ok bool, err error) {
	switch name {
	case "get_post_meta":
		kind := types.ObjectKindPost
		r := meta.Get(kind, uint64(max(arg(args, 0).Int(), 0)), arg(args, 1).String())
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		values := r.OK().Slice()
		if ast.Truthy(arg(args, 2)) {
			if len(values) == 0 {
				return ast.S(""), true, nil
			}
			return from(values[0]), true, nil
		}
		out := ast.NewArray()
		for _, value := range values {
			out.Push(from(value))
		}
		return out, true, nil
	case "get_posts":
		q := arg(args, 0)
		if !q.Get("fields").Is("ids") {
			return ast.V{}, false, nil
		}
		q = q.Copy()
		q.Unset("fields")
		q.Set("ignore_sticky_posts", ast.B(true))
		q.Set("no_found_rows", ast.B(true))
		r := query.Posts(ast.EncodeJSON(q))
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		out := ast.NewArray()
		for _, p := range r.OK().Posts.Slice() {
			out.Push(ast.I(int64(p.ID)))
		}
		return out, true, nil
	case "get_post_thumbnail_id":
		r := attachments.ThumbnailID(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		return ast.I(int64(*r.OK())), true, nil
	case "wp_get_attachment_image":
		attr := arg(args, 3)
		if !attr.IsArray() {
			attr = ast.NewArray()
		}
		r := attachments.Image(uint64(max(arg(args, 0).Int(), 0)), toWIT(orDefault(arg(args, 1), ast.S("thumbnail"))), ast.EncodeJSON(attr))
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		return ast.S(*r.OK()), true, nil
	case "date_i18n":
		ts := cm.None[int64]()
		if t := arg(args, 1); ast.Truthy(t) {
			ts = cm.Some(t.Int())
		}
		r := dates.DateI18n(arg(args, 0).String(), ts, ast.Truthy(arg(args, 2)))
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_time":
		format := arg(args, 0)
		if ast.Empty(format) {
			format = optionText("time_format")
		}
		r := template.Get("get_post_time", list([]ast.V{format}))
		if e := r.Err(); e != nil {
			return ast.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_permalink", "get_the_title", "get_post_type":
		if len(args) == 1 && args[0].K != ast.Null && postID(args[0]) == postID(ast.V{}) {
			r := template.Get(name, list(nil))
			if e := r.Err(); e != nil {
				return ast.V{}, true, Why(*e)
			}
			return from(*r.OK()), true, nil
		}
		return ast.V{}, false, nil
	case "has_excerpt":
		p, err := post(arg(args, 0))
		if err != nil {
			return ast.V{}, true, err
		}
		return ast.B(p != nil && p.Excerpt != ""), true, nil
	case "has_post_thumbnail":
		if postID(arg(args, 0)) == postID(ast.V{}) {
			r := template.Conditional(name, list(nil))
			if e := r.Err(); e != nil {
				return ast.V{}, true, Why(*e)
			}
			return ast.B(*r.OK()), true, nil
		}
		return ast.V{}, false, nil
	case "get_post_field":
		field := arg(args, 0).String()
		p, err := post(arg(args, 1))
		if p == nil || err != nil {
			return ast.S(""), true, err
		}
		switch field {
		case "post_author":
			return ast.I(int64(p.Author)), true, nil
		case "post_parent":
			return ast.I(int64(p.Parent)), true, nil
		case "post_type":
			return ast.S(p.PostType), true, nil
		case "post_status":
			return ast.S(p.Status), true, nil
		case "post_name":
			return ast.S(p.Name), true, nil
		case "post_title":
			return ast.S(p.Title), true, nil
		}
	}
	return ast.V{}, false, nil
}

func orDefault(v, def ast.V) ast.V {
	if v.K == ast.Null {
		return def
	}
	return v
}

func post(id ast.V) (*query.Post, error) {
	r := query.GetPost(postID(id))
	if e := r.Err(); e != nil {
		return nil, Why(*e)
	}
	return r.OK().Some(), nil
}

func postID(v ast.V) uint64 {
	if v.K == ast.Null {
		if r := template.Get("get_the_ID", list(nil)); r.OK() != nil {
			v = from(*r.OK())
		}
	}
	return uint64(max(v.Int(), 0))
}

func optionText(name string) ast.V {
	if r := options.Get(name); r.OK() != nil {
		if some := r.OK().Some(); some != nil {
			return from(*some)
		}
	}
	return ast.S("")
}
