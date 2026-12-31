// SPDX-License-Identifier: AGPL-3.0-or-later

// The hostWp adapter: implements pc.Wp using the hs package, which calls the
// HyScribe SDK. Each method maps one Wp interface call to one or more SDK
// calls.
package main

import (
	"hyscribe-post-cloner/hs"
	"hyscribe-post-cloner/pc"
)

// hostWp implements pc.Wp over the HyScribe SDK calls in package hs.
type hostWp struct{}

func (hostWp) GetPost(id int64) *pc.Post {
	qp := hs.GetQueryPost(uint64(id))
	if qp == nil {
		return nil
	}
	// post_password is not always served by get_post_field. When the call
	// fails the field returns "". Treat the post as password-protected (safe
	// default) so UserCanDuplicate blocks it when DuplicateOtherPassword is
	// disabled, rather than silently stripping the password.
	password := hs.GetPostField("post_password", id)
	if password == "" {
		// The host could not read the field. Use a sentinel so the
		// password-protected check in UserCanDuplicate fires.
		password = "\x00protected"
	}
	return &pc.Post{
		ID:            int64(qp.ID),
		Author:        int64(qp.Author),
		Content:       qp.Content,
		Title:         qp.Title,
		Excerpt:       qp.Excerpt,
		Status:        qp.Status,
		CommentStatus: hs.GetPostField("comment_status", id),
		PingStatus:    hs.GetPostField("ping_status", id),
		Password:      password,
		Name:          qp.Name,
		Parent:        int64(qp.Parent),
		MenuOrder:     int64(qp.MenuOrder),
		PostType:      qp.PostType,
		MimeType:      hs.GetPostField("post_mime_type", id),
		PostDate:      hs.GetPostField("post_date", id),
	}
}

func (hostWp) InsertPost(p *pc.NewPost) (int64, error) {
	postarr := buildPostArr(p)
	id, err := hs.InsertPost(postarr)
	if err != nil {
		return 0, err
	}
	return int64(id), nil
}

func (hostWp) GetPostMeta(id int64, key string) string {
	return hs.GetMeta(uint64(id), key)
}

func (hostWp) GetPostCustomKeys(id int64) []string {
	v, err := hs.Get("get_post_custom_keys", hs.Int(id))
	if err != nil {
		return nil
	}
	return parseJSONStringArray(fromHost(v))
}

func (hostWp) GetPostMetaAll(id int64, key string) []string {
	return hs.GetMetaAll(uint64(id), key)
}

func (hostWp) AddPostMeta(id int64, key, value string) error {
	return hs.AddMeta(uint64(id), key, value)
}

func (hostWp) DeletePostMeta(id int64, key string) {
	hs.DeleteMeta(uint64(id), key)
}

func (hostWp) GetObjectTaxonomies(postType string) []string {
	v, err := hs.Get("get_object_taxonomies", hs.Text(postType))
	if err != nil {
		return nil
	}
	return parseJSONStringArray(fromHost(v))
}

func (hostWp) WpGetObjectTerms(id int64, taxonomy string) []pc.Term {
	v, err := hs.Get("wp_get_object_terms", hs.Int(id), hs.Text(taxonomy))
	if err != nil {
		return nil
	}
	return parseTermsJSON(fromHost(v))
}

func (hostWp) WpSetObjectTerms(id int64, termIDs []int64, taxonomy string) error {
	return hs.SetObjectTerms(uint64(id), int64ArrayJSON(termIDs), taxonomy)
}

func (hostWp) SetPostThumbnail(id int64, thumbnailID int64) {
	hs.SetPostThumbnail(uint64(id), thumbnailID)
}

func (hostWp) GetPostThumbnailID(id int64) int64 {
	return hs.GetPostThumbnailID(uint64(id))
}

func (hostWp) CurrentUserID() int64 {
	return hs.CurrentUserID()
}

func (hostWp) Can(cap string, args ...int64) bool {
	if len(args) == 0 {
		return hs.Can(cap)
	}
	vals := make([]hs.Value, len(args))
	for i, a := range args {
		vals[i] = hs.Int(a)
	}
	return hs.CanWith(cap, vals...)
}

