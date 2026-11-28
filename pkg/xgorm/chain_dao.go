package xgorm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"time"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xresp"
)

// ErrMissingCondition 写操作没有条件时返回，防止 UPDATE/DELETE 打全表。
// 用 errors.Is(err, xgorm.ErrMissingCondition) 判断。
var ErrMissingCondition = errors.New("xgorm: 该操作必须带查询条件，已拒绝执行")

// 操作日志开关，默认关（生产按需打开，一条 SQL 一行日志）。
var opLogEnabled atomic.Bool

// SetOpLog 打开/关闭 op 级日志；xgorm.New 会按 Config.OpLog 设置。
func SetOpLog(enabled bool) { opLogEnabled.Store(enabled) }

// ChainDao 基于 gorm/gen 的通用仓储。
//
//	T：模型值类型，如 model.User（必须内嵌 xgorm.BaseModel / SnowflakeModel 系列）
//	D：gen 生成的 Do 接口，如 query.IUserDo
//
// 调用方只写：
//
//	r := xgorm.NewRepo(q.User.WithContext(ctx), q.User.ID)
//
// 为什么必须从 WithContext 取 Do：*user 上的 As(alias) *user 与 IUserDo 要求的
// As(alias) gen.Dao 签名冲突，*user 不满足自己的接口；WithContext 返回的正好是接口值。
//
// ChainDao 是请求级的：Do 内部是一份 *gorm.DB 副本，构造只是结构体拷贝。
// 事务里用 query.Use(tx) 重新取 q 再 NewRepo。
type ChainDao[T Base, D gen.IGenericsDo[D, *T]] struct {
	do        D           // 当前链，带条件
	original  D           // 初始 Do，Reset 用
	pk        field.Int64 // 主键列
	table     string
	condCount int // Where/Not/Or/Having 的调用次数，写操作守卫用
}

// NewRepo 建立请求级仓储。pk 可选，省略时按 "id" 列名推导。
func WrapDao[T Base, D gen.IGenericsDo[D, *T]](
	do D,
	pk ...field.Int64,
) *ChainDao[T, D] {
	r := &ChainDao[T, D]{do: do, original: do, table: do.TableName()}
	if len(pk) > 0 {
		r.pk = pk[0]
	} else {
		r.pk = field.NewInt64(r.table, "id")
	}
	return r
}

// ---------------------------------------------------------------- 逃生口

// DO 当前链的底层 Do：聚合、ToSQL、自定义 Scan 这类没包装的方法从这里走。
func (r *ChainDao[T, D]) DO() D { return r.do }

// Reset 丢掉所有链式条件，回到构造时的 Do（仍保留 ctx 与连接）。
func (r *ChainDao[T, D]) Reset() *ChainDao[T, D] {
	return &ChainDao[T, D]{do: r.original, original: r.original, pk: r.pk, table: r.table}
}

// PK 主键列表达式。
func (r *ChainDao[T, D]) PK() field.Int64 { return r.pk }

// ToSQL 把链式调用渲染成 SQL，不执行；排查慢查询和单测断言用。
func (r *ChainDao[T, D]) ToSQL(fn func(D)) string { return r.do.ToSQL(fn) }

func (r *ChainDao[T, D]) with(do D, addCond int) *ChainDao[T, D] {
	return &ChainDao[T, D]{
		do:        do,
		original:  r.original,
		pk:        r.pk,
		table:     r.table,
		condCount: r.condCount + addCond,
	}
}

// ---------------------------------------------------------------- 链式

