// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import "unsafe"

// empty is the address of every empty allocation, aligned to 8.
var empty uint64

// cabi_realloc is the allocator the canonical ABI calls to put arguments and
// results into the component's memory. The build uses -gc=leaking, which never
// frees: a fresh instance serves each request, so the memory goes with it.
//
//go:wasmexport cabi_realloc
func cabiRealloc(old unsafe.Pointer, oldSize, align, newSize uint32) unsafe.Pointer {
	if newSize == 0 {
		return unsafe.Pointer(&empty)
	}
	fresh := make([]byte, newSize)
	if oldSize > 0 {
		copy(fresh, unsafe.Slice((*byte)(old), min(oldSize, newSize)))
	}
	return unsafe.Pointer(&fresh[0])
}
