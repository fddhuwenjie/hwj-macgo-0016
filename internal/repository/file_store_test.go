package repository_test

import (
	"context"
	"testing"

	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/repository"
)

func TestPersistenceAndRecovery(t *testing.T) {
	dir := t.TempDir()
	j, _ := journal.NewFileJournal(dir + "/journal")
	store, err := repository.NewFileStore(dir+"/store", j)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tenant := domain.NewTenant("t1", "tenant")
	if err := store.SaveTenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	// 重新打开
	store.Close()
	store2, err := repository.NewFileStore(dir+"/store", j)
	if err != nil {
		t.Fatal(err)
	}
	defer store2.Close()
	got, err := store2.GetTenant(ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "t1" {
		t.Fatalf("expected t1, got %s", got.ID)
	}
}
