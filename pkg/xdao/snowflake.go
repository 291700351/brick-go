package xdao

import (
	"reflect"

	"gorm.io/gorm"

	"github.com/291700351/brick-go/pkg/xid"
)

// 雪花主键在 Create 回调里补号，而不是 BeforeCreate 钩子：
// gorm 看不见内嵌结构上的 BeforeCreate（提升方法不参与钩子查找），
// 但看得见 Statement 里的实际类型，能按接口断言拿到模型。
const snowflakeCallbackName = "xdao:snowflake_id"

// snowflakeModel 由 SnowflakeModel 提供：
//   - SnowflakeId 读当前主键，判断是否需要补号；
//   - AssignSnowflakeID 写主键，必须是指针接收者（值接收者只会改副本）。
type snowflakeModel interface {
	SnowflakeId() int64
	AssignSnowflakeID(id int64)
}

// registerSnowflakeCallback 每个连接注册一次，只影响自己的 Create 链。
func registerSnowflakeCallback(db *gorm.DB) error {
	return db.Callback().Create().Before("gorm:create").Register(snowflakeCallbackName, assignSnowflakeIDs)
}

// assignSnowflakeIDs 给待插入的记录补雪花号：单条、批量、嵌套切片都走这里。
func assignSnowflakeIDs(tx *gorm.DB) {
	if tx.Statement == nil {
		return
	}
	rv := tx.Statement.ReflectValue
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			assignSnowflakeID(rv.Index(i))
		}
	default:
		assignSnowflakeID(rv)
	}
}

func assignSnowflakeID(v reflect.Value) {
	if !v.IsValid() {
		return
	}
	if v.Kind() != reflect.Pointer {
		if !v.CanAddr() {
			return
		}
		v = v.Addr()
	}
	// 只有内嵌了 SnowflakeModel 的模型才满足这个接口，普通自增主键的模型直接跳过。
	m, ok := v.Interface().(snowflakeModel)
	if !ok || m.SnowflakeId() != 0 {
		return
	}
	m.AssignSnowflakeID(xid.NextInt64())
}
