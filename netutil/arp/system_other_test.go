//go:build !linux

package arp_test

import (
	"cmp"
	"testing"

	"github.com/AdguardTeam/golibs/netutil/arp"
	"github.com/AdguardTeam/golibs/osutil/executil"
)

// newTestSystem returns a new *arp.System initialized with common test
// defaults.
func newTestSystem(tb testing.TB, c *arp.SystemConfig, _ string) (s *arp.System) {
	c = cmp.Or(c, &arp.SystemConfig{})
	s = arp.NewSystem(&arp.SystemConfig{
		Logger: testLogger,
		CmdCons: cmp.Or[executil.CommandConstructor](
			c.CmdCons,
			executil.EmptyCommandConstructor{},
		),
	})

	return s
}
