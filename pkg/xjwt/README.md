# xjwt

JWT 签发与解析，只接受 HS256。

```bash
go get github.com/icelee/brick_server/pkg/xjwt@v0.1.0
```

```go
m := xjwt.NewManager(secret, 2*time.Hour, "my-app", "Bearer")

token, err := m.Generate(userID, "user")

claims, err := m.ParseRequest(r)   // 认 "Authorization: Bearer xxx"，也认裸 token
claims.UserID                      // int64，从 Subject 反序列化
claims.Role
m.Expire()                         // 给前端算刷新时机
```

## 为什么只认 HS256

`Parse` 里显式校验 `t.Method.Alg() == HS256`，挡掉 `alg: none` 和 RS/HS 混淆这类经典攻击。
token 过期走 `xerr.ErrUnauthorized`（401），不是内部错误。

`Generate` 的 `Subject` 存 userID 字符串，`UserID` 字段另有 json tag，方便前端解 payload。
