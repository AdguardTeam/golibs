//go:build !linux

package arp_test

import (
	"cmp"
	"testing"

	"github.com/AdguardTeam/golibs/netutil/arp"
	"github.com/AdguardTeam/golibs/osutil/executil"
	"github.com/AdguardTeam/golibs/testutil"
)

// newTestSystem returns a new *arp.System initialized with common test
// defaults.
func newTestSystem(tb testing.TB, c *arp.SystemConfig, _ string) (s *arp.System) {
	c = cmp.Or(c, &arp.SystemConfig{})

	ctx := testutil.ContextWithTimeout(tb, testTimeout)
	s = arp.NewSystem(ctx, &arp.SystemConfig{
		Logger: testLogger,
		CmdCons: cmp.Or[executil.CommandConstructor](
			c.CmdCons,
			executil.EmptyCommandConstructor{},
		),
	})

	return s
}
