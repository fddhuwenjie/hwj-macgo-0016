package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"quota-ledger/internal/domain"
)

// Logger 审计日志
type Logger struct {
	mu    sync.Mutex
	file  *os.File
}

func NewLogger(path string) *Logger {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil
	}
	return &Logger{file: f}
}

func (l *Logger) Log(ctx context.Context, action, entityID, detail string) {
	if l == nil || l.file == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := domain.AuditLog{
		ID:        generateID(),
		Timestamp: time.Now().UTC(),
		Actor:     "system",
		Action:    action,
		EntityID:  entityID,
		Detail:    detail,
	}
	data, _ := json.Marshal(entry)
	fmt.Fprintln(l.file, string(data))
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func generateID() string {
	return fmt.Sprintf("audit-%d", time.Now().UnixNano())
}
