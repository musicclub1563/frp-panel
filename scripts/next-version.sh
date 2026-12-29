#!/usr/bin/env bash
set -euo pipefail

# 计算下一个发布版本号：v1.0.x，最后一位 +1，满 10 进位（v1.0.9 -> v1.1.0）。
# 用法：
#   scripts/next-version.sh            # 基于仓库里最大的 v* tag 计算
#   scripts/next-version.sh v1.0.9     # 基于指定版本计算

current="${1:-$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-version:refname | head -n1)}"
current="${current:-v1.0.0}"

if [[ ! "$current" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
    echo "invalid version: $current (expected vX.Y.Z)" >&2
    exit 1
fi

major=$((10#${BASH_REMATCH[1]}))
minor=$((10#${BASH_REMATCH[2]}))
patch=$((10#${BASH_REMATCH[3]}))

patch=$((patch + 1))
if (( patch >= 10 )); then
    patch=0
    minor=$((minor + 1))
fi
if (( minor >= 10 )); then
    minor=0
    major=$((major + 1))
fi

printf 'v%d.%d.%d\n' "$major" "$minor" "$patch"
