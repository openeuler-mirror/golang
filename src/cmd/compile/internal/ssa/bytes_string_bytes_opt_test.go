// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa_test

import (
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBytesStringBytesOptCorrectness compiles and runs a test program
// with -bytesstringbytesopt enabled to verify the optimization produces
// correct results at runtime, not just correct assembly output.
func TestBytesStringBytesOptCorrectness(t *testing.T) {
	testenv.MustHaveGoBuild(t)

	tmpdir := t.TempDir()
	source := filepath.Join("testdata", "bytes_string_bytes.go")
	output := filepath.Join(tmpdir, "bytes_string_bytes.exe")

	build := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", output, "-gcflags=-bytesstringbytesopt", source)
	buildOut, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build with -bytesstringbytesopt failed: %v\n%s", err, buildOut)
	}

	run := testenv.Command(t, output)
	runOut, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("test program failed: %v\n%s", err, runOut)
	}
	if !strings.Contains(string(runOut), "PASS") {
		t.Fatalf("test program did not print PASS, output:\n%s", runOut)
	}
}

// TestBytesStringBytesOptLog checks the -d=ssa/opt/debug output of
// -bytesstringbytesopt on testdata/bytes_string_bytes.go.
func TestBytesStringBytesOptLog(t *testing.T) {
	testenv.MustHaveGoBuild(t)

	source := filepath.Join("testdata", "bytes_string_bytes.go")
	build := func(gcflags string) string {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", os.DevNull, "-gcflags="+gcflags, source)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("build with %s failed: %v\n%s", gcflags, err, out)
		}
		return string(out)
	}
	const done = "bytesStringBytesOpt: completed optimization for function "

	out := build("-bytesstringbytesopt -d=ssa/opt/debug=1")
	for _, fn := range []string{"bytesStringBytes", "twoStmt", "inlined", "noEscape"} {
		if !strings.Contains(out, done+fn+", rewrote 1 conversions") {
			t.Errorf("debug=1: no report for %s, output:\n%s", fn, out)
		}
	}
	if strings.Contains(out, done+"storeBetween") || strings.Contains(out, "bytesStringBytesOpt: processing") {
		t.Errorf("debug=1: unexpected report, output:\n%s", out)
	}

	out = build("-bytesstringbytesopt -d=ssa/opt/debug=2")
	for _, want := range []string{
		"bytesStringBytesOpt: processing function storeBetween",
		done + "storeBetween, rewrote 0 conversions",
		"escaping result, one makeslicecopy from b",
		"stack buffer, stringtoslicebyte reads b",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("debug=2: missing %q, output:\n%s", want, out)
		}
	}

	if out := build("-d=ssa/opt/debug=1"); strings.Contains(out, "bytesStringBytesOpt") {
		t.Errorf("flag off: unexpected report, output:\n%s", out)
	}
}
