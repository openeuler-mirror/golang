// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !goexperiment.pageshift14

#include "go_asm.h"
#include "textflag.h"

// Test-only.
//
// The frame is unused, but a non-zero frame size forces the prologue
// to spill LR, which BL below clobbers.
TEXT ·ExpandNEON(SB), NOSPLIT, $16-24
	MOVD sizeClass+0(FP), R1
	MOVD packed+8(FP), R0

	// Call the expander for this size class
	MOVD $·gcExpandersNEON(SB), R2
	MOVD (R2)(R1<<3), R3
	BL (R3)

	MOVD unpacked+16(FP), R1 // Expanded output bitmap pointer
	VST1.P [V0.B16, V1.B16, V2.B16, V3.B16], 64(R1)
	VST1 [V4.B16, V5.B16, V6.B16, V7.B16], (R1)
	RET

// COMPRESS_FRAME packs the words of the 64-byte frame at R12 selected
// by the nibble masks in R13 (words 0-3) and R14 (words 4-7) to buf[R2],
// then advances R12 to the next frame and R2 by the number of words
// packed. Clobbers R10, R11, R14, R15, V0-V7 and V16-V19.
//
// NEON has no compress instruction (that's an SVE feature), so we use
// TBL as a byte gather instead: each nibble of the frame's mask byte
// indexes a table of precomputed shuffles that packs the selected
// words of the corresponding 32-byte half-frame to the front. The
// packed high half is stored just past the low half's words.
//
// Both stores write a full 32 bytes, so the scan buffer holds garbage
// past the returned count. The store offsets are bounded by 8 words
// per frame, so they never write past a page-sized buffer.
#define COMPRESS_FRAME \
	VLD1.P 64(R12), [V0.B16, V1.B16, V2.B16, V3.B16]; \
	ADD R13<<5, R5, R10; \
	VLD1 (R10), [V4.B16, V5.B16]; \
	ADD R14<<5, R5, R11; \
	VLD1 (R11), [V6.B16, V7.B16]; \
	VTBL V4.B16, [V0.B16, V1.B16], V16.B16; \
	VTBL V5.B16, [V0.B16, V1.B16], V17.B16; \
	VTBL V6.B16, [V2.B16, V3.B16], V18.B16; \
	VTBL V7.B16, [V2.B16, V3.B16], V19.B16; \
	ADD R2<<3, R1, R10; \
	VST1 [V16.B16, V17.B16], (R10); \
	MOVBU (R6)(R13), R15; \
	ADD R15<<3, R10, R10; \
	VST1 [V18.B16, V19.B16], (R10); \
	MOVBU (R6)(R14), R14; \
	ADD R15, R14, R14; \
	ADD R14, R2, R2

// DENSE_FRAME compresses frame k of the mask word in R7, where the
// frames are laid out consecutively from R12.
#define DENSE_FRAME(k) \
	UBFX $(8*k), R7, $4, R13; \
	UBFX $(8*k+4), R7, $4, R14; \
	COMPRESS_FRAME

TEXT ·scanSpanPackedNEON(SB), NOSPLIT, $136-44
	// V0-V7 = Expand the grey object mask into a grey word mask
	MOVD objMarks+16(FP), R0
	MOVD sizeClass+24(FP), R1
	MOVD $·gcExpandersNEON(SB), R2
	MOVD (R2)(R1<<3), R3
	BL (R3)

	// V16-V23 = Load the pointer mask
	MOVD ptrMask+32(FP), R1
	VLD1.P 64(R1), [V16.B16, V17.B16, V18.B16, V19.B16]
	VLD1 (R1), [V20.B16, V21.B16, V22.B16, V23.B16]

	// V0-V7 = Combine the grey word mask with the pointer mask to get
	// the scan mask
	VAND V16.B16, V0.B16, V0.B16
	VAND V17.B16, V1.B16, V1.B16
	VAND V18.B16, V2.B16, V2.B16
	VAND V19.B16, V3.B16, V3.B16
	VAND V20.B16, V4.B16, V4.B16
	VAND V21.B16, V5.B16, V5.B16
	VAND V22.B16, V6.B16, V6.B16
	VAND V23.B16, V7.B16, V7.B16

	// Now each bit of V0-V7 represents one word of the span. Thus,
	// each byte covers 64 bytes of memory, which is also one frame of
	// the compress loop below, and each 8-byte word of the mask
	// covers 8 frames, 512 bytes.
	//
	// Store the scan mask at 8(RSP). (Unlike amd64, local offsets
	// start at 8(RSP): 0(RSP) holds the LR spill.)
	ADD $8, RSP, R2
	VST1.P [V0.B16, V1.B16, V2.B16, V3.B16], 64(R2)
	VST1 [V4.B16, V5.B16, V6.B16, V7.B16], (R2)

	// R0 = Address of the first frame of the current mask word
	MOVD mem+0(FP), R0
	// R1 = Scan buffer base
	MOVD bufp+8(FP), R1
	// R2 = Index in scan buffer, (R1)(R2<<3) = Current position in scan buffer
	MOVD ZR, R2
	// R3 = Address of the current mask word
	ADD $8, RSP, R3
	// R4 = 1 past the end of the scan mask
	ADD $128, R3, R4
	// R5 = Word compress shuffle table
	MOVD $·gcCompressIdx(SB), R5
	// R6 = Nibble popcount table
	MOVD $·gcNibblePopcnt(SB), R6
	// R19 = The non-empty frame bits (see below) of a word with no
	// empty frame
	MOVD $0x0101010101010101, R19

	// Loop over the mask a word (8 frames) at a time, and within
	// each word visit only the non-empty frames, lowest first.
	//
	// The obvious loop, a test-and-skip branch per frame, costs a
	// mispredict for most non-empty frames at medium densities,
	// because which frames are non-empty is effectively random.
	// Instead, R8 holds bit 8k for each non-empty frame k of the
	// word, so RBIT+CLZ yields 8k directly and the loop-carried work
	// is just clearing that bit. A word with no empty frame, the
	// common case in a dense span, skips even that and compresses
	// its 8 frames straight through.
	//
	// The frame loop's exit branch mispredicts on most words at
	// medium densities, since the number of non-empty frames varies,
	// so before entering it the next word and its non-empty frame
	// bits are computed into R20 and R21, and on exit the next word
	// is ready to go without waiting on a load and that computation
	// again. (The lookahead on the last word reads 8 bytes past the
	// mask, which is why the frame is 8 bytes larger.)
	//
	// Align the loop to keep performance less sensitive to how this
	// function ends up laid out in memory. This is a hot function in
	// the GC, and this is a tight loop.
	PCALIGN $16
