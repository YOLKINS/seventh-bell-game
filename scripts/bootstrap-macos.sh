#!/bin/bash
# All toolchains and modules stay within .tools.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -sm)" == "Darwin arm64" ]] || { echo "macOS arm64 required"; exit 1; }
xcrun --find clang >/dev/null
mkdir -p .tools
cd .tools
download() {
    local url="$1" artifact="$2" expected="$3"
    if [[ ! -f "$artifact" ]]; then
        curl --fail --location --retry 3 --output "$artifact.part" "$url"
        echo "$expected  $artifact.part" | shasum -a 256 -c -
        mv "$artifact.part" "$artifact"
    fi
    echo "$expected  $artifact" | shasum -a 256 -c -
}
base="https://github.com/godotengine/godot/releases/download/4.8-stable"
download https://go.dev/dl/go1.27.5.darwin-arm64.tar.gz go.tgz fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0
download "$base/Godot_v4.8-stable_macos.arm64.zip" godot.zip dfeed8673bc0795672fd895cec7ec0b0a7fe11185b1bff75cfe9883af6f1868a
download "$base/Godot_v4.8-stable_export_templates.tpz" export.tpz b8469c093e25fab3b78c8e3e12474cd962550116ba363eac7bb83adc9c730c78
if [[ ! -x go/bin/go ]]; then tar -xzf go.tgz; fi
if [[ ! -x Godot.app/Contents/MacOS/Godot ]]; then ditto -xk godot.zip .; fi
if [[ ! -f templates/macos.zip ]]; then unzip -oq export.tpz 'templates/macos*'; fi
cd ..
. scripts/env.sh
go version | grep -F 'go1.27.5 darwin/arm64'
Godot --version | grep -F '4.8.stable'
go mod download
go mod verify
