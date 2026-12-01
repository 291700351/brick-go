# xid

雪花 ID 的生成与解析，**纯标准库、零第三方依赖**。

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xid@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xid@v0.2.4
>>>>>>> brick-20
```

布局：`1 位符号 | 41 位毫秒 | 10 位节点 | 12 位序列`，epoch 固定 2024-01-01T00:00:00Z。
出来是 18~19 位整数，单节点每毫秒 4096 个，够 69 年。

它和 `xdao` 完全解耦：`xdao` 只管把 ID 写进表，发号、解析、转字符串都在这层。

## 生成

最省事的两行，什么都不用初始化：

```go
id  := xid.NextInt64()      // 一个 int64
uid := xid.NextUint64()     // 一个 uint64，需要无符号时用
```

节点号默认从 `XID_NODE` / `WORKER_ID` 环境变量读，没配就主机名哈希兜底、再不行 0。要钉死节点号再显式设置：

```go
xid.SetNode(3)              // 0 ~ 1023，多实例必须各不相同

id := xid.Next()            // ID 类型
ids := xid.NextN(10)        // 批量，给子表预分配
s := xid.NextString()       // 直接要字符串

g, _ := xid.New(7)          // 想隔离状态（测试、多租户）就自己建生成器
g.Next()
```

节点号撞了会怎样：两台机在同一毫秒、序列都从 0 开始，会出完全相同的 ID。所以多副本部署要么注入 `POD_INDEX`，要么给不同服务不同号段。

**时钟回拨**不报错、不 sleep：沿着虚拟毫秒继续排队（序列溢出就借下一毫秒），ID 严格递增，代价是 ID 内嵌的时间可能比系统时间略微超前。线上回拨时宁可时间偏一点，也不该让写请求卡住。

## 解析

```go
id, err := xid.Parse("384918005596815360")   // 字符串 → ID
v, _ := strconv.ParseInt(s, 10, 64)
id, err := xid.ParseInt(v)                    // int64 → ID（同样走结构校验）

id.Time()   // 生成时间
id.Node()   // 节点号
id.Seq()    // 同毫秒序列
id.Int64()  // 原始值，给 ORM/SQL
id.String() // 十进制字符串
```

`Parse` 只收十进制数字（拒绝空串、正负号、小数点、空格、`0`、溢出），并要求解出来的时间落在 `[epoch, now+1h]`。
注意小整数（如 `123`）在位布局下会解到 epoch 附近、能通过校验——它是"格式与量纲校验"，不是"这个 ID 一定由我们生成"的证明。

## 前端精度

64 位整数超过 JS 的 `2^53`，JSON 里给数字，前端 `JSON.parse` 会静默把低位抹掉。实测：这个量级的 `float64(id) == float64(id+1)`，相邻 64 个 ID 在前端是同一个数。

`xid.ID` 出站是字符串；入站不实现 `UnmarshalJSON`，统一收 `string` 再 `Parse`：

```go
type UserResp struct {
    ID xid.ID `json:"id"`        // 输出 "384918005596815360"
}

type UserReq struct {
    ID string `json:"id"`        // 入站收字符串
}

id, err := xid.Parse(req.ID)
```

// 数据库字段仍用 int64（gen 生成的 field.Int64 只认 int64）：
type User struct {
    xdao.SnowflakeModel          // ID 是 int64 + json:"id,string"
}
u.ID = xid.Next().Int64()         // 写入前赋值
```

- 出站：模型上的 `json:"id,string"` 或 DTO 里的 `xid.ID`，都是字符串。
- 入站：收 `string` 再用 `xid.Parse` / `ParseAll`。go-zero 的 `httpx.Parse` 走自己的 `mapping` 包、不走 `encoding/json`，就算实现了 `UnmarshalJSON` 也用不上，所以干脆不实现——`ID` 的全部方法保持值接收者，避免 gopls 的 receiver 一致性提示。
- 前端按 `string` 存，要比较/排序再 `BigInt(id)`，不要 `parseInt` 后当 number。

## 其它

```go
id.Value()          // driver.Valuer，落库还是 int64
xid.Format(123)     // 自增主键也能安全转字符串
xid.FormatAll(ids)  // []int64 → []string
xid.MustParse(s)    // 测试/常量用，失败 panic
```
