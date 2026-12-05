// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && !amd64

package syscall

// Only linux/amd64 has the fallback to getrlimit(2) and setrlimit(2).
// See rlimit_legacy_linux_amd64.go. On the other architectures the
// behavior stays the same as upstream: the caller gets ENOSYS.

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
