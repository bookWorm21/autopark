package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// LogLevel -
type LogLevel string

const (
	// ErrorLevel -
	ErrorLevel LogLevel = "error"
	// WarnLevel -
	WarnLevel LogLevel = "warn"
	// InfoLevel -
	InfoLevel LogLevel = "info"
	// DebugLevel -
	DebugLevel LogLevel = "debug"
	// PanicLevel -
	PanicLevel LogLevel = "panic"
	// FatalLevel -
	FatalLevel LogLevel = "fatal"
)

func (l LogLevel) toZapLevel() zapcore.Level {
	switch l {
	case ErrorLevel:
		return zap.ErrorLevel
	case WarnLevel:
		return zap.WarnLevel
	case InfoLevel:
		return zap.InfoLevel
	case DebugLevel:
		return zap.DebugLevel
	case PanicLevel:
		return zap.PanicLevel
	case FatalLevel:
		return zap.FatalLevel
	default:
		return zap.InfoLevel
	}
}
