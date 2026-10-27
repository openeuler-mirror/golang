// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

import (
	"internal/runtime/gc"
	"unsafe"
)

func ScanSpanPackedNEON16KForTest(mem unsafe.Pointer, bufp *uintptr, marks *gc.ObjMask, sc uintptr, ptrs *gc.PtrMask) int32 {
	return scanSpanPackedNEON16K(mem, bufp, marks, sc, ptrs)
}
