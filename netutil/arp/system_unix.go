//go:build darwin || freebsd || linux

package arp

import (
	"bufio"
	"context"
	"log/slog"
	"strings"

	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/logutil/slogutil"
	"github.com/AdguardTeam/golibs/netutil"
)

// parseArp parses the output of the "arp -a -n" command.  It is suitable for
// Linux, macOS and FreeBSD.  l and sc must not be nil.  The expected input
// format:
//
//	hostname (192.0.2.0) at ab:cd:ef:ab:cd:ef [ether] on enp0s3
func parseArp(ctx context.Context, l *slog.Logger, sc *bufio.Scanner) (ns []*Neighbor, err error) {
	for sc.Scan() {
		ln := sc.Text()

		fields := strings.Fields(ln)
		if len(fields) < 4 {
			continue
		}

		ipStr := fields[1]
		if len(ipStr) < 2 {
			continue
		}

		host := validatedHostname(ctx, l, fields[0])
		normalizedMAC := appendNormalizedMAC(fields[3])
		if normalizedMAC == "" {
			l.DebugContext(
				ctx,
				"parsing arp output",
				"line", ln,
				slogutil.KeyError, "invalid mac address",
			)

			continue
		}

		var n *Neighbor
		n, err = newNeighbor(host, ipStr[1:len(ipStr)-1], normalizedMAC)
		if err != nil {
			l.DebugContext(ctx, "parsing arp output", "line", ln, slogutil.KeyError, err)

			continue
		}

		ns = append(ns, n)
	}

	err = errors.Annotate(sc.Err(), "scanning the output: %w")

	return ns, err
}

// validatedHostname returns h if it's a valid hostname, or an empty string
// otherwise, logging the validation error.
func validatedHostname(ctx context.Context, logger *slog.Logger, h string) (host string) {
	err := netutil.ValidateHostname(h)
	if err != nil {
		logger.DebugContext(ctx, "parsing host of arp output", slogutil.KeyError, err)

		return ""
	}

	return h
}

// appendNormalizedMAC returns mac with every colon-separated octet padded to
// two characters.  It expects mac to contain only hexadecimal digits and
// colons, and returns an empty string if mac is not a six-octet MAC address.
func appendNormalizedMAC(mac string) (n string) {
	var buf [17]byte

	pos := 0
	octets := 0

	for i := 0; i < len(mac); {
		var ok bool

		pos, i, ok = appendMACColon(buf[:], pos, octets, mac, i)
		if !ok {
			return ""
		}

		pos, i, ok = appendMACOctet(buf[:], pos, mac, i)
		if !ok {
			return ""
		}

		octets++
	}

	if octets != 6 {
		return ""
	}

	return string(buf[:pos])
}

// appendMACColon appends a colon before the next octet if there are already
// preceding octets.
func appendMACColon(buf []byte, pos, octets int, mac string, i int) (newPos, newI int, ok bool) {
	if octets <= 0 {
		return pos, i, true
	}

	if mac[i] != ':' || octets == 6 {
		return 0, i, false
	}

	buf[pos] = ':'
	pos++
	i++

	return pos, i, true
}

// appendMACOctet scans the next octet in mac and appends it to buf, padding a
// one-character octet with a leading zero.
func appendMACOctet(buf []byte, pos int, mac string, start int) (newPos, next int, ok bool) {
	i := start

	for i < len(mac) && mac[i] != ':' {
		i++
	}

	switch l := i - start; l {
	case 1:
		buf[pos] = '0'
		buf[pos+1] = mac[start]
		pos += 2
	case 2:
		buf[pos] = mac[start]
		buf[pos+1] = mac[start+1]
		pos += 2
	default:
		return 0, i, false
	}

	return pos, i, true
}
