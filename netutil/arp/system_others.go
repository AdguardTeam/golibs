//go:build !linux

package arp

import (
	"context"
	"log/slog"
)

// isOpenWrt returns true if current OS is OpenWrt.
func isOpenWrt(_ context.Context, _ *slog.Logger, _ string) (ok bool) {
	return false
}
