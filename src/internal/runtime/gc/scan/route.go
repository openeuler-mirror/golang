// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scan

// SpanScanMode identifies the implementation selected for one span.
type SpanScanMode uint8

const (
	SpanScanScalar SpanScanMode = iota
	SpanScanPlatform
	SpanScanNEON
)
