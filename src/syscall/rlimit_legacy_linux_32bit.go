// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && (386 || arm)

package syscall

import "unsafe"

// Fallback for kernels without prlimit64 (before 2.6.36) on linux/386 and linux/arm.
// The kernel's struct rlimit has 32-bit fields, 0xffffffff meaning no limit. Use
// ugetrlimit (191), not getrlimit (76): it caps values on 386 and ARM EABI lacks it.

// rlimit32 is the kernel's struct rlimit on a 32-bit architecture.
type rlimit32 struct {
	Cur uint32
	Max uint32
}

const (
	rlimInf32 = ^uint32(0)
	rlimInf64 = ^uint64(0)
)

// rlimitFrom32 converts a value from the kernel to an Rlimit field.
func rlimitFrom32(v uint32) uint64 {
	if v == rlimInf32 {
		return rlimInf64
	}
	return uint64(v)
}

// rlimitTo32 converts v for the kernel; ok is false for a finite v >= 0xffffffff.
//
//go:nosplit
func rlimitTo32(v uint64) (v32 uint32, ok bool) {
	if v == rlimInf64 {
		return rlimInf32, true
	}
	if v >= uint64(rlimInf32) {
		return 0, false
	}
	return uint32(v), true
}

func legacyGetrlimit(resource int, rlim *Rlimit) error {
	var rl rlimit32
	_, _, e1 := RawSyscall(SYS_UGETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(&rl)), 0)
	if e1 != 0 {
		return errnoErr(e1)
	}
	rlim.Cur = rlimitFrom32(rl.Cur)
	rlim.Max = rlimitFrom32(rl.Max)
	return nil
}

func legacySetrlimit(resource int, rlim *Rlimit) error {
	if e1 := rawLegacySetrlimit(resource, rlim); e1 != 0 {
		return errnoErr(e1)
	}
	return nil
}

// rawLegacySetrlimit runs between fork and exec; it returns EINVAL if a limit does not fit.
//
//go:nosplit
func rawLegacySetrlimit(resource int, rlim *Rlimit) Errno {
	var rl rlimit32
	var ok bool
	if rl.Cur, ok = rlimitTo32(rlim.Cur); !ok {
		return EINVAL
	}
	if rl.Max, ok = rlimitTo32(rlim.Max); !ok {
		return EINVAL
	}
	_, _, errno := RawSyscall(SYS_SETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(&rl)), 0)
	return errno
}
