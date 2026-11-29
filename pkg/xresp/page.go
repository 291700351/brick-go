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
	if size <= 0 {
		pages = 0
	} else {
		// 向上取整 (total + size -1) / size
		pages = (total + int64(size) - 1) / int64(size)
	}
	return Page[T]{
		Page:  page,
		Size:  size,
		Pages: pages,
		Total: total,
		List:  list,
		// size<=0 表示不分页/查全部，此时没有"下一页"可言
		HasMore: size > 0 && int64(page*size) < total,
	}
}
