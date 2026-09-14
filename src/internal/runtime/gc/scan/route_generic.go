// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (!amd64 && !arm64) || (arm64 && goexperiment.pageshift14)

package scan

func SupportsSpanScanMode(mode SpanScanMode) bool {
	return mode == SpanScanScalar
}

func SelectSpanScan(sizeClass uintptr, objsMarked, nelems int) SpanScanMode {
	return SpanScanScalar
}
