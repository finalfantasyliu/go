// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && (amd64 || 386 || arm)

package syscall_test

import (
	"syscall"
	"testing"
)

// legacyView returns what getrlimit(2) reports for a limit that prlimit64
// reports as v. The 32-bit system call cannot show a value of 0xffffffff
// or more, and reports it as "no limit".
func legacyView(v uint64) uint64 {
	const is32bit = ^uintptr(0)>>32 == 0
	if is32bit && v >= 0xffffffff {
		return ^uint64(0)
	}
	return v
}

// TestLegacyGetrlimit checks that getrlimit(2) reports the same limits as
// the normal Getrlimit path. On a kernel without prlimit64 both calls use
// getrlimit(2), so the test also passes there.
func TestLegacyGetrlimit(t *testing.T) {
	resources := []struct {
		name string
		id   int
	}{
		{name: "RLIMIT_NOFILE", id: syscall.RLIMIT_NOFILE},
		{name: "RLIMIT_STACK", id: syscall.RLIMIT_STACK},
		{name: "RLIMIT_CORE", id: syscall.RLIMIT_CORE},
	}
	for _, res := range resources {
		t.Run(res.name, func(t *testing.T) {
			var want, got syscall.Rlimit
			if err := syscall.Getrlimit(res.id, &want); err != nil {
				t.Fatalf("Getrlimit: %v", err)
			}
			if err := syscall.LegacyGetrlimit(res.id, &got); err != nil {
				t.Fatalf("LegacyGetrlimit: %v", err)
			}
			want.Cur, want.Max = legacyView(want.Cur), legacyView(want.Max)
			if got != want {
				t.Errorf("LegacyGetrlimit = %+v, want %+v", got, want)
			}
		})
	}
}

// TestLegacySetrlimit sets RLIMIT_CORE to its current value with
// setrlimit(2). The limit does not change, so the test has no side effect.
func TestLegacySetrlimit(t *testing.T) {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_CORE, &lim); err != nil {
		t.Fatalf("Getrlimit: %v", err)
	}
	if err := syscall.LegacySetrlimit(syscall.RLIMIT_CORE, &lim); err != nil {
		t.Fatalf("LegacySetrlimit: %v", err)
	}
	var after syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_CORE, &after); err != nil {
		t.Fatalf("Getrlimit after set: %v", err)
	}
	if after != lim {
		t.Errorf("limit after LegacySetrlimit = %+v, want %+v", after, lim)
	}
}

// TestGetrlimitNoENOSYS fails on a kernel without prlimit64 unless the
// fallback works. Go 1.24 to 1.27 without this patch return ENOSYS there.
func TestGetrlimitNoENOSYS(t *testing.T) {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Fatalf("Getrlimit(RLIMIT_NOFILE) = %v, want nil", err)
	}
	if lim.Max == 0 {
		t.Errorf("Getrlimit(RLIMIT_NOFILE) Max = 0, want > 0")
	}
}
