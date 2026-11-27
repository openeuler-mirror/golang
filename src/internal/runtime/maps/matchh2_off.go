// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !arm64.intrinsicmatchh2

package maps

// intrinsicMatchH2 reports whether ctrlGroupMatchH2 uses the exact arm64
// implementation. It is set by GOARM64=...,intrinsicmatchh2.
const intrinsicMatchH2 = false
