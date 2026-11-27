// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64

package scan

import (
	"internal/goexperiment"
	"internal/runtime/gc"
)

const densityScale = 1000
const maxRoutedSizeClass = 25 // 480B, the largest routed size class.

func SupportsSpanScanMode(mode SpanScanMode) bool {
	return mode == SpanScanNEON && goexperiment.GreenTeaRoute
}

// permille16B is the 16B threshold. With GOEXPERIMENT=greentea16b the
// scalar side is the 16B specialization, which stays faster up to 8%; the
// generic collect loop is slower than NEON from 2.5%, the lowest density
// measured.
const permille16B = 30 + 50*goexperiment.GreenTea16BInt

// scalarToNEONPermille8K is the lowest marked-object density at which a
// vector implementation is selected on 8 KiB pages. The thresholds are the
// three-run median crossings from the KP950 DRAM-resident scan benchmark with
// random object masks. Where NEON already wins at the 10% density step, a
// 2.5% density grid locates the crossing (for 16B, the density above which
// NEON stays faster). The 16B comparator includes its scalar specialization;
// all other classes use the original inline scalar loop.
var scalarToNEONPermille8K = [gc.NumSizeClasses]uint16{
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

// permille16B16K is the 16B threshold for 16 KiB pages: 9% against the 16B
// specialization, 6% against the generic collect loop.
const permille16B16K = 60 + 30*goexperiment.GreenTea16BInt

// scalarToNEONPermille16K holds the thresholds for 16 KiB pages, measured
// the same way. There a span is scanned as two complete-object 8 KiB NEON
// tiles, and 24B-64B cross 4-6 points higher than on 8 KiB pages. Size
// classes 1-25 have the same sizes in both tables.
var scalarToNEONPermille16K = [gc.NumSizeClasses]uint16{
	1:  densityScale + 1, // 8B is not an inline-mark-bits class.
	2:  permille16B16K,   // 16B, 9% or 6%
	3:  120,              // 24B, 12%
	4:  100,              // 32B, 10%
	5:  220,              // 48B, 22%
	6:  150,              // 64B, 15%
	7:  350,              // 80B, 35%
	8:  390,              // 96B, 39%
	9:  430,              // 112B, 43%
	10: 440,              // 128B, 44%
	11: 500,              // 144B, 50%
	12: 520,              // 160B, 52%
	13: 540,              // 176B, 54%
	14: 560,              // 192B, 56%
	15: 540,              // 208B, 54%
	16: 570,              // 224B, 57%
	17: 550,              // 240B, 55%
	18: 530,              // 256B, 53%
	19: 540,              // 288B, 54%
	20: 550,              // 320B, 55%
	21: 530,              // 352B, 53%
	22: 510,              // 384B, 51%
	23: 560,              // 416B, 56%
	24: 500,              // 448B, 50%
	25: 470,              // 480B, 47%
}

// SelectSpanScan selects the scan implementation for one span from its size
// class and marked-object density. The threshold comparison uses integer
// permilles so this remains a single multiply-and-compare.
//
// Only the scalar and NEON implementations take part. NEON is a mandatory
// part of the base ARMv8-A architecture, so this routing needs no runtime
// feature detection. With pageshift14, the scanner rebases mask windows in
// Go before calling the shared 8 KiB kernel.
func SelectSpanScan(sizeClass uintptr, objsMarked, nelems int) SpanScanMode {
	if !goexperiment.GreenTeaRoute || sizeClass == 0 || sizeClass > maxRoutedSizeClass || nelems <= 0 {
		return SpanScanScalar
	}
	threshold := scalarToNEONPermille8K[sizeClass]
	if goexperiment.PageShift14 {
		threshold = scalarToNEONPermille16K[sizeClass]
	}
	if uint64(objsMarked)*densityScale < uint64(nelems)*uint64(threshold) {
		return SpanScanScalar
	}
	return SpanScanNEON
}
