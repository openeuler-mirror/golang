// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64 && !goexperiment.pageshift14

package scan_test

import (
	"internal/runtime/gc/scan"
	"testing"
)

func TestExpandNEON(t *testing.T) {
	testExpand(t, scan.ExpandNEON)
}

func BenchmarkExpandNEON(b *testing.B) {
	benchmarkExpand(b, scan.ExpandNEON)
}
