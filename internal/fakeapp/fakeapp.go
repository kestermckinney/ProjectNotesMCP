// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// Package fakeapp stands in for Project Notes in tests.
package fakeapp

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// Request is one message the fake app received.
type Request struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// Start listens the way Project Notes does and points the client at it. reply
// returns the rest of the reply, such as `"result":{}`, or "" to hang up.
func Start(t *testing.T, reply func(Request) string) {
	t.Helper()
	folder, err := os.MkdirTemp("", "pn") // t.TempDir() is too long for a socket
	if err != nil {
		t.Fatal(err)
	}
	listener, name := listen(t, folder)
	t.Cleanup(func() { listener.Close(); os.RemoveAll(folder) })
	WriteEndpoint(t, folder, name)
	t.Setenv("PROJECTNOTES_DATA_DIR", folder)
	t.Setenv("PROJECTNOTES_PROFILE", "")
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go answer(conn, reply)
		}
	}()
}

// WriteEndpoint writes api-endpoint.json.
func WriteEndpoint(t *testing.T, folder, socket string) {
	t.Helper()
	content, _ := json.Marshal(map[string]any{"apiVersion": 1, "appVersion": "9.9.9", "socket": socket})
	if err := os.WriteFile(filepath.Join(folder, "api-endpoint.json"), content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func answer(conn net.Conn, reply func(Request) string) {
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	for lines.Scan() {
		var r Request
		if json.Unmarshal(lines.Bytes(), &r) != nil {
			return
		}
		body := reply(r)
		if body == "" {
			return
		}
		id, _ := json.Marshal(r.ID)
		_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":` + string(id) + `,` + body + "}\n"))
	}
}
