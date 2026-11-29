#!/usr/bin/env bash
# 给 pkg 子模块打发布 tag。
# Go 的多模块仓库，子目录模块的 tag 必须是 "<模块目录>/v<版本>"，例如 pkg/xerr/v0.1.0，
# 否则 `go get github.com/icelee/brick_server/pkg/xerr@v0.1.0` 找不到这个版本。
#
#   make release m=pkg/xresp v=v0.1.0
set -euo pipefail

m="${1:-}"
v="${2:-}"

if [ -z "$m" ] || [ -z "$v" ]; then
	echo "用法: make release m=pkg/xerr v=v0.1.0" >&2
	exit 1
fi

m="${m%/}"
[ -f "$m/go.mod" ] || {
	echo "找不到模块: $m/go.mod（m 要写仓库相对路径，例如 pkg/xerr）" >&2
	exit 1
}

# 版本号必须带 v 前缀
case "$v" in
	v*) ;;
	*) v="v$v" ;;
esac

tag="$m/$v"

# 工作区必须干净：tag 打在已知的提交上，别把未提交的改动当成已发布
if [ -n "$(git status --porcelain)" ]; then
	echo "工作区不干净，先提交再打 tag:" >&2
	git status --short >&2
	exit 1
fi

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	echo "tag 已存在: $tag（要发新版本请换 v 号）" >&2
	exit 1
fi

git tag -a "$tag" -m "$m $v"
echo "已打 tag: $tag"
echo "推送: git push origin $tag   # 或一次推全部 git push origin --tags"
