#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把 vendor/rime-ice 与 assets 打包进 app/core/embedded（gzip 压缩，Go embed 用）"""
import gzip
import json
import os
import shutil
import subprocess
import datetime

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
VENDOR = os.path.join(ROOT, "vendor", "rime-ice")
EMB = os.path.join(ROOT, "app", "core", "embedded")
EXCLUDE_DIRS = {".git", "build"}
EXCLUDE_FILES = {"AGENTS.md", ".gitkeep"}


def main():
    if os.path.exists(EMB):
        shutil.rmtree(EMB)
    os.makedirs(os.path.join(EMB, "rimeice"))
    os.makedirs(os.path.join(EMB, "assets", "preview"))
    os.makedirs(os.path.join(EMB, "assets", "gui"))

    n, raw, comp = 0, 0, 0
    for dirpath, dirnames, filenames in os.walk(VENDOR):
        dirnames[:] = [d for d in dirnames if d not in EXCLUDE_DIRS]
        for name in filenames:
            if name in EXCLUDE_FILES:
                continue
            src = os.path.join(dirpath, name)
            rel = os.path.relpath(src, VENDOR)
            dst = os.path.join(EMB, "rimeice", rel + ".gz")
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            with open(src, "rb") as fi, gzip.GzipFile(dst, "wb", mtime=0) as fo:
                data = fi.read()
                fo.write(data)
            n += 1
            raw += len(data)
            comp += os.path.getsize(dst)

    a = os.path.join(ROOT, "assets")
    shutil.copy(os.path.join(a, "weasel.custom.yaml"), os.path.join(EMB, "assets", "weasel.custom.yaml"))
    shutil.copy(os.path.join(a, "themes.json"), os.path.join(EMB, "assets", "themes.json"))
    for name in os.listdir(os.path.join(a, "preview")):
        shutil.copy(os.path.join(a, "preview", name), os.path.join(EMB, "assets", "preview", name))
    for name in os.listdir(os.path.join(a, "gui")):
        if name.startswith("gui_") or name == "banner_small.png":
            shutil.copy(os.path.join(a, "gui", name), os.path.join(EMB, "assets", "gui", name))

    commit = subprocess.check_output(["git", "-C", VENDOR, "log", "-1", "--format=%H"], text=True).strip()
    date = subprocess.check_output(["git", "-C", VENDOR, "log", "-1", "--format=%cd", "--date=short"], text=True).strip()
    meta = json.load(open(os.path.join(a, "themes.json"), encoding="utf-8"))
    version = dict(
        app_version=meta["app_version"],
        rime_ice_commit=commit,
        rime_ice_date=date,
        built_at=datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
    )
    with open(os.path.join(EMB, "version.json"), "w", encoding="utf-8") as f:
        json.dump(version, f, ensure_ascii=False, indent=2)

    print("embedded files: %d, raw %.1f MB -> gzip %.1f MB" % (n, raw / 1e6, comp / 1e6))
    print("rime-ice commit:", commit, date)


if __name__ == "__main__":
    main()