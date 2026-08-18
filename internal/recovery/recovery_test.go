package recovery_test

import (
	"context"
	"testing"

	"quota-ledger/internal/journal"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
)

func TestRecoveryManager(t *testing.T) {
	dir := t.TempDir()
	j, _ := journal.NewFileJournal(dir + "/journal")
	store, _ := repository.NewFileStore(dir+"/store", j)
	rec := recovery.NewManager(store, j)
	if err := rec.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
}
