package xresp

// Page 统一分页结构，等价于 Android 侧的 PageBean。
type Page[T any] struct {
	Page    int   `json:"page"`
	Size    int   `json:"size"`
	Total   int64 `json:"total"`
	Pages   int64 `json:"pages"`
	List    []T   `json:"list"`
	HasMore bool  `json:"hasMore"`
}

// NewPage 组装分页响应；list 为 nil 时序列化成 []，避免前端判空多一层。
func NewPage[T any](page, size int, total int64, list []T) Page[T] {
	if list == nil {
		list = make([]T, 0)
	}
	var pages int64
	if size > 0 && total > 0 {
		pages = 1 + (total-1)/int64(size)
	}
	return Page[T]{
		Page:  page,
		Size:  size,
		Pages: pages,
		Total: total,
		List:  list,
		// Avoid multiplying page*size: either operand may be near its integer limit.
		HasMore: size > 0 && page > 0 && total > 0 &&
			int64(page) <= (total-1)/int64(size),
	}
}

// MapPage transforms each item while preserving pagination metadata.
// mapFn must not be nil.
func MapPage[T, U any](page Page[T], mapFn func(T) U) Page[U] {
	list := make([]U, len(page.List))
	for i, item := range page.List {
		list[i] = mapFn(item)
	}
	return Page[U]{
		Page:    page.Page,
		Size:    page.Size,
		Total:   page.Total,
		Pages:   page.Pages,
		List:    list,
		HasMore: page.HasMore,
	}
}
