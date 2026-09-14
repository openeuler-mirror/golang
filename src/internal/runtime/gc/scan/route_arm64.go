// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64 && !goexperiment.pageshift14

package scan

import (
	"internal/goexperiment"
	"internal/runtime/gc"
)

const densityScale = 1000
const maxRoutedSizeClass = 25 // 480B, the largest inline-mark-bits size class.

func SupportsSpanScanMode(mode SpanScanMode) bool {
	return mode == SpanScanNEON && goexperiment.GreenTeaRoute
}

// permille16B is the 16B threshold. With GOEXPERIMENT=greentea16b the
// scalar side is the 16B specialization, which stays faster up to 8%; the
// generic collect loop is slower than NEON from 2.5%, the lowest density
// measured.
const permille16B = 30 + 50*goexperiment.GreenTea16BInt

// scalarToNEONPermille is the lowest marked-object density at which a vector
// implementation is selected. The thresholds are the three-run median
// crossings from the KP950 DRAM-resident scan benchmark with random object
// masks. Where NEON already wins at the 10% density step, a 2.5% density grid
// locates the crossing (for 16B, the density above which NEON stays faster).
// The 16B comparator includes its scalar specialization; all other classes
// use the original inline scalar loop.
var scalarToNEONPermille = [gc.NumSizeClasses]uint16{
	1:  densityScale + 1, // 8B is not an inline-mark-bits class.
	2:  permille16B,      // 16B, 8% or 3%
	3:  70,               // 24B, 7%
	4:  40,               // 32B, 4%
	5:  180,              // 48B, 18%
	6:  110,              // 64B, 11%
	7:  350,              // 80B, 35%
	8:  380,              // 96B, 38%
	9:  450,              // 112B, 45%
	10: 490,              // 128B, 49%
	11: 530,              // 144B, 53%
	12: 540,              // 160B, 54%
	13: 570,              // 176B, 57%
	14: 580,              // 192B, 58%
	15: 610,              // 208B, 61%
	16: 590,              // 224B, 59%
	17: 610,              // 240B, 61%
	18: 570,              // 256B, 57%
	19: 580,              // 288B, 58%
	20: 540,              // 320B, 54%
	21: 540,              // 352B, 54%
	22: 510,              // 384B, 51%
	23: 560,              // 416B, 56%
	24: 520,              // 448B, 52%
	25: 460,              // 480B, 46%
}

// SelectSpanScan selects the scan implementation for one span from its size
// class and marked-object density. The threshold comparison uses integer
// permilles so this remains a single multiply-and-compare.
//
// Only the scalar and NEON implementations take part. NEON is a mandatory
// part of the base ARMv8-A architecture, so this routing needs no runtime
// feature detection and no per-span mark-bitmap conversion.
func SelectSpanScan(sizeClass uintptr, objsMarked, nelems int) SpanScanMode {
	if !goexperiment.GreenTeaRoute || sizeClass == 0 || sizeClass > maxRoutedSizeClass || nelems <= 0 {
		return SpanScanScalar
	}
	if uint64(objsMarked)*densityScale < uint64(nelems)*uint64(scalarToNEONPermille[sizeClass]) {
		return SpanScanScalar
	}
	return SpanScanNEON
}
