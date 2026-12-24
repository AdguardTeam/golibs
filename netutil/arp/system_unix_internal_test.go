//go:build darwin || freebsd || linux

package arp

import (
	"testing"

	"github.com/AdguardTeam/golibs/netutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppendNormalizedMAC(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		mac  string
		want []byte
	}{{
		name: "unpadded_mac_eui48",
		mac:  "0:1:2:a:b:c",
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "unpadded_mac_eui64",
		mac:  "0:1:2:a:b:c:d:e",
		want: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name: "unpadded_mac_eui48_mixed",
		mac:  "0:01:2:0a:b:c",
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "padded_mac_eui48",
		mac:  "00:01:02:0a:0b:0c",
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "padded_mac_eui64",
		mac:  "00:01:02:0a:0b:0c:0d:0e",
		want: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name: "all_zeros_mac_eui48",
		mac:  "0:0:0:0:0:0",
		want: []byte("00:00:00:00:00:00"),
	}, {
		name: "empty_mac",
		mac:  "",
		want: []byte(""),
	}, {
		name: "trailing_separator",
		mac:  "00:01:02:03:04:",
		want: []byte("00:01:02:03:04:"),
	}, {
		name: "leading_separator",
		mac:  ":00:01:02:03:04",
		want: []byte(":00:01:02:03:04"),
	}, {
		name: "consecutive_separators",
		mac:  "00::01:02:03:04",
		want: []byte("00::01:02:03:04"),
	}, {
		name: "too_few_octets",
		mac:  "00:01:02:03:04",
		want: []byte("00:01:02:03:04"),
	}, {
		name: "too_many_octets",
		mac:  "00:01:02:03:04:05:06",
		want: []byte("00:01:02:03:04:05:06"),
	}, {
		name: "octet_longer_than_two_characters",
		mac:  "000:01:02:03:04:05",
		want: []byte("000:01:02:03:04:05"),
	}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			buf := make([]byte, 0, defaultMacBufSize)
			got := appendNormalizedMAC(buf, tc.mac)
			assert.Equal(t, tc.want, got)
		})
	}
}

func BenchmarkAppendNormalizedMAC(b *testing.B) {
	benchCases := []struct {
		name    string
		mac     string
		wantMAC []byte
	}{{
		name:    "unpadded_eui48_mac",
		mac:     "0:1:2:a:b:c",
		wantMAC: []byte("00:01:02:0a:0b:0c"),
	}, {
		name:    "unpadded_eui64_mac",
		mac:     "0:1:2:a:b:c:d:e",
		wantMAC: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name:    "valid_eui48_mac",
		mac:     "00:01:02:0a:0b:0c",
		wantMAC: []byte("00:01:02:0a:0b:0c"),
	}, {
		name:    "valid_eui64_mac",
		mac:     "00:01:02:0a:0b:0c:0d:0e",
		wantMAC: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name:    "valid_hex_only_eui48_mac",
		mac:     "aa:bb:cc:dd:ee:ff",
		wantMAC: []byte("aa:bb:cc:dd:ee:ff"),
	}}

	for _, bc := range benchCases {
		b.Run(bc.name, func(b *testing.B) {
			var got []byte
			buf := make([]byte, 0, defaultMacBufSize)

			b.ReportAllocs()

			for b.Loop() {
				got = appendNormalizedMAC(buf, bc.mac)
			}

			assert.Equal(b, bc.wantMAC, got)
		})
	}

	// Most recent results:
	//	goos: linux
	//	goarch: amd64
	//	pkg: github.com/AdguardTeam/golibs/netutil/arp
	//	cpu: AMD Ryzen AI 7 PRO 350 w/ Radeon 860M
	//	BenchmarkAppendNormalizedMAC/unpadded_eui48_mac-16              96905155                12.37 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/unpadded_eui64_mac-16              71617351                15.51 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_eui48_mac-16                 71678571                16.51 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_eui64_mac-16                 56390396                21.45 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_hex_only_eui48_mac-16        72246082                16.71 ns/op            0 B/op          0 allocs/op
}

func FuzzAppendNormalizedMAC(f *testing.F) {
	for _, seed := range []string{
		"00:11:22:33:44:55",
		"00:11:22:33:44:55:66:77",
		"0:1:2:3:4:5",
		"0:1:2:3:4:5:6:7",
		"0a:1b:2c:3d:4e:5f",
		"AA:BB:CC:DD:EE:FF",
		"a:B:c:D:e:F",
		"",
		":",
		":::::",
		"aa:bb:cc:dd:ee",
		"aa:bb:cc:dd:ee:ff:00",
		"aa::bb:cc:dd:ee:ff",
		"aa:bb:cc:dd:ee:fff",
		"aa:bb:cc:dd:ee:ff:",
		"aa:bb:cc:dd:ee:ff:00:11",
		"00:11:2:3:4:5:6:7",
		"0:0:0:0:0:1B",
		"00:00:00:00:00:1B",
		"X:0:0:0:0:0",
		"123456",
		"xabcde",
	} {
		f.Add(seed)
	}

	buf := make([]byte, 0, defaultMacBufSize)
	f.Fuzz(func(t *testing.T, mac string) {
		require.NotPanics(t, func() {
			buf = appendNormalizedMAC(buf[:0], mac)
		})

		s := string(buf)
		equalToOutput := mac == s
		isValidMAC := netutil.IsValidMACString(s)
		assert.Truef(t, equalToOutput || isValidMAC, "neither unchanged nor valid mac: %q", buf)
	})
}