func (r *ChainDao[T, D]) WithContext(ctx context.Context) *ChainDao[T, D] {
	return r.with(r.do.WithContext(ctx), 0)
}
func (r *ChainDao[T, D]) Where(conds ...gen.Condition) *ChainDao[T, D] {
	return r.with(r.do.Where(conds...), 1)
}
func (r *ChainDao[T, D]) Not(conds ...gen.Condition) *ChainDao[T, D] {
	return r.with(r.do.Not(conds...), 1)
}
func (r *ChainDao[T, D]) Or(conds ...gen.Condition) *ChainDao[T, D] {
	return r.with(r.do.Or(conds...), 1)
}
func (r *ChainDao[T, D]) Having(conds ...gen.Condition) *ChainDao[T, D] {
	return r.with(r.do.Having(conds...), 1)
}
func (r *ChainDao[T, D]) Select(cols ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Select(cols...), 0)
}
func (r *ChainDao[T, D]) Omit(cols ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Omit(cols...), 0)
}
func (r *ChainDao[T, D]) Distinct(cols ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Distinct(cols...), 0)
}
func (r *ChainDao[T, D]) Order(cols ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Order(cols...), 0)
}
func (r *ChainDao[T, D]) Group(cols ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Group(cols...), 0)
}
func (r *ChainDao[T, D]) Limit(n int) *ChainDao[T, D]  { return r.with(r.do.Limit(n), 0) }
func (r *ChainDao[T, D]) Offset(n int) *ChainDao[T, D] { return r.with(r.do.Offset(n), 0) }
func (r *ChainDao[T, D]) Join(t schema.Tabler, on ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.Join(t, on...), 0)
}
func (r *ChainDao[T, D]) LeftJoin(t schema.Tabler, on ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.LeftJoin(t, on...), 0)
}
func (r *ChainDao[T, D]) RightJoin(t schema.Tabler, on ...field.Expr) *ChainDao[T, D] {
	return r.with(r.do.RightJoin(t, on...), 0)
}
func (r *ChainDao[T, D]) Preload(fs ...field.RelationField) *ChainDao[T, D] {
	return r.with(r.do.Preload(fs...), 0)
}

// Unscoped 只关掉软删除过滤，不代表有条件，所以不计入 condCount。
func (r *ChainDao[T, D]) Unscoped() *ChainDao[T, D] { return r.with(r.do.Unscoped(), 0) }

func (r *ChainDao[T, D]) Debug() *ChainDao[T, D] { return r.with(r.do.Debug(), 0) }
func (r *ChainDao[T, D]) Session(cfg *gorm.Session) *ChainDao[T, D] {
	return r.with(r.do.Session(cfg), 0)
}
func (r *ChainDao[T, D]) Clauses(cs ...clause.Expression) *ChainDao[T, D] {
	return r.with(r.do.Clauses(cs...), 0)
}
func (r *ChainDao[T, D]) Scopes(fs ...func(gen.Dao) gen.Dao) *ChainDao[T, D] {
	// Scopes 里可能追加条件但看不到；保守算一次，宁可放过守卫也不误伤
	return r.with(r.do.Scopes(fs...), 1)
}
func (r *ChainDao[T, D]) Attrs(as ...field.AssignExpr) *ChainDao[T, D] {
	return r.with(r.do.Attrs(as...), 0)
}
func (r *ChainDao[T, D]) Assign(as ...field.AssignExpr) *ChainDao[T, D] {
	return r.with(r.do.Assign(as...), 0)
}

// ---------------------------------------------------------------- 单条：查不到返回 nil

func (r *ChainDao[T, D]) First() (*T, error) {
	start := time.Now()
	m, err := firstOrNil(r.do.First())
	r.trace("first", start, rowsOf(m), err)
	return m, err
}

func (r *ChainDao[T, D]) Take() (*T, error) {
	start := time.Now()
	m, err := firstOrNil(r.do.Take())
	r.trace("take", start, rowsOf(m), err)
	return m, err
}

func (r *ChainDao[T, D]) Last() (*T, error) {
	start := time.Now()
	m, err := firstOrNil(r.do.Last())
	r.trace("last", start, rowsOf(m), err)
	return m, err
}

// FindById 按主键查，查不到返回 nil。
func (r *ChainDao[T, D]) FindById(id int64) (*T, error) {
	return r.Where(r.pk.Eq(id)).First()
}

