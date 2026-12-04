//go:build linux

package arp_test

import (
	"cmp"
	"context"
	"net"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AdguardTeam/golibs/netutil/arp"
	"github.com/AdguardTeam/golibs/osutil"
	"github.com/AdguardTeam/golibs/osutil/executil"
	"github.com/AdguardTeam/golibs/testutil"
	"github.com/AdguardTeam/golibs/testutil/fakeos/fakeexec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testOutputARP is a sample output from "arp -a" on Linux.
	testOutputARP = `
invalid.mac (` + testIPv4StrOther + `) at 12:34:56:78:910 on el0 ifscope [ethernet]
invalid.ip  (` + testIPv4StrInvalid + `) at ab:cd:ef:ab:cd:12 on ek0 ifscope [ethernet]
invalid.fmt 1 at 12:cd:ef:ab:cd:ef on er0 ifscope [ethernet]
? (` + testIPv4Str + `) at ab:cd:ef:ab:cd:ef on en0 ifscope [ethernet]
? (` + testIPv6Str + `) at ef:cd:ab:ef:cd:ab on em0 expires in 100 seconds [ethernet]`

	// testOutputARP is a sample output from "arp -a" on OpenWrt.
	testOutputARPOpenWrt = `
IP address HW type Flags HW address Mask Device
` + testIPv4StrInvalid + ` 0x1 0x2 aa:bb:cc:dd:ee:ff * wan
` + testIPv4Str + ` 0x1 0x2 12:34:56:78:910 * wan
` + testIPv4Str + ` 0x1 0x2 ab:cd:ef:ab:cd:ef * wan
` + testIPv6Str + ` 0x1 0x2 ef:cd:ab:ef:cd:ab * wan`

	// testOutputIPNeigh is a sample output from "ip neigh" on Linux.
	testOutputIPNeigh = `
` + testIPv4StrInvalid + ` dev enp0s3 lladdr aa:bb:cc:dd:ee:ff DELAY
` + testIPv4StrOther + ` dev enp0s3 lladdr 12:34:56:78:910 DELAY
` + testIPv4Str + ` dev enp0s3 lladdr ab:cd:ef:ab:cd:ef DELAY
` + testIPv6Str + ` dev enp0s3 lladdr ef:cd:ab:ef:cd:ab router STALE`

	// testARPFileContent is a sample "proc/net/arp" file content for tests.
	testARPFileContent = `IP address HW type Flags HW address Mask Device
` + testIPv4Str + ` 0x1 0x2 ab:cd:ef:ab:cd:ef * wan
` + testIPv6Str + ` 0x1 0x0 ef:cd:ab:ef:cd:ab * br-lan
0.0.0.0 0x0 0x0 00:00:00:00:00:00 * unspec
192.0.2.256 0x1 0x2 aa:bb:cc:dd:ee:ff * wan
192.0.2.1 0x1 0x2 12:34:56:78:910 * wan
`
)

// newTestSystem returns a new *arp.System initialized with common test
// defaults.  If rootPath is empty, empty temp dir is used.
func newTestSystem(tb testing.TB, c *arp.SystemConfig, rootPath string) (s *arp.System) {
	c = cmp.Or(c, &arp.SystemConfig{})
	ctx := testutil.ContextWithTimeout(tb, testTimeout)
	s = arp.NewSystem(ctx, &arp.SystemConfig{
		Logger: testLogger,
		CmdCons: cmp.Or[executil.CommandConstructor](
			c.CmdCons,
			executil.EmptyCommandConstructor{},
		),
	})

	// NOTE: Default path must not be used on Linux, to isolate tests from
	// actual environment.
	if rootPath == "" {
		s.SetRootPath(tb.TempDir())
	} else {
		s.SetRootPath(rootPath)
	}

	s.SetIsOpenWrt(false)

	return s
}

// testNeighbors contains the neighbors expected from the Linux test data.
var testNeighbors = []*arp.Neighbor{{
	IP:  testIPv4,
	MAC: net.HardwareAddr{0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF},
}, {
	IP:  testIPv6,
	MAC: net.HardwareAddr{0xEF, 0xCD, 0xAB, 0xEF, 0xCD, 0xAB},
}}

