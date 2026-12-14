#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
素材归档助手 / Footage Organizer

把散落在各处的视频、音频、图片素材，按日期和项目自动归档、重命名。
Organize scattered video / audio / image footage into folders by date
and project, with consistent file names.

用法 / Usage:
    python organizer.py <源文件夹> [选项]

默认是预览模式（dry-run），只打印将要做的事，不动任何文件。
确认无误后加 --apply 才真正执行。
By default it only previews (dry-run). Add --apply to actually run.
"""

import argparse
import os
import re
import shutil
import sys
from datetime import datetime
from pathlib import Path

MEDIA_EXTS = {
    # video
    ".mp4", ".mov", ".mkv", ".avi", ".mxf", ".mts", ".m2ts", ".wmv", ".flv", ".webm",
    # audio
    ".wav", ".mp3", ".m4a", ".aac", ".flac", ".ogg",
    # image
    ".jpg", ".jpeg", ".png", ".heic", ".heif", ".dng", ".cr2", ".cr3", ".nef", ".arw", ".tif", ".tiff",
}

# 文件名里常见的日期写法：20261214 / 2026-12-14 / 2026_12_14
DATE_PATTERNS = [
    re.compile(r"(20\d{2})[-_]?([01]\d)[-_]?([0-3]\d)"),
]


def file_date(path: Path) -> datetime:
    """优先从文件名里解析日期，解析不到就用文件修改时间。"""
    for pat in DATE_PATTERNS:
        m = pat.search(path.stem)
        if m:
            try:
                return datetime(int(m.group(1)), int(m.group(2)), int(m.group(3)))
            except ValueError:
                pass
    return datetime.fromtimestamp(path.stat().st_mtime)


def sanitize(name: str) -> str:
    """去掉文件名里不允许的字符。"""
    return re.sub(r'[\\/:*?"<>|]', "_", name).strip()


def collect_files(source: Path, recursive: bool):
    files = []
    it = source.rglob("*") if recursive else source.glob("*")
    for p in it:
        if p.is_file() and not p.name.startswith(".") and p.suffix.lower() in MEDIA_EXTS:
            files.append(p)
    return sorted(files)


def plan(source: Path, dest: Path, project: str, by: str, template: str, recursive: bool):
    """生成归档计划：[(源文件, 目标文件), ...]"""
    files = collect_files(source, recursive)
    seq_counter = {}
    used = set()
    moves = []

    for f in files:
        dt = file_date(f)
        date_str = dt.strftime("%Y-%m-%d")
        time_str = dt.strftime("%H%M%S")

        if by == "date":
            folder = dest / date_str
        elif by == "project":
            folder = dest / sanitize(project)
        else:  # date-project
            folder = dest / sanitize(project) / date_str

        key = str(folder)
        seq_counter[key] = seq_counter.get(key, 0) + 1
        seq = seq_counter[key]

        new_name = template.format(
            date=date_str,
            time=time_str,
            project=sanitize(project),
            seq=f"{seq:03d}",
            orig=sanitize(f.stem),
            ext=f.suffix.lower().lstrip("."),
        )
        target = folder / new_name

        # 目标已存在或与计划中其他文件重名时，自动加后缀，绝不覆盖
        n = 1
        candidate = target
        while str(candidate) in used or candidate.exists():
            candidate = folder / f"{target.stem}_{n}{target.suffix}"
            n += 1
        used.add(str(candidate))
        moves.append((f, candidate))

    return moves


def main():
    parser = argparse.ArgumentParser(
        description="素材归档助手：按日期/项目归档并重命名音视频、图片素材。"
    )
    parser.add_argument("source", help="源文件夹（素材现在放的地方）")
    parser.add_argument("--dest", default=None,
                        help="目标文件夹（默认：源文件夹下的 _归档 目录）")
    parser.add_argument("--project", default="未命名项目",
                        help="项目名，用于建文件夹和重命名（默认：未命名项目）")
    parser.add_argument("--by", choices=["date", "project", "date-project"],
                        default="date-project",
                        help="归档方式：date=只按日期，project=只按项目，"
                             "date-project=项目/日期（默认）")
    parser.add_argument("--mode", choices=["copy", "move"], default="copy",
                        help="copy=复制（默认，安全），move=移动")
    parser.add_argument("--template", default="{date}_{project}_{seq}.{ext}",
                        help="重命名模板，可用变量：{date} {time} {project} "
                             "{seq} {orig} {ext}（默认：{date}_{project}_{seq}.{ext}）")
    parser.add_argument("--recursive", action="store_true",
                        help="连子文件夹里的素材一起处理")
    parser.add_argument("--apply", action="store_true",
                        help="真正执行。没有这个参数时只预览，不动文件。")
    args = parser.parse_args()

    source = Path(args.source).expanduser()
    if not source.is_dir():
        print(f"源文件夹不存在：{source}")
        sys.exit(1)
    dest = Path(args.dest).expanduser() if args.dest else source / "_归档"

    moves = plan(source, dest, args.project, args.by, args.template, args.recursive)

    if not moves:
        print("没有找到可归档的素材文件（视频/音频/图片）。")
        return

    action = "移动" if args.mode == "move" else "复制"
    print(f"共找到 {len(moves)} 个素材文件，计划{action}到：{dest}\n")
    for src, dst in moves:
        print(f"  {src.name}  ->  {dst.relative_to(dest)}")

    if not args.apply:
        print("\n这是预览模式，没有动任何文件。确认无误后，加上 --apply 再运行一次。")
        return

    done = 0
    for src, dst in moves:
        dst.parent.mkdir(parents=True, exist_ok=True)
        if args.mode == "move":
            shutil.move(str(src), str(dst))
        else:
            shutil.copy2(str(src), str(dst))
        done += 1
    print(f"\n完成：已{action} {done} 个文件到 {dest}")


if __name__ == "__main__":
    main()
