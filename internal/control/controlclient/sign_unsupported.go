// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build (!windows && !(darwin && cgo)) || ios

package controlclient

import (
	"github.com/cxykevin/tslite/internal/tailcfg"
	"github.com/cxykevin/tslite/internal/types/key"
	"github.com/cxykevin/tslite/internal/util/syspolicy/policyclient"
)

// signRegisterRequest on non-supported platforms always returns errNoCertStore.
func signRegisterRequest(polc policyclient.Client, req *tailcfg.RegisterRequest, serverURL string, serverPubKey, machinePubKey key.MachinePublic) error {
	return errNoCertStore
}
