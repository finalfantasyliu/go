// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && (386 || arm)

package syscall_test

import (
	"syscall"
	"testing"
)

func TestRlimitTo32(t *testing.T) {
	tests := []struct {
		name   string
		in     uint64
		want   uint32
		wantOK bool
	}{
		{name: "zero", in: 0, want: 0, wantOK: true},
		{name: "small", in: 1024, want: 1024, wantOK: true},
		{name: "largest finite", in: 0xfffffffe, want: 0xfffffffe, wantOK: true},
		{name: "no limit", in: ^uint64(0), want: 0xffffffff, wantOK: true},
		{name: "finite value equal to the 32-bit no-limit value", in: 0xffffffff, wantOK: false},
		{name: "4 GiB", in: 1 << 32, wantOK: false},
		{name: "largest finite 64-bit value", in: ^uint64(0) - 1, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := syscall.RlimitTo32(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("RlimitTo32(%#x) = %#x, %v; want %#x, %v", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestRlimitFrom32(t *testing.T) {
	tests := []struct {
		name string
		in   uint32
		want uint64
	}{
		{name: "zero", in: 0, want: 0},
		{name: "small", in: 1024, want: 1024},
		{name: "old no-limit value stays finite", in: 0x7fffffff, want: 0x7fffffff},
		{name: "largest finite", in: 0xfffffffe, want: 0xfffffffe},
		{name: "no limit", in: 0xffffffff, want: ^uint64(0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := syscall.RlimitFrom32(tt.in); got != tt.want {
				t.Errorf("RlimitFrom32(%#x) = %#x, want %#x", tt.in, got, tt.want)
			}
		})
	}
}

// TestLegacySetrlimitRejectsLargeLimit checks that a finite limit that does
// not fit in 32 bits is an error and does not become "no limit".
func TestLegacySetrlimitRejectsLargeLimit(t *testing.T) {
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_CORE, &before); err != nil {
		t.Fatalf("Getrlimit: %v", err)
	}
	tests := []struct {
		name string
		lim  syscall.Rlimit
	}{
		{name: "soft limit of 4 GiB", lim: syscall.Rlimit{Cur: 1 << 32, Max: ^uint64(0)}},
		{name: "hard limit of 4 GiB", lim: syscall.Rlimit{Cur: 0, Max: 1 << 32}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := syscall.LegacySetrlimit(syscall.RLIMIT_CORE, &tt.lim); err != syscall.EINVAL {
				t.Errorf("LegacySetrlimit(%+v) = %v, want EINVAL", tt.lim, err)
			}
			var after syscall.Rlimit
			if err := syscall.Getrlimit(syscall.RLIMIT_CORE, &after); err != nil {
				t.Fatalf("Getrlimit after: %v", err)
			}
			if after != before {
				t.Errorf("limit changed to %+v, want it unchanged (%+v)", after, before)
			}
		})
	}
}
