package recovery

import (
	"os"
)

// SafeTruncate 安全尾部截断日志
func (m *Manager) SafeTruncate() error {
	path := m.journal.GetPath()
	// 截断到空
	return os.Truncate(path, 0)
}
