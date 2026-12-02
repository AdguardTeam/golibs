//go:build !(linux || darwin || windows || freebsd || openbsd)

package arp_test

import (
	"github.com/AdguardTeam/golibs/netutil/arp"
)

// testOutputARP is a sample arp command result on unsupported platforms.
const testOutputARP = ``

// testNeighbors contains the neighbors expected from [testOutputARP].  It is
// empty on unsupported platforms.
var testNeighbors = []*arp.Neighbor{}
