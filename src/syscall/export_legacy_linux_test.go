// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

package syscall

func LegacyGetrlimit(resource int, rlim *Rlimit) error { return legacyGetrlimit(resource, rlim) }

func LegacySetrlimit(resource int, rlim *Rlimit) error { return legacySetrlimit(resource, rlim) }
