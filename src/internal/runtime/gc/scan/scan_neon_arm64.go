// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

import (
	"internal/runtime/gc"
	"unsafe"
)

// ScanSpanPackedNEON uses the existing 8 KiB kernel directly on 8 KiB pages,
// and rebases complete-object tiles on 16 KiB pages. Both paths read dense marks.
func ScanSpanPackedNEON(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) int32 {
	if gc.PageSize == 2*neonKernelPageSize {
		return scanSpanPackedNEON16K(mem, bufp, objMarks, sizeClass, ptrMask)
	}
	return FilterNilNEON(bufp, scanSpanPackedNEON(mem, bufp,
		(*neonKernelMask)(unsafe.Pointer(objMarks)), sizeClass,
		(*neonKernelMask)(unsafe.Pointer(ptrMask))))
}

// The pointer arguments retain the original assembly ABI. Fixed mask types
// also keep scratch storage at 8 KiB-kernel size under pageshift14.
//
//go:noescape
func scanSpanPackedNEON(mem unsafe.Pointer, bufp *uintptr, objMarks *neonKernelMask, sizeClass uintptr, ptrMask *neonKernelMask) (count int32)
