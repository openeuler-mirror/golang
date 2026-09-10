// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gen

// This file provides arm64/NEON support. Unlike AVX-512, NEON has no
// mask registers, no byte-granularity compress, and no bit-matrix
// operations, so code generation for arm64 is built from 128-bit byte
// vectors and the TBL/CMTST/AND/ORR primitives below.

// Uint8x16 is a 128-bit NEON vector of 16 bytes.
type Uint8x16 struct {
	valAny
}

var kindUint8x16 = &kind{typ: "Uint8x16", reg: regClassV}

func ConstUint8x16(c [16]uint8, name string) (y Uint8x16) {
	y.initOp(&op{op: "const", kind: y.kind(), c: c, name: name})
	return y
}

func (Uint8x16) kind() *kind {
	return kindUint8x16
}

func (Uint8x16) wrap(x *op) Uint8x16 {
	var y Uint8x16
	y.initOp(x)
	return y
}

// TableLookup treats x as a 16-byte table and returns, in each byte
// lane i, x[idx[i]] if idx[i] < 16 and 0 otherwise (TBL).
func (x Uint8x16) TableLookup(idx Uint8x16) (y Uint8x16) {
	y.initOp(&op{op: "VTBL", kind: y.kind(), args: []*op{x.op, idx.op}})
	return y
}

// TestBits returns, in each byte lane, 0xFF if x&y is non-zero in that
// lane and 0 otherwise (CMTST).
func (x Uint8x16) TestBits(y Uint8x16) (z Uint8x16) {
	z.initOp(&op{op: "VCMTST", kind: z.kind(), args: []*op{x.op, y.op}})
	return z
}

// And returns the bitwise AND of x and y (AND).
func (x Uint8x16) And(y Uint8x16) (z Uint8x16) {
	z.initOp(&op{op: "VAND", kind: z.kind(), args: []*op{x.op, y.op}})
	return z
}

// Or returns the bitwise OR of x and y (ORR).
func (x Uint8x16) Or(y Uint8x16) (z Uint8x16) {
	z.initOp(&op{op: "VORR", kind: z.kind(), args: []*op{x.op, y.op}})
	return z
}
