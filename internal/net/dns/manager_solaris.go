// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package dns

import (
	"github.com/cxykevin/tslite/internal/control/controlknobs"
	"github.com/cxykevin/tslite/internal/health"
	"github.com/cxykevin/tslite/internal/types/logger"
	"github.com/cxykevin/tslite/internal/util/eventbus"
	"github.com/cxykevin/tslite/internal/util/syspolicy/policyclient"
)

func NewOSConfigurator(logf logger.Logf, health *health.Tracker, bus *eventbus.Bus, _ policyclient.Client, _ *controlknobs.Knobs, iface string) (OSConfigurator, error) {
	return newDirectManager(logf, health, bus), nil
}
