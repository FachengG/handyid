#!/usr/bin/env python3
"""Build a platform wheel bundling handyid.py and the compiled shared library."""
from __future__ import annotations

import base64
import hashlib
import sys
import zipfile
from pathlib import Path


def record_line(name: str, data: bytes) -> str:
    digest = base64.urlsafe_b64encode(hashlib.sha256(data).digest()).rstrip(b"=").decode("ascii")
    return f"{name},sha256={digest},{len(data)}"


def main() -> None:
    if len(sys.argv) != 6:
        raise SystemExit("usage: build_python_wheel.py ROOT VERSION PLATFORM_TAG LIB_PATH LIB_NAME")
    root = Path(sys.argv[1]).resolve()
    version = sys.argv[2].lstrip("v")
    platform_tag = sys.argv[3]
    lib_path = Path(sys.argv[4]).resolve()
    lib_name = sys.argv[5]
    if not lib_path.is_file():
        raise SystemExit(f"missing shared library: {lib_path}")
    module_source = root / "bindings" / "python" / "handyid.py"
    out_dir = root / "dist" / "python"
    out_dir.mkdir(parents=True, exist_ok=True)
    wheel_path = out_dir / f"handyid-{version}-py3-none-{platform_tag}.whl"
    dist_info = f"handyid-{version}.dist-info"
    files: dict[str, bytes] = {
        "handyid/__init__.py": module_source.read_bytes(),
        f"handyid/native/{lib_name}": lib_path.read_bytes(),
        f"{dist_info}/METADATA": (
            "Metadata-Version: 2.1\n"
            "Name: handyid\n"
            f"Version: {version}\n"
            "Summary: Short, unambiguous, human-friendly deterministic identifiers with optional checksum, readability, Structured Seeds, Ed25519 signatures and a Go-compiled native core\n"
            "Requires-Python: >=3.8\n"
            "License: MIT\n"
            "Keywords: id,identifier,short-id,human-friendly,handwriting,checksum,structured-seed,ed25519\n"
            "Project-URL: Homepage, https://github.com/FachengG/handyid\n"
            "Project-URL: Repository, https://github.com/FachengG/handyid\n"
            "Project-URL: Documentation, https://github.com/FachengG/handyid/blob/main/bindings/python/README.md\n"
            "Project-URL: Optional Features, https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md\n"
            "Description-Content-Type: text/markdown\n\n"
            + (root / "bindings" / "python" / "README.md").read_text(encoding="utf-8")
        ).encode("utf-8"),
        f"{dist_info}/WHEEL": (
            "Wheel-Version: 1.0\n"
            "Generator: handyid\n"
            "Root-Is-Purelib: false\n"
            f"Tag: py3-none-{platform_tag}\n"
        ).encode("ascii"),
        f"{dist_info}/LICENSE": (root / "LICENSE").read_bytes(),
    }
    records = [record_line(name, data) for name, data in files.items()]
    records.append(f"{dist_info}/RECORD,,")
    files[f"{dist_info}/RECORD"] = ("\n".join(records) + "\n").encode("utf-8")
    with zipfile.ZipFile(wheel_path, "w", compression=zipfile.ZIP_DEFLATED) as wheel:
        for name, data in files.items():
            wheel.writestr(name, data)
    print(f"==> python wheel: {wheel_path}")


if __name__ == "__main__":
    main()
