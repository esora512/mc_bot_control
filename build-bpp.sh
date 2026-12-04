#!/bin/sh
# Builds the bots as a Betrock++ addon (bots.so): copy it into the server's addons folder.
# BPP: a Betrock++ checkout with addon API 7 (default ../betrockplusplus)
set -e
cd "$(dirname "$0")"
BPP=${BPP:-../betrockplusplus}
CGO_CFLAGS="-I$(cd "$BPP" && pwd)/include" go build -buildmode=c-shared -o bots.so ./bpp
rm -f bots.h
echo "built $(pwd)/bots.so"
