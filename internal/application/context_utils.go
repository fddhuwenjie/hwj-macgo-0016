package application

import (
	"context"
	"time"
)

// WithTimeout 创建带超时的上下文
func WithTimeout(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, timeout)
}
