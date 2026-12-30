# Project Notes MCP

[![Latest release](https://img.shields.io/github/v/release/kestermckinney/ProjectNotesMCP?style=flat-square)](https://github.com/kestermckinney/ProjectNotesMCP/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/kestermckinney/ProjectNotesMCP/total?style=flat-square)](https://github.com/kestermckinney/ProjectNotesMCP/releases)
[![License](https://img.shields.io/github/license/kestermckinney/ProjectNotesMCP?style=flat-square)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/kestermckinney/ProjectNotesMCP/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/kestermckinney/ProjectNotesMCP/actions/workflows/ci.yml)

Use [Project Notes](https://github.com/kestermckinney/ProjectNotes) from Claude and ChatGPT. Ask "What are my overdue items?", "Summarize last week's notes for P-1042" or "Add an action item for Dana, due Friday", and the assistant works with the Project Notes app on your computer.

It works with Claude Code, Claude Desktop, ChatGPT desktop and Codex, on macOS, Windows and Linux.

## Install

Run one command. It downloads the latest release and adds Project Notes to every supported AI application on your computer. It does not need administrator rights.

**macOS or Linux**, in Terminal:

```sh
curl -fsSL https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/install.sh | sh
```

**Windows**, in PowerShell:

```powershell
irm https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/install.ps1 | iex
```

Then:

1. **Turn on the API.** In Project Notes, open **Settings > Preferences** and check **Enable the API**. This needs Project Notes 6.5.5 or later. The Mac App Store version does not have the option.
2. **Restart your AI application.** Quit Claude Desktop or ChatGPT completely and open it again. In a terminal application, start a new session.
3. **Try it.** Ask "What are my open items?"

To update, run the same command again. The download is checked against the release's `SHA256SUMS` before it runs.

To add Project Notes to only some applications on macOS or Linux, name them. The choices are `claude-code`, `claude-desktop` and `chatgpt`, which includes Codex:

```sh
curl -fsSL https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/install.sh | sh -s -- --app claude-code,chatgpt
```

### Claude Desktop without a terminal

Download [ProjectNotes.mcpb](https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/ProjectNotes.mcpb), double-click it, and click **Install**. Use this or the command above, not both, or Claude sees every tool twice.

## Before You Use It

- **Project Notes must be open.** The assistant works through the running app.
- **What the assistant reads goes to its provider.** That includes internal items, budgets and contact details. Check that this is acceptable for your projects and customers.
- **Keep confirmation prompts on for changes and deletes.** Notes often contain text pasted from other people, and an assistant could follow instructions hidden in it.
- **A delete can be undone for 90 days.** Ask the assistant to list recent deletes and restore one.

## If It Does Not Work

Run the installed program with `status`. It shows where Project Notes is added and tests the connection.

| System | Command |
| :--- | :--- |
| macOS | `~/Library/"Application Support"/ProjectNotesMCP/projectnotes-mcp status` |
| Linux | `~/.local/share/projectnotes-mcp/projectnotes-mcp status` |
| Windows | `& "$env:LOCALAPPDATA\Programs\ProjectNotesMCP\projectnotes-mcp.exe" status` |

Use `uninstall` in place of `status` to remove Project Notes from every application. Before changing the Claude Desktop settings file, the installer saves the old one beside it as `claude_desktop_config.json.before-projectnotes-mcp`.

To set up another MCP application by hand, give it the installed program as the command and `serve` as the argument.

## Development

Needs Go 1.27 or later.

```sh
go test ./...                             # uses a stand-in for Project Notes
go run . install --app claude-code        # try it in one application
go run ./tools/release -version 1.2.3     # build every download into dist/
```

Push a tag such as `v1.2.3` to publish a release.

Each API method in `internal/catalog/projectnotes-api-v1.json` becomes one tool. That file is a copy of `docs/api/projectnotes-api-v1.json` in the ProjectNotes repository. After it changes there, copy it here and give any new method a title in `internal/server/server.go`; a test fails without one.

`PROJECTNOTES_PROFILE` selects a developer profile, and `PROJECTNOTES_DATA_DIR` another data folder.

## License

GPL-3.0-only
