// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan_test

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestNEON16KGuardPage(t *testing.T) {
	guard := syscall.Getpagesize()
	end := (16384 + guard - 1) / guard * guard
	mem, err := syscall.Mmap(-1, 0, end+guard, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(mem)
	if err := syscall.Mprotect(mem[end:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	runNEON16KTiles(t, unsafe.Slice((*uintptr)(unsafe.Pointer(&mem[end-16384])), 2048))
}
