// SPDX-License-Identifier: MIT

//go:build !linux && !windows && !darwin && !freebsd

package conf

import (
	"context"
	"errors"
)

func watch(context.Context, string, string, func()) error { return errors.ErrUnsupported }
