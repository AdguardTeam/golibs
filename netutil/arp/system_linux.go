//go:build linux

package arp

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/logutil/slogutil"
	"github.com/AdguardTeam/golibs/stringutil"
	"github.com/c2h5oh/datasize"
)

const (
	// defaultLimit is the default limit for reading release file.
	defaultLimit = int64(64 * datasize.KB)

	// defaultARPFilePath is the default path to ARP cache file.
	defaultARPFilePath = "/proc/net/arp"
)

// tableFunc represents the callback for querying Linux ARP.
type tableFunc func(ctx context.Context) (t *Table, err error)

// table queries ARP and returns resulting table.  On Linux, it returns the
// first successful result of the following actions:
//   - Reading ARP cache.
//   - Running "arp -a -n".
//   - Runnig "ip neigh".
func (s *System) table(ctx context.Context) (t *Table, err error) {
	tableFuncs := []tableFunc{
		s.tableFSys,
		s.tableARP,
		s.tableIPNeigh,
	}

	var errs []error
	for _, f := range tableFuncs {
		t, err = f(ctx)
		if err != nil {
			errs = append(errs, err)

			continue
		}

		if t == nil || len(t.Neighbors) == 0 {
			errs = append(errs, errors.ErrNoValue)

			continue
		}

		return t, nil
	}

	for _, err = range errs {
		if !errors.Is(err, errors.ErrNoValue) {
			return nil, errors.Annotate(errors.Join(errs...), "each table failed: %w")
		}
	}

	return nil, nil
}

// tableFSys is a [tableFunc] that retrieves the network neighbors table from
// the ARP cache file.
func (s *System) tableFSys(ctx context.Context) (t *Table, err error) {
	path := filepath.Join(s.rootPath, defaultARPFilePath)

	var f fs.File
	f, err = os.Open(path)
	if err != nil {
		// Don't wrap the error as it's informative enough as is.
		return nil, err
	}
	defer func() { err = errors.WithDeferred(err, f.Close()) }()

	sc := bufio.NewScanner(f)

	// Skip the header.
	if !sc.Scan() {
		err = sc.Err()
		if err != nil {
			return nil, fmt.Errorf("reading header: %w", err)
		}

		return nil, errors.ErrNoValue
	}

	ns := make([]*Neighbor, 0)
	for sc.Scan() {
		ln := sc.Text()

		fields := stringutil.SplitTrimmed(ln, " ")
		if len(fields) != 6 {
			continue
		}

		var n *Neighbor
		n, err = newNeighbor("", fields[0], fields[3])
		if err != nil || n.IP.IsUnspecified() {
			s.logger.DebugContext(ctx, "parsing arp cache", "line", ln, slogutil.KeyError, err)

			continue
		}

		ns = append(ns, n)
	}

	err = errors.Annotate(sc.Err(), "scanning the output: %w")

	return &Table{Neighbors: ns}, err
}

// tableARP is a [tableFunc] that retrieves the network neighbors table from
// "arp -a -n" run output.
func (s *System) tableARP(ctx context.Context) (t *Table, err error) {
	// Use -n flag to avoid resolving the hostnames of the neighbors.  By
	// default ARP attempts to resolve the hostnames via DNS.  See man 8
	// arp.
	//
	// See also https://github.com/AdguardTeam/AdGuardHome/issues/3157.
	sc, err := s.execCmd(ctx, "arp", []string{"-a", "-n"})
	if err != nil {
		// Don't wrap the error because it's informative enough as is.
		return nil, err
	}

	if s.isOpenWrt {
		return s.parseArpOpenWrt(ctx, s.logger, sc)
	}

	return parseArp(ctx, s.logger, sc)
}

// tableIPNeigh is a [tableFunc] that retrieves the network neighbors table from
// "ip neigh" run output.
func (s *System) tableIPNeigh(ctx context.Context) (t *Table, err error) {
	sc, err := s.execCmd(ctx, "ip", []string{"neigh"})
	if err != nil {
		// Don't wrap the error because it's informative enough as is.
		return nil, err
	}

	return s.parseIPNeigh(ctx, s.logger, sc)
}