func (r *ChainDao[T, D]) FirstOrCreate() (*T, error) {
	start := time.Now()
	m, err := r.do.FirstOrCreate()
	if err != nil {
		err = TranslateGormErr(err)
		r.trace("first_or_create", start, 0, err)
		return nil, err
	}
	if isZeroEntity(m) {
		r.trace("first_or_create", start, 0, nil)
		return nil, nil
	}
	r.trace("first_or_create", start, 1, nil)
	return m, nil
}

func (r *ChainDao[T, D]) FirstOrInit() (*T, error) {
	start := time.Now()
	m, err := r.do.FirstOrInit()
	if err != nil {
		err = TranslateGormErr(err)
		r.trace("first_or_init", start, 0, err)
		return nil, err
	}
	r.trace("first_or_init", start, 1, nil)
	return m, nil
}

// ---------------------------------------------------------------- 列表

func (r *ChainDao[T, D]) Find() ([]*T, error) {
	start := time.Now()
	list, err := r.do.Find()
	if err != nil {
		err = TranslateGormErr(err)
		r.trace("find", start, 0, err)
		return nil, err
	}
	if list == nil {
		list = make([]*T, 0)
	}
	r.trace("find", start, int64(len(list)), nil)
	return list, nil
}

func (r *ChainDao[T, D]) FindIn(ids ...int64) ([]*T, error) {
	if len(ids) == 0 {
		return make([]*T, 0), nil
	}
	return r.Where(r.pk.In(ids...)).Find()
}

func (r *ChainDao[T, D]) FindInBatch(batchSize int, fc func(batch int) error) ([]*T, error) {
	start := time.Now()
	list, err := r.do.FindInBatch(batchSize, func(_ gen.Dao, batch int) error { return fc(batch) })
	err = TranslateGormErr(err)
	r.trace("find_in_batch", start, int64(len(list)), err)
	return list, err
}

func (r *ChainDao[T, D]) FindInBatches(result *[]*T, batchSize int, fc func(batch int) error) error {
	start := time.Now()
	err := r.do.FindInBatches(result, batchSize, func(_ gen.Dao, batch int) error { return fc(batch) })
	err = TranslateGormErr(err)
	rows := int64(0)
	if result != nil {
		rows = int64(len(*result))
	}
	r.trace("find_in_batches", start, rows, err)
	return err
}

func (r *ChainDao[T, D]) Count() (int64, error) {
	start := time.Now()
	n, err := r.do.Count()
	err = TranslateGormErr(err)
	r.trace("count", start, n, err)
	return n, err
}

func (r *ChainDao[T, D]) Exists() (bool, error) {
	n, err := r.Count()
	return n > 0, err
}

func (r *ChainDao[T, D]) ExistsById(id int64) (bool, error) {
	return r.Where(r.pk.Eq(id)).Exists()
}

func (r *ChainDao[T, D]) Pluck(column field.Expr, dest any) error {
	start := time.Now()
	err := TranslateGormErr(r.do.Pluck(column, dest))
	r.trace("pluck", start, 0, err)
	return err
}

func (r *ChainDao[T, D]) Scan(dest any) error {
	start := time.Now()
	err := TranslateGormErr(r.do.Scan(dest))
	r.trace("scan", start, 0, err)
	return err
}

func (r *ChainDao[T, D]) Rows() (*sql.Rows, error) { return r.do.Rows() }
func (r *ChainDao[T, D]) Row() *sql.Row            { return r.do.Row() }

// ---------------------------------------------------------------- 分页

