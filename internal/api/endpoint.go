// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// endpoint is the content of api-endpoint.json, which Project Notes writes
// while its API is on.
type endpoint struct {
	AppVersion string `json:"appVersion"`
	Socket     string `json:"socket"`
}

// DataFolders lists where Project Notes may keep its data on this computer.
// PROJECTNOTES_DATA_DIR replaces the list; PROJECTNOTES_PROFILE selects a
// developer profile.
func DataFolders() []string {
	var folders []string
	if dir := os.Getenv("PROJECTNOTES_DATA_DIR"); dir != "" {
		folders = []string{dir}
	} else {
		home, _ := os.UserHomeDir()
		switch runtime.GOOS {
		case "windows":
			folders = append(folders, filepath.Join(os.Getenv("APPDATA"), "Project Notes"))
			// Windows can give a Microsoft Store app a private copy of the folder.
			private, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "*ProjectNotes*", "LocalCache", "Roaming", "Project Notes"))
			folders = append(folders, private...)
		case "darwin":
			folders = append(folders, filepath.Join(home, "Library", "Application Support", "Project Notes"))
		default:
			folders = append(folders, filepath.Join(home, ".var", "app", "com.projectnotespro.ProjectNotes", "data", "projectnotes"))
			data := os.Getenv("XDG_DATA_HOME")
			if data == "" {
				data = filepath.Join(home, ".local", "share")
			}
			folders = append(folders, filepath.Join(data, "projectnotes"))
		}
	}
	if profile := os.Getenv("PROJECTNOTES_PROFILE"); profile != "" {
		for i := range folders {
			folders[i] = filepath.Join(folders[i], profile)
		}
	}
	return folders
}

func readEndpoint(folder string) (endpoint, bool) {
	var e endpoint
	content, err := os.ReadFile(filepath.Join(folder, "api-endpoint.json"))
	if err != nil || json.Unmarshal(content, &e) != nil {
		return e, false
	}
	// Only ever connect to something on this computer.
	if runtime.GOOS == "windows" {
		return e, strings.HasPrefix(e.Socket, `\\.\pipe\`)
	}
	return e, filepath.IsAbs(e.Socket)
}
