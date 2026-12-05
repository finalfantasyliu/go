// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux

package unix

import "syscall"

// Before Linux 2.6.39 the kernel ignores O_PATH and really opens the file, so the O_PATH
// Fchmodat (go.dev/cl/763761, CVE-2026-32282) gets EACCES, ENXIO or open side effects
// there, as on RHEL 6 (2.6.32). The functions below change the mode without an open.

// kernelIgnoresOPath reports whether the kernel ignores O_PATH. Only 2.6 kernels run
// the probe (3.0 and later have O_PATH); the result is not cached.
func kernelIgnoresOPath() (bool, error) {
	if major, _ := KernelVersion(); major >= 3 {
		return false, nil
	}
	return probeOPathIgnored()
}

// probeOPathIgnored opens "/" with O_PATH and reads from it: only an O_PATH descriptor
// fails the read with EBADF, so any other result means the kernel ignored O_PATH.
func probeOPathIgnored() (bool, error) {
	fd, err := Openat(AT_FDCWD, "/", O_PATH|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err == syscall.EACCES {
		// O_PATH needs no permission on the directory itself,
		// so this was a real open.
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer syscall.Close(fd)

	var buf [1]byte
	_, err = syscall.Read(fd, buf[:])
	return err != syscall.EBADF, nil
}

// legacyFchmodat changes the mode without opening the file and refuses a symlink with
// EOPNOTSUPP. Like Go before the CVE-2026-32282 fix and gnulib without O_PATH, it races:
// a symlink swapped in after the Fstatat check is followed by fchmodat.
func legacyFchmodat(dirfd int, path string, mode uint32) error {
	var st syscall.Stat_t
	if err := Fstatat(dirfd, path, &st, AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	if st.Mode&syscall.S_IFMT == syscall.S_IFLNK {
		return syscall.EOPNOTSUPP
	}
	return syscall.Fchmodat(dirfd, path, mode, 0)
}