// parseIPNeigh parses the output of the "ip neigh" command on Linux.  l and sc
// must not be nil.  The expected input format:
//
//	192.0.2.0 dev enp0s3 lladdr ab:cd:ef:ab:cd:ef REACHABLE
func (s *System) parseIPNeigh(
	ctx context.Context,
	l *slog.Logger,
	sc *bufio.Scanner,
) (t *Table, err error) {
	ns := make([]*Neighbor, 0)
	for sc.Scan() {
		ln := sc.Text()

		fields := strings.Fields(ln)
		if len(fields) < 5 {
			continue
		}

		var n *Neighbor
		n, err = newNeighbor("", fields[0], fields[4])
		if err != nil {
			l.DebugContext(ctx, "parsing arp output", "line", ln, slogutil.KeyError, err)

			continue
		}

		ns = append(ns, n)
	}

	err = errors.Annotate(sc.Err(), "scanning the output: %w")

	return &Table{Neighbors: ns}, err
}

// parseArpOpenWrt parses the output of the "arp -a -n" command on OpenWrt.  The
// expected input format:
//
//	IP address     HW type  Flags  HW address         Mask  Device
//	192.0.2.0      0x1      0x2    5a:92:df:a9:7e:28  *     wan
func (s *System) parseArpOpenWrt(
	ctx context.Context,
	l *slog.Logger,
	sc *bufio.Scanner,
) (t *Table, err error) {
	// Skip the header.
	if !sc.Scan() {
		err = sc.Err()
		if err != nil {
			return nil, fmt.Errorf("reading header: %w", err)
		}

		return nil, errors.ErrNoValue
	}

	ns := make([]*Neighbor, 0)
	for sc.Scan() {
		ln := sc.Text()

		fields := strings.Fields(ln)
		if len(fields) < 4 {
			continue
		}

		var n *Neighbor
		n, err = newNeighbor("", fields[0], fields[3])
		if err != nil {
			l.DebugContext(ctx, "parsing arp output", "line", ln, slogutil.KeyError, err)

			continue
		}

		ns = append(ns, n)
	}

	err = errors.Annotate(sc.Err(), "scanning the output: %w")

	return &Table{Neighbors: ns}, err
}

// isOpenWrt returns true if current OS is OpenWrt.  It looks for "OpenWrt"
// substring entry in one of the possible release files:
//   - /etc/os-release
//   - /usr/lib/os-release
//   - /etc/openwrt_release
//
// See https://www.freedesktop.org/software/systemd/man/latest/os-release.html.
//
// l must not be nil.
func isOpenWrt(ctx context.Context, l *slog.Logger, rootPath string) (ok bool) {
	possibleReleasePaths := []string{
		"/etc/os-release",
		"/usr/lib/os-release",
		"/etc/openwrt_release",
	}

	for _, path := range possibleReleasePaths {
		if checkReleaseFile(ctx, l, filepath.Join(rootPath, path)) {
			return true
		}
	}

	return false
}

// checkReleaseFile reports whether the file at path mentions OpenWrt.  l must
// not be nil.
func checkReleaseFile(ctx context.Context, l *slog.Logger, path string) (ok bool) {
	f, err := os.Open(path)
	if err != nil {
		l.DebugContext(ctx, "failed to open file", "path", path, slogutil.KeyError, err)

		return false
	}
	defer func() {
		err = f.Close()
		if err != nil {
			l.DebugContext(ctx, "failed to close file", "path", path, slogutil.KeyError, err)
		}
	}()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}

	limitReader := io.LimitReader(f, defaultLimit)
	data, err := io.ReadAll(limitReader)
	if err != nil {
		l.DebugContext(ctx, "failed to read release file", slogutil.KeyError, err)

		return false
	}

	return stringutil.ContainsFold(string(data), "openwrt")
}
