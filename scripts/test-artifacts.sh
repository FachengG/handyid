#!/usr/bin/env bash
# Build the npm package and Python wheel, install/extract each into a clean
# temporary directory outside the repository, and run smoke + golden-vector
# checks against the packaged artifacts (not the source tree).
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
VERSION="${VERSION:-1.0.9}"
VERSION="${VERSION#v}"
VECTORS="$ROOT/testdata/format_v1_vectors.json"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if [ ! -f "$ROOT/dist/wasm/handyid-js.wasm" ] || [ ! -f "$ROOT/dist/wasm/wasm_exec.js" ]; then
  echo "missing dist/wasm artifacts; run ./scripts/build-dist.sh first" >&2
  exit 1
fi

# --- npm package: pack, unpack into node_modules, import from outside repo ---
if command -v node >/dev/null 2>&1; then
  echo "==> npm package artifact smoke"
  VERSION="$VERSION" ./scripts/package-js.sh >/dev/null
  TGZ="$(ls dist/npm/handyid-*.tgz | head -1)"
  mkdir -p "$TMP/npm/node_modules/handyid"
  tar -xzf "$TGZ" -C "$TMP/npm/node_modules/handyid" --strip-components=1
  for expected in package.json handyid.mjs handyid.d.ts handyid-js.wasm wasm_exec.js; do
    if [ ! -f "$TMP/npm/node_modules/handyid/$expected" ]; then
      echo "npm package missing $expected" >&2
      exit 1
    fi
  done
  cat > "$TMP/npm/smoke.mjs" <<'JS'
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { loadHandyID } from "handyid";

const vectors = JSON.parse(await readFile(process.env.HANDYID_VECTORS, "utf8"));
const handyid = await loadHandyID();
for (const vector of vectors.vectors) {
  assert.equal(handyid.alphabet(vector.seed), vector.alphabet, `alphabet ${vector.name}`);
  for (const entry of vector.slots) {
    const slot = BigInt(entry.slot);
    assert.equal(handyid.encode(vector.seed, slot), entry.code, `${vector.name} ${slot}`);
    assert.equal(handyid.decode(vector.seed, entry.code), slot, `${vector.name} ${slot}`);
  }
}
const checksumCode = handyid.encodeWithFeatures("42", 42n, undefined, { checksum: true });
assert.equal(handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true }), 42n);
console.log("npm package artifact: ok");
JS
  (cd "$TMP/npm" && HANDYID_VECTORS="$VECTORS" node smoke.mjs)
else
  echo "==> npm package artifact (skipped: node not found)"
fi

# --- Python wheel: build, extract into clean dir, import outside repo ---
if command -v python3 >/dev/null 2>&1; then
  echo "==> Python wheel artifact smoke"
  VERSION="$VERSION" ./scripts/build-python-wheel.sh >/dev/null
  GOOS="$("${GO:-go}" env GOOS)"
  GOARCH="$("${GO:-go}" env GOARCH)"
  case "$GOOS-$GOARCH" in
    darwin-arm64) WHEEL_SUFFIX="_arm64.whl" ;;
    darwin-amd64|linux-amd64) WHEEL_SUFFIX="_x86_64.whl" ;;
    linux-arm64) WHEEL_SUFFIX="_aarch64.whl" ;;
    windows-amd64) WHEEL_SUFFIX="_win_amd64.whl" ;;
    windows-arm64) WHEEL_SUFFIX="_win_arm64.whl" ;;
    *) WHEEL_SUFFIX="$(uname -m).whl" ;;
  esac
  WHEEL="$(ls "$ROOT"/dist/python/handyid-"${VERSION}"-*"${WHEEL_SUFFIX}" 2>/dev/null | head -1 || true)"
  if [ -z "$WHEEL" ]; then
    echo "missing built Python wheel for version $VERSION and host $GOOS/$GOARCH (suffix $WHEEL_SUFFIX)" >&2
    exit 1
  fi
  mkdir -p "$TMP/py"
  python3 - "$WHEEL" "$TMP/py" <<'PY'
import sys, zipfile
with zipfile.ZipFile(sys.argv[1]) as z:
    z.extractall(sys.argv[2])
PY
  cat > "$TMP/py/smoke.py" <<'PY'
import json
import os
import sys

import handyid

with open(os.environ["HANDYID_VECTORS"], encoding="utf-8") as fh:
    vectors = json.load(fh)
for vector in vectors["vectors"]:
    h = handyid.HandyID(vector["seed"])
    assert h.alphabet() == vector["alphabet"], vector["name"]
    for entry in vector["slots"]:
        slot = int(entry["slot"])
        assert h.encode(slot) == entry["code"], (vector["name"], slot)
        assert h.decode(entry["code"]) == slot, (vector["name"], slot)
checksum = handyid.FeatureGenerator("42", checksum=True)
code = checksum.encode(42)
assert checksum.decode(code) == 42
print("Python wheel artifact: ok")
PY
  (cd "$TMP/py" && env -u HANDYID_LIBRARY PYTHONPATH="$TMP/py" HANDYID_VECTORS="$VECTORS" python3 smoke.py)
else
  echo "==> Python wheel artifact (skipped: python3 not found)"
fi

# --- Java jar artifact smoke when Java 22+ is available ---
JAVAC="$(command -v javac || true)"
JAVA="$(command -v java || true)"
if [ -n "$JAVAC" ] && [ -n "$JAVA" ] && [ -f "$ROOT/dist/java/handyid.jar" ]; then
  JAVAC_VERSION="$("$JAVAC" -version 2>&1 | awk '{print $2}')"
  JAVAC_MAJOR="${JAVAC_VERSION%%.*}"
  if [ "${JAVAC_MAJOR:-0}" -ge 22 ] 2>/dev/null; then
    echo "==> Java jar artifact smoke"
    GOOS="$("${GO:-go}" env GOOS)"
    GOARCH="$("${GO:-go}" env GOARCH)"
    case "$GOOS" in
      darwin) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.dylib" ;;
      linux) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.so" ;;
      windows) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/handyid.dll" ;;
      *) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.so" ;;
    esac
    if [ -f "$LIB" ]; then
      cat > "$TMP/JarSmoke.java" <<'JAVA'
import handyid.HandyID;

public final class JarSmoke {
    public static void main(String[] args) {
        String code = HandyID.encode("42", 1);
        if (!"y4PR".equals(code)) throw new AssertionError("encode: " + code);
        if (HandyID.decode("42", code) != 1) throw new AssertionError("decode");
        System.out.println("Java jar artifact: ok");
    }
}
JAVA
      "$JAVAC" -cp "$ROOT/dist/java/handyid.jar" -d "$TMP" "$TMP/JarSmoke.java"
      "$JAVA" --enable-native-access=ALL-UNNAMED -Dhandyid.library="$LIB" \
        -cp "$ROOT/dist/java/handyid.jar:$TMP" JarSmoke
    else
      echo "==> Java jar artifact (skipped: native library not found for $GOOS/$GOARCH)"
    fi
  else
    echo "==> Java jar artifact (skipped: JDK 22+ required)"
  fi
else
  echo "==> Java jar artifact (skipped: javac/java or dist/java/handyid.jar not available)"
fi

echo "==> artifact smoke tests passed"
