// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build !arm64 || purego

package base64

func base64SimdEnabled() bool { return false }

const simdMinDecodeLen = 0

// The SIMD helpers below are never reached without the arm64 assembly; they
// leave all of the work to the generic code.

func encodeSIMD(enc *Encoding, dst, src []byte) ([]byte, []byte) {
	return dst, src
}

func decodeSIMD(enc *Encoding, dst, src []byte) (n int, done bool, err error) {
	return 0, false, nil
}

// EncodeToString returns the base64 encoding of src.
func (enc *Encoding) EncodeToString(src []byte) string {
	buf := make([]byte, enc.EncodedLen(len(src)))
	enc.Encode(buf, src)
	return string(buf)
}
