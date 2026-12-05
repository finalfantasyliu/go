// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

//go:build linux && (386 || arm)

package syscall

func RlimitFrom32(v uint32) uint64 { return rlimitFrom32(v) }

func RlimitTo32(v uint64) (uint32, bool) { return rlimitTo32(v) }
