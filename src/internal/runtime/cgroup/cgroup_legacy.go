// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

package cgroup

// v1Limit returns the cgroup v1 CPU limit quota/period; ok is false for no limit.
// The RHEL 6 kernel (2.6.32) reports quota 0 and period 0 in the root cgroup, and
// 0/0 is NaN (go.dev/issue/80783), so a period that is not positive means no limit.
func v1Limit(quota, period int64) (limit float64, ok bool, err error) {
	if quota < 0 || period <= 0 {
		return 0, false, nil
	}
	return float64(quota) / float64(period), true, nil
}
