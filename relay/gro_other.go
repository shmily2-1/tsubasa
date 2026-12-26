// SPDX-License-Identifier: MIT

//go:build !linux

package relay

import "net"

// coalesced is Linux's UDP_GRO; elsewhere datagrams are read one at a time.
func coalesced(c *net.UDPConn) wireConn { return c }
