// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

import (
	"internal/goarch"
	"internal/runtime/gc"
	"unsafe"
)

const neonKernelPageSize = 8192

// The unchanged assembly consumes one 8 KiB mask, independently of PageShift.
type neonKernelMask [neonKernelPageSize / goarch.PtrSize / goarch.PtrBits]uintptr

// scanSpanPackedNEON16K adapts a 16 KiB span to the unchanged 8 KiB kernel.
// Each kernel call starts at a complete object. Copy only masks whose bits
// need rebasing or padding; byte-aligned pointer windows can be read in place.
func scanSpanPackedNEON16K(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) (count int32) {
	objBytes := uintptr(gc.SizeClassToSize[sizeClass])
	objWords := objBytes / goarch.PtrSize
	tileObjs := neonKernelPageSize / objBytes
	tileWords := tileObjs * objWords
	if tileWords == neonKernelPageSize/goarch.PtrSize && tileObjs%8 == 0 {
		// Exact object boundaries need no mask copies. In particular, 256B
		// objects put the second object mask four bytes after the first;
		// the unchanged ARM64 kernel permits byte-aligned mask addresses.
		for tile := uintptr(0); tile < 2; tile++ {
			out := (*uintptr)(unsafe.Add(unsafe.Pointer(bufp), uintptr(count)*goarch.PtrSize))
			n := scanSpanPackedNEON(unsafe.Add(mem, tile*neonKernelPageSize), out,
				(*neonKernelMask)(unsafe.Add(unsafe.Pointer(objMarks), tile*tileObjs/8)), sizeClass,
				(*neonKernelMask)(unsafe.Add(unsafe.Pointer(ptrMask), tile*neonKernelPageSize/goarch.PtrSize/8)))
			count += FilterNilNEON(out, n)
		}
		return count
	}
	nobjs := 2 * neonKernelPageSize / objBytes
	marks := unsafe.Slice((*uintptr)(unsafe.Pointer(objMarks)), (nobjs+goarch.PtrBits-1)/goarch.PtrBits)
	ptrs := unsafe.Slice((*uintptr)(unsafe.Pointer(ptrMask)), 2*neonKernelPageSize/goarch.PtrSize/goarch.PtrBits)
	var tileMarks, tilePtrs neonKernelMask
	for tile := uintptr(0); tile < 2; tile++ {
		copyNEONMaskWindow(tileMarks[:], marks, tile*tileObjs, tileObjs)
		var windowPtrs *neonKernelMask
		if start := tile * tileWords; start%8 == 0 {
			// Object-mask padding suppresses words beyond the complete tile,
			// so the pointer mask itself needs no padding or copy here.
			windowPtrs = (*neonKernelMask)(unsafe.Add(unsafe.Pointer(ptrMask), start/8))
		} else {
			copyNEONMaskWindow(tilePtrs[:], ptrs, tile*tileWords, tileWords)
			windowPtrs = &tilePtrs
		}
		out := (*uintptr)(unsafe.Add(unsafe.Pointer(bufp), uintptr(count)*goarch.PtrSize))
		n := scanSpanPackedNEON(unsafe.Add(mem, tile*tileWords*goarch.PtrSize), out, &tileMarks, sizeClass, windowPtrs)
		count += FilterNilNEON(out, n)
	}
	// floor(2*x) may exceed 2*floor(x) by one. A raw full-page mask can
	// therefore have one final complete object after the two tiles. Scan it
	// directly: another fixed-width kernel call could read beyond the page.
	// Real runtime spans reserve metadata at the end, so this tail is normally
	// unmarked; retaining it keeps the packed scanner's full-page contract.
	for obj := 2 * tileObjs; obj < nobjs; obj++ {
		if marks[obj/goarch.PtrBits]&(uintptr(1)<<(obj%goarch.PtrBits)) == 0 {
			continue
		}
		for word := obj * objWords; word < (obj+1)*objWords; word++ {
			if ptrs[word/goarch.PtrBits]&(uintptr(1)<<(word%goarch.PtrBits)) == 0 {
				continue
			}
			v := *(*uintptr)(unsafe.Add(mem, word*goarch.PtrSize))
			if v != 0 {
				*(*uintptr)(unsafe.Add(unsafe.Pointer(bufp), uintptr(count)*goarch.PtrSize)) = v
				count++
			}
		}
	}
	return count
}

// copyNEONMaskWindow copies n bits starting at start, rebased to bit zero.
// Its destination includes zero padding required by fixed-width kernel loads.
func copyNEONMaskWindow(dst, src []uintptr, start, n uintptr) {
	clear(dst)
	first, shift := start/goarch.PtrBits, start%goarch.PtrBits
	words := (n + goarch.PtrBits - 1) / goarch.PtrBits
	for i := uintptr(0); i < words; i++ {
		v := src[first+i] >> shift
		if shift != 0 && first+i+1 < uintptr(len(src)) {
			v |= src[first+i+1] << (goarch.PtrBits - shift)
		}
		dst[i] = v
	}
	if tail := n % goarch.PtrBits; tail != 0 {
		dst[words-1] &= uintptr(1)<<tail - 1
	}
}
