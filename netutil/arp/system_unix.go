//go:build darwin || freebsd || linux

package arp

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/logutil/slogutil"
	"github.com/AdguardTeam/golibs/netutil"
)

// defaultMacBufSize is the default size of the buffer used for normalizing MAC
// addresses.  It is the length of the longest possible normalized MAC address
// string, which is 23 characters for EUI-64 addresses.
const defaultMacBufSize = 23

// parseArp parses the output of the "arp -a -n" command.  It is suitable for
// Linux, macOS and FreeBSD.  l and sc must not be nil.  The expected input
// format:
//
//	hostname (192.0.2.0) at ab:cd:ef:ab:cd:ef [ether] on enp0s3
func parseArp(ctx context.Context, l *slog.Logger, sc *bufio.Scanner) (ns []*Neighbor, err error) {
	macBuf := make([]byte, 0, defaultMacBufSize)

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

		buf := macBuf[:0]
		mac := appendNormalizedMAC(buf, macStr)

		var n *Neighbor
		n, err = newNeighbor(host, ipStr[1:len(ipStr)-1], string(mac))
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

// appendNormalizedMAC appends a normalized MAC address to orig by adding a
// leading zero to one-character octets.  It returns the resulting byte slice.
// If the input format is unsupported, the original input is returned as is.
func appendNormalizedMAC(orig []byte, s string) (res []byte) {
	res = orig

	n := strings.Count(s, ":")
	if n != 5 && n != 7 {
		return append(orig, s...)
	}

	current := [2]byte{'0', '0'}
	var numDigits uint8

	// NOTE:  Do not use range over s to iterate over bytes of the string as
	// opposed to runes.
	var b byte
	for i := range len(s) {
		b = s[i]
		switch {
		case b == ':':
			switch numDigits {
			case 0:
				// Unexpected colon.
				return append(orig, s...)
			case 1, 2:
				res = append(res, current[0], current[1], ':')
				current = [2]byte{'0', '0'}
				numDigits = 0
			default:
				panic(fmt.Errorf("unexpected number of mac address digits: %d", numDigits))
			}
		case isValidMACDigit(b, numDigits):
			current[0], current[1] = current[1], b
			numDigits++

			continue
		default:
			// Unexpected digit or character.
			return append(orig, s...)
		}
	}

	if b == ':' {
		// Unexpected trailing colon.
		return append(orig, s...)
	}

	if numDigits > 0 {
		res = append(res, current[:]...)
	}

	return res
}

// isValidMACDigit returns true if b is a valid hexadecimal digit for a MAC
// address octet and the number of digits processed so far is less than 2.
func isValidMACDigit(b byte, numDigits uint8) (ok bool) {
	return isHex(b) && numDigits < 2
}

// isHex returns true if b is a valid hexadecimal digit.
func isHex(b byte) (ok bool) {
	return (b >= '0' && b <= '9') ||
		(b >= 'a' && b <= 'f') ||
		(b >= 'A' && b <= 'F')
}
