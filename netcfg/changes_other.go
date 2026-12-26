// SPDX-License-Identifier: MIT

//go:build !linux && !windows && !freebsd && !darwin

package netcfg

import "context"

func hearChanges(func()) (func(context.Context), error) { return nil, errUnsupported }
