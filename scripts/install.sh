#!/bin/sh
# Installs the Project Notes MCP server on macOS or Linux:
#   curl -fsSL https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/install.sh | sh
# Arguments after "sh -s --" go to the install command, such as --app chatgpt.
set -eu

main() {
    base="${PROJECTNOTES_MCP_URL:-https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download}"
    case "$(uname -s)/$(uname -m)" in
        Darwin/*) file=projectnotes-mcp-macos ;;
        Linux/x86_64) file=projectnotes-mcp-linux-x64 ;;
        Linux/aarch64 | Linux/arm64) file=projectnotes-mcp-linux-arm64 ;;
        *) echo "This system is not supported: $(uname -sm)" >&2; exit 1 ;;
    esac

    folder="$(mktemp -d)"
    trap 'rm -rf "$folder"' EXIT
    echo "Downloading Project Notes MCP..."
    curl -fsSL "$base/$file" -o "$folder/$file"
    curl -fsSL "$base/SHA256SUMS" -o "$folder/SHA256SUMS"
    if command -v sha256sum >/dev/null 2>&1; then check=sha256sum; else check="shasum -a 256"; fi
    (cd "$folder" && grep "  $file\$" SHA256SUMS | $check -c - >/dev/null) || {
        echo "The download is damaged. Please try again." >&2
        exit 1
    }
    chmod +x "$folder/$file"
    "$folder/$file" install "$@"
}

main "$@"
