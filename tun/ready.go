// SPDX-License-Identifier: MIT

//go:build !windows

package tun

// Ready says what an adapter needs here and does not have.
func Ready() error { return nil }
