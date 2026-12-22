//go:build darwin || freebsd || linux

package arp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppendNormalizedMAC(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		mac  []byte
		want []byte
	}{{
		name: "unpadded_mac_eui48",
		mac:  []byte("0:1:2:a:b:c"),
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "unpadded_mac_eui64",
		mac:  []byte("0:1:2:a:b:c:d:e"),
		want: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name: "unpadded_mac_eui48_mixed",
		mac:  []byte("0:01:2:0a:b:c"),
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "padded_mac_eui48",
		mac:  []byte("00:01:02:0a:0b:0c"),
		want: []byte("00:01:02:0a:0b:0c"),
	}, {
		name: "all_zeros_mac_eui48",
		mac:  []byte("0:0:0:0:0:0"),
		want: []byte("00:00:00:00:00:00"),
	}, {
		name: "empty_mac",
		mac:  []byte(""),
		want: nil,
	}, {
		name: "trailing_separator",
		mac:  []byte("00:01:02:03:04:"),
		want: nil,
	}, {
		name: "leading_separator",
		mac:  []byte(":00:01:02:03:04"),
		want: nil,
	}, {
		name: "consecutive_separators",
		mac:  []byte("00::01:02:03:04"),
		want: nil,
	}, {
		name: "too_few_octets",
		mac:  []byte("00:01:02:03:04"),
		want: nil,
	}, {
		name: "too_many_octets",
		mac:  []byte("00:01:02:03:04:05:06"),
		want: nil,
	}, {
		name: "octet_longer_than_two_characters",
		mac:  []byte("000:01:02:03:04:05"),
		want: nil,
	}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dst := make([]byte, 0, 23)
			got := appendNormalizedMAC(tc.mac, dst)
			assert.Equal(t, tc.want, got)
		})
	}
}

func BenchmarkAppendNormalizedMAC(b *testing.B) {
	benchCases := []struct {
		name    string
		mac     []byte
		wantMAC []byte
	}{{
		name:    "unpadded_eui48_mac",
		mac:     []byte("0:1:2:a:b:c"),
		wantMAC: []byte("00:01:02:0a:0b:0c"),
	}, {
		name:    "unpadded_eui64_mac",
		mac:     []byte("0:1:2:a:b:c:d:e"),
		wantMAC: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name:    "valid_eui48_mac",
		mac:     []byte("00:01:02:0a:0b:0c"),
		wantMAC: []byte("00:01:02:0a:0b:0c"),
	}, {
		name:    "valid_eui64_mac",
		mac:     []byte("00:01:02:0a:0b:0c:0d:0e"),
		wantMAC: []byte("00:01:02:0a:0b:0c:0d:0e"),
	}, {
		name:    "valid_hex_only_eui48_mac",
		mac:     []byte("aa:bb:cc:dd:ee:ff"),
		wantMAC: []byte("aa:bb:cc:dd:ee:ff"),
	}}

	for _, bc := range benchCases {
		b.Run(bc.name, func(b *testing.B) {
			var got []byte
			dst := make([]byte, 0, 23)

			b.ReportAllocs()

			for b.Loop() {
				got = appendNormalizedMAC(bc.mac, dst)
			}

			assert.Equal(b, bc.wantMAC, got)
		})
	}

	// Most recent results:
	//	goos: linux
	//	goarch: amd64
	//	pkg: github.com/AdguardTeam/golibs/netutil/arp
	//	cpu: AMD Ryzen AI 7 PRO 350 w/ Radeon 860M
	//	BenchmarkAppendNormalizedMAC/unpadded_eui48_mac-16              91509068                12.75 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/unpadded_eui64_mac-16              79294602                15.21 ns/op            0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_eui48_mac-16                 721282605                1.464 ns/op           0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_eui64_mac-16                 729862482                1.449 ns/op           0 B/op          0 allocs/op
	//	BenchmarkAppendNormalizedMAC/valid_hex_only_eui48_mac-16        792406693                1.451 ns/op           0 B/op          0 allocs/op
}

func FuzzAppendNormalizedMAC(f *testing.F) {
	f.Add("00:11:22:33:44:55")
	f.Add("00:11:22:33:44:55:66:77")
	f.Add("0:1:2:3:4:5")
	f.Add("0:1:2:3:4:5:6:7")
	f.Add("0a:1b:2c:3d:4e:5f")
	f.Add("AA:BB:CC:DD:EE:FF")
	f.Add("a:B:c:D:e:F")
	f.Add("")
	f.Add(":")
	f.Add(":::::")
	f.Add("aa:bb:cc:dd:ee")
	f.Add("aa:bb:cc:dd:ee:ff:00")
	f.Add("aa::bb:cc:dd:ee:ff")
	f.Add("aa:bb:cc:dd:ee:fff")
	f.Add("aa:bb:cc:dd:ee:ff:")
	f.Add("aa:bb:cc:dd:ee:ff:00:11")

	f.Fuzz(func(t *testing.T, mac string) {
		dst := make([]byte, 0, 23)
		got := appendNormalizedMAC([]byte(mac), dst)

		if len(mac) == 17 || len(mac) == 23 {
			require.Equal(t, []byte(mac), got)
			return
		}

		if got == nil {
			return
		}

		parts := strings.Split(string(got), ":")
		require.True(t, len(parts) == 6 || len(parts) == 8)

		for _, part := range parts {
			require.Len(t, part, 2)
		}
	})
}
