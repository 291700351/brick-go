package repo

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"api/internal/model"

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/291700351/brick-go/pkg/xerr"
	"github.com/291700351/brick-go/pkg/xid"
)

// UserRepo 用户仓储：手写，不依赖任何代码生成器。
//
// 三条约定：
//   - 只吃 ctx：事务、多库路由都从 ctx 里取，所以一个 repo 实例只服务一个请求；
//   - 不返回 gorm 错误：一律过 xdao.TranslateGormErr，logic 只认 xerr；
//   - 查询写在 repo 里，logic 不出现 *gorm.DB（换库、加索引时只改这一层）。
type UserRepo struct {
	ctx context.Context
}

func NewUserRepo(ctx context.Context) *UserRepo {
	return &UserRepo{ctx: ctx}
}

// db 取当前请求的连接：ctx 里有事务就用事务，xdao.WithDB 指定了库就用那个库。
func (r *UserRepo) db() *gorm.DB {
	return xdao.DB(r.ctx)
}

// FindById 查不到返回 xerr.ErrRecordNotFound，调用方不用判空。
func (r *UserRepo) FindById(id int64) (*model.User, error) {
	var entity model.User
	if err := r.db().First(&entity, id).Error; err != nil {
		return nil, xdao.TranslateGormErr(err)
	}
	return &entity, nil
}

// FindByPhone 登录用：手机号查不到是正常分支，用 found 区分"没有"和"出错"。
func (r *UserRepo) FindByPhone(phone string) (entity *model.User, found bool, err error) {
	var u model.User
	if err = r.db().Where("phone = ?", phone).First(&u).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, xdao.TranslateGormErr(err)
	}
	return &u, true, nil
}

// ExistsByPhone 重复校验。excludeId 非 0 时排除自己（改手机号场景）。
func (r *UserRepo) ExistsByPhone(phone string, excludeId int64) (bool, error) {
	q := r.db().Model(&model.User{}).Where("phone = ?", phone)
	if excludeId != 0 {
		q = q.Where("id <> ?", excludeId)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, xdao.TranslateGormErr(err)
	}
	return count > 0, nil
}

// Create 主键是雪花号，落库前补号；唯一索引冲突会被翻译成 xerr.ErrConflict。
func (r *UserRepo) Create(entity *model.User) error {
	if entity.Id == 0 {
		entity.Id = xid.NextInt64()
	}
	if err := r.db().Create(entity).Error; err != nil {
		return xdao.TranslateGormErr(err)
	}
	return nil
}

// UpdatesById 按主键更新，受影响行数为 0 说明记录没了。
func (r *UserRepo) UpdatesById(id int64, updates map[string]any) (int64, error) {
	res := r.db().Model(&model.User{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return 0, xdao.TranslateGormErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return 0, xerr.ErrRecordNotFound
	}
	return res.RowsAffected, nil
}

// DeleteById 软删除（模型内嵌 xdao.SnowflakeModel，带 DeletedAt）。
func (r *UserRepo) DeleteById(id int64) error {
	res := r.db().Delete(&model.User{}, id)
	if res.Error != nil {
		return xdao.TranslateGormErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return xerr.ErrRecordNotFound
	}
	return nil
}

// List 分页查询：条件在 repo 里拼，翻页交给 xdao.Page。
// 列表接口不要返回密码哈希，select 里已经排掉。
func (r *UserRepo) List(keyword string, status *int8, page, size int) ([]*model.User, int64, error) {
	q := r.db().Model(&model.User{}).Select("id", "phone", "name", "avatar", "role", "status", "created_at", "updated_at")
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("phone LIKE ? OR name LIKE ?", like, like)
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, xdao.TranslateGormErr(err)
	}

	var list []*model.User
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, xdao.TranslateGormErr(err)
	}
	return list, total, nil
}

// ListByIds 批量取，避免循环单查（N+1）。
func (r *UserRepo) ListByIds(ids []int64) ([]*model.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []*model.User
	if err := r.db().Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, xdao.TranslateGormErr(err)
	}
	return list, nil
}
