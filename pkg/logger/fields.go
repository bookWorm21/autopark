package logger

import "go.uber.org/zap"

// Error -
func Error(err error) Field {
	return zap.Error(err)
}
