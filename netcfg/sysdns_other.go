// SPDX-License-Identifier: MIT

//go:build !linux && !windows && !freebsd && !darwin

package netcfg

import "net/netip"

func SystemResolvers(int, string) []netip.Addr { return nil }
