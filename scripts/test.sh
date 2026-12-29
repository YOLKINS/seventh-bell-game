#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/env.sh
mkdir -p build/logs build/traces
go mod verify
go vet -tags libsqlite3 ./...
go test -count=1 -race -tags libsqlite3 ./...
SB_TRACES="$PWD/build/traces" go test -count=1 -tags libsqlite3 -run '^TestEveryPair$' ./internal/game
SB_TRACES="$PWD/build/traces" go test -count=1 -tags libsqlite3 -run '^TestDurableRoutes$' -timeout=6m ./internal/party
go build -buildvcs=false -trimpath -tags libsqlite3 -o build/bell-core ./cmd/bell
check_godot() {
    local name="$1" file="$PWD/build/logs/$1.txt"
    shift
    Godot --headless --path client --log-file "$PWD/build/logs/$name.log" "$@" >"$file" 2>&1 || { tail -40 "$file"; exit 1; }
    if grep -E '(SCRIPT ERROR|ERROR:|Parse Error|DUO FAILED|ObjectDB instances were leaked)' "$file"; then exit 1; fi
}
check_godot import --import
check_godot world --script res://world/smoke.gd
if [[ $# -eq 0 ]]; then set -- YI0 DG3 LS2 SM1; fi
check_godot duo --script res://tests/duo.gd -- "$@"
grep -E '^(NIGHT|LAN|LOCAL) OK' build/logs/duo.txt
[[ "$(grep -c '^NIGHT OK ' build/logs/duo.txt)" -eq "$#" ]]
while read -r tag file; do
    if [[ "$tag" == REPLAY ]]; then build/bell-core -replay -db "$file"; fi
done <build/logs/duo.txt
[[ "$(grep -c '^REPLAY ' build/logs/duo.txt)" -eq "$#" ]]
