// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan_test

import (
	"fmt"
	"internal/goarch"
	"internal/runtime/gc"
	"internal/runtime/gc/scan"
	"math/rand/v2"
	"testing"
)

type expandFunc func(sizeClass int, packed *gc.ObjMask, unpacked *gc.PtrMask)

func testExpand(t *testing.T, expF expandFunc) {
	expR := scan.ExpandReference

	testObjs(t, func(t *testing.T, sizeClass int, objs *gc.ObjMask) {
		var want, got gc.PtrMask
		expR(sizeClass, objs, &want)
		expF(sizeClass, objs, &got)

		for i := range want {
			if got[i] != want[i] {
				t.Errorf("expansion differs from reference at bit %d", i*goarch.PtrSize)
				if goarch.PtrSize == 4 {
					t.Logf("got:  %032b", got[i])
					t.Logf("want: %032b", want[i])
				} else {
					t.Logf("got:  %064b", got[i])
					t.Logf("want: %064b", want[i])
				}
			}
		}
	})
}

// benchmarkExpand measures the expander alone, for every packed size
// class, with a random object mask.
func benchmarkExpand(b *testing.B, expF expandFunc) {
	rnd := rand.New(rand.NewPCG(42, 42))
	for sizeClass := range gc.NumSizeClasses {
		if sizeClass == 0 || gc.SizeClassToNPages[sizeClass] != 1 {
			continue
		}
		size := uintptr(gc.SizeClassToSize[sizeClass])
		if size > gc.MinSizeForMallocHeader {
			break
		}
		nObj := gc.PageSize / size
		var objs gc.ObjMask
		for i := range objs {
			objs[i] = uintptr(rnd.Uint64())
		}
		for i := nObj; i < uintptr(len(objs))*goarch.PtrBits; i++ {
			objs[i/goarch.PtrBits] &^= 1 << (i % goarch.PtrBits)
		}
		b.Run(fmt.Sprintf("sizeclass=%d", sizeClass), func(b *testing.B) {
			var out gc.PtrMask
			for range b.N {
				expF(sizeClass, &objs, &out)
			}
		})
	}
}
