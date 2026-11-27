// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.greenteagc

package runtime

import (
	"internal/goarch"
	"internal/runtime/gc"
	"unsafe"
)

const GreenTeaInlineMarkBitsSize = unsafe.Sizeof(spanInlineMarkBits{})

func GreenTeaSpanHeapBitsRange(spanBase, spanSize, elemsize uintptr) (uintptr, uintptr) {
	return spanHeapBitsRange(spanBase, spanSize, elemsize)
}

type GreenTeaScanState struct {
	gcw gcWork
}

func NewGreenTeaScanState() *GreenTeaScanState {
	return &GreenTeaScanState{gcw: gcWork{ptrBuf: new([gc.PageSize / goarch.PtrSize]uintptr)}}
}

func (s *GreenTeaScanState) ScanObjectsSmall16(base uintptr, elems uint16, scans *gc.ObjMask) {
	scanObjectsSmall(base, 2*goarch.PtrSize, elems, &s.gcw, scans)
}
