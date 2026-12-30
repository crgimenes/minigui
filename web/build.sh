#!/bin/sh
# Builds the project page into _site: the HTML, the README images and the
# scenes of cmd/minigui-shots compiled to WebAssembly.
set -eu
cd "$(dirname "$0")/.."

rm -rf _site
mkdir _site
cp -R imgs _site/imgs
cp web/index.html _site/

# Browsers keep an old module past a deploy; the commit in the URL forces a new one.
build=$(git rev-parse --short=8 HEAD)
sed "s/@BUILD@/$build/g" web/play.html >_site/play.html

GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o _site/minigui.wasm ./cmd/minigui-shots
# The glue has to match the toolchain that built the module.
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" _site/
