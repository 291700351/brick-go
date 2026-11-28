package xgorm

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Logger 把 GORM 的 SQL 日志接到 go-zero 的 logx，
// 这样一条链路（HTTP access log + SQL）用同一个 requestId 串起来。
type Logger struct {
	log            logx.Logger
	level          logger.LogLevel
	slowThreshold  time.Duration
	ignoreNotFound bool
}

// NewLogger 由 Config 构造，实现 gorm.io/gorm/logger.Interface。
func NewLogger(cfg Config) logger.Interface {
	return &Logger{
		log:            logx.WithContext(context.Background()),
		level:          parseLogLevel(cfg.LogLevel),
		slowThreshold:  withDuration(cfg.SlowThreshold, 200*time.Millisecond),
		ignoreNotFound: cfg.IgnoreNotFoundError,
	}
}

func (l *Logger) LogMode(level logger.LogLevel) logger.Interface {
	clone := *l
	clone.level = level
	return &clone
}

func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Info {
		l.log.WithContext(ctx).Infof(msg, args...)
	}
}

func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Warn {
		l.log.WithContext(ctx).Slowf(msg, args...)
	}
}

func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Error {
		l.log.WithContext(ctx).Errorf(msg, args...)
	}
}

func (l *Logger) Trace(ctx context.Context, begin time.Time,
	fc func() (sql string, rowsAffected int64), err error,
) {
	if l.level <= logger.Silent {
		return
	}

	sql, rows := fc()
	elapsed := time.Since(begin)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) && l.ignoreNotFound {
			return
		}
		if l.level >= logger.Error {
			l.log.WithContext(ctx).Errorf("[GORM] %s | rows=%d | cost=%s | err=%v", lazySql(sql), rows, elapsed, err)
		}
		return
	}

	if elapsed > l.slowThreshold && l.level >= logger.Warn {
		l.log.WithContext(ctx).Slowf("[GORM] SLOW %s | rows=%d | cost=%s", lazySql(sql), rows, elapsed)
		return
	}

	if l.level >= logger.Info {
		l.log.WithContext(ctx).Infof("[GORM] %s | rows=%d | cost=%s", lazySql(sql), rows, elapsed)
	}
}

// lazySql 压掉换行和重复空格，单行日志更好检索。
func lazySql(sql string) string {
	sql = strings.ReplaceAll(sql, "\n", " ")
	return strings.Join(strings.Fields(sql), " ")
}

func parseLogLevel(level string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
