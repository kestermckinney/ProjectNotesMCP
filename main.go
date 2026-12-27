// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// projectnotes-mcp connects AI applications to Project Notes, and installs
// itself into them.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/term"

	"github.com/kestermckinney/ProjectNotesMCP/internal/api"
	"github.com/kestermckinney/ProjectNotesMCP/internal/server"
	"github.com/kestermckinney/ProjectNotesMCP/internal/setup"
)

var version = "0.1.0-dev" // set by tools/release

const usage = `Connects AI applications to Project Notes.

Usage: projectnotes-mcp [command]

  install     Add Project Notes to the AI applications on this computer
  uninstall   Remove it from them
  status      Show where it is added and test the connection
  serve       Run the MCP server (AI applications do this)
  version     Show the version

install and uninstall take --app to choose applications:
  --app claude-code,claude-desktop,chatgpt

Without a command, it asks before installing.
`

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	var err error
	switch command {
	case "":
		if term.IsTerminal(int(os.Stdin.Fd())) {
			err = guided()
		} else {
			err = serve()
		}
	case "serve":
		err = serve()
	case "install", "uninstall":
		var apps []setup.App
		if apps, err = chosenApps(command, os.Args[2:]); err == nil {
			if command == "install" {
				err = install(apps)
			} else {
				err = uninstall(apps, len(os.Args) > 2)
			}
		}
	case "status":
		status()
	case "version", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func serve() error {
	s, err := server.New(version)
	if err != nil {
		return err
	}
	return s.Run(context.Background(), &mcp.StdioTransport{})
}

func chosenApps(command string, args []string) ([]setup.App, error) {
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	list := flags.String("app", "", "applications, separated by commas")
	_ = flags.Parse(args)
	if flags.NArg() > 0 {
		return nil, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	var ids []string
	if *list != "" {
		ids = strings.Split(*list, ",")
	}
	return setup.Select(ids)
}

func install(apps []setup.App) error {
	if len(apps) == 0 {
		return fmt.Errorf("no supported AI application was found. Install Claude Code, Claude Desktop, ChatGPT or Codex, then run this again")
	}
	fmt.Println("Adding Project Notes:")
	err := setup.Install(os.Stdout, apps)
	fmt.Println()
	testConnection()
	return err
}

func uninstall(apps []setup.App, some bool) error {
	fmt.Println("Removing Project Notes:")
	if err := setup.Uninstall(os.Stdout, apps); err != nil || some {
		return err
	}
	return setup.RemoveProgram()
}

func status() {
	for _, app := range setup.Apps() {
		state := "not on this computer"
		if app.Found() {
			state = "not added"
			if app.Added() {
				state = "added"
			}
		}
		fmt.Printf("  %-26s %s\n", app.Name, state)
	}
	fmt.Println()
	testConnection()
}

func testConnection() {
	result, err := api.Call(context.Background(), "projectnotes-mcp", "app.info", nil)
	if err != nil {
		if err == api.ErrNotRunning {
			fmt.Println("One step is left: open Project Notes, go to Settings > Preferences, and turn on Enable the API.")
			fmt.Println("If the option is not there, update Project Notes.")
			return
		}
		fmt.Println("Project Notes answered with an error:", err)
		return
	}
	var info struct {
		Version string `json:"app_version"`
	}
	_ = json.Unmarshal(result, &info)
	fmt.Println(strings.TrimSpace("Connected to Project Notes "+info.Version) + ". Try asking: \"What are my open items?\"")
}

// guided is what someone sees who double-clicks the program.
func guided() error {
	input := bufio.NewReader(os.Stdin)
	fmt.Println("This connects your AI applications to Project Notes, so they can read and change your projects,")
	fmt.Println("notes, items and contacts. What an assistant reads is sent to the company that provides it.")
	fmt.Println()
	apps, err := setup.Select(nil)
	if err == nil && len(apps) > 0 {
		fmt.Println("Found on this computer:")
		for _, app := range apps {
			fmt.Println("  •", app.Name)
		}
		fmt.Print("\nAdd Project Notes to them? [Y/n] ")
		answer, readErr := input.ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))
		if readErr != nil || (answer != "" && answer != "y" && answer != "yes") {
			fmt.Println("Nothing was changed.")
			return nil
		}
		fmt.Println()
	}
	if err == nil {
		err = install(apps)
	}
	if err != nil {
		fmt.Println("\nError:", err)
	}
	fmt.Print("\nPress Enter to close. ")
	_, _ = input.ReadString('\n')
	if err != nil {
		os.Exit(1)
	}
	return nil
}
