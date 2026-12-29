#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/env.sh
mkdir -p dist build/logs
stage="$(mktemp -d "$PWD/build/app.XXXXXX")"
app="$stage/SeventhBell.app"
python3 scripts/stage.py "$stage"
(cd "$stage" && go build -buildvcs=false -tags libsqlite3,packed -trimpath -ldflags="-s -w" -o bell-core ./cmd/bell)
godot_step() {
    local step="$1"
    shift
    local file="$PWD/build/logs/$step.txt"
    Godot --headless --path "$stage/client" --log-file "$PWD/build/logs/$step.log" "$@" >"$file" 2>&1 || { tail -50 "$file"; exit 1; }
    if grep -E 'ERROR:|Parse Error:|Failed to load script|Failed to export' "$file"; then exit 1; fi
}
godot_step materials --script "$PWD/scripts/release_materials.gd"
godot_step import --import
godot_step export --export-release macOS "$app"
bin="$app/Contents/MacOS"
exe="$bin/$(plutil -extract CFBundleExecutable raw "$app/Contents/Info.plist")"
# Keep the display name in Russian. Use a normalization-stable filename
# so codesign recognizes the app's executable and does not seal it as a helper.
if [[ "$exe" != "$bin/SeventhBell" ]]; then
    mv "$app/Contents/Resources/${exe##*/}.pck" "$app/Contents/Resources/SeventhBell.pck"
    mv "$exe" "$bin/SeventhBell"
    exe="$bin/SeventhBell"
    plutil -replace CFBundleExecutable -string SeventhBell "$app/Contents/Info.plist"
fi
if [[ "$(lipo -archs "$exe")" != "arm64" ]]; then
    lipo "$exe" -thin arm64 -output "$exe.thin"
    mv "$exe.thin" "$exe"
    chmod +x "$exe"
fi
install -m 755 "$stage/bell-core" "$bin/bell-core"
plutil -replace NSLocalNetworkUsageDescription -string 'Совместная игра с другим Mac в домашней сети.' "$app/Contents/Info.plist"
notices="$app/Contents/Resources/ThirdPartyNotices.txt"
godot_step notices --script "$PWD/scripts/notices.gd" -- "$notices"
for module in github.com/gorilla/websocket github.com/mattn/go-sqlite3; do
    printf '\n%s\n' "$module" >>"$notices"
    cat "$(go list -m -f '{{.Dir}}' "$module")/LICENSE" >>"$notices"
done
printf '\nGo\n' >>"$notices"
cat "$(go env GOROOT)/LICENSE" >>"$notices"
codesign --force --sign - "$bin/bell-core"
codesign --force --sign - "$app"
codesign --verify --strict --deep "$app"
python3 scripts/archive.py "$app" "$stage/SeventhBell.zip"
if [[ -d dist/SeventhBell.app ]]; then mv dist/SeventhBell.app "$stage/previous.app"; fi
mv "$app" "$stage/SeventhBell.zip" dist/
echo "$PWD/dist/SeventhBell.app"
