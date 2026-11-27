// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"internal/runtime/gc"
	"slices"
	"testing"
)

// TestSizeClassArrayUpperLimit checks that the upper bounds prove assumes for
// loads from the size class tables match the tables of the current
// GOEXPERIMENT, such as pageshift14.
func TestSizeClassArrayUpperLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		max  uint64
	}{
		{"internal/runtime/gc.SizeToSizeClass8", uint64(slices.Max(gc.SizeToSizeClass8[:]))},
		{"internal/runtime/gc.SizeToSizeClass128", uint64(slices.Max(gc.SizeToSizeClass128[:]))},
		{"internal/runtime/gc.SizeClassToSize", uint64(slices.Max(gc.SizeClassToSize[:]))},
	} {
		got, ok := sizeClassArrayUpperLimit(tc.name)
		if !ok || got != tc.max {
			t.Errorf("sizeClassArrayUpperLimit(%q) = %d, %v; want %d, true", tc.name, got, ok, tc.max)
		}
	}
}
