// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package setup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ── Claude Code ──────────────────────────────────────────────────────────────

func claudeCode() App {
	program := findProgram("claude")
	return App{
		ID: "claude-code", Name: "Claude Code",
		Note:  "Start a new session to use it.",
		Found: func() bool { return program != "" },
		Added: func() bool { return program != "" && run(program, "mcp", "get", ServerName) == nil },
		Add: func(server string) error {
			if program == "" {
				return errors.New("the claude command was not found")
			}
			// Adding a name that is there already fails, so replace it.
			_ = run(program, "mcp", "remove", "--scope", "user", ServerName)
			return run(program, "mcp", "add", "--scope", "user", ServerName, "--", server, "serve")
		},
		Remove: func() error { return run(program, "mcp", "remove", "--scope", "user", ServerName) },
	}
}

// ── ChatGPT and Codex ────────────────────────────────────────────────────────

// The ChatGPT desktop app and the Codex terminal app share one settings file.
func chatGPT() App {
	folder := os.Getenv("CODEX_HOME")
	if folder == "" {
		home, _ := os.UserHomeDir()
		folder = filepath.Join(home, ".codex")
	}
	config := filepath.Join(folder, "config.toml")
	program := findProgram("codex", "/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex")
	return App{
		ID: "chatgpt", Name: "ChatGPT desktop and Codex",
		Note:  "Quit and reopen ChatGPT, or start a new Codex session, to use it.",
		Found: func() bool { return program != "" || exists(folder) },
		Added: func() bool {
			content, _ := os.ReadFile(config)
			return bytes.Contains(content, []byte("[mcp_servers."+ServerName+"]"))
		},
		Add: func(server string) error {
			if program != "" {
				return run(program, "mcp", "add", ServerName, "--", server, "serve")
			}
			return editFile(config, func(old []byte) ([]byte, error) { return addToml(old, server) })
		},
		Remove: func() error {
			if program != "" {
				return run(program, "mcp", "remove", ServerName)
			}
			return editFile(config, removeToml)
		},
	}
}

const (
	tomlStart = "# >>> projectnotes-mcp\n"
	tomlEnd   = "# <<< projectnotes-mcp\n"
)

// addToml is for a computer with ChatGPT but no codex command. The new lines are
// marked, so they can be found again without parsing the user's file.
func addToml(old []byte, server string) ([]byte, error) {
	content, err := removeToml(old)
	if err != nil {
		return nil, err
	}
	if len(content) > 0 && !bytes.HasSuffix(content, []byte("\n")) {
		content = append(content, '\n')
	}
	return fmt.Appendf(content, "%s[mcp_servers.%s]\ncommand = %s\nargs = [\"serve\"]\n%s",
		tomlStart, ServerName, quote(server), tomlEnd), nil
}

func removeToml(old []byte) ([]byte, error) {
	content := strings.ReplaceAll(string(old), "\r\n", "\n")
	if before, rest, found := strings.Cut(content, tomlStart); found {
		_, after, ended := strings.Cut(rest, tomlEnd)
		if !ended {
			return nil, errors.New("config.toml has a damaged projectnotes-mcp section; remove it by hand")
		}
		content = before + after
	} else {
		content = string(old)
	}
	if strings.Contains(content, "[mcp_servers."+ServerName+"]") {
		return nil, fmt.Errorf("config.toml already has a [mcp_servers.%s] section; remove it by hand", ServerName)
	}
	return []byte(content), nil
}

// ── Claude Desktop ───────────────────────────────────────────────────────────

func claudeDesktop() App {
	folders := claudeDesktopFolders()
	eachConfig := func(edit func([]byte) ([]byte, error)) error {
		if len(folders) == 0 {
			return errors.New("Claude Desktop was not found; open it once, then try again")
		}
		for _, folder := range folders {
			if err := editFile(filepath.Join(folder, "claude_desktop_config.json"), edit); err != nil {
				return err
			}
		}
		return nil
	}
	return App{
		ID: "claude-desktop", Name: "Claude Desktop",
		Note:  "Quit Claude completely and open it again to use it.",
		Found: func() bool { return len(folders) > 0 },
		Added: func() bool {
			for _, folder := range folders {
				content, _ := os.ReadFile(filepath.Join(folder, "claude_desktop_config.json"))
				var config struct {
					Servers map[string]json.RawMessage `json:"mcpServers"`
				}
				if json.Unmarshal(trimBOM(content), &config) == nil && config.Servers[ServerName] != nil {
					return true
				}
			}
			return false
		},
		Add: func(server string) error {
			return eachConfig(func(old []byte) ([]byte, error) {
				return editServers(old, fmt.Appendf(nil, `{"command":%s,"args":["serve"]}`, quote(server)))
			})
		},
		Remove: func() error {
			return eachConfig(func(old []byte) ([]byte, error) { return editServers(old, nil) })
		},
	}
}

