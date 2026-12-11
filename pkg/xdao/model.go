package xdao

import (
	"time"

	"gorm.io/gorm"
)

// Base 是 ChainDao 的泛型约束：模型必须匿名内嵌下面四个基座之一。
//
// 两个方法都定义在基座上，指针方法集会把它提升上来，所以 *model.User 直接满足
// ChainDao[M Base, D ...] 的约束。XdaoBase 只是标记，挡住"自己写了个 ID 字段"
// 的结构体——它没有这个方法，编译期就过不去。
type Base interface {
	GetId() int64
	XdaoBase()
}

// Model 自增主键 + 时间戳 + 软删除（默认基座）。
//
//	ID 交给 MySQL 自增；单库单表、插入后才需要 ID 的场景用它。
type Model struct {
	Id        int64 `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (m Model) GetId() int64 { return m.Id }
func (Model) XdaoBase()      {}

// SnowflakeModel 雪花主键 + 时间戳 + 软删除。
//
// 与 BaseModel 的唯一差别是主键来源：插入前由 Create 回调填 ID（见 snowflake.go），
// 适用于分库分表、需要在写库前就知道 ID、或者要把 ID 直接给前端当单号用的场景。
//
// ID 是 64 位，超过 JS Number 的 2^53，所以 json 输出成字符串，Flutter Web 不会丢位。
type SnowflakeModel struct {
	Id        int64 `gorm:"primaryKey;autoIncrement:false;comment:主键" json:"id,string"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (m *SnowflakeModel) GetId() int64 { return m.Id }
func (*SnowflakeModel) XdaoBase()      {}

// SnowflakeId / AssignSnowflakeID 是给 Create 回调识别用的标记方法。
// 必须用指针接收者：只有 *User 的方法集里才有它们（接口断言看得见提升方法，
// 而反射的 MethodByName 看不见——所以不能用 BeforeCreate 钩子写在这里）。
func (m *SnowflakeModel) SnowflakeId() int64 { return m.Id }

// AssignSnowflakeID 必须用指针接收者：值接收者只会改到一个副本，
// 插入时主键仍是 0（staticcheck 的 SA4005 就是这条）。
func (m *SnowflakeModel) AssignSnowflakeID(id int64) { m.Id = id }
