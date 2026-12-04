// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build ignore

package controlclient

import "github.com/cxykevin/tslite/internal/metrics"

var patchifyMissStats = metrics.NewLabelMap("counter_patchify_miss", "why")

func init() {
	patchifyMissOnFalse = func(field string) {
		patchifyMissStats.Add(field, 1)
	}
}
