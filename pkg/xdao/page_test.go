package xdao

import (
	"math"
	"testing"
)

func TestPageQueryNormalize(t *testing.T) {
	tests := []struct {
		name     string
		page     *int
		size     *int
		wantPage int
		wantSize int
	}{
		{name: "negative page and missing size", page: intPtr(-2), wantPage: 1, wantSize: DefaultPageSize},
		{name: "invalid size", page: intPtr(3), size: intPtr(0), wantPage: 3, wantSize: DefaultPageSize},
		{name: "size capped", page: intPtr(2), size: intPtr(MaxPageSize + 1), wantPage: 2, wantSize: MaxPageSize},
		{name: "valid values", page: intPtr(4), size: intPtr(5), wantPage: 4, wantSize: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (PageQuery{Page: tt.page, Size: tt.size}).Normalize()
			if got.Page == nil || got.Size == nil || *got.Page != tt.wantPage || *got.Size != tt.wantSize {
				t.Fatalf("Normalize() = %+v, want page=%d size=%d", got, tt.wantPage, tt.wantSize)
			}
		})
	}
}

func TestPageQueryNormalizeUnpaged(t *testing.T) {
	q := PageQuery{Size: intPtr(8)}
	if got := q.Normalize(); got.Page != nil || got.Size != q.Size {
		t.Fatalf("Normalize() must preserve unpaged query, got %+v", got)
	}
	if got := q.Offset(); got != 0 {
		t.Fatalf("Offset() = %d, want 0 for unpaged query", got)
	}
}

func TestPageQueryOffset(t *testing.T) {
	q := PageQuery{Page: intPtr(3), Size: intPtr(7)}
	if got := q.Offset(); got != 14 {
		t.Fatalf("Offset() = %d, want 14", got)
	}
}

func TestPageQueryOffsetSaturates(t *testing.T) {
	q := PageQuery{Page: intPtr(math.MaxInt), Size: intPtr(MaxPageSize)}
	if got := q.Offset(); got != math.MaxInt {
		t.Fatalf("Offset() = %d, want MaxInt", got)
	}
}

func intPtr(value int) *int { return &value }
