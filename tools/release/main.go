// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// Builds every download into dist/: go run ./tools/release -version 1.2.3
//
// It runs on any system. The macOS file holds both processor types.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/kestermckinney/ProjectNotesMCP/internal/server"
)

type target struct{ os, arch, file string }

var targets = []target{
	{"darwin", "arm64", "macos-arm64.part"},
	{"darwin", "amd64", "macos-x64.part"},
	{"windows", "amd64", "projectnotes-mcp-windows-x64.exe"},
	{"windows", "arm64", "projectnotes-mcp-windows-arm64.exe"},
	{"linux", "amd64", "projectnotes-mcp-linux-x64"},
	{"linux", "arm64", "projectnotes-mcp-linux-arm64"},
}

const macFile = "projectnotes-mcp-macos"

func main() {
	version := flag.String("version", "", "version, such as 1.2.3")
	dist := flag.String("out", "dist", "output folder")
	flag.Parse()
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(*version) {
		log.Fatal("give -version as 1.2.3")
	}
	must(os.RemoveAll(*dist))
	must(os.MkdirAll(*dist, 0o755))

	var group sync.WaitGroup
	for _, t := range targets {
		group.Go(func() {
			build := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X main.version="+*version, "-o", filepath.Join(*dist, t.file), ".")
			build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+t.os, "GOARCH="+t.arch)
			if out, err := build.CombinedOutput(); err != nil {
				log.Fatalf("%s/%s: %v\n%s", t.os, t.arch, err, out)
			}
		})
	}
	group.Wait()

	arm, intel := filepath.Join(*dist, targets[0].file), filepath.Join(*dist, targets[1].file)
	must(os.WriteFile(filepath.Join(*dist, macFile), universal(read(arm), read(intel)), 0o755))
	must(os.Remove(arm))
	must(os.Remove(intel))

	bundle(filepath.Join(*dist, "ProjectNotes.mcpb"), *version, read(filepath.Join(*dist, macFile)), read(filepath.Join(*dist, targets[2].file)))
	checksums(*dist)
}

// universal joins two macOS programs into one, as lipo does.
func universal(arm, intel []byte) []byte {
	const align = 14
	round := func(n int) int { return (n + 1<<align - 1) &^ (1<<align - 1) }
	armAt := round(8 + 2*20)
	intelAt := round(armAt + len(arm))
	var out bytes.Buffer
	for _, v := range []uint32{0xcafebabe, 2,
		0x0100000c, 0, uint32(armAt), uint32(len(arm)), align,
		0x01000007, 3, uint32(intelAt), uint32(len(intel)), align} {
		_ = binary.Write(&out, binary.BigEndian, v)
	}
	out.Write(make([]byte, armAt-out.Len()))
	out.Write(arm)
	out.Write(make([]byte, intelAt-out.Len()))
	out.Write(intel)
	return out.Bytes()
}

// bundle writes the file that installs with a double-click in Claude Desktop.
func bundle(path, version string, mac, windows []byte) {
	type tool struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	var tools []tool
	listed, err := server.Tools()
	must(err)
	for _, t := range listed {
		tools = append(tools, tool{t.Name, t.Title})
	}
	manifest, err := json.MarshalIndent(map[string]any{
		"manifest_version": "0.3",
		"name":             "project-notes",
		"display_name":     "Project Notes",
		"version":          version,
		"description":      "Read and update your projects, notes, action items and contacts in Project Notes.",
		"long_description": "Works with the Project Notes app on this computer. In Project Notes, turn on **Settings > Preferences > Enable the API**, and keep the app open while you use it.\n\nWhat Claude reads from Project Notes is sent to Anthropic, as with anything else in a conversation.",
		"author":           map[string]string{"name": "Paul McKinney"},
		"homepage":         "https://github.com/kestermckinney/ProjectNotesMCP",
		"license":          "GPL-3.0-only",
		"icon":             "icon.png",
		"server": map[string]any{
			"type":        "binary",
			"entry_point": "server/projectnotes-mcp",
			"mcp_config": map[string]any{
				"command": "${__dirname}/server/projectnotes-mcp",
				"args":    []string{"serve"},
				"platform_overrides": map[string]any{
					"win32": map[string]any{"command": "${__dirname}/server/projectnotes-mcp.exe"},
				},
			},
		},
		"tools":         tools,
		"compatibility": map[string]any{"platforms": []string{"darwin", "win32"}},
	}, "", "  ")
	must(err)

	file, err := os.Create(path)
	must(err)
	archive := zip.NewWriter(file)
	add := func(name string, mode os.FileMode, content []byte) {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(mode)
		w, err := archive.CreateHeader(header)
		must(err)
		_, err = w.Write(content)
		must(err)
	}
	add("manifest.json", 0o644, manifest)
	add("icon.png", 0o644, read("tools/release/icon.png"))
	add("LICENSE", 0o644, read("LICENSE"))
	add("server/projectnotes-mcp", 0o755, mac)
	add("server/projectnotes-mcp.exe", 0o755, windows)
	must(archive.Close())
	must(file.Close())
}

func checksums(dist string) {
	entries, err := os.ReadDir(dist)
	must(err)
	var list bytes.Buffer
	for _, e := range entries {
		content := read(filepath.Join(dist, e.Name()))
		fmt.Fprintf(&list, "%x  %s\n", sha256.Sum256(content), e.Name())
		fmt.Printf("%6.1f MB  %s\n", float64(len(content))/1e6, e.Name())
	}
	must(os.WriteFile(filepath.Join(dist, "SHA256SUMS"), list.Bytes(), 0o644))
}

func read(path string) []byte {
	content, err := os.ReadFile(path)
	must(err)
	return content
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
