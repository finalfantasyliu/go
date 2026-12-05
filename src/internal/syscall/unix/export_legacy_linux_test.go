// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux

package unix

func KernelIgnoresOPath() (bool, error) { return kernelIgnoresOPath() }

func ProbeOPathIgnored() (bool, error) { return probeOPathIgnored() }

func LegacyFchmodat(dirfd int, path string, mode uint32) error {
	return legacyFchmodat(dirfd, path, mode)
}