// Page 分页，返回 xresp.Page[*T]（list/total/page/size/pages/hasMore）。
//
//	page == nil  → 不分页查全部，size 被忽略，返回 Size=Total、Pages=1（total=0 时 Pages=0）
//	page != nil  → 从 1 开始；size 为 nil 或非法用 20，上限 MaxPageSize
//
// 超出末页不报错，返回空列表 + 真实 total，前端据此纠正页码。
func (r *ChainDao[T, D]) Page(page, size *int) (xresp.Page[*T], error) {
	if page == nil {
		list, err := r.Find()
		if err != nil {
			return xresp.Page[*T]{}, err
		}
		total := int64(len(list))
		pages := 0
		if total > 0 {
			pages = 1
		}

		return xresp.Page[*T]{
			List:  list,
			Total: total,
			Page:  1,
			Size:  len(list),
			Pages: int64(pages),
		}, nil
	}

	p := *page
	if p < DefaultPage {
		p = DefaultPage
	}
	sz := DefaultPageSize
	if size != nil && *size > 0 {
		sz = *size
	}
	if sz > MaxPageSize {
		sz = MaxPageSize
	}

	start := time.Now()
	list, total, err := r.do.FindByPage((p-1)*sz, sz)
	if err != nil {
		err = TranslateGormErr(err)
		r.trace("page", start, 0, err)
		return xresp.Page[*T]{}, err
	}
	r.trace("page", start, int64(len(list)), nil)
	return xresp.NewPage[*T](p, sz, total, list), nil
}

// ---------------------------------------------------------------- 写入

// Create 插入一条或多条。雪花主键由 Create 回调填，见 snowflake.go。
func (r *ChainDao[T, D]) Create(values ...*T) error {
	start := time.Now()
	err := TranslateGormErr(r.do.Create(values...))
	r.trace("create", start, int64(len(values)), err)
	return err
}

func (r *ChainDao[T, D]) CreateInBatches(values []*T, batchSize int) error {
	start := time.Now()
	err := TranslateGormErr(r.do.CreateInBatches(values, batchSize))
	r.trace("create_in_batches", start, int64(len(values)), err)
	return err
}

// Save 全字段 upsert：主键有值 UPDATE 全部列，没值 INSERT。
func (r *ChainDao[T, D]) Save(values ...*T) error {
	start := time.Now()
	err := TranslateGormErr(r.do.Save(values...))
	r.trace("save", start, int64(len(values)), err)
	return err
}

