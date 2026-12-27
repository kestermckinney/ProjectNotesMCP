// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package fakeapp

import (
	"net"
	"path/filepath"
	"testing"

	"github.com/Microsoft/go-winio"
)

func listen(t *testing.T, folder string) (net.Listener, string) {
	name := `\\.\pipe\` + filepath.Base(folder)
	listener, err := winio.ListenPipe(name, nil)
	if err != nil {
		t.Fatal(err)
	}
	return listener, name
}
