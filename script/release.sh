#!/usr/bin/env bash
# 统一版本发布：pkg/* 与 cmd/brick 打同一个版本 tag，并（可选）重置旧 tag、推送到远端。
#
#   ./script/release.sh v0.2.5                 # 只在本机打 tag
#   ./script/release.sh v0.2.5 --reset         # 本机打 tag + 删掉本机旧 tag
#   ./script/release.sh v0.2.5 --reset --push  # 上面两步 + 删远端旧 tag + 推新 tag
#
# Go 的多模块仓库里，子目录模块的 tag 必须是 "<模块目录>/v<版本>"，
# 例如 pkg/xerr/v0.2.5；cmd/brick 的 tag 是 cmd/brick/v0.2.5。版本号统一，方便对照。
#
# --reset 会删除 pkg/* 与 cmd/brick 下所有旧版本 tag（远端的也删），
# 让 go get 只看到当前这一个版本。删远端 tag 的前提是网络能推到 GitHub。
set -euo pipefail

cd "$(dirname "$0")/.."

usage() {
	cat >&2 <<'EOF'
用法: ./script/release.sh <版本> [--reset] [--push] [--dry-run]

  <版本>      统一版本号，如 v0.2.5（不带 v 也认，会自动补）
  --reset     删除 pkg/* 与 cmd/brick 的旧 tag（本机 + 远端）
  --push      推送 tag 到 origin（需要能访问 GitHub）
  --dry-run   只打印会做什么，不真的执行

脚本会自动做版本归一化：把 pkg/*/go.mod 的内部依赖、cmd/brick/deps.go 的 pkgVersion、
README 里的示例版本一起改成目标版本，并自动提交（所以要求工作区干净）。
带 --push 时这个提交会随 master 一起推上去。
EOF
	exit 1
}

ver=""
reset=0
push=0
dry=0
for a in "$@"; do
	case "$a" in
	--reset) reset=1 ;;
	--push) push=1 ;;
	--dry-run) dry=1 ;;
	-h | --help) usage ;;
	-*) echo "未知选项: $a" >&2; usage ;;
	*) ver="$a" ;;
	esac
done

