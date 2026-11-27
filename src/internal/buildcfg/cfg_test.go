// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package buildcfg

import (
	"os"
	"slices"
	"testing"
)

func TestConfigFlags(t *testing.T) {
	os.Setenv("GOAMD64", "v1")
	if goamd64() != 1 {
		t.Errorf("Wrong parsing of GOAMD64=v1")
	}
	os.Setenv("GOAMD64", "v4")
	if goamd64() != 4 {
		t.Errorf("Wrong parsing of GOAMD64=v4")
	}
	Error = nil
	os.Setenv("GOAMD64", "1")
	if goamd64(); Error == nil {
		t.Errorf("Wrong parsing of GOAMD64=1")
	}

	os.Setenv("GORISCV64", "rva20u64")
	if goriscv64() != 20 {
		t.Errorf("Wrong parsing of RISCV64=rva20u64")
	}
	os.Setenv("GORISCV64", "rva22u64")
	if goriscv64() != 22 {
		t.Errorf("Wrong parsing of RISCV64=rva22u64")
	}
	os.Setenv("GORISCV64", "rva23u64")
	if goriscv64() != 23 {
		t.Errorf("Wrong parsing of RISCV64=rva23u64")
	}
	Error = nil
	os.Setenv("GORISCV64", "rva22")
	if _ = goriscv64(); Error == nil {
		t.Errorf("Wrong parsing of RISCV64=rva22")
	}
	Error = nil
	os.Setenv("GOARM64", "v7.0")
	if _ = goarm64(); Error == nil {
		t.Errorf("Wrong parsing of GOARM64=7.0")
	}
	Error = nil
	os.Setenv("GOARM64", "8.0")
	if _ = goarm64(); Error == nil {
		t.Errorf("Wrong parsing of GOARM64=8.0")
	}
	Error = nil
	os.Setenv("GOARM64", "v8.0,lsb")
	if _ = goarm64(); Error == nil {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lsb")
	}
	os.Setenv("GOARM64", "v8.0,lse")
	if goarm64().Version != "v8.0" || goarm64().LSE != true || goarm64().Crypto != false || goarm64().Rcpc != false || goarm64().RPRFM != false {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lse")
	}
	os.Setenv("GOARM64", "v8.0,crypto")
	if goarm64().Version != "v8.0" || goarm64().LSE != false || goarm64().Crypto != true {
		t.Errorf("Wrong parsing of GOARM64=v8.0,crypto")
	}
	os.Setenv("GOARM64", "v8.0,crypto,lse")
	if goarm64().Version != "v8.0" || goarm64().LSE != true || goarm64().Crypto != true {
		t.Errorf("Wrong parsing of GOARM64=v8.0,crypto,lse")
	}
	os.Setenv("GOARM64", "v8.0,lse,crypto")
	if goarm64().Version != "v8.0" || goarm64().LSE != true || goarm64().Crypto != true {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lse,crypto")
	}
	os.Setenv("GOARM64", "v9.0")
	if goarm64().Version != "v9.0" || goarm64().LSE != true || goarm64().Crypto != false {
		t.Errorf("Wrong parsing of GOARM64=v9.0")
	}
	os.Setenv("GOARM64", "v8.0,lse,rcpc")
	if goarm64().Version != "v8.0" || goarm64().LSE != true || goarm64().Rcpc != true {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lse,rcpc")
	}
	os.Setenv("GOARM64", "v8.0,lse,rprfm")
	if goarm64().Version != "v8.0" || goarm64().LSE != true || goarm64().RPRFM != false {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lse,rprfm")
	}
	os.Setenv("GOARM64", "v8.9,lse,rprfm")
	if goarm64().Version != "v8.9" || goarm64().LSE != true || goarm64().RPRFM != true {
		t.Errorf("Wrong parsing of GOARM64=v8.9,lse,rprfm")
	}
	os.Setenv("GOARM64", "v9.0,lse,rprfm")
	if goarm64().Version != "v9.0" || goarm64().LSE != true || goarm64().RPRFM != false {
		t.Errorf("Wrong parsing of GOARM64=v9.0,lse,rprfm")
	}
	os.Setenv("GOARM64", "v9.4,lse,rprfm")
	if goarm64().Version != "v9.4" || goarm64().LSE != true || goarm64().RPRFM != true {
		t.Errorf("Wrong parsing of GOARM64=v9.4,lse,rprfm")
	}

	// nolse tests
	os.Setenv("GOARM64", "v8.0,nolse")
	if g := goarm64(); g.Version != "v8.0" || g.NoLSE != true || g.LSE != false {
		t.Errorf("Wrong parsing of GOARM64=v8.0,nolse: got Version=%s NoLSE=%v LSE=%v", g.Version, g.NoLSE, g.LSE)
	}

	os.Setenv("GOARM64", "v8.1,nolse")
	if g := goarm64(); g.Version != "v8.1" || g.NoLSE != true || g.LSE != true {
		t.Errorf("Wrong parsing of GOARM64=v8.1,nolse: got Version=%s NoLSE=%v LSE=%v", g.Version, g.NoLSE, g.LSE)
	}

	Error = nil
	os.Setenv("GOARM64", "v8.0,lse,nolse")
	if _ = goarm64(); Error == nil {
		t.Errorf("Wrong parsing of GOARM64=v8.0,lse,nolse: expected error for explicit conflict")
	}

	Error = nil
	os.Setenv("GOARM64", "v8.0,nolse,lse")
	if _ = goarm64(); Error == nil {
		t.Errorf("Wrong parsing of GOARM64=v8.0,nolse,lse: expected error for explicit conflict")
	}

	// String() round-trip: Parse(String(Parse("v8.1,nolse"))) should succeed
	os.Setenv("GOARM64", "v8.1,nolse")
	g := goarm64()
	s := g.String()
	_, err := ParseGoarm64(s)
	if err != nil {
		t.Errorf("Round-trip failed: ParseGoarm64(%q) returned error: %v", s, err)
	}
}

