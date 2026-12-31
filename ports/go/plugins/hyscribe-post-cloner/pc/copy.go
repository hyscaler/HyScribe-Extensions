// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "strings"

// disabledTaxonomies are taxonomies that should never be copied.
var disabledTaxonomies = map[string]bool{
	"post_translations": true,
	"post_format":       true,
}

// UserCanDuplicate checks whether the current user may duplicate this post,
// matching PHP's user_can_duplicate().
func UserCanDuplicate(wp Wp, post *Post, settings *Settings) bool {
	if !wp.Can("duplicate_posts") {
		return false
	}
	uid := wp.CurrentUserID()
	if uid != post.Author {
		if !wp.Can("duplicate_others_posts") {
			return false
		}
		if post.Status == "draft" && settings.DuplicateOtherDraft == "disabled" {
			return false
		}
		if post.Status == "pending" && settings.DuplicateOtherPending == "disabled" {
			return false
		}
		if post.Status == "private" && settings.DuplicateOtherPrivate == "disabled" {
			return false
		}
		if post.Password != "" && settings.DuplicateOtherPassword == "disabled" {
			return false
		}
		if post.Status == "future" && settings.DuplicateOtherFuture == "disabled" {
			return false
		}
	}
	return true
}

// DuplicateResult holds the outcome of a duplication.
type DuplicateResult struct {
	NewID int64
	Error string
}

// Duplicate creates a copy of the source post according to the request and
// settings, matching PHP's perform_duplication(). It copies the post's
// fields, taxonomies and meta.
func Duplicate(wp Wp, settings *Settings, req *DuplicateRequest) DuplicateResult {
	source := wp.GetPost(req.OriginalID)
	if source == nil {
		return DuplicateResult{Error: "Original post not found."}
	}

	// Permission check.
	if !UserCanDuplicate(wp, source, settings) {
		return DuplicateResult{Error: "You do not have permission to duplicate this post."}
	}

	// Resolve fields.
	title := settings.ApplyTitle(source.Title, req.Title)
	slug := settings.ApplySlug(source.Name, req.Slug)
	status := settings.ApplyStatus(source.Status, req.Status)
	postType := settings.ApplyPostType(source.PostType, req.PostType)

	// Enforce publish capability for the destination type.
	if status == "publish" || status == "future" || status == "private" {
		typeObj := wp.GetPostTypeObject(postType)
		if typeObj != nil && !wp.Can(typeObj.PublishPosts) {
			status = "pending"
		}
	}

	// Destination type must exist.
	destType := wp.GetPostTypeObject(postType)
	if destType == nil {
		return DuplicateResult{Error: "Invalid destination post type."}
	}
	if !wp.Can(destType.CreatePosts) {
		return DuplicateResult{Error: "You do not have permission to create posts of this type."}
	}

	// Author.
	author := wp.CurrentUserID()
	if req.AuthorID > 0 {
		if wp.Can("edit_others_posts") {
			author = req.AuthorID
		}
	} else if settings.PostAuthor == "original_user" {
		author = source.Author
	}

	// Date.
	postDate := ""
	if req.PostDate != "" {
		postDate = req.PostDate
	} else if settings.Timestamp == "duplicate" {
		postDate = source.PostDate
	} else {
		postDate = wp.CurrentTime()
	}

	// Parent.
	parent := source.Parent
	if req.ParentID >= 0 {
		parent = req.ParentID
	}

	// Content: apply KSES for users without unfiltered_html.
	content := source.Content
	if !wp.Can("unfiltered_html") {
		filtered, err := wp.WpKsesPost(content)
		if err != nil {
			return DuplicateResult{Error: "Content filtering failed: " + err.Error()}
		}
		content = filtered
	}

	newPost := &NewPost{
		Author:        author,
		Content:       content,
		Title:         title,
		Excerpt:       source.Excerpt,
		Status:        status,
		CommentStatus: source.CommentStatus,
		PingStatus:    source.PingStatus,
		Password:      source.Password,
		Name:          slug,
		Parent:        parent,
		MenuOrder:     source.MenuOrder,
		PostType:      postType,
		MimeType:      source.MimeType,
		PostDate:      postDate,
	}

	newID, err := wp.InsertPost(newPost)
	if err != nil {
		return DuplicateResult{Error: err.Error()}
	}
	if newID == 0 {
		return DuplicateResult{Error: "Post creation failed."}
	}

	// Featured image.
	if req.FeaturedImageID > 0 {
		wp.SetPostThumbnail(newID, req.FeaturedImageID)
	} else if req.FeaturedImageID != 0 {
		// -1 or unset: copy from original.
		thumbID := wp.GetPostThumbnailID(req.OriginalID)
		if thumbID > 0 {
			wp.SetPostThumbnail(newID, thumbID)
		}
	}

	// Taxonomies.
	if err := copyTaxonomies(wp, source, newID, postType, req.TaxonomyData); err != nil {
		return DuplicateResult{Error: "Taxonomy copy failed: " + err.Error()}
	}

	// Meta.
	if err := copyMeta(wp, source, newID, settings, req.MetaKeys); err != nil {
		return DuplicateResult{Error: "Meta copy failed: " + err.Error()}
	}

	return DuplicateResult{NewID: newID}
}

func copyTaxonomies(wp Wp, source *Post, newID int64, postType string, taxData map[string][]int64) error {
	taxonomies := wp.GetObjectTaxonomies(postType)
	for _, tax := range taxonomies {
		if disabledTaxonomies[tax] {
			continue
		}
		if taxData != nil {
			if termIDs, ok := taxData[tax]; ok {
				if err := wp.WpSetObjectTerms(newID, termIDs, tax); err != nil {
					return err
				}
				continue
			}
		}
		// Copy from original.
		terms := wp.WpGetObjectTerms(source.ID, tax)
		if len(terms) > 0 {
			ids := make([]int64, len(terms))
			for i, t := range terms {
				ids[i] = t.ID
			}
			if err := wp.WpSetObjectTerms(newID, ids, tax); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyMeta(wp Wp, source *Post, newID int64, settings *Settings, metaKeys []string) error {
	excluded := settings.ExcludedMetaKeysList()
	excludedMap := make(map[string]bool, len(excluded))
	for _, k := range excluded {
		excludedMap[k] = true
	}

	keys := metaKeys
	if keys == nil {
		keys = wp.GetPostCustomKeys(source.ID)
	}

	for _, key := range keys {
		if excludedMap[key] {
			continue
		}
		values := wp.GetPostMetaAll(source.ID, key)
		for _, val := range values {
			// Safety: use add_post_meta so WordPress's maybe_serialize()
			// neutralizes raw serialized payloads (CWE-502).
			if isSerializedObject(val) {
				continue
			}
			if err := wp.AddPostMeta(newID, key, val); err != nil {
				return err
			}
		}
	}
	return nil
}

// isSerializedObject checks if a string looks like a PHP serialized object
// (O:N: or C:N: pattern), which should never be duplicated to prevent PHP
// Object Injection.
func isSerializedObject(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return false
	}
	if (s[0] == 'O' || s[0] == 'C') && s[1] == ':' {
		for i := 2; i < len(s); i++ {
			if s[i] == ':' {
				return true
			}
			if s[i] < '0' || s[i] > '9' {
				return false
			}
		}
	}
	return false
}
