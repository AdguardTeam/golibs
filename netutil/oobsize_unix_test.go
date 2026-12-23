//go:build darwin || freebsd || linux || openbsd

package netutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

func TestIPDstOOBSize(t *testing.T) {
	t.Parallel()

	// See https://github.com/miekg/dns/blob/v1.1.73/udp.go.
	len4 := len(ipv4.NewControlMessage(ipv4.FlagDst | ipv4.FlagInterface))
	len6 := len(ipv6.NewControlMessage(ipv6.FlagDst | ipv6.FlagInterface))

	// TODO(f.setrakov): !! Consider using [assert.Equal].
	assert.LessOrEqual(t, max(len4, len6), IPDstOOBSize)
}
