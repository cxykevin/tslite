// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package cli

import "io"

func colorableOutput() (w io.Writer, ok bool) {
	return Stdout, false
}
