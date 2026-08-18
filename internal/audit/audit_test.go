package audit_test

import (
	"context"
	"testing"

	"quota-ledger/internal/audit"
)

func TestAuditLog(t *testing.T) {
	dir := t.TempDir()
	logger := audit.NewLogger(dir + "/audit.log")
	ctx := context.Background()
	logger.Log(ctx, "test", "entity1", "detail")
	logger.Close()
}
