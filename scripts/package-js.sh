#!/usr/bin/env bash
# Stage and pack the handyid npm package with the compiled WASM artifacts.
# Requires dist/wasm/handyid-js.wasm and dist/wasm/wasm_exec.js (run build-dist.sh first).
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${VERSION:-1.0.9}"
VERSION="${VERSION#v}"
STAGE="dist/npm/package"
rm -rf "$STAGE"
rm -f dist/npm/*.tgz
mkdir -p "$STAGE"
cp bindings/js/handyid.mjs bindings/js/handyid.d.ts bindings/js/handyid-validate.mjs bindings/js/handyid-validate.d.ts bindings/js/README.md bindings/js/README.zh-CN.md "$STAGE/"
cp dist/wasm/handyid-js.wasm dist/wasm/wasm_exec.js "$STAGE/"
cat > "$STAGE/package.json" <<JSON
{
  "name": "handyid",
  "version": "${VERSION}",
  "description": "Short, unambiguous, human-friendly deterministic identifiers with a Go-compiled WebAssembly core, optional checksum/readability, Structured Seeds, and Ed25519 signatures.",
  "keywords": ["id", "identifier", "short-id", "human-friendly", "handwriting", "wasm", "webassembly", "typescript", "checksum", "structured-seed", "ed25519"],
  "homepage": "https://github.com/FachengG/handyid#readme",
  "repository": {
    "type": "git",
    "url": "git+https://github.com/FachengG/handyid.git"
  },
  "license": "MIT",
  "author": "Facheng Guo",
  "type": "module",
  "main": "./handyid.mjs",
  "module": "./handyid.mjs",
  "types": "./handyid.d.ts",
  "exports": {
    ".": {
      "types": "./handyid.d.ts",
      "import": "./handyid.mjs",
      "default": "./handyid.mjs"
    },
    "./validate": {
      "types": "./handyid-validate.d.ts",
      "import": "./handyid-validate.mjs",
      "default": "./handyid-validate.mjs"
    }
  },
  "files": [
    "handyid.mjs",
    "handyid.d.ts",
    "handyid-validate.mjs",
    "handyid-validate.d.ts",
    "handyid-js.wasm",
    "wasm_exec.js",
    "README.md",
    "README.zh-CN.md"
  ],
  "engines": {
    "node": ">=18"
  },
  "sideEffects": false
}
JSON
if command -v npm >/dev/null 2>&1; then
  (cd dist/npm && npm pack ./package --pack-destination .)
else
  (cd dist/npm && tar -czf "handyid-${VERSION}.tgz" package)
fi
echo "==> npm package: $(ls dist/npm/*.tgz)"
