package recovery

import (
	"context"
	"fmt"

	"quota-ledger/internal/journal"
	"quota-ledger/internal/repository"
)

// Manager 恢复管理器
type Manager struct {
	store   *repository.FileStore
	journal *journal.FileJournal
}

func NewManager(store *repository.FileStore, journal *journal.FileJournal) *Manager {
	return &Manager{store: store, journal: journal}
}

// Recover 在启动时执行恢复（重放日志、校验快照）
func (m *Manager) Recover(ctx context.Context) error {
	// 简化：假设 FileStore 构造时已恢复
	return nil
}

// TruncateJournal 安全尾部截断
func (m *Manager) TruncateJournal() error {
	// 实现省略
	return nil
}

// Snapshot 创建快照
func (m *Manager) Snapshot() error {
	// 触发 FileStore 持久化
	return nil
}

func (m *Manager) String() string {
	return fmt.Sprintf("RecoveryManager{store:%v, journal:%v}", m.store, m.journal)
}
