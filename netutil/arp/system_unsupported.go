//go:build !(linux || darwin || windows || freebsd || openbsd)

package arp

import "context"

// table returns nil neighbors slice with nil error on unsupported systems.
func (s *System) table(_ context.Context) (ns []*Neighbor, err error) {
	return nil, nil
}
