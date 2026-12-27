#!/usr/bin/env bash
# Build every precompiled handyid artifact into dist/:
#   - native CLI binaries for a broad OS matrix with amd64/arm64 CPUs (darwin,
#     linux, windows, the BSDs, solaris/illumos/dragonfly; platforms that only
#     exist on amd64 use amd64)
#   - WebAssembly: js/wasm library (with wasm_exec.js) and wasip1/wasm CLI
#   - C shared library for the host platform (+ darwin/amd64 on Apple Silicon)
#   - build metadata and SHA256SUMS
#
# Requires: Go 1.21+ (latest stable recommended; WASI wasip1/wasm needs 1.21+;
# the library itself supports Go 1.14+), a C compiler for the host C shared
# library. No third-party Go or JS/Python dependencies.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
GO="${GO:-go}"
DIST="$ROOT/dist"
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
LDFLAGS="-s -w -X main.buildVersion=${VERSION}"

echo "==> handyid dist build (go $("$GO" version | awk '{print $3}'), version ${VERSION})"
rm -rf "$DIST"
mkdir -p "$DIST/cli" "$DIST/wasm" "$DIST/c"

DEFAULT_CLI_TARGETS="darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64 freebsd/amd64 freebsd/arm64 openbsd/amd64 openbsd/arm64 netbsd/amd64 netbsd/arm64 solaris/amd64 illumos/amd64 dragonfly/amd64"
CLI_TARGETS="${CLI_TARGETS:-$DEFAULT_CLI_TARGETS}"
for target in $CLI_TARGETS; do
  os="${target%/*}"
  arch="${target#*/}"
  ext=""
  if [ "$os" = "windows" ]; then
    ext=".exe"
  fi
  out="$DIST/cli/handyid-${os}-${arch}${ext}"
  echo "    cli ${os}/${arch}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    "$GO" build -trimpath -ldflags "$LDFLAGS" -o "$out" ./cmd/handyid
done

echo "==> WebAssembly js/wasm"
CGO_ENABLED=0 GOOS=js GOARCH=wasm \
  "$GO" build -trimpath -ldflags "$LDFLAGS" -o "$DIST/wasm/handyid-js.wasm" ./wasm
GOROOT="$("$GO" env GOROOT)"
cp "$GOROOT/lib/wasm/wasm_exec.js" "$DIST/wasm/wasm_exec.js"

echo "==> WebAssembly wasip1/wasm"
CGO_ENABLED=0 GOOS=wasip1 GOARCH=wasm \
  "$GO" build -trimpath -ldflags "$LDFLAGS" -o "$DIST/wasm/handyid-wasi.wasm" ./cmd/handyid

build_shared() {
  goos="$1"
  goarch="$2"
  cc="${3:-}"
  dir="$DIST/c/${goos}-${goarch}"
  case "$goos" in
    darwin) libname="libhandyid.dylib" ;;
    linux) libname="libhandyid.so" ;;
    windows) libname="handyid.dll" ;;
    *) libname="libhandyid.so" ;;
  esac
  mkdir -p "$dir"
  if [ -n "$cc" ]; then
    if CGO_ENABLED=1 GOOS="$goos" GOARCH="$goarch" CC="$cc" \
      "$GO" build -buildmode=c-shared -trimpath -ldflags "$LDFLAGS" -o "$dir/$libname" ./cmd/cshared; then
      built=1
    else
      built=0
    fi
  else
    if CGO_ENABLED=1 GOOS="$goos" GOARCH="$goarch" \
      "$GO" build -buildmode=c-shared -trimpath -ldflags "$LDFLAGS" -o "$dir/$libname" ./cmd/cshared; then
      built=1
    else
      built=0
    fi
  fi
  if [ "$built" != "1" ]; then
    rmdir "$dir" 2>/dev/null || true
    echo "    ! skipped c-shared ${goos}/${goarch}" >&2
    return 1
  fi
  echo "    c-shared ${goos}/${goarch} -> dist/c/${goos}-${goarch}/${libname}"
  if [ "$goos" = "darwin" ] && command -v install_name_tool >/dev/null 2>&1; then
    # Use @rpath so C/C++ binaries can link with -L.../-lhandyid plus -rpath.
    install_name_tool -id "@rpath/${libname}" "$dir/$libname"
  fi
  if [ -f "$dir/libhandyid.h" ]; then
    rm -f "$dir/libhandyid.h"
  elif [ -f "$dir/handyid.h" ]; then
    rm -f "$dir/handyid.h"
  fi
  return 0
}

HOST_OS="$("$GO" env GOOS)"
HOST_ARCH="$("$GO" env GOARCH)"
echo "==> C shared library (host ${HOST_OS}/${HOST_ARCH})"
if ! build_shared "$HOST_OS" "$HOST_ARCH"; then
  echo "error: failed to build host C shared library" >&2
  exit 1
fi
if [ "$HOST_OS" = "darwin" ] && [ "$HOST_ARCH" = "arm64" ] && command -v clang >/dev/null 2>&1; then
  # Try to also provide an x86_64 slice for Apple Silicon machines.
  build_shared darwin amd64 "clang -arch x86_64" || true
fi
# Publish the maintained, const-correct C/C++ header alongside the library.
# cgo generates a raw header with non-const char* parameters; this canonical
# header matches the exported ABI and is C++-friendly.
cp "$ROOT/bindings/c/handyid.h" "$DIST/c/handyid.h"

if command -v javac >/dev/null 2>&1 && command -v jar >/dev/null 2>&1; then
  echo "==> Java jar"
  JAVA_CLASSES="$DIST/java/classes"
  mkdir -p "$JAVA_CLASSES"
  if javac --release 22 -d "$JAVA_CLASSES" bindings/java/src/handyid/HandyID.java; then
    jar cf "$DIST/java/handyid.jar" -C "$JAVA_CLASSES" handyid
    rm -rf "$JAVA_CLASSES"
    echo "    dist/java/handyid.jar"
  else
    rm -rf "$DIST/java"
    echo "    ! skipped Java jar (javac does not support --release 22)" >&2
  fi
fi

{
  echo "name: handyid"
  echo "format_version: 1"
  echo "optional_features: checksum, readability, corrections, profiles, structured-seed, ed25519 (off by default)"
  echo "build_version: ${VERSION}"
  echo "go_version: $("$GO" env GOVERSION)"
  echo "cli_targets: ${CLI_TARGETS}"
  echo "wasm: js/wasm (handyid-js.wasm + wasm_exec.js), wasip1/wasm (handyid-wasi.wasm)"
} > "$DIST/BUILD-INFO.txt"

echo "==> SHA256SUMS"
(
  cd "$DIST"
  find . -type f ! -name SHA256SUMS -print | LC_ALL=C sort | while IFS= read -r file; do
    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum "$file"
    else
      shasum -a 256 "$file"
    fi
  done > SHA256SUMS
)

echo "==> done: $DIST"