[ -n "$ver" ] || usage
case "$ver" in
v*) ;;
*) ver="v$ver" ;;
esac
[[ "$ver" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
	echo "版本号格式不对: $ver（要 vX.Y.Z）" >&2
	exit 1
}

# 收齐所有要打 tag 的模块目录：pkg/*（带 go.mod）与 cmd/brick
modules=()
for d in pkg/*; do
	[ -f "$d/go.mod" ] && modules+=("$d")
done
modules+=("cmd/brick")

run() {
	if [ "$dry" = 1 ]; then
		echo "+ $*"
	else
		"$@"
	fi
}

# 0. annotated tag 需要提交者身份
if ! git config user.name >/dev/null 2>&1 || ! git config user.email >/dev/null 2>&1; then
	echo "没配 git 身份，annotated tag 会失败。先执行：" >&2
	echo "  git config user.name  \"IceLee\"" >&2
	echo "  git config user.email \"icelee@users.noreply.github.com\"" >&2
	exit 1
fi

# 1. 干净的工作区：tag 必须打在已提交的提交上
if [ -n "$(git status --porcelain)" ]; then
	echo "工作区不干净，先提交再打 tag：" >&2
	git status --short >&2
	exit 1
fi

# 2. 版本归一化：pkg/*/go.mod 内部依赖 + deps.go 的 pkgVersion + README 示例版本
#    以前这一步要手工改三处，漏一处脚本就退出；现在脚本自己改并提交。
normalize_versions() {
	local target="$1" f
	# 用 perl 而不是 sed -i：macOS 的 BSD sed 要求 -i 后面跟备份后缀（-i ''），
	# GNU/BSD 语法不通用；perl -pi 两边行为一致。
	for f in pkg/*/go.mod; do
		[ -f "$f" ] || continue
		TARGET="$target" perl -pi -e 's#(github\.com/291700351/brick-go/pkg/[a-z]+ )v[0-9]+\.[0-9]+\.[0-9]+#${1}$ENV{TARGET}#g' "$f"
	done
	TARGET="$target" perl -pi -e 's#(const pkgVersion = ")[^"]+(")#${1}$ENV{TARGET}${2}#' cmd/brick/deps.go
	for f in README.md pkg/*/README.md; do
		[ -f "$f" ] || continue
		TARGET="$target" perl -pi -e 's#(brick-go/pkg/[a-z]+@)v[0-9]+\.[0-9]+\.[0-9]+#${1}$ENV{TARGET}#g' "$f"
		TARGET="$target" perl -pi -e 's#(brick-go/pkg/[a-z]+\s+)v[0-9]+\.[0-9]+\.[0-9]+#${1}$ENV{TARGET}#g' "$f"
	done
}

if [ "$dry" = 1 ]; then
	echo "+ 版本归一化 -> $ver（pkg/*/go.mod、cmd/brick/deps.go、README）"
else
	echo "版本归一化 -> $ver"
	normalize_versions "$ver"
	if [ -n "$(git status --porcelain)" ]; then
		git add -A
		git commit -q -m "chore(release): 统一版本 $ver"
		echo "已提交: $(git rev-parse --short HEAD) chore(release): 统一版本 $ver"
	fi
fi

# 3. 复查：归一化之后所有内部依赖都应该是目标版本
bad=0
for d in "${modules[@]}"; do
	[ -f "$d/go.mod" ] || continue
	while IFS= read -r old; do
		[ -z "$old" ] && continue
		[ "$old" = "$ver" ] && continue
		echo "版本不一致: $d/go.mod 里 require ... $old（目标 $ver）" >&2
		bad=1
	done < <(grep -oE 'github\.com/291700351/brick-go/pkg/[a-z]+ v[0-9]+\.[0-9]+\.[0-9]+' "$d/go.mod" | awk '{print $2}')
done
if [ "$dry" != 1 ] && [ "$bad" != 0 ]; then
	echo "归一化后仍不一致，检查上面的文件" >&2
	exit 1
fi

# 4. 提交必须先到远端，否则 tag 指向一个别人拉不到的提交（--push 时顺手推）
if [ "$push" = 1 ] && [ "$dry" != 1 ]; then
	if git rev-parse -q --verify refs/remotes/origin/master >/dev/null 2>&1 &&
		[ "$(git rev-parse HEAD)" != "$(git rev-parse refs/remotes/origin/master)" ]; then
		echo "推送 master（tag 必须指向远端存在的提交）"
		run git push origin HEAD:master
	fi
elif git rev-parse -q --verify refs/remotes/origin/master >/dev/null 2>&1; then
	if [ "$(git rev-parse HEAD)" != "$(git rev-parse refs/remotes/origin/master)" ]; then
		echo "注意: HEAD 与 origin/master 不一致，先 git push origin master，再跑这个脚本" >&2
	fi
fi

echo "统一版本: $ver"
echo "模块数量: ${#modules[@]}"

# 5. 删除旧 tag（本机 + 远端）
if [ "$reset" = 1 ]; then
	old=()
	while IFS= read -r t; do
		[ -z "$t" ] && continue
		[ "$t" = "cmd/brick/$ver" ] && continue
		case "$t" in
		*/"$ver") continue ;;
		esac
		old+=("$t")
	done < <(git tag -l 'pkg/*/v*' 'cmd/brick/v*' || true)

	if [ "${#old[@]}" -gt 0 ]; then
		echo "删除本机旧 tag: ${#old[@]} 个"
		for t in "${old[@]}"; do run git tag -d "$t" >/dev/null; done
		if [ "$push" = 1 ]; then
			echo "删除远端旧 tag..."
			run git push origin --delete "${old[@]}"
		fi
	fi
fi

# 6. 打 tag
for d in "${modules[@]}"; do
	tag="$d/$ver"
	if git rev-parse -q --verify "refs/tags/$tag" >/dev/null 2>&1; then
		echo "已存在，跳过: $tag"
		continue
	fi
	run git tag -a "$tag" -m "$d $ver"
	echo "tag: $tag"
done

# 7. 推送
if [ "$push" = 1 ]; then
	# --force：--reset 之后同一个版本号可能被重新指向新提交
	for d in "${modules[@]}"; do
		run git push --force origin "refs/tags/$d/$ver"
	done
else
	echo
	echo "还没推送。确认无误后执行："
	for d in "${modules[@]}"; do echo "  git push origin refs/tags/$d/$ver"; done
fi

echo
echo "验证（等几十秒让代理索引）："
echo "  git ls-remote --tags origin | grep '$ver'"
echo "  go list -m -versions github.com/291700351/brick-go/pkg/xctx"
