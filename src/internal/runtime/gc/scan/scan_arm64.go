// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !goexperiment.pageshift14

package scan

import (
	"internal/goexperiment"
	"internal/runtime/gc"
	"unsafe"
)

func ScanSpanPacked(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) (count int32) {
	return ScanSpanPackedNEON(mem, bufp, objMarks, sizeClass, ptrMask)
}

func HasFastScanSpanPacked() bool {
	return goexperiment.GreenTeaRoute
}

// -- NEON --

// Go's arm64 port already requires NEON (AdvSIMD), so unlike amd64,
// there is no feature check.

func ScanSpanPackedNEON(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) (count int32) {
	return FilterNilNEON(bufp, scanSpanPackedNEON(mem, bufp, objMarks, sizeClass, ptrMask))
}

//go:noescape
func scanSpanPackedNEON(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) (count int32)
