package xid

import (
	"encoding/json"
	"sync"
	"testing"
	"time"
)

func TestNextUniqueAndMonotonic(t *testing.T) {
	g, err := New(5)
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	const n = 20000
	ids := make([]ID, n)
	var wg sync.WaitGroup
	wg.Add(4)
	for w := 0; w < 4; w++ {
		go func(w int) {
			defer wg.Done()
			for i := w; i < n; i += 4 {
				ids[i] = g.Next()
			}
		}(w)
	}
	wg.Wait()

	seen := make(map[int64]struct{}, n)
	for i, id := range ids {
		if id.IsZero() {
			t.Fatalf("zero id at %d", i)
		}
		if _, dup := seen[id.Int64()]; dup {
			t.Fatalf("duplicate id %s at %d", id, i)
		}
		seen[id.Int64()] = struct{}{}
	}
}

func TestNextStrictlyIncreasing(t *testing.T) {
	g, _ := New(1)
	prev := g.Next()
	for i := 0; i < 5000; i++ {
		cur := g.Next()
		if cur <= prev {
			t.Fatalf("not increasing at %d: %s -> %s", i, prev, cur)
		}
		prev = cur
	}
}

// 序列溢出：人为把 last 顶到当前毫秒、seq 顶满，Next 应该借下一毫秒继续，不回退。
func TestSeqOverflowBorrowsNextMillisecond(t *testing.T) {
	g, _ := New(0)
	g.mu.Lock()
	g.last = time.Now().UnixMilli()
	g.seq = maxSeq
	g.mu.Unlock()

	prev := ID((g.last-Epoch)<<timeShift | 0<<nodeShift | maxSeq)
	next := g.Next()
	if next <= prev {
		t.Fatalf("overflow should advance: %s -> %s", prev, next)
	}
	if next.Seq() != 0 {
		t.Fatalf("expected seq reset to 0, got %d", next.Seq())
	}
}

// 时钟回拨：不阻塞、不回退，顺着虚拟毫秒排。
func TestClockBackwards(t *testing.T) {
	g, _ := New(0)
	g.mu.Lock()
	g.last = time.Now().UnixMilli() + 10_000 // 模拟"系统时间落后 10 秒"
	g.seq = 100
	g.mu.Unlock()

	prev := ID((g.last-Epoch)<<timeShift | 100)
	for i := 0; i < 100; i++ {
		cur := g.Next()
		if cur <= prev {
			t.Fatalf("backwards: %s -> %s", prev, cur)
		}
		prev = cur
	}
	if d := time.Since(prev.Time()); d < 0 && d < -time.Minute {
		t.Fatalf("virtual clock drifted too far: %s", d)
	}
}

func TestFieldsAndNodeBounds(t *testing.T) {
	g, _ := New(7)
	id := g.Next()
	if id.Node() != 7 {
		t.Errorf("node = %d, want 7", id.Node())
	}
	if d := time.Since(id.Time()); d < -time.Minute || d > time.Minute {
		t.Errorf("time drift %s", d)
	}
	for _, node := range []int64{-1, 1024, 99999} {
		if _, err := New(node); err == nil {
			t.Errorf("node %d should be rejected", node)
		}
	}
}

func TestParseRoundtrip(t *testing.T) {
	id := Next()
	s := id.String()
	if len(s) < 18 {
		t.Fatalf("id string too short: %q", s)
	}
	back, err := Parse(s)
	if err != nil || back != id {
		t.Fatalf("roundtrip %s -> %s, %v", id, back, err)
	}

	for _, bad := range []string{"", "abc", "-1", "0", "12.5", "+1", " 1", "9223372036854775808", "1e3"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}

	// 小整数会解到 epoch 附近（位布局决定），结构校验挡不住，别指望它区分自增 ID
	if id, err := Parse("123"); err != nil || id.Time().UnixMilli() < Epoch {
		t.Errorf("small number should map to epoch region: %v %v", id.Time(), err)
	}
	if _, err := ParseInt(-1); err == nil {
		t.Errorf("ParseInt(-1) should fail")
	}
}

func TestJSONStringOut(t *testing.T) {
	id := Next()
	b, err := json.Marshal(struct {
		ID ID `json:"id"`
	}{id})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if want := `{"id":"` + id.String() + `"}`; string(b) != want {
		t.Fatalf("marshal got %s want %s", b, want)
	}

	// 入站不实现 UnmarshalJSON（指针接收者会和值接收者冲突），统一走 Parse
	if back, err := Parse(id.String()); err != nil || back != id {
		t.Fatalf("parse %s: %v", id.String(), err)
	}
	ids, err := ParseAll([]string{id.String(), NextString()})
	if err != nil || len(ids) != 2 {
		t.Fatalf("ParseAll: %v %v", ids, err)
	}
}

func TestValue(t *testing.T) {
	id := Next()
	v, err := id.Value()
	if err != nil || v.(int64) != id.Int64() {
		t.Fatalf("value: %v %v", v, err)
	}
}

// float64（JS Number）在这个量级无法区分相邻 ID，所以出站必须字符串。
func TestFloat64LosesPrecision(t *testing.T) {
	id := Next()
	if float64(id) != float64(id+1) {
		t.Skipf("id %s 恰好可分辨，跳过", id)
	}
	if id.String() == (id + 1).String() {
		t.Fatalf("string form must keep precision")
	}
}

// 一行用法：不初始化也能直接用，返回 int64 / uint64。
func TestSimpleAPI(t *testing.T) {
	a := NextInt64()
	b := NextInt64()
	if a <= 0 || b <= 0 || a == b {
		t.Fatalf("NextInt64: %d %d", a, b)
	}
	if b <= a {
		t.Fatalf("NextInt64 not increasing: %d -> %d", a, b)
	}
	if u := NextUint64(); u == 0 || u <= uint64(b) {
		t.Fatalf("NextUint64 should be > previous id: %d", u)
	}
}

func TestAutoNode(t *testing.T) {
	t.Setenv("XID_NODE", "42")
	if n := autoNode(); n != 42 {
		t.Fatalf("XID_NODE=42 -> %d", n)
	}
	t.Setenv("XID_NODE", "9999") // 非法，应该忽略后落到 WORKER_ID / hostname / 0
	if n := autoNode(); n < 0 || n > MaxNode {
		t.Fatalf("auto node out of range: %d", n)
	}
	t.Setenv("XID_NODE", "")
	t.Setenv("WORKER_ID", "9")
	if n := autoNode(); n != 9 {
		t.Fatalf("WORKER_ID=9 -> %d", n)
	}
}
