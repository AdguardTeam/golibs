//go:build !(linux || darwin || windows || freebsd || openbsd)

package arp

import "context"

// table returns nil table with nil error on unsupported systems.
func (s *System) table(_ context.Context) (t *Table, err error) {
	return nil, nil
}