func TestGoarm64FeaturesSupports(t *testing.T) {
	g, _ := ParseGoarm64("v9.3")

	if !g.Supports("v9.3") {
		t.Errorf("Wrong goarm64Features.Supports for v9.3, v9.3")
	}

	if g.Supports("v9.4") {
		t.Errorf("Wrong goarm64Features.Supports for v9.3, v9.4")
	}

	if !g.Supports("v8.8") {
		t.Errorf("Wrong goarm64Features.Supports for v9.3, v8.8")
	}

	if g.Supports("v8.9") {
		t.Errorf("Wrong goarm64Features.Supports for v9.3, v8.9")
	}

	if g.Supports(",lse") {
		t.Errorf("Wrong goarm64Features.Supports for v9.3, ,lse")
	}
}

func TestGogoarchTags(t *testing.T) {
	old_goarch := GOARCH
	old_goarm64 := GOARM64

	GOARCH = "arm64"

	os.Setenv("GOARM64", "v9.5")
	GOARM64 = goarm64()
	tags := gogoarchTags()
	want := []string{"arm64.v9.0", "arm64.v9.1", "arm64.v9.2", "arm64.v9.3", "arm64.v9.4", "arm64.v9.5",
		"arm64.v8.0", "arm64.v8.1", "arm64.v8.2", "arm64.v8.3", "arm64.v8.4", "arm64.v8.5", "arm64.v8.6", "arm64.v8.7", "arm64.v8.8", "arm64.v8.9"}
	if len(tags) != len(want) {
		t.Errorf("Wrong number of tags for GOARM64=v9.5")
	} else {
		for i, v := range tags {
			if v != want[i] {
				t.Error("Wrong tags for GOARM64=v9.5")
				break
			}
		}
	}

	os.Setenv("GOARM64", "v8.0,intrinsicmatchh2")
	GOARM64 = goarm64()
	tags = gogoarchTags()
	want = []string{"arm64.v8.0", "arm64.intrinsicmatchh2"}
	if !slices.Equal(tags, want) {
		t.Errorf("gogoarchTags() = %v for GOARM64=v8.0,intrinsicmatchh2, want %v", tags, want)
	}

	GOARCH = old_goarch
	GOARM64 = old_goarm64
}

