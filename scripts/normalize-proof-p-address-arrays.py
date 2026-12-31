#!/usr/bin/env python3
"""Normalize §14 proof-table wording to JSON array fields dialAddrs/egressIps/dialAddrs6/egressIps6."""

from __future__ import annotations

import re
import sys
from pathlib import Path

PATH = Path(__file__).resolve().parents[1] / "docs" / "施工报告.md"

FIELDS = ("dialAddrs", "egressIps", "dialAddrs6", "egressIps6")

# IPv4, IPv6-ish, bracketed v6, mapped forms used in proof rows.
IP_IN_BACKTICKS = (
    r"(?:"
    r"\d{1,3}(?:\.\d{1,3}){3}|"
    r"::[\da-fA-F:.]*|"
    r"::ffff:[\da-fA-F:.]+|"
    r"[\da-fA-F]{0,4}(?::[\da-fA-F]{0,4}){2,}|"
    r"\[[\da-fA-F:]+\](?::\d+)?|"
    r"[\da-fA-F:.]+:[\da-fA-F:.]+"
    r")"
)

SKIP_VAL_PREFIXES = ("JSON ", "IPv4", "IPv6", "[", "空", "null", "NULL")


def wrap_field_scalars(text: str) -> str:
    for field in FIELDS:
        pat = rf"(`{field}`)\s+(为|是)\s+`([^`]+)`"

        def repl(m: re.Match[str]) -> str:
            val = m.group(3)
            if val.startswith(SKIP_VAL_PREFIXES) or val.endswith("」"):
                return m.group(0)
            if val.startswith("[") and val.endswith("]"):
                return m.group(0)
            return f"{m.group(1)} {m.group(2)} `[\"{val}\"]`"

        text = re.sub(pat, repl, text)
    return text


def fix_get_list_field_is_simple(text: str) -> str:
    """`GET ...` 里该字段是 `IP` → `["IP"]`."""
    pat = rf"(里该字段是)\s+`({IP_IN_BACKTICKS})`"

    def repl(m: re.Match[str]) -> str:
        ip = m.group(2)
        if ip.startswith("["):
            return m.group(0)
        return f'{m.group(1)} `["{ip}"]`'

    return re.sub(pat, repl, text)


def fix_contains_single_ip(text: str) -> str:
    for field in FIELDS:
        pat = rf"(`{field}`)\s+含\s+`({IP_IN_BACKTICKS})`"

        def repl(m: re.Match[str], f: str = field) -> str:
            ip = m.group(2)
            return f'{m.group(1)} 为 `["{ip}"]`'

        text = re.sub(pat, repl, text)
    return text


def fix_null_wording(text: str) -> str:
    text = text.replace("`dialAddrs6` 为 NULL", "无 IPv6 拨号行（`dialAddrs6` 为空数组）")
    text = text.replace("`egressIps6` 为 NULL", "无 IPv6 出口行（`egressIps6` 为空数组）")
    text = text.replace("`dialAddrs6` 是 NULL", "无 IPv6 拨号行（`dialAddrs6` 为空数组）")
    text = text.replace("`egressIps6` 是 NULL", "无 IPv6 出口行（`egressIps6` 为空数组）")
    text = text.replace("两列都是 NULL", "`dialAddrs6` 与 `egressIps6` 在响应中均为空数组，库中无 IPv6 地址行")
    text = text.replace("都是 NULL", "均为空数组且库中无对应 IPv6 行")
    text = text.replace("第二对地址", "`dialAddrs6`/`egressIps6`")
    text = text.replace("第二地址", "`dialAddrs6`/`egressIps6`")
    text = text.replace("第一对地址", "`dialAddrs`/`egressIps`")
    text = text.replace("这两列都是空字符串", "`dialAddrs6` 与 `egressIps6` 都是空数组")
    text = text.replace("都是空字符串", "都是空数组")
    return text


SPECIAL_PROOF: dict[str, str] = {
    "P333": (
        "`dialAddrs` 为 `[\"203.0.113.20\"]`，`egressIps` 为 `[\"203.0.113.21\"]`，"
        "`dialAddrs6` 为 `[\"2001:0DB8::1\"]`，`egressIps6` 为 `[\"2001:db8::2\"]` 时创建成功，"
        "在 `node_dial_addresses` 中含 IPv6 `2001:db8::1`。本行不测只有 IPv6 的节点。"
    ),
    "P334": (
        "`dialAddrs` 为 `[\"2001:db8::1\"]`，`egressIps` 为 `[\"2001:db8::2\"]`，"
        "请求体不包含 `dialAddrs6` 和 `egressIps6` 时返回 400。"
        "`dialAddrs6` 与 `egressIps6` 都是空数组时也返回 400。"
        "`egressIps` 改为 `[\"203.0.113.40\"]` 且仍然不包含 IPv6 列表时也返回 400。三处都要测到。"
        "不返回 `serverKeyPem`。本行不测 IPv6 列表元组为 IPv4。本行不测大小写入库。"
    ),
    "P369": (
        "`dialAddrs6` 为 `[\"2001:db8::1\"]` 的节点，在 `GET /v1/operator/nodes` 里 `dialAddrs6` 为 `[\"2001:db8::1\"]`。"
        "该节点的 `dialAddrs` 为 `[\"203.0.113.20\"]`。本行不测第二个元素的文本。本行不测只有 IPv6 的节点。"
    ),
    "P370": (
        "`egressIps` 为 `[\"2001:db8::1\"]` 的节点，在 `GET /v1/operator/nodes` 里 `egressIps` 为 `[\"2001:db8::1\"]`。"
        "该节点的 `dialAddrs` 为 `[\"203.0.113.10\"]`，无 IPv6 地址列表。本行不测 `dialAddrs` 元素为 IPv6。"
    ),
    "P371": (
        "`dialAddrs6` 与 `egressIps6` 都是空数组时创建成功，库中无 IPv6 拨号行。"
        "两处都要测到。本行不测省略字段。本行不测 JSON null。`dialAddrs` 为 `[\"203.0.113.10\"]`。"
        "本行不测 `dialAddrs` 元素为 IPv6。"
    ),
    "P372": (
        "请求体不包含 `dialAddrs6` 和 `egressIps6` 时创建成功，库中无 IPv6 地址行。"
        "两处都要测到。本行不测空数组。`dialAddrs` 为 `[\"203.0.113.10\"]`。本行不测 `dialAddrs` 元素为 IPv6。"
    ),
}


def transform_proof_cell(pid: str, cell: str) -> str:
    if pid in SPECIAL_PROOF:
        return SPECIAL_PROOF[pid]
    cell = fix_null_wording(cell)
    cell = wrap_field_scalars(cell)
    cell = fix_get_list_field_is_simple(cell)
    cell = fix_contains_single_ip(cell)
    return cell


def transform_line(line: str) -> str:
    m = re.match(r"^\| (P\d+) \|", line)
    if not m:
        return line
    pid = m.group(1)
    parts = line.split("|")
    if len(parts) < 6:
        return line
    parts[5] = transform_proof_cell(pid, parts[5])
    return "|".join(parts)


def main() -> int:
    text = PATH.read_text(encoding="utf-8")
    lines = text.splitlines(keepends=True)
    out = [transform_line(ln) if re.match(r"^\| P\d+ \|", ln) else ln for ln in lines]
    PATH.write_text("".join(out), encoding="utf-8")
    return 0


if __name__ == "__main__":
    sys.exit(main())