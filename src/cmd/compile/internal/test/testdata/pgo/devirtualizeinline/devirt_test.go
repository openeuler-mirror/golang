// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package devirtualizeinline

import "testing"

func TestDevirtualizeInline(t *testing.T) {
	if got, want := loop(Hot{}, 10), 55; got != want {
		t.Errorf("loop(Hot{}) = %d, want %d", got, want)
	}
	if got, want := loop(Cold{}, 10), 65; got != want {
		t.Errorf("loop(Cold{}) = %d, want %d", got, want)
	}
	if got, want := funcLoop(HotFunc, 10), 75; got != want {
		t.Errorf("funcLoop(HotFunc) = %d, want %d", got, want)
	}
	if got, want := funcLoop(ColdFunc, 10), 85; got != want {
		t.Errorf("funcLoop(ColdFunc) = %d, want %d", got, want)
	}
}
