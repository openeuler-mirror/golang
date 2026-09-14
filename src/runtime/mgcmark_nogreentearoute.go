// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.greenteagc && !goexperiment.greentearoute

package runtime

// neonScanStats is empty without GOEXPERIMENT=greentearoute, so the Green Tea
// scan statistics keep the size they have in the build without the experiment.
type neonScanStats struct{}

func (s *neonScanStats) recordNEONScan(objs int)      {}
func (s *neonScanStats) addNEONStats(o neonScanStats) {}
func (s neonScanStats) printNEONStats()               { print("\n") }
