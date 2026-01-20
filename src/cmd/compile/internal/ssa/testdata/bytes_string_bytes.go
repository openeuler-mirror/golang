// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"os"
)

//go:noinline
func bytesStringBytes(b []byte) []byte {
	return []byte(string(b))
}

//go:noinline
func twoStmt(b []byte) []byte {
	s := string(b)
	return []byte(s)
}

func toBytes(s string) []byte { return []byte(s) }

//go:noinline
func inlined(b []byte) []byte { return toBytes(string(b)) }

//go:noinline
func storeBetween(b []byte) []byte {
	s := string(b)
	b[0] = 'X'
	return []byte(s)
}

//go:noinline
func noEscape(b []byte) int {
	x := []byte(string(b))
	x[0]++
	return len(x) + int(x[0])
}

func check(name string, input, result []byte) {
	if !bytes.Equal(result, input) {
		fmt.Fprintf(os.Stderr, "%s: content mismatch: input=%v result=%v\n", name, input, result)
		os.Exit(1)
	}
	if len(input) > 0 && &result[0] == &input[0] {
		fmt.Fprintf(os.Stderr, "%s: result shares backing array with input\n", name)
		os.Exit(1)
	}
}

func main() {
	check("nil", nil, bytesStringBytes(nil))
	check("empty", []byte{}, bytesStringBytes([]byte{}))
	check("single", []byte{42}, bytesStringBytes([]byte{42}))
	check("small", []byte{1, 2, 3, 4, 5}, bytesStringBytes([]byte{1, 2, 3, 4, 5}))

	medium := make([]byte, 100)
	for i := range medium {
		medium[i] = byte(i)
	}
	check("medium", medium, bytesStringBytes(medium))

	large := make([]byte, 10000)
	for i := range large {
		large[i] = byte(i % 256)
	}
	check("large", large, bytesStringBytes(large))

	check("with_zero", []byte{0, 1, 2, 0, 3, 4}, bytesStringBytes([]byte{0, 1, 2, 0, 3, 4}))

	allZeros := make([]byte, 50)
	check("all_zeros", allZeros, bytesStringBytes(allZeros))

	// Subslice with a non-zero offset: exercises makeslicecopy copying from an
	// interior pointer (mirrors BenchmarkBytesStringBytesSubslice's input) and
	// verifies the result does not alias the backing array.
	big := make([]byte, 4096)
	for i := range big {
		big[i] = byte(i)
	}
	sub := big[4 : 4+1024]
	check("subslice", sub, bytesStringBytes(sub))

	// Verify independence: modifying input after conversion must not affect result.
	src := []byte{10, 20, 30}
	dst := bytesStringBytes(src)
	src[0] = 99
	if dst[0] == 99 {
		fmt.Fprintf(os.Stderr, "independence: modifying input affected result\n")
		os.Exit(1)
	}

	// The intermediate string can also come from a separate statement or
	// from an inlined callee. An escaping result comes from makeslicecopy,
	// whose capacity equals the length.
	for _, n := range []int{0, 1, 31, 32, 33, 100, 5000} {
		in := make([]byte, n)
		for i := range in {
			in[i] = byte(i*7 + 1)
		}
		want := n
		for name, f := range map[string]func([]byte) []byte{"direct": bytesStringBytes, "twoStmt": twoStmt, "inlined": inlined} {
			r := f(in)
			check(fmt.Sprintf("%s/%d", name, n), in, r)
			if cap(r) != want {
				fmt.Fprintf(os.Stderr, "%s/%d: cap %d, want %d\n", name, n, cap(r), want)
				os.Exit(1)
			}
		}
		if n > 0 && noEscape(in) != n+int(in[0])+1 {
			fmt.Fprintf(os.Stderr, "noEscape/%d: wrong result\n", n)
			os.Exit(1)
		}
	}

	// A store to b between the conversions must not leak into the result.
	if r := storeBetween([]byte("hello")); string(r) != "hello" {
		fmt.Fprintf(os.Stderr, "storeBetween: got %q\n", r)
		os.Exit(1)
	}

	fmt.Println("PASS")
}
