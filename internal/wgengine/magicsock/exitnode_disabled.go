// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package magicsock

import (
	"github.com/cxykevin/tslite/internal/tstime/mono"
	"github.com/cxykevin/tslite/internal/types/key"
)

func (*endpoint) reportExitNodeHeartbeatStateLocked()      {}
func (*endpoint) checkExitNodeResponsiveness()             {}
func (*Conn) reportExitNodePong(key.NodePublic, mono.Time) {}
