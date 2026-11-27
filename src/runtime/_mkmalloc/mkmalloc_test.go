// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"os"
	"testing"
)

func TestNoChange(t *testing.T) {
	classes := makeClasses()
	sizeToSizeClass := makeSizeToSizeClass(classes)

	checkSizeClassesFile(t, classes)

	outfile := "../malloc_generated.go"
	want, err := os.ReadFile(outfile)
	if err != nil {
		t.Fatal(err)
	}
	got := mustFormat(inline(specializedMallocConfig(classes, sizeToSizeClass)))
	if !bytes.Equal(want, got) {
		t.Fatalf("want:\n%s\ngot:\n%s\n", withLineNumbers(want), withLineNumbers(got))
	}

	tablefile := "../malloc_tables_generated.go"
	wanttable, err := os.ReadFile(tablefile)
	if err != nil {
		t.Fatal(err)
	}
	gotTable := mustFormat(generateTable(sizeToSizeClass))
	if !bytes.Equal(wanttable, gotTable) {
		t.Fatalf("want:\n%s\ngot:\n%s\n", withLineNumbers(wanttable), withLineNumbers(gotTable))
	}
}

func TestNoChangePageShift14(t *testing.T) {
	setPageShift(14)
	defer setPageShift(defaultPageShift)

	classes := makeClasses()
	checkSizeClassesFile(t, classes)
	if err := checkSharedMallocs(classes, makeSizeToSizeClass(classes)); err != nil {
		t.Fatal(err)
	}
}

func checkSizeClassesFile(t *testing.T, classes []class) {
	t.Helper()
	file := sizeClassesFile()
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	got := mustFormat(generateSizeClasses(classes))
	if !bytes.Equal(want, got) {
		t.Fatalf("%s is out of date; want:\n%s\ngot:\n%s\n", file, withLineNumbers(want), withLineNumbers(got))
	}
}
