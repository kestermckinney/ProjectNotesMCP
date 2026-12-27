// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// Package setup adds the MCP server to the AI applications on this computer.
package setup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// ServerName is the name of the server in every application's settings.
const ServerName = "project-notes"

// App is an AI application the server can be added to.
type App struct {
	ID   string // for --app
	Name string
	Note string // what the user has to do afterwards
	// Found reports whether the application is on this computer.
	Found func() bool
	// Added reports whether the server is in its settings.
	Added  func() bool
	Add    func(program string) error
	Remove func() error
}

// Apps returns every application known to this program.
func Apps() []App {
	return []App{claudeCode(), claudeDesktop(), chatGPT()}
}

// Select returns the applications with the given IDs, or all that are on this
// computer when there are none.
func Select(ids []string) ([]App, error) {
	var chosen []App
	known := []string{}
	for _, app := range Apps() {
		known = append(known, app.ID)
		if slices.Contains(ids, app.ID) || (len(ids) == 0 && app.Found()) {
			chosen = append(chosen, app)
		}
	}
	for _, id := range ids {
		if !slices.Contains(known, id) {
			return nil, fmt.Errorf("unknown application %q; use %s", id, strings.Join(known, ", "))
		}
	}
	return chosen, nil
}

// Install copies this program to its permanent place and adds it to the apps.
func Install(out io.Writer, apps []App) error {
	program, err := copySelf()
	if err != nil {
		return fmt.Errorf("could not copy the program: %w", err)
	}
	return each(out, apps, "added", func(app App) error { return app.Add(program) }, true)
}

// Uninstall removes the server from the apps.
func Uninstall(out io.Writer, apps []App) error {
	return each(out, apps, "removed", func(app App) error {
		if !app.Added() {
			return nil
		}
		return app.Remove()
	}, false)
}

// RemoveProgram deletes the installed copy, but never the running program.
func RemoveProgram() error {
	installed, err := InstalledPath()
	if err != nil {
		return err
	}
	if self, err := os.Executable(); err == nil && sameFile(self, installed) {
		if runtime.GOOS == "windows" {
			return fmt.Errorf("Windows cannot delete a running program; delete %s yourself", installed)
		}
	}
	os.Remove(installed + ".old")
	if err := os.Remove(installed); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	os.Remove(filepath.Dir(installed)) // only succeeds when empty
	return nil
}

func each(out io.Writer, apps []App, done string, do func(App) error, notes bool) error {
	var failed []string
	for _, app := range apps {
		if err := do(app); err != nil {
			fmt.Fprintf(out, "  ✗ %s: %v\n", app.Name, err)
			failed = append(failed, app.Name)
			continue
		}
		fmt.Fprintf(out, "  ✓ %s: %s\n", app.Name, done)
		if notes {
			fmt.Fprintf(out, "      %s\n", app.Note)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("not finished: %s", strings.Join(failed, ", "))
	}
	return nil
}

// InstalledPath is where the program is kept. AI applications store this path,
// so it must not depend on the version or on where the download was saved.
func InstalledPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, "Programs", "ProjectNotesMCP", "projectnotes-mcp.exe"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "ProjectNotesMCP", "projectnotes-mcp"), nil
	default:
		return filepath.Join(home, ".local", "share", "projectnotes-mcp", "projectnotes-mcp"), nil
	}
}

func copySelf() (string, error) {
	target, err := InstalledPath()
	if err != nil {
		return "", err
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	if sameFile(self, target) {
		return target, nil
	}
	content, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		// A running program cannot be replaced on Windows, but it can be renamed.
		os.Remove(target + ".old")
		os.Rename(target, target+".old")
	}
	return target, replaceFile(target, content, 0o755)
}

func sameFile(a, b string) bool {
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)
	return errX == nil && errY == nil && os.SameFile(x, y)
}

// replaceFile writes a complete new file and moves it into place, so a failure
// halfway never leaves a damaged one.
func replaceFile(path string, content []byte, mode os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".projectnotes-mcp-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(content)
	if err == nil {
		err = temp.Chmod(mode)
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// findProgram looks on the PATH and then in the usual places, because a program
// started by double-clicking does not get the user's own PATH.
func findProgram(name string, places ...string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		places = append(places,
			filepath.Join(home, ".local", "bin", name+".exe"),
			filepath.Join(os.Getenv("APPDATA"), "npm", name+".cmd"))
	} else {
		places = append(places,
			filepath.Join(home, ".local", "bin", name),
			filepath.Join("/opt/homebrew/bin", name),
			filepath.Join("/usr/local/bin", name))
	}
	for _, place := range places {
		if path, err := exec.LookPath(place); err == nil {
			return path
		}
	}
	return ""
}

// run starts an application's own command and returns its message on failure.
func run(program string, args ...string) error {
	command := exec.Command(program, args...)
	command.Dir, _ = os.UserHomeDir()
	output, err := command.CombinedOutput()
	if err != nil {
		if message := strings.TrimSpace(string(output)); message != "" {
			return errors.New(message)
		}
	}
	return err
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
