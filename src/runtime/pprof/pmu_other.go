// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !linux

package pprof

import "errors"

var errPMUUnsupported = errors.New("PMU profiling is only supported on linux")

// SampleBRBE reports whether BRBE sampling is supported. It is always
// false on this platform.
func SampleBRBE() bool { return false }

// SamplePMU reports whether PMU sampling is supported. It is always
// false on this platform.
func SamplePMU() bool { return false }

func pmuOpen(*PMUAttr) (int, error) { return -1, errPMUUnsupported }

func pmuReset(int) error { return errPMUUnsupported }

func pmuEnable(int) error { return errPMUUnsupported }

func pmuDisable(int) error { return errPMUUnsupported }

func pmuRead(int) ([]sample, error) { return nil, errPMUUnsupported }

func pmuClose(int) error { return nil }
