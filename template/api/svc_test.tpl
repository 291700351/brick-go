// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}

package svc

import (
	"testing"

	"{{.projectPkg}}/internal/config"

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 只有配了 DB.Dsn 才构造 ServiceContext：构造即连库，空配置会直接 panic。
// CI 上没有库就自动跳过，别把测试写死成"必须有 MySQL"。
func TestNewServiceContext(t *testing.T) {
	c := config.Config{}
	if c.DB.Dsn == "" {
		t.Skip("未配置 DB.Dsn，跳过 ServiceContext 构造")
	}

	svcCtx := NewServiceContext(c)
	require.NotNil(t, svcCtx)
	assert.Equal(t, c, svcCtx.Config)
	// 连接池注册到 xdao 默认槽位，gen 生成的 DAO / Transaction 从这里取连接
	assert.NotNil(t, xdao.Default())
}
