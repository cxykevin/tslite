// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package tailscaleroot holds the module version metadata that upstream
// tailscale.com exposes from its root package.
package tailscaleroot

import _ "embed"

// VersionDotTxt is the tslite release version.
//
//go:embed version.txt
var VersionDotTxt string
