// asmcheck -gcflags=-bytesstringbytesopt

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codegen

// This file contains code generation tests for -bytesstringbytesopt, which
// lets []byte(string(b)) copy directly from b instead of first building the
// string with runtime.slicebytetostring: an escaping result is a single
// runtime.makeslicecopy, otherwise runtime.stringtoslicebyte reads b.

func BytesStringBytes(data []byte) []byte {
	// amd64:`CALL runtime\.makeslicecopy`,-`runtime\.slicebytetostring`,-`runtime\.stringtoslicebyte`
	// arm64:`CALL runtime\.makeslicecopy`,-`runtime\.slicebytetostring`,-`runtime\.stringtoslicebyte`
	// 386:`CALL runtime\.makeslicecopy`,-`runtime\.slicebytetostring`,-`runtime\.stringtoslicebyte`
	// riscv64:`JAL\s+X1, runtime\.makeslicecopy`,-`runtime\.slicebytetostring`,-`runtime\.stringtoslicebyte`
	return []byte(string(data))
}

func BytesStringBytesSub(buf []byte, l int) []byte {
	// amd64:-`runtime\.slicebytetostring`
	// arm64:-`runtime\.slicebytetostring`
	return []byte(string(buf[4:l]))
}

func BytesStringBytesTwoStmt(data []byte) []byte {
	// amd64:-`runtime\.slicebytetostring`
	// arm64:-`runtime\.slicebytetostring`
	s := string(data)
	return []byte(s)
}

func BytesStringBytesNoEscape(data []byte) int {
	// amd64:`CALL runtime\.stringtoslicebyte`,-`runtime\.slicebytetostring`
	// arm64:`CALL runtime\.stringtoslicebyte`,-`runtime\.slicebytetostring`
	x := []byte(string(data))
	x[0]++
	return len(x) + int(x[0])
}

// The store between the two conversions must be ordered after the string copy.
func BytesStringBytesStoreBetween(data []byte) []byte {
	// amd64:`CALL runtime\.slicebytetostring`
	// arm64:`CALL runtime\.slicebytetostring`
	s := string(data)
	data[0] = 0
	return []byte(s)
}

// The string has another use, so it must still be built.
func BytesStringBytesStringUsed(data []byte) ([]byte, string) {
	// amd64:`CALL runtime\.slicebytetostring`
	// arm64:`CALL runtime\.slicebytetostring`
	s := string(data)
	return []byte(s), s
}
