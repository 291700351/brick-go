#!/usr/bin/env bash
# 用仓库自带 goctl 模板 scaffold 一个 api 服务：DB / dao / 事务开箱即用。
#
#   ./script/new-api.sh files/apis/order.api apps/order/api
#   ./script/new-api.sh files/apis/order.api apps/order/api --test   # 连带测试文件
#
# 模板用 {{.projectPkg}} 拼 import，所以服务是独立模块、module 名即 import 前缀。
# 一个 go.work 里不能有两个同名 module，新服务的 module 默认从目录名推导（apps/order/api -> orderapi）。
set -euo pipefail

if [ $# -lt 2 ]; then
	echo "usage: $0 <api-file> <service-dir> [goctl flags...]" >&2
	exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
api_file=$1
svc_dir=$2
shift 2

if [ ! -f "$api_file" ]; then
	echo "api file not found: $api_file" >&2
	exit 2
fi
api_file=$(cd "$(dirname "$api_file")" && pwd)/$(basename "$api_file")
mkdir -p "$svc_dir"
svc_dir=$(cd "$svc_dir" && pwd)

# 新模块必须先登记到 go.work，否则 goctl 里 `go env GOMOD` 得到 /dev/null，
# 会误判成"不是模块"并去 go mod init，然后死在 go.mod already exists。
mod_name=${MODULE_NAME:-}
if [ -z "$mod_name" ]; then
	parent=$(basename "$(dirname "$svc_dir")")
	mod_name=${parent}api
	# 单服务仓库习惯就叫 api，保持和已有模块一致
	if ! grep -rqs '^module api$' --include=go.mod "$root/apps" "$root/pkg" "$root/example" 2>/dev/null; then
		mod_name=api
	fi
fi

if [ ! -f "$svc_dir/go.mod" ]; then
	printf 'module %s\n\ngo 1.27.3\n' "$mod_name" > "$svc_dir/go.mod"
fi

cd "$root"
go work use "./${svc_dir#"$root"/}"

# --home 指到仓库 template/，否则用 goctl 自带模板（没有 DB / dao / 事务那一套）
cd "$svc_dir"
if ! goctl api go -api "$api_file" -dir . --home "$root/template" --style go_zero "$@"; then
	echo "goctl failed; remove $svc_dir from go.work if you're not going to retry" >&2
	exit 1
fi

echo "scaffolded $svc_dir (module $mod_name)"
echo "next: 在 $svc_dir/internal/model 里定义结构体，回仓库根跑 make gen（或 go run ./tools/gen $svc_dir）"
