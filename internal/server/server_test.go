// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package server

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kestermckinney/ProjectNotesMCP/internal/catalog"
	"github.com/kestermckinney/ProjectNotesMCP/internal/fakeapp"
)

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	s, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := s.Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func call(t *testing.T, s *mcp.ClientSession, tool string, args any) (string, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func TestToolsAreListedWhileProjectNotesIsClosed(t *testing.T) {
	t.Setenv("PROJECTNOTES_DATA_DIR", t.TempDir())
	s := connect(t)
	listed, err := s.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	tools := map[string]*mcp.Tool{}
	for _, tool := range listed.Tools {
		tools[tool.Name] = tool
	}
	c, _ := catalog.Load()
	valid := regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	for _, m := range c.Methods {
		tool := tools[ToolName(m.Name)]
		if strings.HasPrefix(m.Name, "api.") {
			if tool != nil {
				t.Errorf("%s should not be a tool", m.Name)
			}
			continue
		}
		if tool == nil {
			t.Errorf("no tool for %s", m.Name)
			continue
		}
		if !valid.MatchString(tool.Name) || tool.Title == "" || tool.Description == "" {
			t.Errorf("incomplete tool %q (%q)", tool.Name, tool.Title)
		}
		a := tool.Annotations
		if a.ReadOnlyHint != (m.Effect == "read") || *a.DestructiveHint != (m.Effect == "change" || m.Effect == "delete") || *a.OpenWorldHint {
			t.Errorf("wrong annotations for %s (%s)", m.Name, m.Effect)
		}
	}
	if s.InitializeResult().Instructions == "" {
		t.Error("no instructions")
	}
	text, isError := call(t, s, "app_info", nil)
	if !isError || !strings.Contains(text, "Enable the API") {
		t.Errorf("unhelpful message: %s", text)
	}
}

func TestCallsReachProjectNotes(t *testing.T) {
	var mu sync.Mutex
	var seen []fakeapp.Request
	fakeapp.Start(t, func(r fakeapp.Request) string {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, r)
		return `"result":{"method":"` + r.Method + `","text":"Añadido 日本"}`
	})
	s := connect(t)
	args := map[string]any{"project": "P1", "name": "Line one\nline \"two\" <b>"}
	text, isError := call(t, s, "items_create", args)
	if isError || text != `{"method":"items.create","text":"Añadido 日本"}` {
		t.Fatalf("got %s", text)
	}
	if len(seen) != 2 || seen[0].Method != "api.hello" || seen[1].Method != "items.create" {
		t.Fatalf("got %+v", seen)
	}
	var hello struct {
		Client     string
		APIVersion int
	}
	_ = json.Unmarshal(seen[0].Params, &hello)
	if hello.Client != "test-client (projectnotes-mcp)" || hello.APIVersion != 1 {
		t.Errorf("hello was %+v", hello)
	}
	var got map[string]any
	_ = json.Unmarshal(seen[1].Params, &got)
	if got["name"] != args["name"] {
		t.Errorf("name arrived as %q", got["name"])
	}
	// No arguments still sends an object.
	call(t, s, "app_info", nil)
	if string(seen[3].Params) != "{}" {
		t.Errorf("params were %s", seen[3].Params)
	}
}

func TestErrorsKeepTheirDetails(t *testing.T) {
	fakeapp.Start(t, func(r fakeapp.Request) string {
		if r.Method == "api.hello" {
			return `"result":{}`
		}
		return `"error":{"code":-32000,"message":"This deletes 148 records.","data":{"code":"confirmation-required","expected_count":148}}`
	})
	text, isError := call(t, connect(t), "records_delete", map[string]any{"entity": "projects", "id": "1", "revision": "a"})
	if !isError || !strings.Contains(text, "This deletes 148 records.") || !strings.Contains(text, `"expected_count":148`) {
		t.Errorf("got %v %s", isError, text)
	}
}

func TestLostConnectionWarnsAboutRepeating(t *testing.T) {
	var attempts atomic.Int32
	fakeapp.Start(t, func(r fakeapp.Request) string {
		if r.Method == "api.hello" {
			return `"result":{}`
		}
		attempts.Add(1)
		return ""
	})
	text, isError := call(t, connect(t), "items_create", map[string]any{"name": "x"})
	if !isError || !strings.Contains(text, "may or may not have been saved") || attempts.Load() != 1 {
		t.Errorf("got %v after %d attempts: %s", isError, attempts.Load(), text)
	}
}

func TestFileLeftByACrashMeansNotRunning(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("PROJECTNOTES_DATA_DIR", folder)
	for _, socket := range []string{filepath.Join(folder, "gone"), `\\.\pipe\projectnotes-gone`, `\\other-computer\pipe\x`, "relative", ""} {
		fakeapp.WriteEndpoint(t, folder, socket)
		if text, isError := call(t, connect(t), "app_info", nil); !isError || !strings.Contains(text, "Enable the API") {
			t.Errorf("%q: %s", socket, text)
		}
	}
}
