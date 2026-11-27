// run -gcflags=-aggressiveprove

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// -aggressiveprove rewrites x+c <=U d to x <=U d-c. The new constant
// must keep the type and limit of the operand it replaces, or a branch
// that is decided after the rewrite can be removed.

package main

//go:noinline
func leq64(a bool, x uint) int {
	if x < 10 || x > 200 {
		return -1
	}
	if a || x+1 <= 100 {
		return 1
	}
	return 0
}

//go:noinline
func less32(a bool, x uint32) int {
	if x < 10 || x > 200 {
		return -1
	}
	if a || x+1 < 100 {
		return 1
	}
	return 0
}

//go:noinline
func leq8(a bool, x uint8) int {
	if x < 10 || x > 200 {
		return -1
	}
	if a || x+1 <= 100 {
		return 1
	}
	return 0
}

func main() {
	for _, tc := range []struct {
		f    func(bool, uint) int
		x    uint
		want int
	}{
		{func(a bool, x uint) int { return leq64(a, x) }, 50, 1},
		{func(a bool, x uint) int { return leq64(a, x) }, 150, 0},
		{func(a bool, x uint) int { return less32(a, uint32(x)) }, 50, 1},
		{func(a bool, x uint) int { return less32(a, uint32(x)) }, 150, 0},
		{func(a bool, x uint) int { return leq8(a, uint8(x)) }, 50, 1},
		{func(a bool, x uint) int { return leq8(a, uint8(x)) }, 150, 0},
	} {
		if got := tc.f(false, tc.x); got != tc.want {
			panic(got)
		}
		if got := tc.f(true, tc.x); got != 1 {
			panic(got)
		}
	}
}
