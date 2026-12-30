// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

// ExcerptWrapperBlocks are the blocks
// generateblocks_set_excerpt_allowed_wrapper_blocks() adds on
// excerpt_allowed_wrapper_blocks: an excerpt looks inside them.
var ExcerptWrapperBlocks = []string{"generateblocks/container", "generateblocks/element"}

// ExcerptBlocks are the blocks generateblocks_set_excerpt_allowed_blocks()
// adds on excerpt_allowed_blocks: an excerpt keeps their text.
var ExcerptBlocks = []string{"generateblocks/headline", "generateblocks/container", "generateblocks/text", "generateblocks/element"}

// AddExcerptBlocks is $allowed[] for each name. A scalar other than null or
// false, where PHP stops with an error, is answered as it is.
func AddExcerptBlocks(allowed V, names []string) V {
	out := allowed.Copy()
	if allowed.K == Null || allowed.K == Bool && !Truthy(allowed) {
		out = NewArray()
	}
	for _, name := range names {
		out.Push(S(name))
	}
	return out
}
