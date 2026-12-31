#!/usr/bin/env python3
"""Replace legacy 第一对/第二对 wording in docs/施工报告.md with four-array field names."""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOC = ROOT / "docs" / "施工报告.md"


def reword(text: str) -> str:
    # Longer / specific phrases first.
    pairs = [
        (
            "第二对地址和第一对不同族，所以两对里总有一个 IPv4",
            "`dialAddrs6`/`egressIps6` 与 `dialAddrs`/`egressIps` 地址族不同，所以四组列表里总有一条 IPv4 拨号",
        ),
        (
            "第二对地址未设置时是空数组",
            "未设置 `dialAddrs6`/`egressIps6` 时是空数组 `[]`",
        ),
        (
            "节点创建表单的第一对和第二对地址都接受 IPv6",
            "节点创建表单的 `dialAddrs`/`egressIps` 与 `dialAddrs6`/`egressIps6` 都接受 IPv6",
        ),
        (
            "创建时写上第二对地址",
            "创建时写上 `dialAddrs6`/`egressIps6`",
        ),
        ("两个第二地址输入框都留空", "`dialAddrs6` 与 `egressIps6` 输入框都留空"),
        ("两个第二地址输入框", "`dialAddrs6` 与 `egressIps6` 输入框"),
        ("两个第二地址都留空", "`dialAddrs6` 与 `egressIps6` 都留空"),
        ("两个第二地址都有值", "`dialAddrs6` 与 `egressIps6` 都有值"),
        (
            "只改 `console/` 的第二对为 IPv6 时保留第一对",
            "只改 `console/` 的 `dialAddrs6`/`egressIps6` 为 IPv6 时保留 `dialAddrs`/`egressIps`",
        ),
        ("不测第二对的文本", "不测 `dialAddrs6`/`egressIps6` 的文本"),
        ("不测第一对是 IPv6", "不测 `dialAddrs`/`egressIps` 为 IPv6"),
        ("不测第一对都是 IPv6", "不测 `dialAddrs`/`egressIps` 都是 IPv6"),
        ("不测第一对出口是 IPv6", "不测 `egressIps` 为 IPv6"),
        ("不测第二对留空", "不测 `dialAddrs6`/`egressIps6` 留空"),
        ("不测第二对有值", "不测 `dialAddrs6`/`egressIps6` 有值"),
        ("不测第二对是 IPv4", "不测 `dialAddrs6`/`egressIps6` 为 IPv4"),
        ("第一对 IPv6 且第二对留空", "`dialAddrs`/`egressIps` 为 IPv6 且 `dialAddrs6`/`egressIps6` 留空"),
        ("第一对出口为 IPv6 且第二对留空", "`egressIps` 为 IPv6 且 `dialAddrs6`/`egressIps6` 留空"),
        (
            "第一对拨号为 IPv6 且出口为 IPv4、第二对留空",
            "`dialAddrs` 为 IPv6 且 `egressIps` 为 IPv4，`dialAddrs6`/`egressIps6` 留空",
        ),
        ("只改 `console/` 的节点第一对 IPv6 地址", "只改 `console/` 的 `dialAddrs`/`egressIps` 为 IPv6"),
        ("只改 `console/` 的第一对为 IPv6 时只填第二对其中一个", "只改 `console/` 的 `dialAddrs`/`egressIps` 为 IPv6 时只填 `dialAddrs6`/`egressIps6` 其中一个"),
        ("只改 `console/` 的只填第二拨号地址", "只改 `console/` 的只填 `dialAddrs6`"),
        ("只改 `console/` 的只填第二出口地址", "只改 `console/` 的只填 `egressIps6`"),
        ("只改 `console/` 的节点第二地址", "只改 `console/` 的 `dialAddrs6`/`egressIps6`"),
        ("只改 `console/` 的节点第二地址留空", "只改 `console/` 的 `dialAddrs6`/`egressIps6` 留空"),
        ("只改 `console/` 的未设置第二地址", "只改 `console/` 的未设置 `dialAddrs6`/`egressIps6`"),
        ("只改 `control/` 的第二地址省略", "只改 `control/` 的省略 `dialAddrs6`/`egressIps6`"),
        ("只改 `control/` 的第一对地址不同族", "只改 `control/` 的 `dialAddrs`/`egressIps` 不同族"),
        ("只改 `control/` 的第二地址空列表", "只改 `control/` 的 `dialAddrs6`/`egressIps6` 空列表"),
        ("只改 `control/` 的第二地址服务数", "只改 `control/` 的 `dialAddrs6` 非空时服务数"),
        ("第二拨号地址撞上第二地址", "`dialAddrs6` 撞上互补拨号地址"),
        ("拨号地址撞上第二地址", "拨号地址撞上 `dialAddrs6`"),
        ("第二拨号映射地址撞上第二地址", "`dialAddrs6` 映射地址撞上互补拨号地址"),
        ("拨号映射地址撞上第二地址", "拨号映射地址撞上 `dialAddrs6`"),
        ("不测第一对地址", "不测 `dialAddrs`/`egressIps`"),
        ("第二拨号地址", "`dialAddrs6` 元素"),
        ("第二出口地址", "`egressIps6` 元素"),
        ("第二地址", "`dialAddrs6`/`egressIps6`"),
        ("第一对地址", "`dialAddrs`/`egressIps`"),
        ("第二对地址", "`dialAddrs6`/`egressIps6`"),
        ("第二对", "`dialAddrs6`/`egressIps6`"),
        ("第一对", "`dialAddrs`/`egressIps`"),
    ]
    for old, new in pairs:
        text = text.replace(old, new)

    # P437: GET list uses empty arrays, not null (see §JSON 空数组).
    text = text.replace(
        "未设置IPv6 地址列表时，`GET /v1/operator/nodes` 里的 `dialAddrs6` 和 `egressIps6` 都是 `null`",
        "未设置 `dialAddrs6`/`egressIps6` 时，`GET /v1/operator/nodes` 里的 `dialAddrs6` 和 `egressIps6` 都是空数组 `[]`",
    )

    # Line 733 mega paragraph — grep any remaining 第二对
    if "第二对" in text or "第一对" in text:
        leftover = [line for line in text.splitlines() if "第二对" in line or "第一对" in line]
        if leftover:
            print("warning: leftover 第一对/第二对 lines:", len(leftover), file=sys.stderr)
            for line in leftover[:5]:
                print(line[:200], file=sys.stderr)

    return text


def main() -> int:
    raw = DOC.read_text(encoding="utf-8")
    out = reword(raw)
    if raw == out:
        print("no changes")
        return 0
    DOC.write_text(out, encoding="utf-8")
    print(f"updated {DOC}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())