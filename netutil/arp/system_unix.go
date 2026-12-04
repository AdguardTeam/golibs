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
//
// TODO(f.setrakov): Fix skipping neighbors with MAC addresses containing
// single-digit octets.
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

		var n *Neighbor
		n, err = newNeighbor(host, ipStr[1:len(ipStr)-1], fields[3])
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
