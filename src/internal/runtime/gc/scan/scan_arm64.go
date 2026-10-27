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

// gcExpandersNEON is the PCs of expander functions. These cannot be called
// directly as they don't follow the Go ABI, but you can use this to check if a
// given expander PC is 0.
//
// It is defined in assembly.
var gcExpandersNEON [len(gc.SizeClassToSize)]uintptr