wordloop:
	// R7 = the masks of this word's 8 frames. Skip empty words.
	MOVD (R3), R7
	CBZ R7, nextword

	// R8 = bit 8k set iff byte k of R7 is non-zero.
	ORR R7>>4, R7, R8
	ORR R8>>2, R8, R8
	ORR R8>>1, R8, R8
	AND $0x0101010101010101, R8, R8
wordready:
	CMP R19, R8
	BEQ denseword

	// R20, R21 = the next word and its non-empty frame bits.
	MOVD 8(R3), R20
	ORR R20>>4, R20, R21
	ORR R21>>2, R21, R21
	ORR R21>>1, R21, R21
	AND $0x0101010101010101, R21, R21

frameloop:
	// R9 = 8k for the lowest non-empty frame k, and clear its bit.
	RBIT R8, R9
	CLZ R9, R9
	SUB $1, R8, R10
	AND R10, R8, R8

	// R13, R14 = the low and high nibbles of frame k's mask.
	LSR R9, R7, R11
	AND $0x0f, R11, R13
	UBFX $4, R11, $4, R14
	// R12 = address of frame k: R0 + 64k.
	ADD R9<<3, R0, R12

	COMPRESS_FRAME

	CBNZ R8, frameloop

	// Advance to the next word, which is ready in R20 and R21.
	MOVD R20, R7
	MOVD R21, R8
	ADD $512, R0
	ADD $8, R3
	CMP R4, R3
	BGE done
	CBNZ R8, wordready

nextword:
	ADD $512, R0
	ADD $8, R3
	CMP R4, R3
	BLT wordloop

done:
	MOVW R2, count+40(FP)
	RET

denseword:
	MOVD R0, R12
	DENSE_FRAME(0)
	DENSE_FRAME(1)
	DENSE_FRAME(2)
	DENSE_FRAME(3)
	DENSE_FRAME(4)
	DENSE_FRAME(5)
	DENSE_FRAME(6)
	DENSE_FRAME(7)
	B nextword

// gcCompressIdx is a table of TBL shuffles for packing marked words
// to the front of a 32-byte half-frame. Entry m (32 bytes) gathers
// the words selected by the bits of the 4-bit mask m, in order;
// unused index bytes are 0xFF, which TBL turns into 0.
GLOBL ·gcCompressIdx(SB), RODATA, $512
DATA ·gcCompressIdx+0x00(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x08(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x10(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x18(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x20(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x28(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x30(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x38(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x40(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x48(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x50(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x58(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x60(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x68(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x70(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x78(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x80(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0x88(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x90(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x98(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0xa0(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0xa8(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0xb0(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0xb8(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0xc0(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0xc8(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0xd0(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0xd8(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0xe0(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0xe8(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0xf0(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0xf8(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x100(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x108(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x110(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x118(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x120(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x128(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x130(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x138(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x140(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x148(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x150(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x158(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x160(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x168(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x170(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x178(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x180(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0x188(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x190(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x198(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x1a0(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x1a8(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0x1b0(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x1b8(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x1c0(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x1c8(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0x1d0(SB)/8, $0x1f1e1d1c1b1a1918
DATA ·gcCompressIdx+0x1d8(SB)/8, $0xffffffffffffffff
DATA ·gcCompressIdx+0x1e0(SB)/8, $0x0706050403020100
DATA ·gcCompressIdx+0x1e8(SB)/8, $0x0f0e0d0c0b0a0908
DATA ·gcCompressIdx+0x1f0(SB)/8, $0x1716151413121110
DATA ·gcCompressIdx+0x1f8(SB)/8, $0x1f1e1d1c1b1a1918

// gcNibblePopcnt[m] is the number of bits set in the 4-bit mask m.
GLOBL ·gcNibblePopcnt(SB), RODATA, $16
DATA ·gcNibblePopcnt+0x00(SB)/8, $0x0302020102010100
DATA ·gcNibblePopcnt+0x08(SB)/8, $0x0403030203020201
