// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !goexperiment.pageshift14

package scan

// FilterNilNEON is the NEON implementation of FilterNil.
//
//go:noescape
func FilterNilNEON(bufp *uintptr, n int32) int32
