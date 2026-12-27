//go:build !windows

// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package api

import (
	"context"
	"net"
)

func dial(ctx context.Context, name string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", name)
}
