// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !linux

package tstun

import "github.com/cxykevin/tslite/internal/control/controlknobs"

func (t *Wrapper) SetLinkFeaturesPostUp(_ *controlknobs.Knobs) {}

func (t *Wrapper) ApplyGROKnobs(_ *controlknobs.Knobs) {}
