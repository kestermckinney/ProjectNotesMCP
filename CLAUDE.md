# CLAUDE.md

MCP server for the Project Notes desktop app, written in Go. The app's side is `ProjectNotesApi/` in `../ProjectNotes`; its design is `docs/ApiDesign.md` there. See `README.md` for commands.

- `internal/api` calls the app: JSON-RPC over a local socket or pipe, one connection per call, never repeating a call that may have been saved.
- `internal/server` turns each catalog method into a tool. Dots become underscores, because AI applications reject dots. The catalog's `effect` sets the tool annotations.
- `internal/setup` adds the server to AI applications. It uses their own `mcp add` command where there is one. Editing a settings file is the fallback, and a file it cannot parse is left alone.
- `serve` must write nothing but MCP messages to standard output.
- The installed path is stored in users' AI applications, so `InstalledPath()` and the server name `project-notes` must not change.
- Test the installer only with a temporary `HOME`, `CLAUDE_CONFIG_DIR` and `CODEX_HOME`, never the real settings.

Documentation style: no em-dashes, plain words, no meta-commentary.
