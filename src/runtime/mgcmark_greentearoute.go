// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.greenteagc && goexperiment.greentearoute

package runtime

// neonScanStats counts the spans and objects that GOEXPERIMENT=greentearoute
// sends to the NEON kernel.
type neonScanStats struct {
	spansNEONScanned    uint64 // ARM64 spans scanned with NEON.
	spanObjsNEONScanned uint64 // ARM64 objects scanned with NEON.
}

func (s *neonScanStats) recordNEONScan(objs int) {
	s.spansNEONScanned++
	s.spanObjsNEONScanned += uint64(objs)
}

func (s *neonScanStats) addNEONStats(o neonScanStats) {
	s.spansNEONScanned += o.spansNEONScanned
	s.spanObjsNEONScanned += o.spanObjsNEONScanned
}

// printNEONStats ends a dumpScanStats line with the NEON counts.
func (s neonScanStats) printNEONStats() {
	print(", arm64 neon ", s.spanObjsNEONScanned, "/", s.spansNEONScanned, " objs/spans\n")
}
