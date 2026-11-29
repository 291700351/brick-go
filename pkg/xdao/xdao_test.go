package xdao

import (
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/icelee/brick_server/pkg/xerr"
)

func TestNew_EmptyDsn(t *testing.T) {
	if _, err := New(Config{}); err == nil || !strings.Contains(err.Error(), "dsn is empty") {
		t.Fatalf("空 DSN 应报错，实际 %v", err)
	}
	if _, err := New(Config{Dsn: "   "}); err == nil {
		t.Fatalf("空白 DSN 也应报错")
	}
}

func TestTranslateGormErr(t *testing.T) {
	tests := []struct {
		name   string
		in     error
		wanted int
	}{
		{"nil", nil, 0},
		{"查不到", gorm.ErrRecordNotFound, xerr.CodeNotFound},
		{"唯一键冲突", gorm.ErrDuplicatedKey, xerr.CodeConflict},
		{"外键冲突", gorm.ErrForeignKeyViolated, xerr.CodeConflict},
		{"非法数据", gorm.ErrInvalidData, xerr.CodeParamInvalid},
		{"非法值", gorm.ErrInvalidValue, xerr.CodeParamInvalid},
		{"未知错误", errors.New("boom"), xerr.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TranslateGormErr(tt.in)
			if tt.in == nil {
				if got != nil {
					t.Fatalf("nil 应原样返回 nil，实际 %v", got)
				}
				return
			}
			if xerr.Code(got) != tt.wanted {
				t.Fatalf("code = %d, want %d", xerr.Code(got), tt.wanted)
			}
			if !errors.Is(got, tt.in) {
				t.Fatalf("原始错误应保留在 cause，便于排查")
			}
		})
	}
}

func TestTranslateGormErr_KeepsXerr(t *testing.T) {
	// 已经是业务错误时不该被再包一层
	orig := xerr.ErrForbidden
	if got := TranslateGormErr(orig); got != orig {
		t.Fatalf("xerr 应原样返回")
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := map[string]logger.LogLevel{
		"silent": logger.Silent,
		"ERROR":  logger.Error,
		"warn":   logger.Warn,
		"info":   logger.Info,
		" info ": logger.Info,
		"":       logger.Warn,
		"debug":  logger.Warn, // 未识别一律按 warn，不静默丢日志
	}
	for in, want := range tests {
		if got := parseLogLevel(in); got != want {
			t.Fatalf("parseLogLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestLazySql(t *testing.T) {
	got := lazySql("SELECT *\n\tFROM users\n   WHERE id = ?")
	if got != "SELECT * FROM users WHERE id = ?" {
		t.Fatalf("lazySql = %q", got)
	}
}

func TestWithDefault(t *testing.T) {
	if got := withDefault(0, 50); got != 50 {
		t.Fatalf("0 应回退默认值，实际 %d", got)
	}
	if got := withDefault(-1, 10); got != 10 {
		t.Fatalf("负数应回退默认值，实际 %d", got)
	}
	if got := withDefault(8, 10); got != 8 {
		t.Fatalf("显式值应优先，实际 %d", got)
	}
}

func TestWithDuration(t *testing.T) {
	if got := withDuration(0, time.Hour); got != time.Hour {
		t.Fatalf("0 应回退默认值，实际 %v", got)
	}
	if got := withDuration(-time.Second, time.Hour); got != time.Hour {
		t.Fatalf("负数应回退默认值，实际 %v", got)
	}
	if got := withDuration(30*time.Minute, time.Hour); got != 30*time.Minute {
		t.Fatalf("显式值应优先，实际 %v", got)
	}
}
