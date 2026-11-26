// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build ts_omit_exitnodehealth || ts_omit_health || ts_omit_useexitnode

package magicsock

import (
	"github.com/sagernet/tailscale/tstime/mono"
	"github.com/sagernet/tailscale/types/key"
)

func (*endpoint) reportExitNodeHeartbeatStateLocked()      {}
func (*endpoint) checkExitNodeResponsiveness()             {}
func (*Conn) reportExitNodePong(key.NodePublic, mono.Time) {}
