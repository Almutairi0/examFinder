#!/bin/sh
# Builds the examsFinder website into web/dist, ready for `npx wrangler dev`
# or `npx wrangler deploy` (see wrangler.jsonc at the repo root).
set -eu

cd "$(dirname "$0")/.."

rm -rf web/dist
mkdir -p web/dist

# The Go parser, compiled to WebAssembly.
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/dist/examsfinder.wasm ./cmd/wasm

# wasm_exec.js must come from the same Go version that built the .wasm file.
goroot="$(go env GOROOT)"
if [ -f "$goroot/lib/wasm/wasm_exec.js" ]; then
  cp "$goroot/lib/wasm/wasm_exec.js" web/dist/
else
  cp "$goroot/misc/wasm/wasm_exec.js" web/dist/ # Go 1.23 and older
fi

cp web/index.html web/app.js web/style.css web/_headers web/dist/

# Exams typed in by hand for pages of the PDF that are a picture (see README).
if [ -f web/extra-exams.json ]; then
  cp web/extra-exams.json web/dist/
fi

# Optional: ship the official schedule so it loads by default.
if [ -f web/schedule.pdf ]; then
  cp web/schedule.pdf web/dist/
fi

echo "Built web/dist:"
ls -l web/dist
