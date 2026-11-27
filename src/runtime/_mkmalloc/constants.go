// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

const (
	// Constants that we use and will transfer to the runtime.
	minHeapAlign = 8
	maxSmallSize = 32 << 10
	smallSizeDiv = 8
	smallSizeMax = 1024
	largeSizeDiv = 128
	tinySize     = 16

	// defaultPageShift is the page shift of the default 8 KiB runtime page.
	defaultPageShift = 13
)

// The runtime page size that size classes are generated for. These are
// variables so that -pageshift=14 can generate the 16 KiB page size class
// table used by GOEXPERIMENT=pageshift14. Use setPageShift to change them.
var (
	pageShift = defaultPageShift
	pageSize  = 1 << pageShift
)

func setPageShift(shift int) {
	pageShift = shift
	pageSize = 1 << shift
}

const (
	maxPtrSize = max(4, 8)
	maxPtrBits = 8 * maxPtrSize

	// Maximum size smallScanNoHeader would be called for, which is the
	// maximum value gc.MinSizeForMallocHeader can have on any platform.
	// gc.MinSizeForMallocHeader is defined as goarch.PtrSize * goarch.PtrBits.
	smallScanNoHeaderMax = maxPtrSize * maxPtrBits
)
