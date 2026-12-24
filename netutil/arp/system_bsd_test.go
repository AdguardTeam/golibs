//go:build darwin || freebsd

package arp_test

import (
	"net"
	"net/netip"

	"github.com/AdguardTeam/golibs/netutil/arp"
)

// testOutputARP is sample output from "arp -a" on macOS and FreeBSD.
const testOutputARP = `
unpadded.mac (` + testIPv4StrUnpadded + `) at b:d:f:b:d:f on el0 ifscope [ethernet]
invalid.mac (` + testIPv4StrOther + `) at 12:34:56:78:910 on el0 ifscope [ethernet]
invalid.ip  (` + testIPv4StrInvalid + `) at ab:cd:ef:ab:cd:12 on ek0 ifscope [ethernet]
invalid.fmt 1 at 12:cd:ef:ab:cd:ef on er0 ifscope [ethernet]
hostname.one (` + testIPv4Str + `) at ab:cd:ef:ab:cd:ef on en0 ifscope [ethernet]
hostname.two (` + testIPv6Str + `) at ef:cd:ab:ef:cd:ab on em0 expires in 1198 seconds [ethernet]
? (` + testIPv6StrOther + `) at aa:bb:cc:dd:ee:ff on ej0 expires in 1918 seconds [ethernet]
`

// testNeighbors contains the neighbors expected from [testOutputARP].
var testNeighbors = []*arp.Neighbor{{
	Name: "unpadded.mac",
	IP:   netip.MustParseAddr(testIPv4StrUnpadded),
	MAC:  net.HardwareAddr{0x0B, 0x0D, 0x0F, 0x0B, 0x0D, 0x0F},
}, {
	Name: "hostname.one",
	IP:   testIPv4,
	MAC:  net.HardwareAddr{0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF},
}, {
	Name: "hostname.two",
	IP:   testIPv6,
	MAC:  net.HardwareAddr{0xEF, 0xCD, 0xAB, 0xEF, 0xCD, 0xAB},
}, {
	Name: "",
	IP:   netip.MustParseAddr(testIPv6StrOther),
	MAC:  net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF},
}}
