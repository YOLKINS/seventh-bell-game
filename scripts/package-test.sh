#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/env.sh
root="$PWD"
stage="$(mktemp -d "$PWD/build/verify.XXXXXX")"
ditto -x -k "${1:-dist/SeventhBell.zip}" "$stage"
bundle="$stage/SeventhBell.app"
codesign --verify --deep --strict "$bundle"
bin="$bundle/Contents/MacOS"
for f in "$bin/SeventhBell" "$bin/bell-core"; do
    [[ $(lipo -archs "$f") == "arm64" ]]
done
# Check the packaged runtime, then close the game via its own quit
# handler. A forced --quit-after would interrupt the looping audio.
mkdir -p "$stage/home" "$stage/empty" "$stage/build"
export TMPDIR="$stage/" HOME="$stage/home" CFFIXED_USER_HOME="$stage/home"
"$bin/SeventhBell" --headless --version >"$stage/native" 2>&1
grep -Fq '4.8.stable' "$stage/native"
# Run the original .pck through the matching engine. In editor mode
# link.gd looks for ../build/bell-core relative to this empty directory.
cp "$bin/bell-core" "$stage/build/bell-core"
cd "$stage/empty"
Godot --headless --audio-driver Dummy --main-pack "$bundle/Contents/Resources/SeventhBell.pck" \
    --log-file "$stage/test.log" --script "$root/scripts/check_pack.gd" --quit-after 1100 \
    >"$stage/result" 2>&1 || { head -30 "$stage/result"; exit 1; }
cat "$stage/result"
grep -q 'PACKAGE OK' "$stage/result"
if grep -E 'SCRIPT ERROR|ERROR:|Parse Error' "$stage/native" "$stage/result"; then exit 1; fi
