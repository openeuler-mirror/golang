// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package devirtualizeinline

type Worker interface {
	Work(int) int
}

type Hot struct{}

func (Hot) Work(x int) int { return x + 1 }

type Cold struct{}

func (Cold) Work(x int) int { return x + 2 }

func wrapper(w Worker, x int) int {
	return w.Work(x)
}

//go:noinline
func loop(w Worker, n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		sum += wrapper(w, i)
	}
	return sum
}

func HotFunc(x int) int { return x + 3 }

func ColdFunc(x int) int { return x + 4 }

func funcWrapper(f func(int) int, x int) int {
	return f(x)
}

//go:noinline
func funcLoop(f func(int) int, n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		sum += funcWrapper(f, i)
	}
	return sum
}
