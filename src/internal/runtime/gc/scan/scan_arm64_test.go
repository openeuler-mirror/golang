// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64 && !goexperiment.pageshift14

package scan_test

import (
	"internal/goexperiment"
	"internal/runtime/gc/scan"
	"testing"
)

func TestScanSpanPackedNEON(t *testing.T) {
	testScanSpanPacked(t, scan.ScanSpanPackedNEON)
}

func TestSelectSpanScan(t *testing.T) {
	if !goexperiment.GreenTeaRoute {
		t.Skip("routing requires GOEXPERIMENT=greentearoute")
	}
	at16 := 3
	if goexperiment.GreenTea16B {
		at16 = 8
	}
	tests := []struct {
		name      string
		sizeClass uintptr
		marked    int
		nelems    int
		want      scan.SpanScanMode
	}{
		{"16B-below-scalar-boundary", 2, at16 - 1, 100, scan.SpanScanScalar},
		{"16B-neon", 2, at16, 100, scan.SpanScanNEON},
		{"16B-neon-at-full-density", 2, 100, 100, scan.SpanScanNEON},
		{"24B-below-scalar-boundary", 3, 6, 100, scan.SpanScanScalar},
		{"24B-neon", 3, 7, 100, scan.SpanScanNEON},
		{"24B-neon-at-full-density", 3, 100, 100, scan.SpanScanNEON},
		{"32B-below-scalar-boundary", 4, 3, 100, scan.SpanScanScalar},
		{"32B-neon", 4, 4, 100, scan.SpanScanNEON},
		{"32B-neon-at-full-density", 4, 100, 100, scan.SpanScanNEON},
		{"48B-below-scalar-boundary", 5, 17, 100, scan.SpanScanScalar},
		{"48B-neon", 5, 18, 100, scan.SpanScanNEON},
		{"64B-below-scalar-boundary", 6, 10, 100, scan.SpanScanScalar},
		{"64B-neon", 6, 11, 100, scan.SpanScanNEON},
		{"64B-neon-at-full-density", 6, 100, 100, scan.SpanScanNEON},
		{"80B-below-scalar-boundary", 7, 34, 100, scan.SpanScanScalar},
		{"80B-neon", 7, 35, 100, scan.SpanScanNEON},
		{"96B-below-scalar-boundary", 8, 37, 100, scan.SpanScanScalar},
		{"96B-neon", 8, 38, 100, scan.SpanScanNEON},
		{"112B-below-scalar-boundary", 9, 44, 100, scan.SpanScanScalar},
		{"112B-neon", 9, 45, 100, scan.SpanScanNEON},
		{"128B-below-scalar-boundary", 10, 48, 100, scan.SpanScanScalar},
		{"128B-neon", 10, 49, 100, scan.SpanScanNEON},
		{"208B-below-scalar-boundary", 15, 60, 100, scan.SpanScanScalar},
		{"208B-neon", 15, 61, 100, scan.SpanScanNEON},
		{"240B-below-scalar-boundary", 17, 60, 100, scan.SpanScanScalar},
		{"240B-neon", 17, 61, 100, scan.SpanScanNEON},
		{"320B-below-scalar-boundary", 20, 53, 100, scan.SpanScanScalar},
		{"320B-neon", 20, 54, 100, scan.SpanScanNEON},
		{"416B-below-scalar-boundary", 23, 55, 100, scan.SpanScanScalar},
		{"416B-neon", 23, 56, 100, scan.SpanScanNEON},
		{"480B-below-scalar-boundary", 25, 45, 100, scan.SpanScanScalar},
		{"480B-neon", 25, 46, 100, scan.SpanScanNEON},
		{"480B-neon-at-full-density", 25, 100, 100, scan.SpanScanNEON},
		{"8B-not-inline", 1, 100, 100, scan.SpanScanScalar},
		{"512B-not-inline", 26, 100, 100, scan.SpanScanScalar},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := scan.SelectSpanScan(tt.sizeClass, tt.marked, tt.nelems); got != tt.want {
				t.Fatalf("SelectSpanScan(%d, %d, %d) = %d, want %d", tt.sizeClass, tt.marked, tt.nelems, got, tt.want)
			}
		})
	}
}
