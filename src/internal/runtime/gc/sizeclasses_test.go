// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gc_test

import (
	"internal/goexperiment"
	"internal/runtime/gc"
	"slices"
	"testing"
)

func TestPageShift(t *testing.T) {
	wantShift, wantClasses := 13, 68
	if goexperiment.PageShift14 {
		wantShift, wantClasses = 14, 71
	}
	if gc.PageShift != wantShift || gc.NumSizeClasses != wantClasses {
		t.Errorf("PageShift = %d, NumSizeClasses = %d; want %d, %d", gc.PageShift, gc.NumSizeClasses, wantShift, wantClasses)
	}
}

// smallSizeClasses are the size classes up to 512 bytes, the largest value
// gc.MinSizeForMallocHeader has on any platform.
//
// They must be the same for every page size. runtime/malloc_generated.go is
// shared by all page sizes, and cmd/compile picks its functions using the
// size classes of the toolchain, which may have been built for another page
// size.
var smallSizeClasses = []uint16{0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512}

func TestSmallSizeClasses(t *testing.T) {
	n := len(smallSizeClasses)
	if got := gc.SizeClassToSize[:n]; !slices.Equal(got, smallSizeClasses) {
		t.Fatalf("size classes up to 512 bytes are %v, want %v", got, smallSizeClasses)
	}
	for sc := 1; sc < n; sc++ {
		// Green Tea's inline mark bits and the size-specialized tiny
		// allocator assume these spans are a single page.
		if npages := gc.SizeClassToNPages[sc]; npages != 1 {
			t.Errorf("size class %d (%d bytes) spans %d pages, want 1", sc, smallSizeClasses[sc], npages)
		}
	}
	for size := 0; size <= 512; size += gc.SmallSizeDiv {
		sc := int(gc.SizeToSizeClass8[size/gc.SmallSizeDiv])
		if sc >= n || int(smallSizeClasses[sc]) < size || sc > 0 && int(smallSizeClasses[sc-1]) >= size {
			t.Errorf("SizeToSizeClass8[%d] = %d, which is not the size class for %d bytes", size/gc.SmallSizeDiv, sc, size)
		}
	}
}
