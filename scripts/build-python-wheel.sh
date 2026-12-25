#!/usr/bin/env bash
# Build a Python wheel bundling handyid.py and the compiled C shared library.
# Defaults to the host platform; set GOOS/GOARCH/LIB_PATH/PYTHON_PLATFORM_TAG
# to package a cross-built library (for example linux-arm64 from an amd64 runner).
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${VERSION:-1.0.0}"
VERSION="${VERSION#v}"
GO="${GO:-go}"
GOOS="${GOOS:-$("$GO" env GOOS)}"
GOARCH="${GOARCH:-$("$GO" env GOARCH)}"
case "$GOOS" in
  darwin) LIB_NAME="libhandyid.dylib" ;;
  linux) LIB_NAME="libhandyid.so" ;;
  windows) LIB_NAME="handyid.dll" ;;
  *) LIB_NAME="libhandyid.so" ;;
esac
LIB_PATH="${LIB_PATH:-dist/c/${GOOS}-${GOARCH}/${LIB_NAME}}"
if [ -z "${PYTHON_PLATFORM_TAG:-}" ]; then
  case "$GOOS-$GOARCH" in
    darwin-arm64) PYTHON_PLATFORM_TAG="macosx_11_0_arm64" ;;
    darwin-amd64) PYTHON_PLATFORM_TAG="macosx_10_15_x86_64" ;;
    linux-amd64) PYTHON_PLATFORM_TAG="manylinux_2_39_x86_64" ;;
    linux-arm64) PYTHON_PLATFORM_TAG="manylinux_2_39_aarch64" ;;
    windows-amd64) PYTHON_PLATFORM_TAG="win_amd64" ;;
    windows-arm64) PYTHON_PLATFORM_TAG="win_arm64" ;;
    *) PYTHON_PLATFORM_TAG="any" ;;
  esac
fi
PYTHON="${PYTHON:-}"
if [ -z "$PYTHON" ]; then
  if command -v python3 >/dev/null 2>&1; then PYTHON="python3"; else PYTHON="python"; fi
fi
"$PYTHON" scripts/build_python_wheel.py "$PWD" "$VERSION" "$PYTHON_PLATFORM_TAG" "$LIB_PATH" "$LIB_NAME"
