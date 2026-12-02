package arp

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"fmt"
	"log/slog"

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
	logger    *slog.Logger
	cmdCons   executil.CommandConstructor
	rootPath  string
	isOpenWrt bool
}

// NewSystem returns the properly initialized *System.  If c is nil, default
// values are used.
func NewSystem(ctx context.Context, c *SystemConfig) (s *System) {
	if c == nil {
		c = &SystemConfig{}
	}

	logger := cmp.Or(c.Logger, slog.Default())

	return &System{
		cmdCons: cmp.Or[executil.CommandConstructor](
			c.CmdCons,
			&executil.SystemCommandConstructor{},
		),
		logger:    logger,
		rootPath:  defaultRootPath,
		isOpenWrt: isOpenWrt(ctx, logger, defaultRootPath),
	}
}

// type check
var _ Interface = (*System)(nil)

// Table implements the [Interface] for *System.  It may return non-nil table
// and non-nil err.
func (s *System) Table(ctx context.Context) (t *Table, err error) {
	// TODO(f.setrakov): Consider initializing command configs at construction
	// time.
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
