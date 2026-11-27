// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && !goexperiment.pageshift14

package scan_test

import (
	"internal/runtime/gc/scan"
	"testing"
)

func TestExpandAVX512(t *testing.T) {
	if !scan.CanAVX512() {
		t.Skip("no AVX512")
	}
	testExpand(t, scan.ExpandAVX512)
}

func BenchmarkExpandAVX512(b *testing.B) {
	if !scan.CanAVX512() {
		b.Skip("no AVX512")
	}
	benchmarkExpand(b, scan.ExpandAVX512)
}
