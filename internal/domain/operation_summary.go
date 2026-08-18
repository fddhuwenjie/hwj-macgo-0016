package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// OperationSummary 用于幂等键，基于租户、配额池和操作摘要
type OperationSummary struct {
	TenantID  string `json:"tenant_id"`
	PoolID    string `json:"pool_id"`
	Operation string `json:"operation"`
	Digest    string `json:"digest"` // 操作内容的哈希
}

func NewOperationSummary(tenantID, poolID, operation string, content []byte) OperationSummary {
	h := sha256.Sum256(content)
	return OperationSummary{
		TenantID:  tenantID,
		PoolID:    poolID,
		Operation: operation,
		Digest:    hex.EncodeToString(h[:]),
	}
}

func (o OperationSummary) Key() string {
	return fmt.Sprintf("%s:%s:%s:%s", o.TenantID, o.PoolID, o.Operation, o.Digest)
}
