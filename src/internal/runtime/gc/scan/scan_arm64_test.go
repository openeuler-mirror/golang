// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64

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
	// at is the lowest marked count out of 100 objects that selects NEON,
	// on 8 KiB pages and with GOEXPERIMENT=pageshift14.
	at16, at16K16 := 3, 6
	if goexperiment.GreenTea16B {
		at16, at16K16 = 8, 9
	}
	boundaries := []struct {
		name      string
		sizeClass uintptr
		at, at16K int
	}{
		{"16B", 2, at16, at16K16},
		{"24B", 3, 7, 12},
		{"32B", 4, 4, 10},
		{"48B", 5, 18, 22},
		{"64B", 6, 11, 15},
		{"80B", 7, 35, 35},
		{"96B", 8, 38, 39},
		{"112B", 9, 45, 43},
		{"128B", 10, 49, 44},
		{"208B", 15, 61, 54},
		{"240B", 17, 61, 55},
		{"320B", 20, 54, 55},
		{"416B", 23, 56, 56},
		{"480B", 25, 46, 47},
	}
	type test struct {
		name      string
		sizeClass uintptr
		marked    int
		nelems    int
		want      scan.SpanScanMode
	}
	var tests []test
	for _, b := range boundaries {
		at := b.at
		if goexperiment.PageShift14 {
			at = b.at16K
		}
		tests = append(tests,
			test{b.name + "-below-scalar-boundary", b.sizeClass, at - 1, 100, scan.SpanScanScalar},
			test{b.name + "-neon", b.sizeClass, at, 100, scan.SpanScanNEON},
			test{b.name + "-neon-at-full-density", b.sizeClass, 100, 100, scan.SpanScanNEON})
	}
	tests = append(tests,
		test{"8B-not-inline", 1, 100, 100, scan.SpanScanScalar},
		test{"512B-not-routed", 26, 100, 100, scan.SpanScanScalar})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := scan.SelectSpanScan(tt.sizeClass, tt.marked, tt.nelems); got != tt.want {
				t.Fatalf("SelectSpanScan(%d, %d, %d) = %d, want %d", tt.sizeClass, tt.marked, tt.nelems, got, tt.want)
			}
		})
	}
}
