#!/usr/bin/env python3
"""Check that repository-relative paths quoted in AI docs actually exist."""

from __future__ import annotations

import os
import re
import subprocess
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
SCAN = [
    "AGENT.MD",
    "README.md",
    os.path.join("docs", "README.md"),
    os.path.join("docs", "system_design.md"),
    os.path.join("deploy", "README.md"),
    os.path.join("deploy", "deploy.md"),
]
SCAN_DIRS = [
    "aiDoc",
    os.path.join(".cursor", "rules"),
    os.path.join("docs", "pkg"),
    os.path.join("docs", "config"),
]
SKIP_FILES = {
    os.path.join("aiDoc", "examples", "backend", "dependency-inversion-example.md"),
}
SKIP_DIR_PREFIXES = (
    os.path.join("aiDoc", "memory") + os.sep,
)
ROOT_PREFIXES = (
    "cmd/",
    "config/",
    "internal/",
    "pkg/",
    "migrations/",
    "frontend/",
    "deploy/",
    "nginx/",
    "docs/",
    "aiDoc/",
    "scripts/",
    "test/",
    "static/",
    ".cursor/",
    ".github/",
)
ROOT_FILES = {
    "AGENT.MD",
    "README.md",
    "Makefile",
    "go.mod",
    "go.sum",
}
BACKTICK = re.compile(r"`([^`]+)`")
SKIP_TOKEN = re.compile(r"[\s*|<>{}]|://|\.\.\.|\$")
GO_IDENT = re.compile(r"\.[A-Z][A-Za-z0-9]*$")


def iter_files() -> list[str]:
    files = [os.path.join(ROOT, name) for name in SCAN if os.path.isfile(os.path.join(ROOT, name))]
    for directory in SCAN_DIRS:
        base = os.path.join(ROOT, directory)
        if not os.path.isdir(base):
            continue
        for dirpath, dirnames, filenames in os.walk(base):
            dirnames[:] = [name for name in dirnames if name not in {".git", "node_modules"}]
            for name in filenames:
                if name.endswith((".md", ".mdc")):
                    files.append(os.path.join(dirpath, name))
    return files


def ignored(rel: str) -> bool:
    try:
        result = subprocess.run(
            ["git", "check-ignore", "-q", rel],
            cwd=ROOT,
            check=False,
        )
    except OSError:
        return False
    return result.returncode == 0


def candidate(token: str) -> str | None:
    text = token.strip().rstrip(".,;:)")
    if not text or SKIP_TOKEN.search(text):
        return None
    if text in ROOT_FILES:
        return text
    if GO_IDENT.search(text):
        return None
    if text.startswith(ROOT_PREFIXES):
        return text.rstrip("/")
    return None


def main() -> int:
    missing: list[str] = []
    checked = 0
    for path in iter_files():
        rel_file = os.path.relpath(path, ROOT)
        if rel_file in SKIP_FILES or rel_file.startswith(SKIP_DIR_PREFIXES):
            continue
        with open(path, encoding="utf-8") as handle:
            content = handle.read()
        for match in BACKTICK.finditer(content):
            rel = candidate(match.group(1))
            if rel is None:
                continue
            checked += 1
            target = os.path.join(ROOT, rel)
            if os.path.exists(target) or ignored(rel):
                continue
            missing.append(f"{rel_file}: `{rel}`")
    if missing:
        print("missing documentation paths:")
        for item in missing:
            print(f"  {item}")
        return 1
    print(f"checked {checked} documentation paths")
    return 0


if __name__ == "__main__":
    sys.exit(main())
