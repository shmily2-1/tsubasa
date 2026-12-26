// SPDX-License-Identifier: MIT

//go:build !linux

package relay

import "net"

// batchWriter is Linux's sendmmsg; elsewhere there is none and datagrams go
// one at a time.
type batchWriter struct{}

func newBatchWriter(packetWire) *batchWriter { return nil }

func (b *batchWriter) write([][]byte, []*net.UDPAddr, bool) error { return nil }

func (b *batchWriter) takeRefusal() error { return nil }
