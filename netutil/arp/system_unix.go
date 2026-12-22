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
	"github.com/AdguardTeam/golibs/syncutil"
)

// macBufferPool is a pool of pointers to byte slices with length zero and
// capacity 23.  This capacity fits a normalized MAC address.  Callers must
// return obtained values to the pool after use.
var macBufferPool = syncutil.NewPool(
	func() (b *[]byte) {
		buf := make([]byte, 0, 23)

		return &buf
	},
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

		macStr := fields[3]
		host := validatedHostname(ctx, l, fields[0])

		bufPtr := macBufferPool.Get()
		buf := (*bufPtr)[:0]

		mac := appendNormalizedMAC([]byte(macStr), buf)

		var n *Neighbor
		n, err = newNeighbor(host, ipStr[1:len(ipStr)-1], string(mac))
		if err != nil {
			macBufferPool.Put(bufPtr)

			l.DebugContext(ctx, "parsing arp output", "line", ln, slogutil.KeyError, err)

			continue
		}

		macBufferPool.Put(bufPtr)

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

// appendNormalizedMAC appends a normalized MAC address from orig to dst by
// adding a leading zero to one-character octets.  It does not validate hex
// digits.  Unsupported formats results in a nil return value.  The following
// MAC address formats are supported and returned as-is:
//   - EUI-48 (e.g., "00:11:22:33:44:55")
//   - EUI-64 (e.g., "AA:BB:CC:DD:EE:FF:00:11")
//
// The main purpose of this function is to normalize EUI-48 and EUI-64 MAC
// addresses with single-character octets by adding leading zeros, as some
// operating systems may output MAC addresses in this format.
func appendNormalizedMAC(orig, dst []byte) (res []byte) {
	if isValidMACLen(orig) {
		return orig
	}

	var (
		ok     bool
		octets int
	)

	for i := 0; i < len(orig); {
		if octets > 0 {
			dst, i, ok = appendMACColon(dst, orig, i, octets)
			if !ok {
				return nil
			}
		}

		dst, i, ok = appendMACOctet(dst, orig, i)
		if !ok {
			return nil
		}

		octets++
	}

	if !isValidOctetLen(octets) {
		return nil
	}

	return dst
}

// isValidMACLen returns true if the length of the MAC address is valid.  The
// supported lengths are:
//   - 17 for EUI-48
//   - 23 for EUI-64.
func isValidMACLen(mac []byte) (ok bool) {
	return len(mac) == 17 || len(mac) == 23
}

// isValidOctetLen returns true if the number of octets corresponds to a valid
// MAC address length (6 for EUI-48 or 8 for EUI-64).
func isValidOctetLen(octets int) (ok bool) {
	return octets == 6 || octets == 8
}

// appendMACColon appends a colon to dst and returns the next index in orig when
// octets is less than eight and orig[idx] is a colon.  idx must be a valid
// index in orig.  ok is false if the separator is missing or the maximum number
// of octets has been reached.
func appendMACColon(
	dst []byte,
	orig []byte,
	idx int,
	octets int,
) (res []byte, next int, ok bool) {
	if octets >= 8 || orig[idx] != ':' {
		return nil, idx, false
	}

	return append(dst, ':'), idx + 1, true
}

// appendMACOctet appends the octet starting at start from orig to dst.  It
// pads a one-character octet with a leading zero and copies a two-character
// octet as is.  It does not validate hexadecimal digits.  start must be a
// non-negative offset in orig.  ok is false if the octet is empty or longer
// than two characters.  next is the index of the next colon or the length of
// orig.
func appendMACOctet(
	dst []byte,
	orig []byte,
	start int,
) (res []byte, next int, ok bool) {
	i := start
	for i < len(orig) && orig[i] != ':' {
		i++
	}

	switch i - start {
	case 1:
		return append(dst, '0', orig[start]), i, true
	case 2:
		return append(dst, orig[start], orig[start+1]), i, true
	default:
		return nil, i, false
	}
}