var goodFIPS = []string{
	"v1.0.0",
	"v1.0.1",
	"v1.2.0",
	"v1.2.3",
}

var badFIPS = []string{
	"v1.0.0-fips",
	"v1.0.0+fips",
	"1.0.0",
	"x1.0.0",
}

func TestIsFIPSVersion(t *testing.T) {
	// good
	for _, s := range goodFIPS {
		if !isFIPSVersion(s) {
			t.Errorf("isFIPSVersion(%q) = false, want true", s)
		}
	}
	// truncated
	const v = "v1.2.3"
	for i := 0; i < len(v); i++ {
		if isFIPSVersion(v[:i]) {
			t.Errorf("isFIPSVersion(%q) = true, want false", v[:i])
		}
	}
	// bad
	for _, s := range badFIPS {
		if isFIPSVersion(s) {
			t.Errorf("isFIPSVersion(%q) = true, want false", s)
		}
	}
}

func TestPageShift14Platforms(t *testing.T) {
	for _, tc := range []struct {
		goos, goarch string
		on           bool
	}{
		{"linux", "arm64", true},
		{"darwin", "arm64", true},
		{"android", "arm64", true},
		{"windows", "arm64", false},
		{"ios", "arm64", false},
		{"linux", "amd64", false},
		{"linux", "386", false},
	} {
		flags, err := ParseGOEXPERIMENT(tc.goos, tc.goarch, "pageshift14")
		if err != nil {
			t.Fatalf("ParseGOEXPERIMENT(%s, %s, pageshift14): %v", tc.goos, tc.goarch, err)
		}
		if flags.PageShift14 != tc.on {
			t.Errorf("ParseGOEXPERIMENT(%s, %s, pageshift14).PageShift14 = %v, want %v", tc.goos, tc.goarch, flags.PageShift14, tc.on)
		}
	}
}

func TestPageShift14NEONRoute(t *testing.T) {
	for _, exp := range []string{
		"pageshift14,greentearoute", "greentearoute,pageshift14",
		"pageshift14,greentearoute,greentea16b",
	} {
		flags, err := ParseGOEXPERIMENT("linux", "arm64", exp)
		if err != nil {
			t.Fatalf("%s: %v", exp, err)
		}
		if !flags.PageShift14 || !flags.GreenTeaRoute || !flags.GreenTeaGC {
			t.Fatalf("%s: route was not kept enabled: %+v", exp, flags.Flags)
		}
	}
	flags, err := ParseGOEXPERIMENT("linux", "amd64", "pageshift14,greentearoute")
	if err != nil || flags.PageShift14 || flags.GreenTeaRoute {
		t.Fatalf("amd64: flags=%+v err=%v", flags, err)
	}
}

func TestArm64PageShiftAndPrefetch(t *testing.T) {
	for _, arch := range []string{"arm64", "amd64", "386", "ppc64le"} {
		for _, exp := range []string{"", "pageshift14", "greenteaprefetch", "pageshift14,greenteaprefetch"} {
			flags, err := ParseGOEXPERIMENT("linux", arch, exp)
			if err != nil {
				t.Fatal(err)
			}
			want := ""
			if arch == "arm64" {
				want = exp
			}
			if got := flags.String(); got != want {
				t.Errorf("ParseGOEXPERIMENT(linux, %s, %q) = %q, want %q", arch, exp, got, want)
			}
		}
	}
}
