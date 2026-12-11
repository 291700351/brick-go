package xresp

import (
	"encoding/json"
	"fmt"
	"reflect"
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

func TestNewPage_LargeValuesDoNotOverflow(t *testing.T) {
	maxInt64 := int64(^uint64(0) >> 1)
	p := NewPage[int](int(^uint(0)>>1), 2, maxInt64, nil)
	if p.Pages != maxInt64/2+1 {
		t.Fatalf("pages = %d, want ceil(MaxInt64/2)", p.Pages)
	}
	if p.HasMore {
		t.Fatal("a page beyond the available total must not have more results")
	}
}

func TestNewPage_NonPositivePageHasNoMore(t *testing.T) {
	if p := NewPage[int](0, 10, 100, nil); p.HasMore {
		t.Fatal("page <= 0 must not report more results")
	}
}

func TestMapPage_PreservesMetadata(t *testing.T) {
	in := NewPage(2, 2, 5, []int{3, 4})
	out := MapPage(in, func(value int) string { return fmt.Sprint(value) })
	if out.Page != in.Page || out.Size != in.Size || out.Total != in.Total ||
		out.Pages != in.Pages || out.HasMore != in.HasMore {
		t.Fatalf("metadata changed: got %+v, want %+v", out, in)
	}
	if !reflect.DeepEqual(out.List, []string{"3", "4"}) {
		t.Fatalf("list = %v", out.List)
	}
}

func TestMapPage_NilListBecomesEmpty(t *testing.T) {
	out := MapPage(Page[int]{}, func(value int) string { return fmt.Sprint(value) })
	if out.List == nil {
		t.Fatal("mapped nil list must remain a non-nil empty slice")
	}
}
