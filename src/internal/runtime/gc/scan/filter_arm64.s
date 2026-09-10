// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !goexperiment.pageshift14

#include "go_asm.h"
#include "textflag.h"

// FilterNilNEON works on blocks of 8 words in two passes, up to 128
// blocks at a time: the first pass computes the mask of non-nil words
// of every block into a byte array at 8(RSP), and the second compresses
// each block by its mask. Computing a mask is a long dependency chain
// (compare, combine, reduce, and move to a general register) and, when
// the compress consumed it directly, the out-of-order window could not
// hide it. With no consumer, the first pass pipelines freely, and the
// second pass has exactly the shape of the loop in scanSpanPackedNEON.
TEXT ·FilterNilNEON(SB), NOSPLIT, $128-20
	MOVD bufp+0(FP), R0 // R0 = bufp (start of the uint64 array)
	MOVW n+8(FP), R1    // R1 = n (total length)
	MOVD ZR, R2         // R2 = cnt
	MOVD ZR, R3         // R3 = scanned
	MOVD $·gcCompressIdx(SB), R4
	MOVD $·gcNibblePopcnt(SB), R5
	// R15 = multiplier that gathers the low bit of each byte into
	// the top byte, in order.
	MOVD $0x0102040810204080, R15

chunk:
	// R6 = min((n - scanned) / 8, 128) = number of blocks in this chunk
	SUB R3, R1, R6
	LSR $3, R6, R6
	CBZ R6, scalar_loop // If (n - scanned) < 8, jump to the scalar cleanup
	MOVD $128, R7
	CMP R7, R6
	CSEL LT, R6, R7, R6

	// Pass 1: masks[i] = mask of non-zero words of block i.
	ADD R3<<3, R0, R7 // R7 = &buf[scanned]
	ADD $8, RSP, R8   // R8 = &masks[0]
	MOVD R6, R9       // R9 = blocks remaining
mask_loop:
	// Load 8 words.
	VLD1.P 64(R7), [V0.B16, V1.B16, V2.B16, V3.B16]

	// Build the mask of non-zero words: CMTST of a word with itself
	// is all-ones iff the word is non-zero. Narrow the 8 flags to a
	// byte each with three UZP1 steps (note that the Go assembler
	// takes the sources in the reverse of ARM's order), then gather
	// the low bit of each byte with a multiply.
	VCMTST V0.D2, V0.D2, V4.D2
	VCMTST V1.D2, V1.D2, V5.D2
	VCMTST V2.D2, V2.D2, V6.D2
	VCMTST V3.D2, V3.D2, V7.D2
	VUZP1 V5.S4, V4.S4, V8.S4    // words 0-3, as 32-bit flags
	VUZP1 V7.S4, V6.S4, V9.S4    // words 4-7
	VUZP1 V9.H8, V8.H8, V10.H8   // words 0-7, as 16-bit flags
	VUZP1 V10.B16, V10.B16, V10.B16 // words 0-7, as bytes
	VMOV V10.D[0], R10
	AND $0x0101010101010101, R10, R10
	MUL R15, R10, R10
	LSR $56, R10, R10
	MOVB.P R10, 1(R8)

	SUBS $1, R9, R9
	BNE mask_loop

	// Pass 2: compress each block by its mask, exactly as in
	// scanSpanPackedNEON (see there for the table details).
	//
	// Both stores write a full 32 bytes, so up to 8 words are written
	// at buf[cnt]. Since cnt <= scanned, that never reaches past the
	// end of the current block, so no unread word is clobbered.
	ADD R3<<3, R0, R7 // R7 = &buf[scanned]
	ADD $8, RSP, R8   // R8 = &masks[0]
	MOVD R6, R9       // R9 = blocks remaining
compress_loop:
	MOVBU.P 1(R8), R10 // R10 = mask of this block
	VLD1.P 64(R7), [V0.B16, V1.B16, V2.B16, V3.B16]
	AND $0x0f, R10, R11
	LSR $4, R10, R12
	ADD R11<<5, R4, R13
	VLD1 (R13), [V16.B16, V17.B16]
	ADD R12<<5, R4, R14
	VLD1 (R14), [V18.B16, V19.B16]
	VTBL V16.B16, [V0.B16, V1.B16], V20.B16
	VTBL V17.B16, [V0.B16, V1.B16], V21.B16
	VTBL V18.B16, [V2.B16, V3.B16], V22.B16
	VTBL V19.B16, [V2.B16, V3.B16], V23.B16
	ADD R2<<3, R0, R13 // R13 = &buf[cnt]
	VST1 [V20.B16, V21.B16], (R13)
	MOVBU (R5)(R11), R14 // R14 = popcount of the low nibble
	ADD R14<<3, R13, R13
	VST1 [V22.B16, V23.B16], (R13)
	MOVBU (R5)(R12), R12
	ADD R12, R14, R14
	ADD R14, R2, R2 // cnt += popcount(mask)

	SUBS $1, R9, R9
	BNE compress_loop

	ADD R6<<3, R3, R3 // scanned += 8*blocks
	B chunk

scalar_loop:
	CMP R1, R3
	BGE end // If scanned >= n, loop is done

scalar_next_i:
	MOVD (R0)(R3<<3), R7 // R7 = buf[scanned]

	CBZ R7, scalar_increment_i // If buf[scanned] == 0, skip to increment

	MOVD R7, (R0)(R2<<3) // buf[cnt] = buf[scanned]
	ADD $1, R2           // cnt++

scalar_increment_i:
	ADD $1, R3 // scanned++

	CMP R1, R3
	BLT scalar_next_i // if scanned < n, continue

end:
	MOVW R2, ret+16(FP)
	RET
