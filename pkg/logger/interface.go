package logger

import "context"

// Logger -
type Logger interface {
	Debug(ctx context.Context, msg string, fields ...Field)
	Info(ctx context.Context, msg string, fields ...Field)
	Warn(ctx context.Context, msg string, fields ...Field)
	Error(ctx context.Context, msg string, fields ...Field)
	Fatal(ctx context.Context, msg string, fields ...Field)

	// With создаёт дочерний логгер с дополнительными полями.
	With(fields ...Field) Logger

	// Named создаёт именованный дочерний логгер (добавляет имя через точку).
	Named(name string) Logger
}
