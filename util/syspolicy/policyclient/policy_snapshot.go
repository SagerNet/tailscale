// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !ts_omit_syspolicy

package policyclient

import (
	"github.com/sagernet/tailscale/util/syspolicy/pkey"
	"github.com/sagernet/tailscale/util/syspolicy/setting"
)

// PolicySnapshot is an alias for [settings.Snapshot] unless syspolicy is omitted
// from the build.
type policySnapshot = setting.Snapshot

func GetStringArrayFromSnapshot(snapshot *PolicySnapshot, key pkey.Key) []string {
	if snapshot == nil {
		return nil
	}
	values, _ := snapshot.Get(key).([]string)
	return values
}
