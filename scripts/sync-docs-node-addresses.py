#!/usr/bin/env python3
"""Align 施工报告 proof rows and §14 deferral paragraph with dialAddrs[] and child tables."""

from __future__ import annotations

import re
import sys
from pathlib import Path

PATH = Path(__file__).resolve().parents[1] / "docs" / "施工报告.md"

NDA = "§NDA§"
NEA = "§NEA§"


def shield_session_dial(s: str) -> str:
    patterns = [
        r"(accessPoints[^§]{0,160}?)`dialAddr`",
        r"(引导[^§]{0,60}?)`dialAddr`",
        r"(探测[^§]{0,40}?)`dialAddr`",
        r"(冷却[^§]{0,30}?)`dialAddr`",
        r"(同一[^§]{0,30}?)`dialAddr`",
        r"(另一个[^§]{0,20}?)`dialAddr`",
        r"(两个[^§]{0,20}?)`dialAddr`",
        r"(相同[^§]{0,20}?)`dialAddr`",
        r"(按[^§]{0,10}?)`dialAddr`",
        r"(键是引导里的[^§]{0,10}?)`dialAddr`",
        r"(`dialAddr` 原文)",
        r"(`dialAddr` 加)",
        r"(`dialAddr` 为 IPv6)",
        r"(`dialAddr` 的同一)",
        r"(引导 IPv6 )`dialAddr`",
        r"(引导 )`dialAddr`",
        r"(列表里的 IPv6 )`dialAddr`",
        r"(列表里的 )`dialAddr`",
        r"(节点列表里的 IPv6 )`dialAddr`",
        r"(节点列表里的 )`dialAddr`",
    ]
    for p in patterns:
        s = re.sub(p, lambda m: m.group(1) + "§SESSION_DIAL§", s)
    return s


def transform_line(s: str) -> str:
    s = shield_session_dial(s)
    s = s.replace("dialAddr6", "dialAddrs6")
    s = s.replace("egressIp6", "egressIps6")
    s = re.sub(r"egressIp(?!s)", "egressIps", s)
    s = re.sub(r"dialAddr(?!s)", "dialAddrs", s)
    s = s.replace("§SESSION_DIAL§", "`dialAddr`")

    s = s.replace("node_dial_addresses", NDA)
    s = s.replace("node_egress_addresses", NEA)
    s = s.replace("host(dial_addr6)", "node_dial_addresses 含 IPv6 拨号")
    s = s.replace("host(egress_ip6)", "node_egress_addresses 含 IPv6 出口")
    s = s.replace("host(dial_addr)", "node_dial_addresses 含 IPv4 拨号")
    s = s.replace("host(egress_ip)", "node_egress_addresses 含出口")
    s = s.replace("`dial_addr6`", "`dialAddrs6`")
    s = s.replace("`egress_ip6`", "`egressIps6`")
    s = s.replace("`dial_addr`", f"`{NDA}.addr`")
    s = s.replace("`egress_ip`", f"`{NEA}.addr`")
    s = re.sub(r"(?<![\w/])dial_addr6(?![\w])", "`dialAddrs6`", s)
    s = re.sub(r"(?<![\w/])egress_ip6(?![\w])", "`egressIps6`", s)
    s = re.sub(r"(?<![\w/])dial_addr(?![\w])", f"`{NDA}.addr`", s)
    s = re.sub(r"(?<![\w/])egress_ip(?![\w])", f"`{NEA}.addr`", s)
    s = s.replace(NDA, "node_dial_addresses")
    s = s.replace(NEA, "node_egress_addresses")
    return s


def main() -> int:
    lines = PATH.read_text(encoding="utf-8").splitlines(keepends=True)
    out: list[str] = []
    for line in lines:
        if re.match(r"^\| P\d+ \|", line):
            parts = line.split("|")
            for idx in range(4, len(parts)):
                parts[idx] = transform_line(parts[idx])
            line = "|".join(parts)
        elif line.startswith("P118 忽略"):
            line = transform_line(line)
            if "P859" not in line:
                line = line.rstrip("\n") + "节点 DELETE 递增 `config_epoch` 从 P859 起。拨号条数上限 `address_limit` 从 P860 起。\n"
        out.append(line)
    PATH.write_text("".join(out), encoding="utf-8")
    return 0


if __name__ == "__main__":
    sys.exit(main())