func (hostWp) GetPostTypeObject(postType string) *pc.PostTypeInfo {
	v, err := hs.Get("get_post_type_object", hs.Text(postType))
	if err == nil {
		raw := fromHost(v)
		if raw != "" && raw != "null" {
			if info := parsePostTypeInfoJSON(raw); info != nil {
				return info
			}
		}
	}
	// Fall back to defaults for core types the host may not serve.
	return corePostTypeInfo(postType)
}

// corePostTypeInfo returns default PostTypeInfo for core WordPress types.
func corePostTypeInfo(pt string) *pc.PostTypeInfo {
	switch pt {
	case "post":
		return &pc.PostTypeInfo{
			Name: "Post", ShowUI: true,
			CreatePosts: "edit_posts", PublishPosts: "publish_posts", EditPosts: "edit_posts",
		}
	case "page":
		return &pc.PostTypeInfo{
			Name: "Page", ShowUI: true, Hierarchical: true,
			CreatePosts: "edit_pages", PublishPosts: "publish_pages", EditPosts: "edit_pages",
		}
	case "attachment":
		return &pc.PostTypeInfo{
			Name: "Media", ShowUI: true,
			CreatePosts: "upload_files", PublishPosts: "upload_files", EditPosts: "upload_files",
		}
	}
	return nil
}

func (hostWp) SanitizeTitle(title string) string {
	v, err := hs.Get("sanitize_title", hs.Text(title))
	if err != nil {
		return title
	}
	return fromHost(v)
}

func (hostWp) WpKsesPost(html string) (string, error) {
	v, err := hs.Get("wp_kses_post", hs.Text(html))
	if err != nil {
		return "", err
	}
	return fromHost(v), nil
}

func (hostWp) CurrentTime() string {
	return hs.CurrentTimeMysql()
}

func (hostWp) CreateNonce(action string) string {
	return hs.CreateNonce(action)
}

// buildPostArr encodes a NewPost as a JSON object for wp_insert_post().
// Only includes fields the host's posts.Insert is known to serve.
func buildPostArr(p *pc.NewPost) string {
	var b []byte
	b = append(b, '{')
	b = jsonKV(b, "post_author", intStr64(p.Author))
	b = append(b, ',')
	b = jsonKVStr(b, "post_title", p.Title)
	b = append(b, ',')
	b = jsonKVStr(b, "post_content", p.Content)
	b = append(b, ',')
	b = jsonKVStr(b, "post_excerpt", p.Excerpt)
	b = append(b, ',')
	b = jsonKVStr(b, "post_status", p.Status)
	b = append(b, ',')
	b = jsonKVStr(b, "post_name", p.Name)
	b = append(b, ',')
	b = jsonKVStr(b, "post_type", p.PostType)
	if p.PostDate != "" {
		b = append(b, ',')
		b = jsonKVStr(b, "post_date", p.PostDate)
	}
	if p.Parent != 0 {
		b = append(b, ',')
		b = jsonKV(b, "post_parent", intStr64(p.Parent))
	}
	if p.MenuOrder != 0 {
		b = append(b, ',')
		b = jsonKV(b, "menu_order", intStr64(p.MenuOrder))
	}
	if p.CommentStatus != "" {
		b = append(b, ',')
		b = jsonKVStr(b, "comment_status", p.CommentStatus)
	}
	if p.PingStatus != "" {
		b = append(b, ',')
		b = jsonKVStr(b, "ping_status", p.PingStatus)
	}
	if p.Password != "" {
		b = append(b, ',')
		b = jsonKVStr(b, "post_password", p.Password)
	}
	b = append(b, '}')
	return string(b)
}

func jsonKV(b []byte, key, numVal string) []byte {
	b = append(b, '"')
	b = append(b, key...)
	b = append(b, '"', ':')
	b = append(b, numVal...)
	return b
}

func jsonKVStr(b []byte, key, val string) []byte {
	b = append(b, '"')
	b = append(b, key...)
	b = append(b, '"', ':', '"')
	b = appendJSONEsc(b, val)
	b = append(b, '"')
	return b
}

func appendJSONEsc(b []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			b = append(b, '\\', '"')
		case '\\':
			b = append(b, '\\', '\\')
		case '\n':
			b = append(b, '\\', 'n')
		case '\r':
			b = append(b, '\\', 'r')
		case '\t':
			b = append(b, '\\', 't')
		default:
			if s[i] < 0x20 {
				b = append(b, '\\', 'u', '0', '0',
					"0123456789abcdef"[s[i]>>4],
					"0123456789abcdef"[s[i]&0xf])
			} else {
				b = append(b, s[i])
			}
		}
	}
	return b
}

