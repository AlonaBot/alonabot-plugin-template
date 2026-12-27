#!/usr/bin/env bash
# 为五个目标平台生成组件归档，从 CHANGELOG.md 取出本版本的说明。
# 用法：scripts/release.sh v0.1.0 owner/repo
# 输出：dist/ 下的归档与 notes.md。
set -euo pipefail

if [[ $# != 2 && ( $# != 3 || $3 != --notes-only ) ]]; then
  echo "Usage: scripts/release.sh <tag> <owner/repo> [--notes-only]" >&2
  exit 1
fi
tag="$1"
repo="$2"

version="$(sed -n 's/^version: *//p' plugin.yaml)"
source="$(sed -n 's/^source: *//p' plugin.yaml)"

if [[ "$tag" != "v$version" ]]; then
  echo "tag $tag does not match plugin.yaml version $version" >&2
  exit 1
fi
if [[ "$source" != "github.com/$repo" ]]; then
  echo "plugin.yaml source $source does not match github.com/$repo" >&2
  exit 1
fi

# 版本按字面匹配，发布前拦截空章节，保留上一次的构建产物。
notes=$(awk -v heading="[$version]" '
  $1 == "##" { if (found) exit; found = ($2 == heading); next }
  found { print }
' CHANGELOG.md)
if ! grep -q '[^[:space:]]' <<< "$notes"; then
  echo "CHANGELOG.md has no release notes for $version" >&2
  exit 1
fi

rm -rf dist
if [[ ${3:-} == --notes-only ]]; then
  mkdir dist
else
  targets=(linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64)
  args=()
  for target in "${targets[@]}"; do
    args+=(--target "$target")
  done
  alonabot pack . "${args[@]}" --out dist
fi

printf '%s\n' "$notes" > dist/notes.md
