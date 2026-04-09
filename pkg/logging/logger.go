package logging

import (
	"strings"

	"k8s.io/klog/v2"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var currentLevel = LevelInfo

func Configure(level string) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "", "info":
		currentLevel = LevelInfo
	case "debug":
		currentLevel = LevelDebug
	case "warn", "warning":
		currentLevel = LevelWarn
	case "error":
		currentLevel = LevelError
	default:
		currentLevel = LevelInfo
		klog.Warningf("unknown log level %q, fallback to info", level)
	}
}

func Debugf(format string, args ...interface{}) {
	if currentLevel <= LevelDebug {
		klog.Infof(format, args...)
	}
}

func Info(args ...interface{}) {
	if currentLevel <= LevelInfo {
		klog.Info(args...)
	}
}

func Infof(format string, args ...interface{}) {
	if currentLevel <= LevelInfo {
		klog.Infof(format, args...)
	}
}

func Warningf(format string, args ...interface{}) {
	if currentLevel <= LevelWarn {
		klog.Warningf(format, args...)
	}
}

func Errorf(format string, args ...interface{}) {
	if currentLevel <= LevelError {
		klog.Errorf(format, args...)
	}
}
