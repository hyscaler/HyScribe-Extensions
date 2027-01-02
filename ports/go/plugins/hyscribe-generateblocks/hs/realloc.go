// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import "unsafe"

// empty is the address of every empty allocation, aligned to 8.
var empty uint64

// The build uses -gc=leaking, which never frees: a fresh instance serves
// each request, so the memory goes with it. A callback's arguments are the
// exception. render_block hands both of the plugin's callbacks every block
// of a page with all its inner blocks and their markup, and a request that
// renders many pages, such as a REST collection of them with their content
// and excerpts, comes to more than the instance's memory. So the arguments
// of a callback are lifted into one buffer, which the next callback's
// arguments use again: a callback keeps nothing of its arguments past its
// return without a copy, and the host reads its answer before it lifts the
// next arguments.
var (
	// args is the buffer, used how much of it the coming call's arguments
	// take so far.
	args []byte
	used uintptr
	// running is how many callbacks run: the host lifts a callback's
	// arguments while none does.
	running int
)

// cabi_realloc is the allocator the canonical ABI calls to put arguments and
// results into the component's memory: a callback's arguments into the
// buffer, the answers of the host's functions onto the heap.
//
//go:wasmexport cabi_realloc
func cabiRealloc(old unsafe.Pointer, oldSize, align, newSize uint32) unsafe.Pointer {
	if newSize == 0 {
		return unsafe.Pointer(&empty)
	}
	var fresh []byte
	if running == 0 {
		fresh = lend(uintptr(newSize), uintptr(align))
	} else {
		fresh = make([]byte, newSize)
	}
	if oldSize > 0 {
		copy(fresh, unsafe.Slice((*byte)(old), min(oldSize, newSize)))
	}
	return unsafe.Pointer(&fresh[0])
}

// lend is n bytes of the buffer, aligned to align. When the buffer is too
// small, one at least twice its size takes its place for what is still to
// be lifted; what was lifted into the old one stays there.
func lend(n, align uintptr) []byte {
	if align == 0 {
		align = 1
	}
	at := aligned(used, align)
	if at+n > uintptr(len(args)) {
		args = make([]byte, max(2*uintptr(len(args)), n+align, 1<<16))
		used = 0
		at = aligned(0, align)
	}
	used = at + n
	return args[at : at+n : at+n]
}

// aligned is the first offset from off in the buffer whose address is a
// multiple of align.
func aligned(off, align uintptr) uintptr {
	if len(args) == 0 {
		return 0
	}
	base := uintptr(unsafe.Pointer(unsafe.SliceData(args)))
	return (base+off+align-1)&^(align-1) - base
}

// enter and leave mark a callback's run. Once none runs, the next
// arguments the host lifts take the buffer from its start.
func enter() { running++ }

func leave() {
	running--
	if running == 0 {
		used = 0
	}
}
