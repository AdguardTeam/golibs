//go:build linux

package arp

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AdguardTeam/golibs/logutil/slogutil"
	"github.com/AdguardTeam/golibs/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testLogger is a common logger for tests.
var testLogger = slogutil.NewDiscardLogger()

const (
	// testTimeout is a common timeout for tests.
	testTimeout = 1 * time.Second

	// testPerm are common permissions for tests.
	testPerm fs.FileMode = 0o700
)

// SetRootPath is a setter for root path on Linux.  It is intended to be used
// for testing purposes.
func (s *System) SetRootPath(path string) {
	s.rootPath = path
}

// SetIsOpenWrt is a setter for OpenWrt detection flag on Linux.  It is intended
// to be used for testing purposes.
func (s *System) SetIsOpenWrt(isOpenWrt bool) {
	s.isOpenWrt = isOpenWrt
}

func TestIsOpenWrt(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		want assert.BoolAssertionFunc
		path string
	}{{
		path: "/etc/os-release",
		want: assert.True,
	}, {
		path: "/usr/lib/os-release",
		want: assert.True,
	}, {
		path: "/etc/openwrt_release",
		want: assert.True,
	}, {
		path: "/foo/bar",
		want: assert.False,
	}}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()

			subtestIsOpenWrt(t, tc.path, tc.want)
		})
	}
}

// subtestIsOpenWrt makes sure that OpenWrt is identified correctly on Linux
// systems, based on given file content inside os-release dir.
func subtestIsOpenWrt(tb testing.TB, path string, want assert.BoolAssertionFunc) {
	dir := tb.TempDir()

	release := filepath.Join(dir, path)
	err := os.MkdirAll(filepath.Dir(release), testPerm)
	require.NoError(tb, err)

	err = os.WriteFile(release, []byte("openwrt"), testPerm)
	require.NoError(tb, err)

	want(tb, isOpenWrt(testutil.ContextWithTimeout(tb, testTimeout), testLogger, dir))
}
