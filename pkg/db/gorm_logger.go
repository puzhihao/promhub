package db

import (
	"context"
	"errors"
	"time"

	"github.com/puzhihao/promhub/pkg/logging"
	gormlogger "gorm.io/gorm/logger"
)

type gormLogger struct {
	slowThreshold time.Duration
}

func NewGormLogger(slowThreshold time.Duration) gormlogger.Interface {
	if slowThreshold <= 0 {
		slowThreshold = 200 * time.Millisecond
	}
	return &gormLogger{slowThreshold: slowThreshold}
}

func (l *gormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return l
}

func (l *gormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	logging.Debugf(msg, data...)
}

func (l *gormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	logging.Debugf(msg, data...)
}

func (l *gormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	logging.Errorf(msg, data...)
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	if err != nil && !errors.Is(err, gormlogger.ErrRecordNotFound) {
		logging.Errorf("gorm sql error elapsed=%s rows=%d err=%v sql=%s", elapsed, rows, err, sql)
		return
	}

	if elapsed >= l.slowThreshold {
		logging.Debugf("gorm slow sql elapsed=%s rows=%d sql=%s", elapsed, rows, sql)
		return
	}

	logging.Debugf("gorm sql elapsed=%s rows=%d sql=%s", elapsed, rows, sql)
}
