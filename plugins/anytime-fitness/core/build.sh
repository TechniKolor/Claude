#!/bin/sh
# Builds the self-contained technikolor-core binaries that ship in the plugin.
# Needs Go (https://go.dev/dl) and, for the universal Mac binary, macOS `lipo`.
#   bin/darwin/technikolor-core          macOS universal (Apple silicon + Intel)
#   bin/Windows_NT/technikolor-core.exe  Windows x64 (also runs on Windows on Arm), plus an identical copy without .exe
# .mcp.json picks the folder with ${OS:-darwin}: Windows sets OS=Windows_NT, macOS leaves it unset.
set -eu
cd "$(dirname "$0")"
go vet ./...
go test ./...
tmp=$(mktemp -d)
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$tmp/arm64" ./cmd/technikolor-core
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$tmp/amd64" ./cmd/technikolor-core
mkdir -p bin/darwin bin/Windows_NT
lipo -create -output bin/darwin/technikolor-core "$tmp/arm64" "$tmp/amd64"
chmod 755 bin/darwin/technikolor-core
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/Windows_NT/technikolor-core.exe ./cmd/technikolor-core
# Same file without .exe: Windows resolves the extensionless .mcp.json path either literally or by adding .exe.
# Git stores identical files once, so this costs no repo space.
cp bin/Windows_NT/technikolor-core.exe bin/Windows_NT/technikolor-core
rm -rf "$tmp"
# ad-hoc sign both slices (Apple silicon refuses unsigned code); not quarantined when installed by git, so no notarization needed
codesign --force --sign - bin/darwin/technikolor-core
codesign --verify --verbose=1 bin/darwin/technikolor-core
ls -l bin/darwin bin/Windows_NT
