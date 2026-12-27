# Installs the Project Notes MCP server on Windows:
#   irm https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download/install.ps1 | iex
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $base = if ($env:PROJECTNOTES_MCP_URL) { $env:PROJECTNOTES_MCP_URL } else { 'https://github.com/kestermckinney/ProjectNotesMCP/releases/latest/download' }
    $file = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'projectnotes-mcp-windows-arm64.exe' } else { 'projectnotes-mcp-windows-x64.exe' }
    $folder = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
    New-Item -ItemType Directory $folder | Out-Null
    try {
        Write-Host 'Downloading Project Notes MCP...'
        Invoke-WebRequest "$base/$file" -OutFile "$folder\$file" -UseBasicParsing
        Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$folder\SHA256SUMS" -UseBasicParsing
        $line = Get-Content "$folder\SHA256SUMS" | Where-Object { $_.EndsWith("  $file") }
        if (-not $line -or $line.Split(' ')[0] -ne (Get-FileHash "$folder\$file" -Algorithm SHA256).Hash) {
            throw 'The download is damaged. Please try again.'
        }
        [Console]::OutputEncoding = [Text.Encoding]::UTF8
        & "$folder\$file" install
        if ($LASTEXITCODE -ne 0) { Write-Host 'The installation did not finish. See the message above.' }
    } finally {
        Remove-Item -Recurse -Force $folder -ErrorAction SilentlyContinue
    }
}
