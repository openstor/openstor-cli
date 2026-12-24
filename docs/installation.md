# Install and upgrade OpenStor CLI

[Documentation index](README.md) · [简体中文](zh_CN/installation.md)

Use a release archive for a native executable, a [container](containers.md) for an isolated runtime, or a source build for development. Release archives are published for four launch targets:

- `linux/amd64` → `linux-amd64`
- `linux/arm64` → `linux-arm64`
- `darwin/arm64` → `darwin-arm64`
- `windows/amd64` → `windows-amd64` (ZIP archive)

Each release contains four archives, `checksums.txt`, and `release-manifest.json`. Archive names are `openstor-cli-<tag>-<os>-<arch>.tar.gz` (or `.zip` on Windows). An archive contains `openstor-cli` (`openstor-cli.exe` on Windows), `openstor-console`, `LICENSE`, `NOTICE`, `CREDITS`, `licenses/notify-LICENSE`, `README.md`, `README_zh_CN.md`, and `docs/compatibility.json`.

Tags use `RELEASE.YYYY-MM-DDTHH-MM-SSZ` in UTC. Checksums detect corruption and bind assets to the downloaded manifest; they are not detached signatures.

## Install on Linux or macOS

```sh
set -euo pipefail
TAG=RELEASE.2026-12-24T00-00-00Z
PLATFORM=linux-amd64
ARCHIVE="openstor-cli-$TAG-$PLATFORM.tar.gz"
WORK_DIR="$(mktemp -d)"
BASE_URL="https://github.com/openstor/openstor-cli/releases/download/$TAG"
curl --fail --location "$BASE_URL/$ARCHIVE" --output "$WORK_DIR/$ARCHIVE"
curl --fail --location "$BASE_URL/checksums.txt" --output "$WORK_DIR/checksums.txt"
awk -v name="$ARCHIVE" '$2 == name { print }' "$WORK_DIR/checksums.txt" > "$WORK_DIR/selected-checksum.txt"
test "$(wc -l < "$WORK_DIR/selected-checksum.txt" | tr -d ' ')" = 1
(cd "$WORK_DIR" && shasum -a 256 -c selected-checksum.txt)
tar -xzf "$WORK_DIR/$ARCHIVE" -C "$WORK_DIR"
mkdir -p "$HOME/.local/bin"
install -m 0755 "$WORK_DIR/openstor-cli-$TAG-$PLATFORM/openstor-cli" "$HOME/.local/bin/openstor-cli"
install -m 0755 "$WORK_DIR/openstor-cli-$TAG-$PLATFORM/openstor-console" "$HOME/.local/bin/openstor-console"
"$HOME/.local/bin/openstor-cli" --version
```

On Linux use `sha256sum -c selected-checksum.txt` instead of `shasum`. Keep the extracted licenses and notices when redistributing. On macOS, set `PLATFORM=darwin-arm64` on Apple Silicon or `darwin-amd64` only if the release publishes that target; the current launch list includes `darwin-arm64`.

## Install on Windows

```powershell
$ErrorActionPreference = 'Stop'
$Tag = 'RELEASE.2026-12-24T00-00-00Z'
$Platform = 'windows-amd64'
$Archive = "openstor-cli-$Tag-$Platform.zip"
$WorkDir = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $WorkDir | Out-Null
$BaseUrl = "https://github.com/openstor/openstor-cli/releases/download/$Tag"
Invoke-WebRequest "$BaseUrl/$Archive" -OutFile (Join-Path $WorkDir $Archive)
Invoke-WebRequest "$BaseUrl/checksums.txt" -OutFile (Join-Path $WorkDir 'checksums.txt')
$Lines = @(Get-Content (Join-Path $WorkDir 'checksums.txt') | Where-Object {
    $_ -match ('\s{2}' + [Regex]::Escape($Archive) + '$')
})
if ($Lines.Count -ne 1) { throw 'Expected exactly one archive checksum' }
$Expected = ($Lines[0] -split '\s+')[0]
$ArchiveHash = (Get-FileHash (Join-Path $WorkDir $Archive) -Algorithm SHA256).Hash.ToLowerInvariant()
if ($ArchiveHash -ne $Expected) { throw 'Archive checksum mismatch' }
Expand-Archive -LiteralPath (Join-Path $WorkDir $Archive) -DestinationPath $WorkDir
$InstallDir = Join-Path $HOME 'bin'
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item (Join-Path $WorkDir "openstor-cli-$Tag-$Platform/openstor-cli.exe") (Join-Path $InstallDir 'openstor-cli.exe')
Copy-Item (Join-Path $WorkDir "openstor-cli-$Tag-$Platform/openstor-console.exe") (Join-Path $InstallDir 'openstor-console.exe')
& (Join-Path $InstallDir 'openstor-cli.exe') --version
```

The default configuration directory on Windows is `%USERPROFILE%\openstor-cli`.

## Build from source

Go `1.27.5`, Git, and Make are required; CI and Make set `GOTOOLCHAIN=local`.

```sh
git clone https://github.com/openstor/openstor-cli.git
cd openstor-cli
make build
make build-console
./openstor-cli --help
./openstor-console --version
```

Without Make:

```sh
GOTOOLCHAIN=local go build -trimpath -o openstor-cli .
GOTOOLCHAIN=local go build -trimpath -o openstor-console ./cmd/openstor-console
```

The repository is `openstor/openstor-cli`; the Go module path is `github.com/openstor/openstor-cli`. Direct OpenStor dependencies use the `openstor` organization; local `replace` directives are not permitted in committed `go.mod` files.

## Upgrade and rollback

There is no self-update command and no configuration import or migration command. Download and verify a chosen release archive, preserve your configuration, and replace the executable manually. `openstor-cli --version` prints its release tag; `release-manifest.json` records the source commit and compatibility metadata. Keep a backup of the previous executable and configuration when rolling back.