func int64ArrayJSON(ids []int64) string {
	if len(ids) == 0 {
		return "[]"
	}
	var b []byte
	b = append(b, '[')
	for i, id := range ids {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, intStr64(id)...)
	}
	b = append(b, ']')
	return string(b)
}

// parseJSONStringArray reads a JSON array of strings: ["a","b","c"].
func parseJSONStringArray(raw string) []string {
	raw = trimJSON(raw)
	if len(raw) < 2 || raw[0] != '[' {
		return nil
	}
	var out []string
	i := 1
	for i < len(raw) {
		for i < len(raw) && (raw[i] == ' ' || raw[i] == ',' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i >= len(raw) || raw[i] == ']' {
			break
		}
		if raw[i] == '"' {
			j := i + 1
			for j < len(raw) && raw[j] != '"' {
				if raw[j] == '\\' {
					j++
				}
				j++
			}
			if j < len(raw) {
				out = append(out, raw[i+1:j])
				i = j + 1
			} else {
				break
			}
		} else {
			i++
		}
	}
	return out
}

// parseTermsJSON reads wp_get_object_terms() JSON: an array of objects
// with term_id, name, slug and taxonomy.
func parseTermsJSON(raw string) []pc.Term {
	raw = trimJSON(raw)
	if len(raw) < 2 || raw[0] != '[' {
		return nil
	}
	var out []pc.Term
	i := 1
	for i < len(raw) {
		for i < len(raw) && raw[i] != '{' && raw[i] != ']' {
			i++
		}
		if i >= len(raw) || raw[i] == ']' {
			break
		}
		// Find matching }.
		depth := 0
		start := i
		for i < len(raw) {
			if raw[i] == '{' {
				depth++
			} else if raw[i] == '}' {
				depth--
				if depth == 0 {
					i++
					break
				}
			} else if raw[i] == '"' {
				i++
				for i < len(raw) && raw[i] != '"' {
					if raw[i] == '\\' {
						i++
					}
					i++
				}
			}
			i++
		}
		obj := raw[start:i]
		t := parseSingleTerm(obj)
		if t.ID != 0 {
			out = append(out, t)
		}
	}
	return out
}

func parseSingleTerm(raw string) pc.Term {
	var t pc.Term
	m := pc.ParsePostData(raw)
	if v, ok := m["term_id"]; ok {
		t.ID = atoi64(v)
	}
	if v, ok := m["name"]; ok {
		t.Name = v
	}
	if v, ok := m["slug"]; ok {
		t.Slug = v
	}
	if v, ok := m["taxonomy"]; ok {
		t.Taxonomy = v
	}
	return t
}

func atoi64(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int64(s[i]-'0')
		}
	}
	return n
}

// parsePostTypeInfoJSON reads get_post_type_object()'s JSON answer.
func parsePostTypeInfoJSON(raw string) *pc.PostTypeInfo {
	m := pc.ParsePostData(raw)
	if len(m) == 0 {
		return nil
	}
	info := &pc.PostTypeInfo{
		Name: m["name"],
	}
	if m["label"] != "" {
		info.Name = m["label"]
	}
	info.ShowUI = m["show_ui"] == "true" || m["show_ui"] == "1"
	info.Hierarchical = m["hierarchical"] == "true" || m["hierarchical"] == "1"
	// Capabilities come nested; use defaults keyed by the type name.
	if cap, ok := m["cap"]; ok && cap != "" {
		capMap := pc.ParsePostData(cap)
		if v, ok := capMap["create_posts"]; ok {
			info.CreatePosts = v
		}
		if v, ok := capMap["publish_posts"]; ok {
			info.PublishPosts = v
		}
		if v, ok := capMap["edit_posts"]; ok {
			info.EditPosts = v
		}
	}
	// Fall back to standard capabilities if not parsed from nested cap.
	if info.CreatePosts == "" {
		info.CreatePosts = "edit_posts"
	}
	if info.PublishPosts == "" {
		info.PublishPosts = "publish_posts"
	}
	if info.EditPosts == "" {
		info.EditPosts = "edit_posts"
	}
	return info
}
