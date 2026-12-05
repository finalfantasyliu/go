// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

package cgroup

func V1Limit(quota, period int64) (limit float64, ok bool, err error) {
	return v1Limit(quota, period)
}
