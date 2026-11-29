package xresp

import (
	"encoding/json"
	"testing"
)

func TestNewPage_Basic(t *testing.T) {
	p := NewPage(2, 10, 35, []string{"a", "b"})
	if p.Page != 2 || p.Size != 10 {
		t.Fatalf("page/size = %d/%d", p.Page, p.Size)
	}
	if p.Pages != 4 { // ceil(35/10)
		t.Fatalf("pages = %d, want 4", p.Pages)
	}
	if !p.HasMore {
		t.Fatalf("第 2 页共 4 页，hasMore 应为 true")
	}
}

func TestNewPage_LastPage(t *testing.T) {
	p := NewPage[int](4, 10, 35, nil)
	if p.HasMore {
		t.Fatalf("最后一页 hasMore 应为 false")
	}
}

func TestNewPage_ExactDivision(t *testing.T) {
	p := NewPage[int](3, 10, 30, nil)
	if p.Pages != 3 {
		t.Fatalf("pages = %d, want 3", p.Pages)
	}
	if p.HasMore {
		t.Fatalf("整除时最后一页 hasMore 应为 false")
	}
}

func TestNewPage_NilListBecomesEmptySlice(t *testing.T) {
	p := NewPage[int](1, 10, 0, nil)
	if p.List == nil {
		t.Fatalf("nil list 应序列化成 []")
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if list, ok := m["list"].([]any); !ok || len(list) != 0 {
		t.Fatalf("list 应序列化成 []，实际 %v", m["list"])
	}
}

func TestNewPage_ZeroSize(t *testing.T) {
	p := NewPage[int](1, 0, 10, nil)
	if p.Pages != 0 {
		t.Fatalf("size=0 时 pages 应保持 0，实际 %d", p.Pages)
	}
	if p.HasMore {
		t.Fatalf("size=0 时 hasMore 应为 false，避免除零与除零后的错误结论")
	}
}

func TestNewPage_ZeroTotal(t *testing.T) {
	p := NewPage[int](1, 10, 0, nil)
	if p.Pages != 0 || p.HasMore {
		t.Fatalf("pages/hasMore = %d/%v", p.Pages, p.HasMore)
	}
}
