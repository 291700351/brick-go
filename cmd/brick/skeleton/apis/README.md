# apis

`.api` / `.proto` 定义放这里，目录结构自由——goctl 直接读你给的文件路径。

推荐按「域 / 版本」分目录，和生成的 rpc 模块同名：

```
apis/user/v1/user.api
apis/order/v1/order.proto
```

生成服务用项目根的 `template/`：

```bash
goctl api go --api apis/user/v1/user.api --dir apps/user/api --home template
goctl rpc protoc apis/order/v1/order.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=. --home ../../../template
```

注意 goctl 对已存在文件是 `exists, ignored generation`，重生成前先删目标文件。
