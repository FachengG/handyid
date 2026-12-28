#!/usr/bin/env bash
# Run cross-language parity tests against the artifacts in dist/.
# Missing runtimes are skipped with a notice; any failing test exits non-zero.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
GO="${GO:-go}"
GOOS="$("$GO" env GOOS)"
GOARCH="$("$GO" env GOARCH)"
case "$GOOS" in
  darwin) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.dylib" ;;
  linux) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.so" ;;
  windows) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/handyid.dll" ;;
  *) LIB="$ROOT/dist/c/${GOOS}-${GOARCH}/libhandyid.so" ;;
esac
LIBDIR="$(dirname "$LIB")"
if [ ! -f "$LIB" ]; then
  echo "missing $LIB; run ./scripts/build-dist.sh first" >&2
  exit 1
fi
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if command -v python3 >/dev/null 2>&1; then
  echo "==> python"
  PYTHONPATH=bindings/python HANDYID_LIBRARY="$LIB" python3 bindings/python/test_handyid.py
else
  echo "==> python (skipped: python3 not found)"
fi

if command -v node >/dev/null 2>&1; then
  echo "==> javascript wasm"
  node bindings/js/test_handyid.mjs
  echo "==> javascript lite validator"
  node bindings/js/test_validate_lite.mjs
  echo "==> wasi wasm cli"
  node bindings/js/test_wasi.mjs
  if command -v npx >/dev/null 2>&1; then
    echo "==> typescript typecheck"
    npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
    echo "==> typescript example"
    NODE_MAJOR="$(node --version | sed 's/^v//' | cut -d. -f1)"
    NODE_MINOR="$(node --version | sed 's/^v//' | cut -d. -f2)"
    if [ "$NODE_MAJOR" -gt 22 ] || { [ "$NODE_MAJOR" -eq 22 ] && [ "$NODE_MINOR" -ge 18 ]; }; then
      node bindings/js/example.ts
    else
      echo "    (skipped: Node 22.18+ required for direct TypeScript execution)"
    fi
  fi
else
  echo "==> javascript (skipped: node not found)"
fi

if command -v cc >/dev/null 2>&1; then
  echo "==> c"
  cc bindings/c/example.c -Ibindings/c -L"$LIBDIR" -lhandyid \
    -Wl,-rpath,"$LIBDIR" -o "$TMP/handyid-c-example"
  "$TMP/handyid-c-example"
else
  echo "==> c (skipped: cc not found)"
fi

CXX_BIN="$(command -v c++ || command -v clang++ || true)"
if [ -n "$CXX_BIN" ]; then
  echo "==> c++"
  "$CXX_BIN" -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
    bindings/cpp/test_vectors.cpp -L"$LIBDIR" -lhandyid \
    -Wl,-rpath,"$LIBDIR" -o "$TMP/handyid-cpp-test"
  "$TMP/handyid-cpp-test"
  "$CXX_BIN" -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
    bindings/cpp/example.cpp -L"$LIBDIR" -lhandyid \
    -Wl,-rpath,"$LIBDIR" -o "$TMP/handyid-cpp-example"
  "$TMP/handyid-cpp-example"
else
  echo "==> c++ (skipped: c++ compiler not found)"
fi

if command -v javac >/dev/null 2>&1 && command -v java >/dev/null 2>&1; then
  JAVAC_VERSION="$(javac -version 2>&1 | awk '{print $2}')"
  JAVAC_MAJOR="${JAVAC_VERSION%%.*}"
  if [ "${JAVAC_MAJOR:-0}" -ge 22 ] 2>/dev/null; then
    echo "==> java"
    mkdir -p "$TMP/java"
    javac --release 22 -d "$TMP/java" \
      bindings/java/src/handyid/HandyID.java bindings/java/test/HandyIDTest.java
    HANDYID_LIBRARY="$LIB" java --enable-native-access=ALL-UNNAMED \
      -cp "$TMP/java" handyid.HandyIDTest
  else
    echo "==> java (skipped: JDK 22+ required for java.lang.foreign; found $JAVAC_VERSION)"
  fi
else
  echo "==> java (skipped: javac/java not found)"
fi

if command -v dotnet >/dev/null 2>&1; then
  echo "==> csharp"
  dotnet build bindings/csharp/tests/HandyId.Tests.csproj -c Release -o "$TMP/csharp" --nologo -v quiet
  cp "$LIB" "$TMP/csharp/"
  dotnet "$TMP/csharp/HandyId.Tests.dll"
else
  echo "==> csharp (skipped: dotnet not found)"
fi

echo "==> all available binding tests passed"
