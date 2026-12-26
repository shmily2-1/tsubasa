// SPDX-License-Identifier: MIT

//go:build !windows

package relay

// GoFirst is Windows's. (On Linux neither nice nor shorter slices did away with the wait.)
func GoFirst() {}
