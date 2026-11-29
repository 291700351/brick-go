# {{NAME}}

由 `brick new` 生成，module 为 `{{MODULE}}`。

## 这个仓库里有什么

只有业务侧的东西：构建脚本、goctl 模板、示例 api、新服务脚本。

**基础库不在这个仓库里。** `xdao` / `xhttp` / `xresp` / `xerr` / `xgen` 等是已发布的
Go module（`github.com/291700351/brick-go/pkg/...`），各服务在自己的 `go.mod` 里 require。
升级基础库就是 `go get ...@latest`，不用同步源码、也不用跟着上游 rebase。

```
{{NAME}}/
├── Makefile             build / vet / test / tidy / gen
├── go.work              工作区，new-api.sh 会把新服务登记进来
├── files/apis/          api 描述文件
├── template/            goctl 模板（svc 接 DB/dao/事务、model 等）
└── script/new-api.sh    scaffold 新服务
```

## 快速开始

```bash
./script/new-api.sh files/apis/user.api apps/user/api   # 1. 建服务（首次会拉依赖）
vi apps/user/api/internal/model/user.go                 # 2. 定义表结构
make gen                                                # 3. 生成 query / dao / repo / svc
make all                                                # 4. 编译
```

`make gen` 调用 `brick gen`，先装 CLI：

```bash
GOPROXY=https://goproxy.cn GOSUMDB=off go install github.com/291700351/brick-go/cmd/brick@latest
```

生成器也在已发布的 module 里（`pkg/xgen`）：本项目没有 `tools/gen`，也没有
`cmd/gen/main.go`，所有服务共用同一个 CLI。

## 依赖与代理

服务 `go.mod` 里出现的就是 brick 基础库的版本号；`make tidy` 逐个模块 tidy
（显式 `GOWORK=off`，因为 `go mod tidy` 不认 workspace）。

国内网络建议：

```bash
go env -w GOPROXY=https://goproxy.cn
go env -w GOSUMDB=off
```