// Common commands for tests.
var (
	testCmdSuccess = &fakeexec.Command{
		OnStart: func(_ context.Context) (err error) { return nil },
		OnWait:  func(_ context.Context) (err error) { return nil },
	}

	testCmdFail = &fakeexec.Command{
		OnStart: func(_ context.Context) (err error) {
			return testExitError(osutil.ExitCodeFailure)
		},
		OnWait: func(_ context.Context) (err error) { return nil },
	}
)

// newTestFailCmdCons is a helper that returns mock command constructor that
// writes given stdout to the conf stdout if path and args match successPath and
// successArgs.  Constructor returns error otherwise.
func newTestFailCmdCons(
	tb testing.TB,
	stdout string,
	successPath string,
	successArgs []string,
) (cmdCons executil.CommandConstructor) {
	tb.Helper()

	return &fakeexec.CommandConstructor{
		OnNew: func(_ context.Context, conf *executil.CommandConfig) (c executil.Command, err error) {
			var success bool

			if conf.Path == successPath && slices.Equal(conf.Args, successArgs) {
				success = true

				_, err = conf.Stdout.Write([]byte(stdout))
				require.NoError(tb, err)
			}

			if success {
				return testCmdSuccess, nil
			}

			return testCmdFail, nil
		},
	}
}

func TestSystem_Table_linux(t *testing.T) {
	t.Parallel()

	rootARP := t.TempDir()
	arpFilePath := filepath.Join(rootARP, arpCachePath)
	writeFile(t, arpFilePath, testARPFileContent)

	rootEmpty := t.TempDir()
	failARPFilePath := filepath.Join(rootEmpty, arpCachePath)
	errMsg := `each table failed: open ` + failARPFilePath + `: no such file or directory
running command: unexpected exit code 1
running command: unexpected exit code 1`

	testCases := []struct {
		name       string
		rootPath   string
		cmdPath    string
		stdout     string
		wantErrMsg string
		cmdArgs    []string
		isOpenWrt  bool
	}{{
		name:       "fsys",
		rootPath:   rootARP,
		cmdPath:    "",
		stdout:     "",
		wantErrMsg: "",
		cmdArgs:    []string{},
		isOpenWrt:  false,
	}, {
		name:       "arp_openwrt",
		rootPath:   "",
		cmdPath:    "arp",
		stdout:     testOutputARPOpenWrt,
		wantErrMsg: "",
		cmdArgs:    []string{"-a", "-n"},
		isOpenWrt:  true,
	}, {
		name:       "arp_linux",
		rootPath:   "",
		cmdPath:    "arp",
		stdout:     testOutputARP,
		wantErrMsg: "",
		cmdArgs:    []string{"-a", "-n"},
		isOpenWrt:  false,
	}, {
		name:       "ip_neigh",
		rootPath:   "",
		cmdPath:    "ip",
		stdout:     testOutputIPNeigh,
		wantErrMsg: "",
		cmdArgs:    []string{"neigh"},
		isOpenWrt:  false,
	}, {
		name:       "fail",
		rootPath:   rootEmpty,
		cmdPath:    ".",
		stdout:     testOutputIPNeigh,
		wantErrMsg: errMsg,
		cmdArgs:    []string{""},
		isOpenWrt:  false,
	}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conf := &arp.SystemConfig{
				CmdCons: newTestFailCmdCons(t, tc.stdout, tc.cmdPath, tc.cmdArgs),
			}

			s := newTestSystem(t, conf, tc.rootPath)
			if tc.isOpenWrt {
				s.SetIsOpenWrt(true)
			}

			table, tableErr := s.Table(testutil.ContextWithTimeout(t, testTimeout))
			testutil.AssertErrorMsg(t, tc.wantErrMsg, tableErr)

			if tc.wantErrMsg == "" {
				wantTable := &arp.Table{Neighbors: testNeighbors}
				assert.Equal(t, wantTable, table)
			}
		})
	}
}
