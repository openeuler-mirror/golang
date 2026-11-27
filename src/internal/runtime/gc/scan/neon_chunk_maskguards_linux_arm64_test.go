// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan_test

import (
	"fmt"
	"internal/runtime/gc"
	"internal/runtime/gc/scan"
	"slices"
	"syscall"
	"testing"
	"unsafe"
)

func TestNEON16KReadOnlyMaskGuards(t *testing.T) {
	for sc, size := range gc.SizeClassToSize {
		if size == 0 || size > 512 {
			continue
		}
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			guard := syscall.Getpagesize()
			newMask := func() ([]byte, *[32]uintptr) {
				b, err := syscall.Mmap(-1, 0, 2*guard, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := syscall.Munmap(b); err != nil {
						t.Error(err)
					}
				})
				if err := syscall.Mprotect(b[guard:], syscall.PROT_NONE); err != nil {
					t.Fatal(err)
				}
				return b, (*[32]uintptr)(unsafe.Pointer(&b[guard-256]))
			}
			markMap, marks := newMask()
			ptrMap, ptrs := newMask()
			nobjs, words := 16384/int(size), int(size)/8
			for obj := 0; obj < nobjs; obj++ {
				marks[obj/64] |= uintptr(1) << (obj % 64)
			}
			for i := range ptrs {
				ptrs[i] = ^uintptr(0)
			}
			if err := syscall.Mprotect(markMap[:guard], syscall.PROT_READ); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mprotect(ptrMap[:guard], syscall.PROT_READ); err != nil {
				t.Fatal(err)
			}
			end := (16384 + guard - 1) / guard * guard
			output, err := syscall.Mmap(-1, 0, end+guard, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
			if err != nil {
				t.Fatal(err)
			}
			defer syscall.Munmap(output)
			if err := syscall.Mprotect(output[end:], syscall.PROT_NONE); err != nil {
				t.Fatal(err)
			}
			buf := unsafe.Slice((*uintptr)(unsafe.Pointer(&output[end-16384])), 2048)
			mem := make([]uintptr, 2048)
			var want []uintptr
			for i := range mem {
				if i%5 != 0 {
					mem[i] = uintptr(0x10000 + i)
					if i < nobjs*words {
						want = append(want, mem[i])
					}
				}
			}
			n := scan.ScanSpanPackedNEON16KForTest(unsafe.Pointer(&mem[0]), &buf[0], (*gc.ObjMask)(unsafe.Pointer(marks)), uintptr(sc), (*gc.PtrMask)(unsafe.Pointer(ptrs)))
			if n < 0 || int(n) > len(buf) || !slices.Equal(buf[:n], want) {
				t.Fatalf("guarded mask scan differs: count=%d want=%d", n, len(want))
			}
		})
	}
}

func TestNEON16KAllClassesNoAllocs(t *testing.T) {
	mem, buf := make([]uintptr, 2048), make([]uintptr, 2048)
	var marks, ptrs [32]uintptr
	marks[0], ptrs[0], mem[0] = 1, 1, 0x12345678
	for sc, size := range gc.SizeClassToSize {
		if size == 0 || size > 512 {
			continue
		}
		allocs := testing.AllocsPerRun(100, func() {
			if scan.ScanSpanPackedNEON16KForTest(unsafe.Pointer(&mem[0]), &buf[0], (*gc.ObjMask)(unsafe.Pointer(&marks)), uintptr(sc), (*gc.PtrMask)(unsafe.Pointer(&ptrs))) != 1 {
				t.Fatal("lost marked pointer")
			}
		})
		if allocs != 0 {
			t.Fatalf("size=%d: %g allocations/call", size, allocs)
		}
	}
}