// claudeDesktopFolders returns the settings folders that exist. The Windows
// packaged version reads a private copy, so there can be two.
func claudeDesktopFolders() []string {
	home, _ := os.UserHomeDir()
	var folders []string
	switch runtime.GOOS {
	case "windows":
		folders = append(folders, filepath.Join(os.Getenv("APPDATA"), "Claude"))
		private, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "Claude_*", "LocalCache", "Roaming", "Claude"))
		folders = append(folders, private...)
	case "darwin":
		folders = append(folders, filepath.Join(home, "Library", "Application Support", "Claude"))
	default:
		folders = append(folders, filepath.Join(home, ".config", "Claude"))
	}
	found := folders[:0]
	for _, folder := range folders {
		if exists(folder) {
			found = append(found, folder)
		}
	}
	return found
}

// editServers sets this server's entry in claude_desktop_config.json, or removes
// it when entry is nil. Everything else keeps its value and its order.
func editServers(old, entry []byte) ([]byte, error) {
	config, err := parseObject(old)
	if err != nil {
		return nil, fmt.Errorf("claude_desktop_config.json is not valid JSON, so it was left alone: %w", err)
	}
	servers, err := parseObject(config.get("mcpServers"))
	if err != nil {
		return nil, fmt.Errorf("mcpServers in claude_desktop_config.json is not an object, so it was left alone: %w", err)
	}
	servers.set(ServerName, entry)
	config.set("mcpServers", servers.bytes())
	var out bytes.Buffer
	if err := json.Indent(&out, config.bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// object is a JSON object that remembers the order of its members.
type object []member

type member struct {
	name  string
	value json.RawMessage
}

func parseObject(content []byte) (object, error) {
	content = bytes.TrimSpace(trimBOM(content))
	if len(content) == 0 {
		return nil, nil
	}
	var whole map[string]json.RawMessage // also rejects anything after the object
	if err := json.Unmarshal(content, &whole); err != nil {
		return nil, err
	}
	if whole == nil {
		return nil, errors.New("found null")
	}
	var o object
	decoder := json.NewDecoder(bytes.NewReader(content))
	_, _ = decoder.Token() // the opening brace
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		o = append(o, member{name.(string), value})
	}
	return o, nil
}

func (o object) get(name string) json.RawMessage {
	for _, m := range o {
		if m.name == name {
			return m.value
		}
	}
	return nil
}

func (o *object) set(name string, value json.RawMessage) {
	for i, m := range *o {
		if m.name == name {
			if value == nil {
				*o = append((*o)[:i], (*o)[i+1:]...)
			} else {
				(*o)[i].value = value
			}
			return
		}
	}
	if value != nil {
		*o = append(*o, member{name, value})
	}
}

func (o object) bytes() []byte {
	out := []byte{'{'}
	for i, m := range o {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(append(append(out, quote(m.name)...), ':'), m.value...)
	}
	return append(out, '}')
}

// ── Shared ───────────────────────────────────────────────────────────────────

// quote writes a string that is valid in both JSON and TOML.
func quote(s string) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(s)
	return strings.TrimSpace(out.String())
}

func trimBOM(content []byte) []byte { return bytes.TrimPrefix(content, []byte("\xef\xbb\xbf")) }

// editFile changes a settings file, keeping the previous version beside it.
func editFile(path string, edit func([]byte) ([]byte, error)) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real // keep a linked settings file linked
	}
	mode := os.FileMode(0o600)
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	content, err := edit(old)
	if err != nil {
		return err
	}
	if bytes.Equal(content, old) {
		return nil
	}
	if old != nil {
		if err := replaceFile(path+".before-projectnotes-mcp", old, mode); err != nil {
			return err
		}
	}
	return replaceFile(path, content, mode)
}
