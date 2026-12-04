// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build ignore

// Package ssh registers the Tailscale SSH feature, including host key
// management and the SSH server.
package ssh

import (
	"github.com/cxykevin/tslite/internal/feature"
	"github.com/cxykevin/tslite/internal/ssh/tailssh"
)

func init() {
	if !feature.Register("ssh") {
		return
	}
	tailssh.Register()
}
