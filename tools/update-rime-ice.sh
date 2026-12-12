#!/usr/bin/env bash
# 更新内嵌的 rime-ice 到上游最新，然后重新打包内嵌资产
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -d vendor/rime-ice/.git ]; then
  git -C vendor/rime-ice pull --ff-only
else
  git clone --depth 1 https://github.com/iDvel/rime-ice vendor/rime-ice
fi
python3 tools/prepare_embed.py
echo "更新完成，重新运行 build.sh / build.bat 生成新 exe"