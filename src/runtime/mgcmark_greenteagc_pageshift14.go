// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.greenteagc && goexperiment.pageshift14

package runtime

import (
	"internal/goarch"
	"internal/runtime/gc"
	"unsafe"
)

func init() {
	// spanSetScans and moveInlineMarks access scans and marks a word at
	// a time, and expect owned and class to be the top byte of the last
	// word.
	if (spanInlineMarkBitsLen+1)%goarch.PtrSize != 0 {
		throw("bad spanInlineMarkBits length")
	}
	// spanInlineMarkBits sits at the end of a page. Keep it a power of two
	// in size so that it is aligned to its size.
	if size := unsafe.Sizeof(spanInlineMarkBits{}); size&(size-1) != 0 {
		throw("spanInlineMarkBits size is not a power of 2")
	}
	// The inline mark bits are found by rounding an address down to a page
	// boundary, so spans that have them must be exactly one page, and every
	// object in such a span needs a bit in marks and scans.
	for sc := 1; sc < gc.NumSizeClasses; sc++ {
		size := uintptr(gc.SizeClassToSize[sc])
		if !gcUsesSpanInlineMarkBits(size) {
			continue
		}
		if gc.SizeClassToNPages[sc] != 1 {
			throw("span with inline mark bits is not one page")
		}
		if (gc.PageSize-unsafe.Sizeof(spanInlineMarkBits{}))/size > spanInlineMarkBitsLen*8 {
			throw("too many objects for spanInlineMarkBits")
		}
	}
}
