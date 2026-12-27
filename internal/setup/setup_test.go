// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const server = `C:\Users\Ann "A" O'Neil\projectnotes-mcp.exe`

func TestClaudeDesktopKeepsOtherSettings(t *testing.T) {
	old := "\xef\xbb\xbf" + `{"zeta":1.50,"mcpServers":{"other":{"command":"a&b"}},"alpha":{"z":1,"a":[2]}}`
	added, err := editServers([]byte(old), []byte(`{"command":`+quote(server)+`,"args":["serve"]}`))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Servers map[string]struct{ Command string } `json:"mcpServers"`
	}
	if err := json.Unmarshal(added, &config); err != nil {
		t.Fatal(err)
	}
	if config.Servers[ServerName].Command != server || config.Servers["other"].Command != "a&b" {
		t.Errorf("got %s", added)
	}
	removed, err := editServers(added, nil)
	if err != nil {
		t.Fatal(err)
	}
	compact := strings.NewReplacer("\n", "", " ", "").Replace(string(removed))
	if compact != strings.TrimPrefix(old, "\xef\xbb\xbf") {
		t.Errorf("order or values changed: %s", compact)
	}
	for _, empty := range []string{"", "{}", "{\n}"} {
		if _, err := editServers([]byte(empty), []byte(`{}`)); err != nil {
			t.Errorf("%q: %v", empty, err)
		}
	}
	for _, bad := range []string{"{", "[]", "null", `{"a":1} x`, `{"mcpServers":[]}`, "// note\n{}"} {
		if _, err := editServers([]byte(bad), []byte(`{}`)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestTomlSection(t *testing.T) {
	old := "model = \"x\"\n\n[mcp_servers.other]\ncommand = \"y\""
	once, err := addToml([]byte(old), "/old")
	if err != nil {
		t.Fatal(err)
	}
	twice, err := addToml(once, server)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(twice), "[mcp_servers."+ServerName+"]") != 1 || !strings.Contains(string(twice), "command = "+quote(server)) {
		t.Errorf("got %s", twice)
	}
	if removed, err := removeToml(twice); err != nil || strings.TrimSpace(string(removed)) != old {
		t.Errorf("got %v %s", err, removed)
	}
	if _, err := addToml([]byte("[mcp_servers."+ServerName+"]\n"), server); err == nil {
		t.Error("a second section would make the file invalid")
	}
	if _, err := removeToml([]byte(tomlStart + "x")); err == nil {
		t.Error("a damaged section was accepted")
	}
}

func TestEditFileKeepsABackupAndLeavesBadFilesAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "claude_desktop_config.json")
	add := func(old []byte) ([]byte, error) { return editServers(old, []byte(`{"command":"x"}`)) }
	if err := os.WriteFile(path, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := editFile(path, add); err != nil {
		t.Fatal(err)
	}
	if backup, _ := os.ReadFile(path + ".before-projectnotes-mcp"); string(backup) != `{"a":1}` {
		t.Errorf("backup is %q", backup)
	}
	if err := os.WriteFile(path, []byte(`{broken`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := editFile(path, add); err == nil {
		t.Error("a broken file was accepted")
	}
	if now, _ := os.ReadFile(path); string(now) != `{broken` {
		t.Errorf("the file became %q", now)
	}
}

func TestSelectRejectsUnknownNames(t *testing.T) {
	if _, err := Select([]string{"claude-code", "netscape"}); err == nil {
		t.Error("netscape was accepted")
	}
	if apps, err := Select([]string{"chatgpt"}); err != nil || len(apps) != 1 || apps[0].ID != "chatgpt" {
		t.Errorf("got %v %v", apps, err)
	}
}
