#!/usr/bin/env bash
# 用本项目 template/ 里的 goctl 模板 scaffold 一个 api 服务：DB / dao / 事务开箱即用。
#
#   ./script/new-api.sh files/apis/order.api apps/order/api
#   ./script/new-api.sh files/apis/order.api apps/order/api --test
#
# 模板用 {{.projectPkg}} 拼服务内部 import，brick 基础库则 import 已发布的 module
# （github.com/291700351/brick-go/pkg/...），所以服务是独立模块、依赖走 go.mod，不复制源码。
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
if ! command -v goctl >/dev/null 2>&1; then
	echo "没找到 goctl：go install github.com/zeromicro/go-zero/tools/goctl@v1.9.2" >&2
	exit 2
fi

api_file=$(cd "$(dirname "$api_file")" && pwd)/$(basename "$api_file")
mkdir -p "$svc_dir"
svc_dir=$(cd "$svc_dir" && pwd)
rel=${svc_dir#"$root"/}

# 新模块必须先登记到 go.work，否则 goctl 里 `go env GOMOD` 得到 /dev/null，
# 会误判成"不是模块"并去 go mod init，然后死在 go.mod already exists。
mod_name=${MODULE_NAME:-}
if [ -z "$mod_name" ]; then
	parent=$(basename "$(dirname "$svc_dir")")
	mod_name=${parent}api
	# 单服务仓库习惯就叫 api，保持和已有模块一致
	if ! grep -rqs '^module api$' --include=go.mod "$root" 2>/dev/null; then
		mod_name=api
	fi
fi

if [ ! -f "$svc_dir/go.mod" ]; then
	printf 'module %s\n\ngo 1.27.3\n' "$mod_name" > "$svc_dir/go.mod"
fi

cd "$root"
go work use "./$rel"

cd "$svc_dir"
if ! goctl api go -api "$api_file" -dir . --home "$root/template" --style go_zero "$@"; then
	echo "goctl failed; 如果不再重试，把 $rel 从 go.work 里摘掉" >&2
	exit 1
fi

# brick 基础库是发布过的 module：首次需要联网（或走 GOPROXY 代理）把它们和 go-zero / gorm 拉下来。
# go mod tidy 不认 workspace，这里显式 GOWORK=off，按各模块自己的 go.mod 解析。
echo "解析依赖（首次会下载 brick pkg / go-zero / gorm）..."
if ! GOWORK=off go mod tidy; then
	echo "警告: go mod tidy 失败（网络/代理？）依赖没拉全时 make all 会失败，可稍后重试" >&2
fi

echo "scaffolded $svc_dir (module $mod_name)"
echo "next: 在 $svc_dir/internal/model 里定义结构体，然后回项目根跑 make gen（或 brick gen）"
