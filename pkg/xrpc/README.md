# xrpc

把 `pkg/xerr` 的业务错误和 gRPC status 对齐，同时把 requestId 在 api ↔ rpc 之间透传。
**服务端只返回 `xerr`，客户端拿到的还是 `xerr`**，业务码全程不丢。

```bash
go get github.com/291700351/brick-go/pkg/xrpc@v0.3.12
```

## 用法

服务端：一行拦截器，必须加在 `Start()` 之前。

```go
s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
    pb.RegisterUserServer(grpcServer, server.NewUserServer(ctx))
})
s.AddUnaryInterceptors(xrpc.UnaryServerInterceptor())
defer s.Stop()
s.Start()
```

客户端：不挂拦截器就退化成裸 status，`errors.Is(err, xerr.ErrRecordNotFound)` 不成立。

```go
cli := zrpc.MustNewClient(c.UserRpc,
    zrpc.WithUnaryClientInterceptor(xrpc.UnaryClientInterceptor()))
```

logic 里照常 `return xerr.ErrRecordNotFound`，不用管 status 怎么拼：

```go
func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserReq) (*pb.UserResp, error) {
    u, err := repo.NewUserRepo(ctx).FindById(req.Id)
    if err != nil {
        return nil, err        // 没有被记录 → 客户端收到 code 30001
    }
    logx.WithContext(ctx).Infof("rid=%s", xctx.RequestId(ctx))
    return toPB(u), nil
}
```

手工转换（把 status 塞进别的错误包装、或写非 zrpc 的客户端时）：

```go
err = xrpc.ToStatus(err)     // *xerr.Error → status
err = xrpc.FromStatus(err)   // status → *xerr.Error
rid := xrpc.RequestId(ctx)   // 服务端拦截器保证非空
```

非 HTTP 调用方可以先写入 requestId，客户端拦截器会自动把它放进 outgoing metadata：

```go
ctx := xrpc.WithRequestId(ctx, "job-20260601-001")
response, err := client.GetUser(ctx, req)
```

## 服务端拦截器做了什么

| 步骤 | 行为 |
| --- | --- |
| 取 requestId | 依次看 ctx、metadata `x-request-id`，都没有就生成 16 位 hex，写进 ctx |
| 调 handler | panic 兜成 `codes.Internal`，进程不会因为一个 handler 挂掉 |
| 处理返回 | 业务错误走 `ToStatus`，失败打一行带 requestId 和完整方法名的日志 |

## 错误码映射

业务码通过 status message 的 `[30001] ` 前缀透传，客户端优先按前缀还原，
所以自定义码（比如 `xerr.New(30101, ...)`）也能原样回来。前缀缺失时按 status code 反推：

| `xerr` 业务码 | gRPC code | 反推回来 |
| --- | --- | --- |
| 10001 / 10002 / 10003（参数） | `InvalidArgument` | 10001 |
| 20001 / 20002（认证） | `Unauthenticated` | 20001 |
| 20003 / 20004（权限） | `PermissionDenied` | 20003 |
| 30001（不存在） | `NotFound` | 30001 |
| 30002（冲突） | `AlreadyExists` | 30002 |
| 42901（限流） | `ResourceExhausted` | 42901 |
| 50000（系统） | `Internal` | 50000 |
| 50200（上游） | `Unavailable` | 50200 |
| 其它未登记 | `Unknown` | 50000 |

两种特殊错误单独处理：`context.Canceled` → `Canceled`，`context.DeadlineExceeded` → `DeadlineExceeded`；
其它未归一化的 error 一律 `Internal` + `[50000] 服务器开小差了`，**原始信息只留在服务端日志**，不回给调用方。

## 链路 id

`x-request-id` 是 metadata key（`xrpc.HeaderRequestId`）：

- 客户端拦截器把 `xctx.RequestId(ctx)` 塞进 outgoing metadata，api 的 requestId 一路带到 rpc；
- 服务端拦截器取不到就自己生成一个，所以 rpc 被内部任务直接调用时也有 id；
- rpc 里的 `xctx.RequestId(ctx)`、SQL 日志、业务日志都用这一个 id。

## 测试

```bash
cd pkg/xrpc && go test -cover ./...
```

覆盖 `ToStatus` / `FromStatus` 的双向映射、前缀解析、未登记码兜底，以及拦截器对 panic 和 requestId 的处理。