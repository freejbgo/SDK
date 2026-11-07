#!/usr/bin/env python3
"""Rewrite sdk-core _test.go hook assigns to set*ForTest helpers."""
from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "sdk-core"


def transform(content: str) -> str:
    lines = content.splitlines(keepends=True)
    out: list[str] = []
    i = 0
    while i < len(lines):
        line = lines[i]
        m = re.match(r"^(\s*)SessionURL = (.+)\s*$", line)
        if m and not line.strip().startswith("setSessionURLForTest"):
            indent, rest = m.group(1), m.group(2).rstrip()
            if rest.endswith(";"):
                rest = rest[:-1]
            out.append(f"{indent}setSessionURLForTest({rest})\n")
            i += 1
            continue
        m = re.match(r"^(\s*)bootstrapRoundTripper = ", line)
        if m:
            indent = m.group(1)
            rest = line[len(m.group(0)) :]
            if rest.strip().startswith("&"):
                block = [f"{indent}setBootstrapRoundTripperForTest({rest.lstrip()}"]
                if "{" not in rest:
                    # single line
                    block[0] = block[0].rstrip() + ")\n"
                    out.append(block[0])
                    i += 1
                    continue
                depth = rest.count("{") - rest.count("}")
                i += 1
                while i < len(lines) and depth > 0:
                    l = lines[i]
                    depth += l.count("{") - l.count("}")
                    if depth == 0 and l.strip() == "}":
                        block.append(l.rstrip("\n") + ")\n")
                    else:
                        block.append(l)
                    i += 1
                out.extend(block)
                continue
        m = re.match(r"^(\s*)tunnelDialContext = ", line)
        if m and "setTunnelDialContextForTest" not in line and "clearTunnelDialContextForTest" not in line:
            indent = m.group(1)
            rest = line[len(m.group(0)) :]
            if rest.strip() == "nil":
                out.append(f"{indent}clearTunnelDialContextForTest()\n")
                i += 1
                continue
            depth = rest.count("{") - rest.count("}")
            if depth == 0:
                out.append(f"{indent}setTunnelDialContextForTest({rest.rstrip()})\n")
                i += 1
                continue
            block = [f"{indent}setTunnelDialContextForTest({rest.lstrip()}"]
            i += 1
            while i < len(lines) and depth > 0:
                l = lines[i]
                depth += l.count("{") - l.count("}")
                if depth == 0 and l.strip() == "}":
                    block.append(l.rstrip("\n") + ")\n")
                else:
                    block.append(l)
                i += 1
            out.extend(block)
            continue
        m = re.match(r"^(\s*)bootstrapDialContext = ", line)
        if m and "setBootstrapDialContextForTest" not in line:
            indent = m.group(1)
            rest = line[len(m.group(0)) :]
            if rest.strip().startswith("func") or rest.strip().startswith("nil"):
                depth = rest.count("{") - rest.count("}")
                if depth == 0:
                    out.append(f"{indent}setBootstrapDialContextForTest({rest.rstrip()})\n")
                    i += 1
                    continue
                block = [f"{indent}setBootstrapDialContextForTest({rest.lstrip()}"]
                i += 1
                while i < len(lines) and depth > 0:
                    l = lines[i]
                    depth += l.count("{") - l.count("}")
                    if depth == 0 and l.strip() == "}":
                        block.append(l.rstrip("\n") + ")\n")
                    else:
                        block.append(l)
                    i += 1
                out.extend(block)
                continue
        if "t.Cleanup(func() { tunnelDialContext = nil })" in line:
            out.append(line.replace(
                "t.Cleanup(func() { tunnelDialContext = nil })",
                "t.Cleanup(clearTunnelDialContextForTest)",
            ))
            i += 1
            continue
        out.append(line)
        i += 1
    return "".join(out)


def main() -> int:
    changed = 0
    for path in sorted(ROOT.glob("*.go")):
        if not path.name.endswith("_test.go"):
            continue
        if path.name == "engine_test_helpers_test.go":
            continue
        text = path.read_text()
        new = transform(text)
        if new != text:
            path.write_text(new)
            changed += 1
    print(f"updated {changed} files")
    return 0


if __name__ == "__main__":
    sys.exit(main())
