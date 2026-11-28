package xgorm

// 分页相关的常量与入参。
//
// 注意：分页结果的结构体在 xresp 里（xresp.Page[T]），
// 因为 "page/size/total/pages/hasMore/list" 是协议的一部分，
// 查库的 ChainDao 只负责算出这些数字，不另立一套结构。

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// PageQuery 分页入参：两个字段都是指针，nil 表示不分页、查全部。
//
// 嵌进 go-zero 的 api 类型时写成：
//
//	type ListUserReq struct {
//		Page *int `json:"page,optional" form:"page,optional"`
//		Size *int `json:"size,optional" form:"size,optional"`
//	}
//
// 客户端传 ?page=2&size=50 时两个指针有值；不传就是 nil，
// 直接交给 ChainDao.Page(req.Page, req.Size) 即可，不用在 logic 里写 if。
type PageQuery struct {
	Page *int `json:"page,optional" form:"page,optional"`
	Size *int `json:"size,optional" form:"size,optional"`
}

// Args 便于 r.Page(req.PageQuery.Args()) 这样透传。
func (q PageQuery) Args() (*int, *int) { return q.Page, q.Size }
