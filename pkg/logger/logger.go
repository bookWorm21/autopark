package logger

import (
	"context"
	"fmt"

	"autopark/pkg/env"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Field -
type Field = zap.Field

type zapLogger struct {
	logger *zap.Logger
}

// NewZapLogger -
func NewZapLogger(level LogLevel, env env.Env) (Logger, error) {
	var cfg zap.Config
	if env.IsDev() {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		cfg = zap.NewProductionConfig()
	}

	cfg.Level = zap.NewAtomicLevelAt(level.toZapLevel())

	l, err := cfg.Build(
		zap.AddCaller(),
		zap.AddCallerSkip(1), // чтобы caller указывал на вызывающий код, а не на обёртку
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	if err != nil {
		return nil, fmt.Errorf("build zap logger: %w", err)
	}

	return &zapLogger{logger: l}, nil
}

// NewZapLoggerFromCore -
func NewZapLoggerFromCore(core zapcore.Core, opts ...zap.Option) Logger {
	return &zapLogger{logger: zap.New(core, opts...)}
}

func (z zapLogger) Debug(_ context.Context, msg string, fields ...Field) {
	z.logger.Debug(msg, fields...)
}

func (z zapLogger) Info(_ context.Context, msg string, fields ...Field) {
	z.logger.Info(msg, fields...)
}

func (z zapLogger) Warn(_ context.Context, msg string, fields ...Field) {
	z.logger.Warn(msg, fields...)
}

func (z zapLogger) Error(_ context.Context, msg string, fields ...Field) {
	z.logger.Error(msg, fields...)
}

func (z zapLogger) Fatal(_ context.Context, msg string, fields ...Field) {
	z.logger.Fatal(msg, fields...)
}

func (z zapLogger) With(fields ...Field) Logger {
	return &zapLogger{logger: z.logger.With(fields...)}
}

func (z zapLogger) Named(name string) Logger {
	return &zapLogger{logger: z.logger.Named(name)}
}
