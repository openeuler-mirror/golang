// buildrun -gcflags="all=-aggressiveprove -d=forceinline=2"

//go:build !(mips || mipsle || mips64 || mips64le || wasm)

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func main() {
	exePath, err := os.Executable()
	if err != nil {
		panic(err)
	}

	// forceinline=2 inlines the mallocgc sub-functions into mallocgc;
	// aggressiveprove then removes their size-class table bounds checks.
	const name = "runtime.mallocgc"
	cmd := exec.Command("go", "tool", "objdump", "-s", "^"+regexp.QuoteMeta(name)+"$", exePath)
	output, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	if !strings.Contains(string(output), "TEXT "+name+"(SB)") {
		panic("missing assembly for " + name)
	}
	callRegex := regexp.MustCompile(`\bCALL\s+runtime\.panicBounds[^\s]*`)
	count := 0
	for _, line := range strings.Split(string(output), "\n") {
		if callRegex.MatchString(line) {
			count++
		}
	}
	fmt.Printf("Number of calls to runtime.panicBounds* in %s: %d\n", name, count)
	if count != 0 {
		panic("expected no bounds checks in " + name)
	}
}
