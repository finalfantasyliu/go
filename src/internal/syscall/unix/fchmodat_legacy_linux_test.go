// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux

package unix_test

import (
	"internal/syscall/unix"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// chmodCase is one kind of file system object to change the mode of.
type chmodCase struct {
	name string
	// create makes the object at path. It may make helper files next to it.
	create func(t *testing.T, path string)
	// wantErr is the result of a chmod that must not follow symbolic links.
	wantErr error
}

// chmodCases lists the objects. The socket, the FIFO and the unreadable file
// are the ones that an open without a working O_PATH cannot handle.
func chmodCases() []chmodCase {
	return []chmodCase{
		{name: "regular file", create: createFile(0o644)},
		{name: "unreadable file", create: createFile(0o000)},
		{name: "directory", create: createDir},
		{name: "unix socket", create: createSocket},
		{name: "fifo", create: createFIFO},
		{name: "symlink to file", create: createSymlink(true), wantErr: syscall.EOPNOTSUPP},
		{name: "dangling symlink", create: createSymlink(false), wantErr: syscall.EOPNOTSUPP},
		{name: "missing name", create: func(*testing.T, string) {}, wantErr: syscall.ENOENT},
	}
}

func createFile(mode os.FileMode) func(*testing.T, string) {
	return func(t *testing.T, path string) {
		t.Helper()
		if err := os.WriteFile(path, nil, mode); err != nil {
			t.Fatal(err)
		}
		// WriteFile applies the umask; set the exact mode.
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
}

func createDir(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func createSocket(t *testing.T, path string) {
	t.Helper()
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(fd) })
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		t.Fatalf("bind %s: %v", path, err)
	}
}

func createFIFO(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
}

// targetMode is the mode of the file that a symbolic link in a test points to.
const targetMode = 0o604

func createSymlink(withTarget bool) func(*testing.T, string) {
	return func(t *testing.T, path string) {
		t.Helper()
		target := path + ".target"
		if withTarget {
			createFile(targetMode)(t, target)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}
}

// openDir opens dir and returns a descriptor that is closed when the test ends.
func openDir(t *testing.T, dir string) int {
	t.Helper()
	fd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(fd) })
	return fd
}

// checkChmodResult checks the mode after a chmod of dir/obj to newMode that
// returned err.
func checkChmodResult(t *testing.T, tc chmodCase, dir string, newMode os.FileMode, err error) {
	t.Helper()
	if err != tc.wantErr {
		t.Fatalf("error = %v, want %v", err, tc.wantErr)
	}
	if tc.wantErr == nil {
		st, err := os.Lstat(filepath.Join(dir, "obj"))
		if err != nil {
			t.Fatal(err)
		}
		if got := st.Mode().Perm(); got != newMode {
			t.Errorf("mode after chmod = %v, want %v", got, newMode)
		}
	}
	// A symbolic link must never pass the change on to its target.
	if st, err := os.Lstat(filepath.Join(dir, "obj.target")); err == nil {
		if got := st.Mode().Perm(); got != targetMode {
			t.Errorf("mode of the link target = %v, want it unchanged (%v)", got, os.FileMode(targetMode))
		}
	}
}

// TestLegacyFchmodat runs the code for kernels without O_PATH.
// The code does not depend on the kernel version, so the test runs everywhere.
func TestLegacyFchmodat(t *testing.T) {
	const newMode = 0o640
	for _, tc := range chmodCases() {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.create(t, filepath.Join(dir, "obj"))
			err := unix.LegacyFchmodat(openDir(t, dir), "obj", newMode)
			checkChmodResult(t, tc, dir, newMode, err)
		})
	}
}

// TestFchmodatNofollowFileTypes runs Fchmodat with AT_SYMLINK_NOFOLLOW on
// each kind of object. Without this patch, the socket, FIFO and unreadable
// file cases fail on a kernel without O_PATH (the FIFO case blocks).
func TestFchmodatNofollowFileTypes(t *testing.T) {
	const newMode = 0o640
	for _, tc := range chmodCases() {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.create(t, filepath.Join(dir, "obj"))
			err := unix.Fchmodat(openDir(t, dir), "obj", newMode, unix.AT_SYMLINK_NOFOLLOW)
			checkChmodResult(t, tc, dir, newMode, err)
		})
	}
}

// TestOPathProbe compares the probe with the kernel version. Every kernel
// from 3.0 on has O_PATH. For a 2.6 kernel the test logs the result, because
// the version number does not tell whether the kernel has O_PATH.
func TestOPathProbe(t *testing.T) {
	probed, err := unix.ProbeOPathIgnored()
	if err != nil {
		t.Fatalf("ProbeOPathIgnored: %v", err)
	}
	major, minor := unix.KernelVersion()
	t.Logf("kernel %d.%d: the probe says O_PATH is ignored = %v", major, minor, probed)
	if major >= 3 && probed {
		t.Errorf("ProbeOPathIgnored = true on kernel %d.%d, want false", major, minor)
	}

	ignored, err := unix.KernelIgnoresOPath()
	if err != nil {
		t.Fatalf("KernelIgnoresOPath: %v", err)
	}
	if ignored != probed {
		t.Errorf("KernelIgnoresOPath = %v, the probe says %v", ignored, probed)
	}
}
