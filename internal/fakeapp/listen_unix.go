//go:build !windows

// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package fakeapp

import (
	"net"
	"path/filepath"
	"testing"
)

func listen(t *testing.T, folder string) (net.Listener, string) {
	name := filepath.Join(folder, "s")
	listener, err := net.Listen("unix", name)
	if err != nil {
		t.Fatal(err)
	}
	return listener, name
}
