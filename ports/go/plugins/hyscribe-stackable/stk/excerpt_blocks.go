// SPDX-License-Identifier: GPL-3.0-only

package stk

// ExcerptWrapperBlocks are the blocks stackable_add_excerpt_wrapper_blocks()
// adds on excerpt_allowed_wrapper_blocks: an excerpt looks inside them.
var ExcerptWrapperBlocks = []string{
	"stackable/accordion", "stackable/blockquote", "stackable/button-group", "stackable/call-to-action",
	"stackable/card", "stackable/column", "stackable/columns", "stackable/expand", "stackable/feature-grid",
	"stackable/feature", "stackable/hero", "stackable/icon-box", "stackable/icon-label", "stackable/image-box",
	"stackable/notification", "stackable/posts", "stackable/price", "stackable/tabs", "stackable/tab-content",
	"stackable/pricing-box", "stackable/team-member", "stackable/testimonial", "stackable/timeline",
	"stackable/video-popup", "stackable/horizontal-scroller",
}

// ExcerptBlocks are the blocks without inner blocks
// stackable_add_excerpt_blocks() adds on excerpt_allowed_blocks: an excerpt
// keeps their text.
var ExcerptBlocks = []string{
	"stackable/button", "stackable/count-up", "stackable/countdown", "stackable/divider", "stackable/heading",
	"stackable/icon-button", "stackable/icon-list", "stackable/icon", "stackable/image", "stackable/number-box",
	"stackable/map", "stackable/progress-bar", "stackable/progress-circle", "stackable/separator",
	"stackable/spacer", "stackable/subtitle", "stackable/table-of-contents", "stackable/tab-labels",
	"stackable/text",
}

// AddExcerptBlocks is array_merge( $allowed, $names ): the list's integer
// keys numbered again, its string keys kept, then the names. A value that
// is no array, where PHP 8 stops with a TypeError, is answered as it is.
func AddExcerptBlocks(allowed Value, names []string) Value {
	if allowed.K != Arr {
		return allowed
	}
	out := NewArray()
	for i := 0; i < allowed.A.Len(); i++ {
		k, v := allowed.A.At(i)
		if k.IsInt {
			out.Append(v)
		} else {
			out.SetKey(k, v)
		}
	}
	for _, name := range names {
		out.Append(Str(name))
	}
	return ArrV(out)
}
