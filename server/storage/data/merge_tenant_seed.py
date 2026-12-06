#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
把 storage/data/migrate 下的多租户迁移合并进种子 SQL（G-03c）。

做法：在种子末尾维护一个带标记的「多租户结构段」，内容为对应方言迁移脚本的原文按序拼接。
- 迁移脚本全部为幂等写法（IF NOT EXISTS / 守卫过程），对全新库直接生效；
- 不改写种子原有 43 张表定义，避免手工改 31 张表带来的回归风险；
- 段内保留 DELIMITER（MySQL）与 DO $$（PG）原文，由各自客户端正确解析；
- 重复运行时按标记整段替换，不会累积。
"""
import hashlib
import pathlib
import sys

DATA = pathlib.Path(__file__).resolve().parent
MIGRATE = DATA / "migrate"

BEGIN = "-- >>> BEGIN MULTI-TENANT SEGMENT (generated from storage/data/migrate, do not edit by hand)"
END = "-- <<< END MULTI-TENANT SEGMENT"

TARGETS = [
    ("hotgo-pg.sql", "pgsql"),
    ("hotgo.sql", "mysql"),
]


def build_segment(dialect: str) -> str:
    files = sorted(p for p in MIGRATE.glob(f"*_{dialect}.sql"))
    if not files:
        raise SystemExit(f"未找到 {dialect} 迁移脚本")
    parts = [
        BEGIN,
        "-- 多租户结构段：由以下迁移脚本按序合并生成。",
        "-- 全新环境导入本种子后即具备完整多租户结构；存量库升级由启动时的迁移执行器处理。",
        "-- 重新生成方式见 docs/多租户升级/README.md。",
        f"-- 来源（{len(files)} 份）：" + ", ".join(p.name for p in files),
        "",
    ]
    for p in files:
        parts.append(f"-- ---------- {p.name} ----------")
        parts.append(p.read_text(encoding="utf-8").rstrip())
        parts.append("")
    parts.append(END)
    return "\n".join(parts) + "\n"


def strip_segment(text: str) -> str:
    """移除已有的结构段（含标记），用于幂等重新生成。"""
    while True:
        b = text.find(BEGIN)
        if b < 0:
            return text
        e = text.find(END, b)
        if e < 0:
            raise SystemExit("发现起始标记但缺少结束标记，种子文件可能被手工破坏")
        text = text[:b] + text[e + len(END):].lstrip("\n")


def main() -> int:
    for name, dialect in TARGETS:
        path = DATA / name
        if not path.exists():
            print(f"跳过（不存在）: {name}")
            continue
        original = path.read_text(encoding="utf-8")
        base = strip_segment(original)
        segment = build_segment(dialect)
        merged = base.rstrip("\n") + "\n\n\n" + segment
        path.write_text(merged, encoding="utf-8")
        print(f"{name}: 合并 {dialect} 段，"
              f"{len(original)} -> {len(merged)} 字节，"
              f"md5={hashlib.md5(merged.encode()).hexdigest()[:12]}")
    return 0


if __name__ == "__main__":
    sys.exit(main())