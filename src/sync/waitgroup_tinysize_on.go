// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.tinysize

package sync

import "sync/atomic"

// A WaitGroup is a counting semaphore typically used to wait
// for a group of goroutines or tasks to finish.
//
// Typically, a main goroutine will start tasks, each in a new
// goroutine, by calling [WaitGroup.Go] and then wait for all tasks to
// complete by calling [WaitGroup.Wait]. For example:
//
//	var wg sync.WaitGroup
//	wg.Go(task1)
//	wg.Go(task2)
//	wg.Wait()
//
// A WaitGroup may also be used for tracking tasks without using Go to
// start new goroutines by using [WaitGroup.Add] and [WaitGroup.Done].
//
// The previous example can be rewritten using explicitly created
// goroutines along with Add and Done:
//
//	var wg sync.WaitGroup
//	wg.Add(1)
//	go func() {
//		defer wg.Done()
//		task1()
//	}()
//	wg.Add(1)
//	go func() {
//		defer wg.Done()
//		task2()
//	}()
//	wg.Wait()
//
// This pattern is common in code that predates [WaitGroup.Go].
//
// A WaitGroup must not be copied after first use.
type WaitGroup struct {
	noCopy noCopy

	// Bits (high to low):
	//   bits[0:32]  counter
	//   bits[32]    flag: synctest bubble membership
	//   bits[33:64] wait count
	state atomic.Uint64
	sema  uint32

	// The tiny allocator batches noscan objects below the tiny block size into
	// a single allocation slot, and the garbage collector marks such a slot as
	// a whole. The goroutine leak detector decides whether a goroutine blocked
	// in Wait is still runnable by testing the mark bit of the WaitGroup it is
	// blocked on (see isMaybeRunnable in runtime/mgc.go), so a WaitGroup that
	// shares a slot with a live neighbor looks reachable and the leak goes
	// unreported. Without this experiment WaitGroup is exactly the size of a
	// tiny block and is never batched; the experiment doubles the block size,
	// so pad WaitGroup up to it to keep the dedicated slot it already had.
	//
	// The declaration is duplicated in waitgroup_tinysize_off.go rather than
	// using a [waitGroupPad]byte field of experiment-dependent length, because
	// a zero-length field would still appear in the default build's type
	// descriptor and in the shape names of generic instantiations over it.
	_ [16]byte
}
