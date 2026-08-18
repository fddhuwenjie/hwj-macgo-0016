package application_test

import (
	"context"
	"quota-ledger/internal/application"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/query"
	"quota-ledger/internal/repository"
	"testing"
)

func TestBug09AllocateUsesNewestActiveVersion(t *testing.T) {
	ctx := context.Background()
	repo, _ := repository.NewFileStore(t.TempDir(), nil)
	_ = repo.SavePool(ctx, domain.NewQuotaPool("p", "t", "p"))
	_ = repo.SaveQuotaVersion(ctx, domain.NewQuotaVersion("v1", "p", 1, 100, true))
	_ = repo.SaveQuotaVersion(ctx, domain.NewQuotaVersion("v2", "p", 2, 200, true))
	svc := application.NewService(repo, nil, nil, query.NewService(repo), nil, nil)
	if _, err := svc.Allocate(ctx, application.AllocateCommand{PoolID: "p", Amount: 10, RequestID: "r", ExpectedVersion: 2}); err != nil {
		t.Fatal(err)
	}
}
