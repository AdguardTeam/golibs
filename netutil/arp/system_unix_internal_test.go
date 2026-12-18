//go:build darwin || freebsd || linux

package arp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppendNormalizedMAC(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		mac  string
		want string
	}{{
		name: "single_digit_octets",
		mac:  "0:1:2:a:b:c",
		want: "00:01:02:0a:0b:0c",
	}, {
		name: "single_digit_octets_mixed",
		mac:  "0:01:2:0a:b:c",
		want: "00:01:02:0a:0b:0c",
	}, {
		name: "already_normalized",
		mac:  "00:01:02:0a:0b:0c",
		want: "00:01:02:0a:0b:0c",
	}, {
		name: "all_zeros",
		mac:  "0:0:0:0:0:0",
		want: "00:00:00:00:00:00",
	}, {
		name: "all_maximum_values",
		mac:  "f:f:f:f:f:f",
		want: "0f:0f:0f:0f:0f:0f",
	}, {
		name: "empty_mac",
		mac:  "",
		want: "",
	}, {
		name: "trailing_separator",
		mac:  "00:01:02:03:04:",
		want: "",
	}, {
		name: "leading_separator",
		mac:  ":00:01:02:03:04",
		want: "",
	}, {
		name: "consecutive_separators",
		mac:  "00::01:02:03:04",
		want: "",
	}, {
		name: "too_few_octets",
		mac:  "00:01:02:03:04",
		want: "",
	}, {
		name: "too_many_octets",
		mac:  "00:01:02:03:04:05:06",
		want: "",
	}, {
		name: "octet_longer_than_two_characters",
		mac:  "000:01:02:03:04:05",
		want: "",
	}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := appendNormalizedMAC(tc.mac)
			require.Equal(t, tc.want, got)
		})
	}
}

func BenchmarkAppendNormalizedMAC(b *testing.B) {
	macs := []string{
		"0:1:2:a:b:c",
		"00:01:02:0a:0b:0c",
		"aa:bb:cc:dd:ee:ff",
		"0:0:0:0:0:0",
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		appendNormalizedMAC(macs[i%len(macs)])
	}

	// Most recent results:
	//	goos: linux
	//	goarch: amd64
	//	pkg: github.com/AdguardTeam/golibs/netutil/arp
	//	cpu: AMD Ryzen AI 7 PRO 350 w/ Radeon 860M
	//	BenchmarkAppendNormalizedMAC-16    	19844764	        63.32 ns/op	      24 B/op	       1 allocs/op
}

func FuzzAppendNormalizedMAC(f *testing.F) {
	f.Add("00:11:22:33:44:55")
	f.Add("0:1:2:3:4:5")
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

	f.Fuzz(func(t *testing.T, mac string) {
		got := appendNormalizedMAC(mac)
		if got == "" {
			return
		}

		require.Len(t, got, 17)

		for i := 0; i < len(got); i++ {
			c := got[i]
			wantColon := i == 2 || i == 5 || i == 8 || i == 11 || i == 14
			require.True(t, (c == ':') == wantColon)
		}
	})
}