// Update 单列更新。没有条件直接拒绝（ErrMissingCondition）。
func (r *ChainDao[T, D]) Update(column field.Expr, value any) (int64, error) {
	if err := r.requireCond("update"); err != nil {
		return 0, err
	}
	start := time.Now()
	info, err := r.do.Update(column, value)
	err = TranslateGormErr(err)
	r.trace("update", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

func (r *ChainDao[T, D]) UpdateSimple(cols ...field.AssignExpr) (int64, error) {
	if err := r.requireCond("update_simple"); err != nil {
		return 0, err
	}
	start := time.Now()
	info, err := r.do.UpdateSimple(cols...)
	err = TranslateGormErr(err)
	r.trace("update_simple", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

// Updates 按 struct/map 更新；struct 忽略零值，要写零值用 map 或 UpdateColumns。
func (r *ChainDao[T, D]) Updates(value any) (int64, error) {
	if err := r.requireCond("updates"); err != nil {
		return 0, err
	}
	start := time.Now()
	info, err := r.do.Updates(value)
	err = TranslateGormErr(err)
	r.trace("updates", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

func (r *ChainDao[T, D]) UpdateColumn(column field.Expr, value any) (int64, error) {
	if err := r.requireCond("update_column"); err != nil {
		return 0, err
	}
	start := time.Now()
	info, err := r.do.UpdateColumn(column, value)
	err = TranslateGormErr(err)
	r.trace("update_column", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

func (r *ChainDao[T, D]) UpdateColumns(value any) (int64, error) {
	if err := r.requireCond("update_columns"); err != nil {
		return 0, err
	}
	start := time.Now()
	info, err := r.do.UpdateColumns(value)
	err = TranslateGormErr(err)
	r.trace("update_columns", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

// UpdatesById 按主键更新（自身带条件，不受守卫限制）。
func (r *ChainDao[T, D]) UpdatesById(id int64, value any) (int64, error) {
	return r.Where(r.pk.Eq(id)).Updates(value)
}

// Delete 传实体按主键删；不传时必须有 Where 条件，否则拒绝。
// 软删除表自动 UPDATE deleted_at，物理删除用 Unscoped().Delete。
func (r *ChainDao[T, D]) Delete(values ...*T) (int64, error) {
	if len(values) == 0 {
		if err := r.requireCond("delete"); err != nil {
			return 0, err
		}
	}
	start := time.Now()
	info, err := r.do.Delete(values...)
	err = TranslateGormErr(err)
	r.trace("delete", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

func (r *ChainDao[T, D]) DeleteById(id int64) (int64, error) {
	start := time.Now()
	info, err := r.Where(r.pk.Eq(id)).do.Delete()
	err = TranslateGormErr(err)
	r.trace("delete_by_id", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

func (r *ChainDao[T, D]) DeleteByIDs(ids ...int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	start := time.Now()
	info, err := r.Where(r.pk.In(ids...)).do.Delete()
	err = TranslateGormErr(err)
	r.trace("delete_by_ids", start, info.RowsAffected, err)
	return info.RowsAffected, err
}

// ---------------------------------------------------------------- 内部

// requireCond 写操作守卫：链上没有任何条件就拒绝，避免全表 UPDATE/DELETE。
func (r *ChainDao[T, D]) requireCond(op string) error {
	if r.condCount > 0 {
		return nil
	}
	return xerr.WithCause(xerr.ErrInternal, fmt.Errorf("%w (table=%s op=%s)", ErrMissingCondition, r.table, op))
}

func (r *ChainDao[T, D]) trace(op string, start time.Time, rows int64, err error) {
	if !opLogEnabled.Load() {
		return
	}
	cost := time.Since(start)
	if err != nil {
		logx.Errorf("[xgorm] op=%s table=%s rows=%d cost=%s err=%v", op, r.table, rows, cost, err)
		return
	}
	logx.Infof("[xgorm] op=%s table=%s rows=%d cost=%s", op, r.table, rows, cost)
}

func rowsOf[T any](m *T) int64 {
	if m == nil {
		return 0
	}
	return 1
}

// firstOrNil 把"查不到"抹平成 nil。两条路径都要处理：
// 1. 真库：gorm 返回 ErrRecordNotFound，gen 给的是 nil；
// 2. DryRun/未命中但没有错误：gen 的 singleQuery 会 new 一个零值实体返回。
func firstOrNil[T any](m *T, err error) (*T, error) {
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, TranslateGormErr(err)
	}
	if isZeroEntity(m) {
		return nil, nil
	}
	return m, nil
}

func isZeroEntity[T any](m *T) bool {
	v := reflect.ValueOf(m)
	if !v.IsValid() {
		return true
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		return v.Elem().IsZero()
	}
	return v.IsZero()
}

// TranslateGormErr 把驱动/gorm 错误翻成业务错误；ErrDuplicatedKey 依赖
// gorm.Config{TranslateError: true}，xgorm.New 已开。
func TranslateGormErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return xerr.WithCause(xerr.ErrRecordNotFound, err)
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return xerr.WithCause(xerr.ErrConflict, err)
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return xerr.WithCause(xerr.ErrConflict, err)
	case errors.Is(err, gorm.ErrInvalidData), errors.Is(err, gorm.ErrInvalidValue):
		return xerr.WithCause(xerr.ErrParamInvalid, err)
	default:
		return xerr.Cause(err)
	}
}

// Tx 事务模板。fn 里必须 query.Use(tx) 重新取 q 再 NewRepo：
//
//	err := xgorm.Tx(ctx, svc.DB, func(tx *gorm.DB) error {
//		q := query.Use(tx)
//		return xgorm.NewRepo(q.Order.WithContext(ctx), q.Order.ID).Create(&order)
//	})
func Tx(ctx context.Context, db *gorm.DB, fn func(tx *gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(fn)
}
