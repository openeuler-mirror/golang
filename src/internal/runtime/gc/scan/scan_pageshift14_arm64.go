// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.pageshift14

package scan

import (
	"internal/goexperiment"
	"internal/runtime/gc"
	"unsafe"
)

func HasFastScanSpanPacked() bool {
	return goexperiment.GreenTeaRoute
}

func ScanSpanPacked(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) int32 {
	return ScanSpanPackedNEON(mem, bufp, objMarks, sizeClass, ptrMask)
}
