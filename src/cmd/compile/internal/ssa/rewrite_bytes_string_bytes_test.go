// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"fmt"
	"runtime"
	"testing"
)

// The benchmarks below are compiled with the ssa package's default gcflags, so by
// default they measure the unoptimized baseline: []byte(string([]byte)) lowered to
// runtime.slicebytetostring + runtime.stringtoslicebyte (two allocations). To
// measure -bytesstringbytesopt (a single runtime.makeslicecopy, one allocation)
// build the test binary with the flag, e.g.:
//
//	go test -run=^$ -bench=BenchmarkBytesStringBytes \
//	    -gcflags=-bytesstringbytesopt cmd/compile/internal/ssa
//
// Runtime correctness of the optimization is verified separately, always with the
// flag on, by TestBytesStringBytesOptCorrectness in bytes_string_bytes_opt_test.go
// (it builds and runs testdata/bytes_string_bytes.go with -bytesstringbytesopt);
// the generated call sequence is asserted by asmcheck in
// test/codegen/bytes_string_bytes.go.

var sinkBytes []byte

// BenchmarkBytesStringBytesSubslice measures the cost of repeated
// []byte(string([]byte)) conversions on a subslice (e.g. s[4:l]).
func BenchmarkBytesStringBytesSubslice(b *testing.B) {
	// Large backing array; we'll always convert a subslice of it.
	buf := make([]byte, (1<<20)+64)
	for i := range buf {
		buf[i] = byte(i)
	}

	const off = 4
	const n = 4 << 10

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBytes = []byte(string(buf[off : off+n]))
	}
	runtime.KeepAlive(buf)
}

// BenchmarkBytesStringBytesSubsliceSizes measures the same conversion
// across different subslice sizes.
func BenchmarkBytesStringBytesSubsliceSizes(b *testing.B) {
	sizes := []int{8, 32, 128, 512, 2 << 10, 8 << 10, 32 << 10, 128 << 10}
	max := 0
	for _, n := range sizes {
		if n > max {
			max = n
		}
	}

	buf := make([]byte, max+64)
	for i := range buf {
		buf[i] = byte(i)
	}

	const off = 4
	for _, n := range sizes {
		n := n
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sinkBytes = []byte(string(buf[off : off+n]))
			}
			runtime.KeepAlive(buf)
		})
	}
}
