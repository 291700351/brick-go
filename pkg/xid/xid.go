// Package xid 雪花 ID 的生成与解析，纯标准库，零第三方依赖。
//
// 布局（共 63 位有效）：
//
//	1 位符号 | 41 位毫秒时间 | 10 位节点 | 12 位序列
//
// 41 位毫秒 ≈ 69 年，12 位序列 = 单节点每毫秒 4096 个。
// epoch 固定 2024-01-01T00:00:00Z，改了 epoch 就等于换一套 ID 空间，老 ID 解析结果会变。
//
// 它不依赖 xgorm：xgorm 只负责把 ID 写进表（SnowflakeModel 的 autoIncrement:false），
// 生成、解析、给前端转字符串都在这层做。
package xid

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 布局常量。
const (
	// Epoch 毫秒时间戳起点：2024-01-01T00:00:00Z。
	Epoch int64 = 1704067200000

	// MaxNode 节点号上限，含。
	MaxNode int64 = 1023

	nodeBits        = 10
	seqBits         = 12
	maxSeq    int64 = -1 ^ (-1 << seqBits) // 4095
	nodeShift       = seqBits
	timeShift       = seqBits + nodeBits
)

// ID 一个雪花 ID。底层是 int64，但 JSON 序列化成字符串——
// 超过 JS 的 2^53 直接给数字，前端会静默丢位。
//
// 只用在 DTO / 响应；数据库模型字段仍写 int64，
// 否则 gen 生成出来的 field.Int64 和命名类型对不上。
//
// 所有方法都是**值接收者**：`any(id)`、`map[string]ID`、函数参数这些不可寻址的位置
// 也照样走 MarshalJSON（json 包对指针接收者要求可寻址，那些位置会静默退回成数字，
// 正好踩精度坑）。
//
// 代价是不实现 UnmarshalJSON / sql.Scanner——它们必须是指针接收者，和值接收者混在
// 一个类型上会触发 gopls 的 receiver 一致性提示。入参本来就该统一收 string 再 Parse
// （go-zero 的 httpx.Parse 走自家 mapping 包，本来也不认 UnmarshalJSON）。
type ID int64

// 编译期确认 JSON / SQL 出站能力。
var (
	_ json.Marshaler = ID(0)
	_ driver.Valuer  = ID(0)
)

// Int64 取原始值，给 ORM、SQL 参数用。
func (i ID) Int64() int64 { return int64(i) }

// String 十进制字符串，19 位以内。
func (i ID) String() string { return strconv.FormatInt(int64(i), 10) }

// Time ID 的生成时间（毫秒精度）。
func (i ID) Time() time.Time { return time.UnixMilli((int64(i) >> timeShift) + Epoch) }

// Node 生成它的节点号。
func (i ID) Node() int64 { return (int64(i) >> nodeShift) & MaxNode }

// Seq 同一毫秒内的序列号。
func (i ID) Seq() int64 { return int64(i) & maxSeq }

// IsZero 是否是零值（未赋值）。
func (i ID) IsZero() bool { return i == 0 }

// MarshalJSON 输出带引号的字符串，前端拿到的就是 "384918005596815360"。
func (i ID) MarshalJSON() ([]byte, error) {
	if i == 0 {
		return []byte(`""`), nil
	}
	return []byte(`"` + i.String() + `"`), nil
}

// Value 实现 driver.Valuer，落库仍是 int64。
func (i ID) Value() (driver.Value, error) { return int64(i), nil }

// ---------------------------------------------------------------- 解析

// Parse 把字符串解析成 ID，并做结构校验：
//
//   - 只接受十进制数字，不收空串、正负号、小数点、空格、0；
//   - 解出来的时间必须落在 [Epoch, now+1h]，明显乱造的整数过不了；
//     注意小整数（如 123）会解到 epoch 附近，这个校验区分不了自增主键。
//
// 入参来自 path / query / body 时统一走这里，不要直接 strconv 后塞给 ORM。
func Parse(s string) (ID, error) {
	if s == "" {
		return 0, errors.New("xid: empty id")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("xid: invalid id %q: not a decimal number", s)
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("xid: invalid id %q: %w", s, err)
	}
	id := ID(v)
	if err := id.Validate(); err != nil {
		return 0, fmt.Errorf("xid: invalid id %q: %w", s, err)
	}
	return id, nil
}

// ParseInt 从 int64 构造，同样做结构校验（比如收到的是自增主键时能挡下来）。
func ParseInt(v int64) (ID, error) {
	id := ID(v)
	if err := id.Validate(); err != nil {
		return 0, err
	}
	return id, nil
}

