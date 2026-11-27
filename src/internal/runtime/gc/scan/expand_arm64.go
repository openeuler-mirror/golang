// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

import "internal/runtime/gc"

// ExpandNEON expands each bit in packed into f consecutive bits in unpacked,
// where f is the word size of objects in sizeClass.
//
// This is the testing entrypoint for the fixed 8 KiB kernel expanders.
// It writes 128 bytes, including in a pageshift14 build; span scanning uses
// the Go complete-object adapter to cover a full 16 KiB page.
//
//go:noescape
func ExpandNEON(sizeClass int, packed *gc.ObjMask, unpacked *gc.PtrMask)
