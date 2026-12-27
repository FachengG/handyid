#!/usr/bin/env python3
"""Assemble clearly named per-language/per-platform zip assets for a release.

Usage: package_release.py ARTIFACTS_DIR OUTPUT_DIR VERSION

ARTIFACTS_DIR contains downloaded GitHub Actions artifacts; OUTPUT_DIR receives
one zip per language/platform plus SHA256SUMS and BUILD-INFO.txt.
"""
from __future__ import annotations

import hashlib
import shutil
import sys
import tempfile
import zipfile
from pathlib import Path

FORMAT_FACTS = (
    "handyid format v1\n"
    "Default alphabet: 3457DFHJPRTaefhjnrty (20 chars, case-sensitive)\n"
    "Default code length: 4..12; custom alphabets and length bounds are supported.\n"
    "Optional features (off by default): checksum/Enhanced, readability, corrections,\n"
    "local profiles, Structured Seeds, and optional Ed25519 signatures.\n"
    "Docs: https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md\n"
)


def find_one(root: Path, name: str, component: str | None = None) -> Path | None:
    matches = sorted(p for p in root.rglob(name) if p.is_file())
    if component is not None:
        matches = [p for p in matches if component in p.parts]
    return matches[0] if matches else None


def write_zip(out_path: Path, entries: list[tuple[str, Path | bytes]]) -> None:
    with zipfile.ZipFile(out_path, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        for arcname, source in entries:
            if isinstance(source, bytes):
                archive.writestr(arcname, source)
            else:
                archive.write(source, arcname)


def readme_bytes(title: str, usage: str) -> bytes:
    return (f"{title}\n{'=' * len(title)}\n\n{usage}\n\n{FORMAT_FACTS}").encode("utf-8")


REPO_ROOT = Path(__file__).resolve().parent.parent


def repo_doc(rel: str, title: str, usage: str) -> Path | bytes:
    path = REPO_ROOT / rel
    return path if path.is_file() else readme_bytes(title, usage)


def main() -> None:
    if len(sys.argv) != 4:
        raise SystemExit("usage: package_release.py ARTIFACTS_DIR OUTPUT_DIR VERSION")
    artifacts = Path(sys.argv[1]).resolve()
    output = Path(sys.argv[2]).resolve()
    version = sys.argv[3].lstrip("v")
    if not artifacts.is_dir():
        raise SystemExit(f"missing artifacts directory: {artifacts}")
    if output.exists():
        shutil.rmtree(output)
    output.mkdir(parents=True)

    created: list[Path] = []

    # CLI binaries: discover every built target from the artifacts and create
    # one zip per platform. BUILD-INFO records the expected target matrix; fail
    # if any reported target is missing rather than silently shipping a partial
    # CLI matrix.
    cli_binaries: dict[str, Path] = {}
    for binary in sorted(p for p in artifacts.rglob("handyid-*") if p.is_file() and "cli" in p.parts):
        stem_name = binary.name[:-4] if binary.name.endswith(".exe") else binary.name
        if not stem_name.startswith("handyid-"):
            continue
        platform = stem_name[len("handyid-"):]
        cli_binaries.setdefault(platform, binary)

    build_info = next((p for p in sorted(artifacts.rglob("BUILD-INFO.txt")) if p.is_file()), None)
    expected_cli: list[str] = []
    if build_info is not None:
        for line in build_info.read_text(encoding="utf-8").splitlines():
            if line.startswith("cli_targets:"):
                for target in line.split(":", 1)[1].split():
                    if "/" in target:
                        expected_cli.append(target.replace("/", "-"))
                break
    if expected_cli:
        missing = sorted(set(expected_cli) - set(cli_binaries))
        if missing:
            raise SystemExit(f"missing expected CLI binaries for platforms: {', '.join(missing)}")
    if not cli_binaries:
        raise SystemExit("no CLI binaries found in artifacts")
    for platform in sorted(cli_binaries):
        binary = cli_binaries[platform]
        stem = f"handyid-cli-{version}-{platform}"
        package = output / f"{stem}.zip"
        write_zip(package, [
            (f"{stem}/{binary.name}", binary),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid CLI {version} ({platform})",
                f"Run ./{binary.name} encode -seed 42 -slot 1\n"
                "Subcommands: encode, decode, validate, suggest-corrections, seed, alphabet, normalize, version, help.\n"
                "Optional flags: -enhanced, -checksum, -readability, -structured-seed, -profile-file/-key-id, -signature-public-key, -producer-key/-producer-signature-length/-producer-signature-placement.\n"
                "Basic flag subset: -alphabet, -min-length, -max-length, -trim. Use '<command> -h' for flags.",
            )),
            (f"{stem}/README.md", repo_doc("bindings/cli/README.md",
                f"handyid CLI {version} ({platform})", "See README.txt for quick usage.")),
            (f"{stem}/README.zh-CN.md", repo_doc("bindings/cli/README.zh-CN.md",
                f"handyid CLI {version} ({platform})", "See README.txt for quick usage.")),
        ])
        created.append(package)

    # C shared libraries + header: one zip per platform.
    c_platforms = [
        ("darwin-arm64", "libhandyid.dylib"),
        ("darwin-amd64", "libhandyid.dylib"),
        ("linux-amd64", "libhandyid.so"),
        ("linux-arm64", "libhandyid.so"),
        ("windows-amd64", "handyid.dll"),
    ]
    header = find_one(artifacts, "handyid.h")
    if header is None:
        print("warning: missing handyid.h", file=sys.stderr)
    for platform, libname in c_platforms:
        library = find_one(artifacts, libname, platform)
        if library is None:
            print(f"warning: missing C library {platform}/{libname}", file=sys.stderr)
            continue
        stem = f"handyid-c-{version}-{platform}"
        package = output / f"{stem}.zip"
        entries: list[tuple[str, Path | bytes]] = [
            (f"{stem}/lib/{libname}", library),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid C library {version} ({platform})",
                f"Link against lib/{libname} and include include/handyid.h.",
            )),
        ]
        if header is not None:
            entries.append((f"{stem}/include/handyid.h", header))
        entries.append((f"{stem}/README.md", repo_doc("bindings/c/README.md",
            f"handyid C library {version} ({platform})", "Link against lib/ and include include/handyid.h.")))
        entries.append((f"{stem}/README.zh-CN.md", repo_doc("bindings/c/README.zh-CN.md",
            f"handyid C library {version} ({platform})", "Link against lib/ and include include/handyid.h.")))
        example = REPO_ROOT / "bindings" / "c" / "example.c"
        if example.is_file():
            entries.append((f"{stem}/example.c", example))
        write_zip(package, entries)
        created.append(package)

    # Java jar.
    jar = find_one(artifacts, "handyid.jar")
    if jar is not None:
        stem = f"handyid-java-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [
            (f"{stem}/handyid.jar", jar),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid Java {version}",
                "Requires JDK 22+. Put handyid.jar on the classpath and provide the "
                "platform C shared library via HANDYID_LIBRARY or -Dhandyid.library.",
            )),
            (f"{stem}/README.md", repo_doc("bindings/java/README.md",
                f"handyid Java {version}", "Requires JDK 22+ and the platform C shared library.")),
            (f"{stem}/README.zh-CN.md", repo_doc("bindings/java/README.zh-CN.md",
                f"handyid Java {version}", "Requires JDK 22+ and the platform C shared library.")),
        ])
        created.append(package)
    else:
        print("warning: missing handyid.jar", file=sys.stderr)

    # JavaScript/TypeScript + WASM bundle (package directory is npm-installable).
    js_files = ["handyid.mjs", "handyid.d.ts", "handyid-js.wasm", "wasm_exec.js", "package.json", "README.md", "README.zh-CN.md"]
    js_dir = None
    mjs = find_one(artifacts, "handyid.mjs")
    if mjs is not None:
        candidate = mjs.parent
        if all((candidate / name).is_file() for name in js_files):
            js_dir = candidate
    if js_dir is None:
        collected: dict[str, Path] = {}
        for name in js_files:
            path = find_one(artifacts, name)
            if path is not None:
                collected[name] = path
        if len(collected) == len(js_files):
            temp = Path(tempfile.mkdtemp())
            for name, path in collected.items():
                shutil.copy2(path, temp / name)
            js_dir = temp
    if js_dir is not None:
        stem = f"handyid-js-wasm-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [(f"{stem}/{name}", js_dir / name) for name in js_files])
        created.append(package)
    else:
        print("warning: missing JS/WASM package files", file=sys.stderr)

    # WASI CLI webassembly.
    wasi = find_one(artifacts, "handyid-wasi.wasm")
    if wasi is not None:
        stem = f"handyid-wasi-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [
            (f"{stem}/handyid-wasi.wasm", wasi),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid WASI CLI {version}",
                "Run with a WASI preview 1 runtime, e.g.\n"
                "  wasmtime handyid-wasi.wasm encode -seed 42 -slot 1",
            )),
            (f"{stem}/README.md", repo_doc("bindings/wasi/README.md",
                f"handyid WASI CLI {version}", "Run with a WASI preview 1 runtime.")),
            (f"{stem}/README.zh-CN.md", repo_doc("bindings/wasi/README.zh-CN.md",
                f"handyid WASI CLI {version}", "Run with a WASI preview 1 runtime.")),
        ])
        created.append(package)
    else:
        print("warning: missing handyid-wasi.wasm", file=sys.stderr)

    # Python wheels: one zip per platform/wheel.
    wheels = sorted(p for p in artifacts.rglob("handyid-*.whl") if p.is_file())
    for wheel in wheels:
        tag = wheel.stem.split("-py3-none-", 1)[-1]
        stem = f"handyid-python-{version}-{tag}"
        package = output / f"{stem}.zip"
        entries: list[tuple[str, Path | bytes]] = [
            (f"{stem}/{wheel.name}", wheel),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid Python {version} ({tag})",
                f"Install with: pip install {wheel.name}\n"
                "The wheel bundles the platform native library; no compiler is needed.",
            )),
        ]
        python_readme = Path(__file__).resolve().parent.parent / "bindings" / "python" / "README.md"
        if python_readme.is_file():
            entries.append((f"{stem}/README.md", python_readme))
        python_readme_zh = python_readme.with_name("README.zh-CN.md")
        if python_readme_zh.is_file():
            entries.append((f"{stem}/README.zh-CN.md", python_readme_zh))
        write_zip(package, entries)
        created.append(package)

    # npm tarball, wrapped in a clearly named zip as well.
    tarball = find_one(artifacts, f"handyid-{version}.tgz")
    if tarball is not None:
        stem = f"handyid-npm-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [
            (f"{stem}/{tarball.name}", tarball),
            (f"{stem}/README.txt", readme_bytes(
                f"handyid npm package {version}",
                f"Install with: npm install ./{tarball.name}",
            )),
            (f"{stem}/README.md", repo_doc("bindings/js/README.md",
                f"handyid npm package {version}", f"Install with: npm install ./{tarball.name}")),
            (f"{stem}/README.zh-CN.md", repo_doc("bindings/js/README.zh-CN.md",
                f"handyid npm package {version}", f"Install with: npm install ./{tarball.name}")),
        ])
        created.append(package)
    else:
        print(f"warning: missing handyid-{version}.tgz", file=sys.stderr)

    # C++ header-only wrapper package (includes C header and example).
    cpp_files = {
        "cpp/handyid.hpp": REPO_ROOT / "bindings" / "cpp" / "handyid.hpp",
        "c/handyid.h": REPO_ROOT / "bindings" / "c" / "handyid.h",
        "example.cpp": REPO_ROOT / "bindings" / "cpp" / "example.cpp",
        "README.md": REPO_ROOT / "bindings" / "cpp" / "README.md",
        "README.zh-CN.md": REPO_ROOT / "bindings" / "cpp" / "README.zh-CN.md",
    }
    if all(path.is_file() for path in cpp_files.values()):
        stem = f"handyid-cpp-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [(f"{stem}/{name}", path) for name, path in cpp_files.items()])
        created.append(package)

    # C# source package (P/Invoke wrapper + tests + README).
    csharp_files = {
        "src/HandyID.cs": REPO_ROOT / "bindings" / "csharp" / "src" / "HandyID.cs",
        "src/HandyId.csproj": REPO_ROOT / "bindings" / "csharp" / "src" / "HandyId.csproj",
        "tests/HandyId.Tests.csproj": REPO_ROOT / "bindings" / "csharp" / "tests" / "HandyId.Tests.csproj",
        "tests/Program.cs": REPO_ROOT / "bindings" / "csharp" / "tests" / "Program.cs",
        "README.md": REPO_ROOT / "bindings" / "csharp" / "README.md",
        "README.zh-CN.md": REPO_ROOT / "bindings" / "csharp" / "README.zh-CN.md",
    }
    if all(path.is_file() for path in csharp_files.values()):
        stem = f"handyid-csharp-{version}"
        package = output / f"{stem}.zip"
        write_zip(package, [(f"{stem}/{name}", path) for name, path in csharp_files.items()])
        created.append(package)

    # Checksums and build metadata.
    sums_lines = []
    for path in sorted(created):
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        sums_lines.append(f"{digest}  {path.name}")
    (output / "SHA256SUMS").write_text("\n".join(sums_lines) + "\n", encoding="utf-8")
    (output / "BUILD-INFO.txt").write_text(
        f"name: handyid\nformat_version: 1\nversion: {version}\n"
        "base_alphabet: 3457DFHJPRTaefhjnrty\n"
        "default_length: 4..12\n"
        "optional_features: checksum, readability, corrections, profiles, structured-seed, ed25519, short-signature (off by default)\n"
        f"cli_platforms: {','.join(sorted(cli_binaries))}\n"
        "packages: cli, c, java, js-wasm, wasi, python, npm (each in its own zip)\n",
        encoding="utf-8",
    )
    print(f"==> packaged {len(created)} zip assets into {output}")


if __name__ == "__main__":
    main()