// ParseAll 批量解析，常用于请求里的 id 列表。
func ParseAll(ss []string) ([]ID, error) {
	out := make([]ID, 0, len(ss))
	for _, s := range ss {
		id, err := Parse(s)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// MustParse 解析失败直接 panic，只用在测试和常量初始化。
func MustParse(s string) ID {
	id, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return id
}

// Validate 校验结构：非零、时间在 [Epoch, now+1h]。
func (i ID) Validate() error {
	if i <= 0 {
		return errors.New("must be positive")
	}
	t := i.Time()
	if t.UnixMilli() < Epoch {
		return fmt.Errorf("timestamp %s earlier than epoch", t.Format(time.RFC3339))
	}
	if t.After(time.Now().Add(time.Hour)) {
		return fmt.Errorf("timestamp %s is in the future", t.Format(time.RFC3339))
	}
	return nil
}

// ---------------------------------------------------------------- 生成

// Generator 一个独立的生成器实例（节点号 + 序列状态）。
// 单进程一个就够；多租户/测试里想隔离状态时各自 New。
type Generator struct {
	mu   sync.Mutex
	node int64
	last int64 // 上一次用掉的毫秒，可能是虚拟推进出来的
	seq  int64
}

// New 按节点号建生成器。多实例部署节点号必须各不相同，否则同一毫秒会撞 ID。
func New(node int64) (*Generator, error) {
	if node < 0 || node > MaxNode {
		return nil, fmt.Errorf("xid: node %d out of range [0,%d]", node, MaxNode)
	}
	return &Generator{node: node}, nil
}

// Next 取一个 ID。并发安全。
//
// 时钟回拨不报错也不阻塞：沿着虚拟毫秒继续排队（序列溢出就借下一毫秒），
// 保证严格递增；代价是 ID 内嵌的时间可能比系统时间略微超前。
func (g *Generator) Next() ID {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()
	if now > g.last {
		g.last = now
		g.seq = 0
	} else {
		g.seq++
		if g.seq > maxSeq {
			g.last++
			g.seq = 0
		}
	}
	return ID((g.last-Epoch)<<timeShift | g.node<<nodeShift | g.seq)
}

// NextN 批量取，适合一次插入多行或给子表预分配。
func (g *Generator) NextN(n int) []ID {
	if n <= 0 {
		return nil
	}
	ids := make([]ID, n)
	for i := range ids {
		ids[i] = g.Next()
	}
	return ids
}

// NextString 直接拿字符串形态。
func (g *Generator) NextString() string { return g.Next().String() }

var (
	defaultGen = &Generator{}
	autoOnce   sync.Once
)

// NextInt64 一行用法，什么都不用初始化：
//
//	id := xid.NextInt64()      // 1 个 int64
//	uid := xid.NextUint64()    // 1 个 uint64，需要无符号时用
//
// 节点号按 XID_NODE / WORKER_ID 环境变量取，没配就主机名哈希兜底，再不行用 0。
// 想钉死节点号再调 SetNode。
func NextInt64() int64 { return int64(defaultGenerator().Next()) }

// NextUint64 同上，返回 uint64。
func NextUint64() uint64 { return uint64(defaultGenerator().Next()) }

// Next 默认生成器，返回 ID（内部 int64，JSON 出字符串）。
func Next() ID { return defaultGenerator().Next() }

// NextN 默认生成器批量取。
func NextN(n int) []ID { return defaultGenerator().NextN(n) }

// NextString 默认生成器取字符串。
func NextString() string { return defaultGenerator().NextString() }

// defaultGenerator 首次使用时才推导节点号，这样 main 里现设的环境变量也能生效。
func defaultGenerator() *Generator {
	autoOnce.Do(func() {
		defaultGen.mu.Lock()
		defaultGen.node = autoNode()
		defaultGen.mu.Unlock()
	})
	return defaultGen
}

// autoNode 环境变量优先（XID_NODE / WORKER_ID），其次主机名哈希，最后 0。
// 不返回错误：解析不了就当没配——生产环境想要确定节点号，直接 SetNode。
func autoNode() int64 {
	for _, key := range []string{"XID_NODE", "WORKER_ID"} {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			continue
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil && n >= 0 && n <= MaxNode {
			return n
		}
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		sum := fnv.New32a()
		_, _ = sum.Write([]byte(h))
		return int64(sum.Sum32() % uint32(MaxNode+1))
	}
	return 0
}

// SetNode 显式指定节点号（0~1023），之后不再自动推导。
func SetNode(node int64) error {
	if node < 0 || node > MaxNode {
		return fmt.Errorf("xid: node %d out of range [0,%d]", node, MaxNode)
	}
	autoOnce.Do(func() {}) // 消费掉自动推导，避免被覆盖
	defaultGen.mu.Lock()
	defer defaultGen.mu.Unlock()
	defaultGen.node = node
	return nil
}

// Format 把已有 int64 主键（比如自增 ID）也转成 JSON 安全的字符串。
func Format(v int64) string { return strconv.FormatInt(v, 10) }

// FormatAll 批量转，常用于 []int64 → []string 的响应字段。
func FormatAll(vs []int64) []string {
	if vs == nil {
		return nil
	}
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = strconv.FormatInt(v, 10)
	}
	return out
}
