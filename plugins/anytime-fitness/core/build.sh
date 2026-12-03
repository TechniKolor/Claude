#!/bin/sh
# Builds the self-contained technikolor-core binaries that ship in the plugin.
# Needs Go (https://go.dev/dl) and, for signing, macOS `codesign`.
#   bin/darwin/technikolor-core          small launcher script (kept in git, not built) that runs the build for this Mac's chip
#   bin/darwin/technikolor-core-arm64    macOS Apple silicon
#   bin/darwin/technikolor-core-x86_64   macOS Intel
# Mac builds ship as two files, not one universal binary, to stay under the plugin directory's 5 MiB file limit.
#   bin/Windows_NT/technikolor-core.exe  Windows x64 (also runs on Windows on Arm), plus an identical copy without .exe
# .mcp.json picks the folder with ${OS:-darwin}: Windows sets OS=Windows_NT, macOS leaves it unset.
set -eu
cd "$(dirname "$0")"
go vet ./...
go test ./...
tmp=$(mktemp -d)
mkdir -p bin/darwin bin/Windows_NT
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/darwin/technikolor-core-arm64 ./cmd/technikolor-core
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/darwin/technikolor-core-x86_64 ./cmd/technikolor-core
chmod 755 bin/darwin/technikolor-core bin/darwin/technikolor-core-arm64 bin/darwin/technikolor-core-x86_64
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/Windows_NT/technikolor-core.exe ./cmd/technikolor-core
# Same file without .exe: Windows resolves the extensionless .mcp.json path either literally or by adding .exe.
# Git stores identical files once, so this costs no repo space.
cp bin/Windows_NT/technikolor-core.exe bin/Windows_NT/technikolor-core
rm -rf "$tmp"
# ad-hoc sign both Mac builds (Apple silicon refuses unsigned code); not quarantined when installed by git, so no notarization needed
for f in bin/darwin/technikolor-core-arm64 bin/darwin/technikolor-core-x86_64; do
  codesign --force --sign - "$f"
  codesign --verify --verbose=1 "$f"
done
# every shipped file must stay under the plugin directory's 5 MiB limit
find bin -type f -size +5M -exec echo "TOO LARGE for the plugin directory: {}" \; -exec false {} +
ls -l bin/darwin bin/Windows_NT
