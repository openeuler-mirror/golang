// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

import (
	"internal/goarch"
	"internal/goexperiment"
	"internal/runtime/gc"
	"internal/runtime/sys"
	"unsafe"
)

// ScanSpanPackedSparseEmu emulates the runtime's scanObjectsSmall sparse path
// (see runtime/mgcmark_greenteagc.go) with the same memory access pattern, so
// that benchmarks can compare the dense kernels against the sparse path the
// density gate actually chooses between. It mirrors:
//
//   - iteration over set object mark bits word-by-word (TrailingZeros),
//   - the runtime's 16B unrolled two-bit extract (GOEXPERIMENT=greentea16b)
//     and its original generic collect loop for every other size class,
//   - the empirically-placed prefetch of each pointer slot,
//   - the two-pass structure: collect slots, then dereference.
//
// The slots are collected as byte offsets from mem rather than addresses,
// so that the second pass does not convert a stored uintptr back to a
// pointer, which checkptr would reject.
//
// Differences from the runtime path (believed negligible): heapScanWork
// accounting is omitted, and dereferenced values are stored back to buf
// (the runtime instead feeds them to tryDeferToSpanScan).
func ScanSpanPackedSparseEmu(mem unsafe.Pointer, bufp *uintptr, objMarks *gc.ObjMask, sizeClass uintptr, ptrMask *gc.PtrMask) (count int32) {
	objSize := uintptr(gc.SizeClassToSize[sizeClass])
	expandBy := objSize / goarch.PtrSize
	nelems := gc.PageSize / objSize
	buf := unsafe.Slice(bufp, gc.PageWords)

	nptrs := 0
	if goexperiment.GreenTea16B && objSize == 2*goarch.PtrSize {
		nptrs = sparseEmuCollect16(mem, buf, objMarks, ptrMask, nelems)
	} else {
		for i, bits := range objMarks {
			if uintptr(i*goarch.PtrBits) > nelems {
				break
			}
			n := sys.OnesCount64(uint64(bits))
			for range n {
				j := sys.TrailingZeros64(uint64(bits))
				bits &^= 1 << j

				objIndex := uintptr(i*goarch.PtrBits + j)
				wordIdx := objIndex * expandBy
				ptrBits := extractPtrBitsSmall(ptrMask, wordIdx, expandBy)

				m := sys.OnesCount64(uint64(ptrBits))
				for range m {
					k := sys.TrailingZeros64(uint64(ptrBits))
					ptrBits &^= 1 << k
					off := (wordIdx + uintptr(k)) * goarch.PtrSize

					// Prefetch the slot since we're about to use it, mirroring
					// the empirically chosen prefetch point in scanObjectsSmall.
					sys.Prefetch(uintptr(unsafe.Add(mem, off)))

					buf[nptrs] = off
					nptrs++
				}
			}
		}
	}

	// Process all the pointers we just got, mirroring the dereference loop.
	for _, off := range buf[:nptrs] {
		v := *(*uintptr)(unsafe.Add(mem, off))
		if v == 0 {
			continue
		}
		buf[count] = v
		count++
	}
	return count
}

func sparseEmuCollect16(mem unsafe.Pointer, buf []uintptr, objMarks *gc.ObjMask, ptrMask *gc.PtrMask, nelems uintptr) int {
	nptrs := 0
	for i, bits := range objMarks {
		if uintptr(i*goarch.PtrBits) > nelems {
			break
		}
		n := sys.OnesCount64(uint64(bits))
		for range n {
			j := sys.TrailingZeros64(uint64(bits))
			bits &^= 1 << j

			objIndex := uintptr(i*goarch.PtrBits + j)
			wordIdx := objIndex * 2
			ptrBits := (ptrMask[wordIdx/goarch.PtrBits] >> (wordIdx % goarch.PtrBits)) & 3

			if ptrBits&1 != 0 {
				off := wordIdx * goarch.PtrSize
				sys.Prefetch(uintptr(unsafe.Add(mem, off)))
				buf[nptrs] = off
				nptrs++
			}
			if ptrBits&2 != 0 {
				off := (wordIdx + 1) * goarch.PtrSize
				sys.Prefetch(uintptr(unsafe.Add(mem, off)))
				buf[nptrs] = off
				nptrs++
			}
		}
	}
	return nptrs
}

// extractPtrBitsSmall mirrors runtime.extractHeapBitsSmall: load the word or
// two of the pointer bitmap covering one object of nw pointer-words starting
// at word index wordIdx, and return the object's pointer bits in the low bits.
func extractPtrBitsSmall(ptrMask *gc.PtrMask, wordIdx, nw uintptr) uintptr {
	i := wordIdx / goarch.PtrBits
	off := wordIdx % goarch.PtrBits
	bits := ptrMask[i] >> off
	if off+nw > goarch.PtrBits && i+1 < uintptr(len(ptrMask)) {
		bits |= ptrMask[i+1] << (goarch.PtrBits - off)
	}
	return bits & ((uintptr(1) << nw) - 1)
}
