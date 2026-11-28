package model

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xgorm"
)

// 用户状态
const (
	UserStatusDisabled int8 = 0
	UserStatusNormal   int8 = 1
)

func (*User) TableName() string {
	return "users"
}

// User 用户表模型。
//
// 内嵌 xgorm.BaseModel 后自动满足 xgorm.Repo 的泛型约束，
// 主键、时间戳、软删除都由基座提供。
// 查询代码由仓库根 tools/gen 生成到 internal/query，仓储见 internal/repo。
type User struct {
	xgorm.SnowflakeModel

	Phone    string `gorm:"size:32;uniqueIndex:uk_users_phone;not null;comment:手机号" json:"phone"`
	Name     string `gorm:"size:64;not null;comment:昵称" json:"name"`
	Password string `gorm:"size:128;not null;comment:bcrypt 密码哈希" json:"-"`
	Avatar   string `gorm:"size:255;comment:头像" json:"avatar"`
	Role     string `gorm:"size:32;not null;default:user;comment:角色" json:"role"`
	Status   int8   `gorm:"not null;default:1;comment:1 正常 0 禁用" json:"status"`
}

// SetPassword 生成 bcrypt 哈希，长度校验放在这里避免各处重复。
func (u *User) SetPassword(raw string) error {
	if len(raw) < 6 {
		return xerr.New(xerr.CodeParamInvalid, "密码长度不能小于 6 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return xerr.WithCause(xerr.ErrInternal, err)
	}
	u.Password = string(hash)
	return nil
}

func (u *User) CheckPassword(raw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(raw)) == nil
}

func (u *User) IsDisabled() bool {
	return u.Status != UserStatusNormal
}
