#!/usr/bin/env bash
# 把这个脚手架派生成一个新项目：整仓复制 + 把 module 前缀换成你的仓库地址。
#
#   ./script/new-project.sh ~/Projects/myapp github.com/you/myapp
#   ./script/new-project.sh ~/Projects/myapp github.com/you/myapp --drop-example --git
#
# 保留：pkg/（8 个基础库）、template/（goctl 模板）、tools/gen（代码生成器）、
#       Makefile、script/、go.work。apps/user/api 是示例服务，默认留下当样板。
set -euo pipefail

if [ $# -lt 2 ]; then
	echo "usage: $0 <target-dir> <new-module-prefix> [--drop-example] [--git]" >&2
	echo "  例: $0 ~/Projects/myapp github.com/you/myapp" >&2
	exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
target=$1
new_mod=${2%/}
shift 2

drop_example=0
init_git=0
for a in "$@"; do
	case "$a" in
		--drop-example) drop_example=1 ;;
		--git) init_git=1 ;;
		*) echo "unknown option: $a" >&2; exit 2 ;;
	esac
done

# 旧前缀从 go.mod 里读，仓库被改过名也能正确派生
old_mod=$(sed -n 's/^module \(.*\)\/pkg\/xerr$/\1/p' "$root/pkg/xerr/go.mod")
if [ -z "$old_mod" ]; then
	echo "读不到旧 module 前缀（pkg/xerr/go.mod 格式变了？）" >&2
	exit 1
fi
if [ "$new_mod" = "$old_mod" ]; then
	echo "新 module 前缀和旧的一样（$new_mod），不需要派生" >&2
	exit 1
fi

# 目标目录必须不存在或是空目录，避免覆盖已有项目
if [ -e "$target" ] && [ -n "$(ls -A "$target" 2>/dev/null)" ]; then
	echo "目标目录非空: $target（换一个路径，或先清空）" >&2
	exit 1
fi

mkdir -p "$target"
target=$(cd "$target" && pwd)

echo "1/4 复制 $root -> $target"
tar -cf - \
	--exclude=.git \
	--exclude='*/bin' \
	--exclude=_gentmp \
	--exclude='*.log' \
	-C "$root" . | tar -xf - -C "$target"

echo "2/4 替换 module 前缀: $old_mod -> $new_mod"
# 只处理含旧前缀的文本文件；go.sum 里是哈希，天然不会命中
cd "$target"
grep -rl -- "$old_mod" . 2>/dev/null | while IFS= read -r f; do
	sed -i "s|$old_mod|$new_mod|g" "$f"
done

if [ "$drop_example" = "1" ]; then
	echo "3/4 删除示例服务 apps/"
	rm -rf apps
	# 从 go.work 里摘掉，否则 go 工具链会报 use 目录不存在
	# go.work 的 use 块是 tab 缩进的，要连缩进一起匹配
	sed -i '\|^[[:space:]]*\./apps/|d' go.work
fi

if [ "$init_git" = "1" ]; then
	echo "4/4 git init + 首次提交"
	git init -q
	git add -A
	git -c user.name="${GIT_AUTHOR_NAME:-$(git config user.name || echo dev)}" \
		-c user.email="${GIT_AUTHOR_EMAIL:-$(git config user.email || echo dev@localhost)}" \
		commit -q -m "init: from brick-go scaffold"
fi

echo
echo "完成: $target   module: $new_mod"
echo
echo "下一步:"
echo "  cd $target"
echo "  make all                      # 全模块 build + vet"
echo "  make gen                      # 依据各服务 internal/model 生成 dao/repo/svc"
[ "$drop_example" = "0" ] && echo "  make example                  # 跑示例服务（先改 etc/user-api.yaml 的 DSN）"
echo "  ./script/new-api.sh files/apis/xxx.api apps/xxx/api   # 新服务"
echo
[ "$drop_example" = "1" ] && echo "注意: README 里还留着 apps 示例服务的说明，按需删改"
echo "注意: pkg 的发布 tag 要在新仓库重新打（module 路径变了）:"
echo "  ./script/release.sh pkg/xctx v0.1.0   # 8 个包各一次，再 git push origin --tags"
