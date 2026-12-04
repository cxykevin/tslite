// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build ignore

package cli

import "github.com/toqueteos/webbrowser"

func init() {
	hookOpenURL.Set(webbrowser.Open)
}
