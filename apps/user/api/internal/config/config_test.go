package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
)

// 配置里 DB 直接嵌 xdao.Config，这里守住两件事：
//   - etc/user-api.yaml 能被 go-zero 的 conf 读进来（时间字段必须带单位）
//   - 缺省值来自 xdao.Config 的 tag，不是模板里另抄的一份
func TestLoadEtcYaml(t *testing.T) {
	var c Config
	require.NoError(t, conf.Load("../../etc/user-api.yaml", &c))

	assert.Equal(t, "mysql", c.DB.Driver)
	assert.Equal(t, 100, c.DB.MaxOpenConns)
	assert.Equal(t, 20, c.DB.MaxIdleConns)
	assert.Equal(t, time.Hour, c.DB.ConnMaxLifetime)
	assert.Equal(t, 30*time.Minute, c.DB.ConnMaxIdleTime)
	assert.Equal(t, 200*time.Millisecond, c.DB.SlowThreshold)
	assert.Equal(t, "info", c.DB.LogLevel)
	assert.Contains(t, c.DB.Dsn, "CHANGE_ME")
}

// 不写 DB 段时的兜底：默认 mysql、100/20 连接、1h 生命周期——和老模板的行为一致。
func TestDefaultsWithoutDB(t *testing.T) {
	var c Config
	require.NoError(t, conf.LoadFromYamlBytes([]byte("Name: x\nHost: 0.0.0.0\nPort: 8888\n"), &c))

	assert.Equal(t, "mysql", c.DB.Driver)
	assert.Equal(t, 100, c.DB.MaxOpenConns)
	assert.Equal(t, 20, c.DB.MaxIdleConns)
	assert.Equal(t, time.Hour, c.DB.ConnMaxLifetime)
	assert.Equal(t, 200*time.Millisecond, c.DB.SlowThreshold)
	assert.Empty(t, c.DB.Dsn)
}
