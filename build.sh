#!/bin/sh
# Builds retromc with the bots: expects a retromc checkout next to this one (../retromc), or its path in RETROMC.
# The binary lands in the retromc checkout as retromc-bots.
set -e
here=$(cd "$(dirname "$0")" && pwd)
retromc=${RETROMC:-$here/../retromc}
retromc=$(cd "$retromc" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
printf 'go 1.25.0\n\nuse (\n\t%s\n\t%s\n)\n' "$retromc" "$here" > "$work/go.work"
cd "$retromc"
GOWORK="$work/go.work" go build -tags bots \
	-ldflags "-X main.GitCommit=$(git rev-parse --short HEAD) -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
	-o retromc-bots .
echo "built $retromc/retromc-bots"
