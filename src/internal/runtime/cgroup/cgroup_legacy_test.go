// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local patch for old Linux kernels. It is not part of upstream Go.

package cgroup_test

import (
	"internal/runtime/cgroup"
	"testing"
)

func TestV1Limit(t *testing.T) {
	tests := []struct {
		name          string
		quota, period int64
		wantLimit     float64
		wantOK        bool
	}{
		{name: "no quota", quota: -1, period: 100000, wantLimit: 0, wantOK: false},
		{name: "half cpu", quota: 50000, period: 100000, wantLimit: 0.5, wantOK: true},
		{name: "two cpus", quota: 200000, period: 100000, wantLimit: 2, wantOK: true},
		{name: "rhel6 root cgroup", quota: 0, period: 0, wantLimit: 0, wantOK: false},
		{name: "zero period with quota", quota: 100000, period: 0, wantLimit: 0, wantOK: false},
		{name: "negative period", quota: 100000, period: -1, wantLimit: 0, wantOK: false},
		// The next two rows are the same as upstream Go: only the period check is new.
		{name: "zero quota with a period", quota: 0, period: 100000, wantLimit: 0, wantOK: true},
		{name: "largest quota", quota: 1<<63 - 1, period: 1, wantLimit: 1 << 63, wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit, ok, err := cgroup.V1Limit(tt.quota, tt.period)
			if err != nil {
				t.Fatalf("V1Limit(%d, %d) error = %v, want nil", tt.quota, tt.period, err)
			}
			if limit != tt.wantLimit || ok != tt.wantOK {
				t.Errorf("V1Limit(%d, %d) = %v, %v; want %v, %v", tt.quota, tt.period, limit, ok, tt.wantLimit, tt.wantOK)
			}
		})
	}
}
