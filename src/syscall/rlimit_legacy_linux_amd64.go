// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

package syscall

import "unsafe"

// Go 1.24+ uses only prlimit64 (go.dev/cl/609178), new in Linux 2.6.36, so the RHEL 6
// kernel (2.6.32) returns ENOSYS. After ENOSYS, use getrlimit(2) and setrlimit(2) as
// Go 1.23 did; on amd64 the kernel's struct rlimit has the same layout as Rlimit.

func legacyGetrlimit(resource int, rlim *Rlimit) error {
	_, _, e1 := RawSyscall(SYS_GETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(rlim)), 0)
	if e1 != 0 {
		return errnoErr(e1)
	}
	return nil
}

func legacySetrlimit(resource int, rlim *Rlimit) error {
	_, _, e1 := RawSyscall(SYS_SETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(rlim)), 0)
	if e1 != 0 {
		return errnoErr(e1)
	}
	return nil
}

// rawLegacySetrlimit runs between fork and exec, so it must not split the stack or allocate.
//
//go:nosplit
func rawLegacySetrlimit(resource int, rlim *Rlimit) Errno {
	_, _, errno := RawSyscall(SYS_SETRLIMIT, uintptr(resource), uintptr(unsafe.Pointer(rlim)), 0)
	return errno
}
