// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64

package scan

func SupportsSpanScanMode(mode SpanScanMode) bool {
	return mode == SpanScanPlatform && HasFastScanSpanPacked()
}

func SelectSpanScan(sizeClass uintptr, objsMarked, nelems int) SpanScanMode {
	if !HasFastScanSpanPacked() || nelems <= 0 || objsMarked < nelems/8 {
		return SpanScanScalar
	}
	return SpanScanPlatform
}
