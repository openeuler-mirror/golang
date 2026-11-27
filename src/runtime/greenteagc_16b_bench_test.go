// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.greenteagc

package runtime_test

import (
	"fmt"
	"internal/goarch"
	"internal/runtime/gc"
	"runtime"
	"testing"
	"unsafe"
)

func BenchmarkScanObjectsSmall16(b *testing.B) {
	const (
		objSize    = 2 * goarch.PtrSize
		workingSet = 64 << 20
	)
	mem := make([]byte, workingSet)
	pages := len(mem) / gc.PageSize
	elems := uint16((gc.PageSize - runtime.GreenTeaInlineMarkBitsSize - gc.PageSize/goarch.PtrSize/8) / objSize)

	for page := range pages {
		pageMem := mem[page*gc.PageSize:][:gc.PageSize]
		base := uintptr(unsafe.Pointer(&pageMem[0]))
		hbitsBase, hbitsSize := runtime.GreenTeaSpanHeapBitsRange(base, gc.PageSize, objSize)
		hbits := pageMem[hbitsBase-base:][:hbitsSize]
		for i := range hbits {
			hbits[i] = 0x55 // The first word of every 16-byte object is a pointer.
		}
	}

	for _, density := range []int{1, 5, 10} {
		b.Run(fmt.Sprintf("density=%d%%", density), func(b *testing.B) {
			var scans gc.ObjMask
			marked := int(elems) * density / 100
			for i := range marked {
				obj := i * int(elems) / marked
				scans[obj/(goarch.PtrSize*8)] |= uintptr(1) << (obj % (goarch.PtrSize * 8))
			}
			state := runtime.NewGreenTeaScanState()
			page := 0
			b.ResetTimer()
			for range b.N {
				base := uintptr(unsafe.Pointer(&mem[page*gc.PageSize]))
				state.ScanObjectsSmall16(base, elems, &scans)
				page = (page + 1) & (pages - 1)
			}
			runtime.KeepAlive(mem)
		})
	}
}
