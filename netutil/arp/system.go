package arp

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/logutil/slogutil"
	"github.com/AdguardTeam/golibs/osutil/executil"
)

const (
	// defaultRootPath is the default path to system root directory.  It is used
	// only on Linux.
	defaultRootPath = "/"
)

// SystemConfig is the configuration structure for [*System].
type SystemConfig struct {
	// Logger is used to log ARP operations.  If it is nil, [slog.Default] is
	// used.
	Logger *slog.Logger

	// CmdCons is used for constructing OS commands.  If it is nil,
	// [executil.SystemCommandConstructor] is used.
	CmdCons executil.CommandConstructor
}

// System is a default implementation of the [Interface] which uses system
// commands to query OS-specific ARP.  It must be created using [NewSystem].
type System struct {
	logger   *slog.Logger
	cmdCons  executil.CommandConstructor
	rootPath string
}

// NewSystem returns the properly initialized *System.  If c is nil, default
// values are used.
func NewSystem(c *SystemConfig) (s *System) {
	if c == nil {
		c = &SystemConfig{}
	}

	return &System{
		cmdCons: cmp.Or[executil.CommandConstructor](
			c.CmdCons,
			&executil.SystemCommandConstructor{},
		),
		logger:   cmp.Or(c.Logger, slog.Default()),
		rootPath: defaultRootPath,
	}
}

// type check
var _ Interface = (*System)(nil)

// Table implements the [Interface] for *System.  It may return non-nil table
// and non-nil err.
func (s *System) Table(ctx context.Context) (t *Table, err error) {
	t, err = s.table(ctx)
	if err != nil || (t != nil && len(t.Neighbors) > 0) {
		// Don't wrap the error because it's informative enough as is.
		return t, err
	}

	// Return nil table on empty neighbors slice to satisfy [Interface] nilness
	// contract.
	return nil, nil
}

// execCmd executes a command by given path with given args, and returns the
// output scanner.
func (s *System) execCmd(
	ctx context.Context,
	path string,
	args []string,
) (sc *bufio.Scanner, err error) {
	var stdout bytes.Buffer
	err = executil.Run(
		ctx,
		s.cmdCons,
		&executil.CommandConfig{
			Path:   path,
			Args:   args,
			Stdout: &stdout,
		},
	)
	if err != nil {
		if code, ok := executil.ExitCodeFromError(err); ok {
			return nil, fmt.Errorf("running command: unexpected exit code %d", code)
		}

		return nil, fmt.Errorf("running command: %w", err)
	}

	return bufio.NewScanner(&stdout), nil
}

// parseArp parses the output of the "arp -a -n" command.  It is suitable for
// Linux, macOS and FreeBSD.  l and sc must not be nil.  The expected input
// format:
//
//	hostname (192.0.2.0) at ab:cd:ef:ab:cd:ef [ether] on enp0s3
func parseArp(ctx context.Context, l *slog.Logger, sc *bufio.Scanner) (t *Table, err error) {
	ns := make([]*Neighbor, 0)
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

	return &Table{Neighbors: ns}, errors.Annotate(sc.Err(), "scanning the output: %w")
}
