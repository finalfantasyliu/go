// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && !amd64 && !386 && !arm

package syscall

// Only linux/amd64, 386 and arm have the getrlimit(2)/setrlimit(2) fallback
// (rlimit_legacy_linux_amd64.go, rlimit_legacy_linux_32bit.go). Elsewhere the
// caller still gets ENOSYS, as upstream.

func legacyGetrlimit(resource int, rlim *Rlimit) error {
	return ENOSYS
}

func legacySetrlimit(resource int, rlim *Rlimit) error {
	return ENOSYS
}

//go:nosplit
func rawLegacySetrlimit(resource int, rlim *Rlimit) Errno {
	return ENOSYS
}
