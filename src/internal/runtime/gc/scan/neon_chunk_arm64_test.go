// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan_test

import (
	"fmt"
	"internal/goarch"
	"internal/goexperiment"
	"internal/runtime/gc"
	"internal/runtime/gc/scan"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"
)

func TestNEON16KObjectTiles(t *testing.T) {
	runNEON16KTiles(t, make([]uintptr, 2048))
}

func TestNEON16KDispatch(t *testing.T) {
	t.Logf("page=%d route=%v 16b=%v fast=%v neon=%v", gc.PageSize,
		goexperiment.GreenTeaRoute, goexperiment.GreenTea16B,
		scan.HasFastScanSpanPacked(), scan.SupportsSpanScanMode(scan.SpanScanNEON))
	if gc.PageShift != 14 {
		return
	}
	if scan.HasFastScanSpanPacked() != goexperiment.GreenTeaRoute ||
		scan.SupportsSpanScanMode(scan.SpanScanNEON) != goexperiment.GreenTeaRoute {
		t.Fatal("NEON capability does not match the effective route flag")
	}
	for sc := uintptr(2); sc <= 25; sc++ {
		want := scan.SpanScanScalar
		if goexperiment.GreenTeaRoute {
			want = scan.SpanScanNEON
		}
		if got := scan.SelectSpanScan(sc, 100, 100); got != want {
			t.Fatalf("class=%d: selected %v, want %v", sc, got, want)
		}
	}
}

func TestNEON16KNoAllocs(t *testing.T) {
	mem, buf := make([]uintptr, 2048), make([]uintptr, 2048)
	var marks, ptrs [32]uintptr
	marks[0], ptrs[0] = 1, 1
	mem[0] = 0x12345678
	allocs := testing.AllocsPerRun(100, func() {
		if scan.ScanSpanPackedNEON16KForTest(unsafe.Pointer(&mem[0]), &buf[0],
			(*gc.ObjMask)(unsafe.Pointer(&marks)), 3, (*gc.PtrMask)(unsafe.Pointer(&ptrs))) != 1 {
			t.Fatal("lost marked pointer")
		}
	})
	if allocs != 0 {
		t.Fatalf("GC scanner allocated: %g allocations/call", allocs)
	}
}

func runNEON16KTiles(t *testing.T, mem []uintptr) {
	rnd := rand.New(rand.NewPCG(73, 94))
	for sc, size16 := range gc.SizeClassToSize {
		size := uintptr(size16)
		if size == 0 || size > 512 {
			continue
		}
		nobjs, tile := uintptr(16384)/size, uintptr(8192)/size
		for _, pattern := range []string{"boundary", "upper", "tail", "pct=0", "pct=3", "pct=50", "pct=100"} {
			for _, ptrPattern := range []string{"all", "alternating", "random"} {
				for _, nils := range []bool{false, true} {
					t.Run(fmt.Sprintf("size=%d/%s/ptrs=%s/nils=%t", size, pattern, ptrPattern, nils), func(t *testing.T) {
						var marks, ptrs [32]uintptr
						for obj := uintptr(0); obj < nobjs; obj++ {
							mark := false
							switch pattern {
							case "boundary":
								mark = obj == tile-1 || obj == tile || obj == tile+1 || obj == nobjs/2 || obj == nobjs/2-1
							case "upper":
								mark = obj*size >= 8192
							case "tail":
								mark = obj == nobjs-1
							case "pct=3":
								mark = rnd.IntN(100) < 3
							case "pct=50":
								mark = rnd.IntN(100) < 50
							case "pct=100":
								mark = true
							}
							if mark {
								marks[obj/64] |= uintptr(1) << (obj % 64)
							}
						}
						for i := range mem {
							mem[i] = 0x10000 + uintptr(i)
							if nils && i%5 == 0 {
								mem[i] = 0
							}
							if ptrPattern == "all" || ptrPattern == "alternating" && i%2 == 0 || ptrPattern == "random" && rnd.IntN(2) == 0 {
								ptrs[i/64] |= uintptr(1) << (i % 64)
							}
						}
						const canary = ^uintptr(0)
						out := make([]uintptr, 2048+16)
						for i := range out {
							out[i] = canary
						}
						var want []uintptr
						for word := uintptr(0); word < 2048; word++ {
							obj := word / (size / goarch.PtrSize)
							if obj < nobjs && marks[obj/64]&(uintptr(1)<<(obj%64)) != 0 && ptrs[word/64]&(uintptr(1)<<(word%64)) != 0 && mem[word] != 0 {
								want = append(want, mem[word])
							}
						}
						n := scan.ScanSpanPackedNEON16KForTest(unsafe.Pointer(&mem[0]), &out[8], (*gc.ObjMask)(unsafe.Pointer(&marks)), uintptr(sc), (*gc.PtrMask)(unsafe.Pointer(&ptrs)))
						if n < 0 || n > 2048 {
							t.Fatalf("invalid output count %d", n)
						}
						if !slices.Equal(out[8:8+int(n)], want) {
							t.Fatalf("count %d, want %d; output differs", n, len(want))
						}
						for _, v := range append(out[:8:8], out[2056:]...) {
							if v != canary {
								t.Fatal("output canary overwritten")
							}
						}
					})
				}
			}
		}
	}
}
