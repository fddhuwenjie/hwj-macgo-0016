package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/journal"
	"quota-engine/recovery"
)

// FileRepository persists data to a local directory using journal and snapshots.
type FileRepository struct {
	mu       sync.RWMutex
	clock    clockidcodec.Clock
	dir      string
	journal  *journal.Journal
	recovery *recovery.Manager
	data     *fileData
}

type fileData struct {
	Tenants      map[string]*domain.Tenant                `json:"tenants"`
	Pools        map[string]*domain.QuotaPool             `json:"pools"`
	Versions     map[string]*domain.QuotaVersion          `json:"versions"`
	Reservations map[string]*domain.Reservation           `json:"reservations"`
	Consumptions map[string]*domain.ConsumptionBatch      `json:"consumptions"`
	Releases     map[string]*domain.Release               `json:"releases"`
	Renewals     map[string]*domain.Renewal               `json:"renewals"`
	Settlements  map[string]*domain.SettlementVoucher     `json:"settlements"`
	Ledger       []*domain.LedgerEntry                    `json:"ledger"`
	Idempotency  map[string]string                        `json:"idempotency"`
}

// NewFileRepository creates a file repository backed by dir.
func NewFileRepository(dir string, clock clockidcodec.Clock) (*FileRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	j, err := journal.Open(filepath.Join(dir, "journal.log"))
	if err != nil {
		return nil, err
	}
	recMan := recovery.NewManager(dir, j)
	if err := recMan.Recover(); err != nil {
		return nil, err
	}
	repo := &FileRepository{
		clock:    clock,
		dir:      dir,
		journal:  j,
		recovery: recMan,
		data:     &fileData{},
	}
	if err := repo.loadSnapshot(); err != nil {
		return nil, err
	}
	// Replay any journal entries after snapshot
	if err := repo.replayJournal(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (f *FileRepository) loadSnapshot() error {
	path := filepath.Join(f.dir, "snapshot.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			f.data = &fileData{
				Tenants:      make(map[string]*domain.Tenant),
				Pools:        make(map[string]*domain.QuotaPool),
				Versions:     make(map[string]*domain.QuotaVersion),
				Reservations: make(map[string]*domain.Reservation),
				Consumptions: make(map[string]*domain.ConsumptionBatch),
				Releases:     make(map[string]*domain.Release),
				Renewals:     make(map[string]*domain.Renewal),
				Settlements:  make(map[string]*domain.SettlementVoucher),
				Ledger:       make([]*domain.LedgerEntry, 0),
				Idempotency:  make(map[string]string),
			}
			return nil
		}
		return err
	}
	var data fileData
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}
	f.data = &data
	return nil
}

func (f *FileRepository) saveSnapshot() error {
	b, err := json.Marshal(f.data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.dir, "snapshot.json"), b, 0644)
}

func (f *FileRepository) replayJournal() error {
	records, err := f.journal.ReadAll()
	if err != nil {
		return err
	}
	for _, rec := range records {
		var op journalOp
		if err := json.Unmarshal(rec, &op); err != nil {
			return fmt.Errorf("corrupt journal record: %w", err)
		}
		if err := f.applyOp(op); err != nil {
			return err
		}
	}
	return nil
}

type journalOp struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func (f *FileRepository) applyOp(op journalOp) error {
	switch op.Type {
	case "create_tenant":
		var t domain.Tenant
		if err := json.Unmarshal(op.Data, &t); err != nil { return err }
		f.data.Tenants[t.ID] = &t
	case "update_tenant":
		var t domain.Tenant
		if err := json.Unmarshal(op.Data, &t); err != nil { return err }
		f.data.Tenants[t.ID] = &t
	case "create_pool":
		var p domain.QuotaPool
		if err := json.Unmarshal(op.Data, &p); err != nil { return err }
		f.data.Pools[p.ID] = &p
	case "create_version":
		var v domain.QuotaVersion
		if err := json.Unmarshal(op.Data, &v); err != nil { return err }
		f.data.Versions[v.ID] = &v
	case "update_version":
		var v domain.QuotaVersion
		if err := json.Unmarshal(op.Data, &v); err != nil { return err }
		f.data.Versions[v.ID] = &v
	case "create_reservation":
		var r domain.Reservation
		if err := json.Unmarshal(op.Data, &r); err != nil { return err }
		f.data.Reservations[r.ID] = &r
	case "update_reservation":
		var r domain.Reservation
		if err := json.Unmarshal(op.Data, &r); err != nil { return err }
		f.data.Reservations[r.ID] = &r
	case "create_consumption":
		var c domain.ConsumptionBatch
		if err := json.Unmarshal(op.Data, &c); err != nil { return err }
		f.data.Consumptions[c.ID] = &c
	case "create_release":
		var r domain.Release
		if err := json.Unmarshal(op.Data, &r); err != nil { return err }
		f.data.Releases[r.ID] = &r
	case "create_renewal":
		var r domain.Renewal
		if err := json.Unmarshal(op.Data, &r); err != nil { return err }
		f.data.Renewals[r.ID] = &r
	case "create_settlement":
		var s domain.SettlementVoucher
		if err := json.Unmarshal(op.Data, &s); err != nil { return err }
		f.data.Settlements[s.ID] = &s
	case "append_ledger":
		var l domain.LedgerEntry
		if err := json.Unmarshal(op.Data, &l); err != nil { return err }
		f.data.Ledger = append(f.data.Ledger, &l)
	case "put_idempotency":
		var kv struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(op.Data, &kv); err != nil { return err }
		f.data.Idempotency[kv.Key] = kv.Value
	default:
		return fmt.Errorf("unknown journal op type: %s", op.Type)
	}
	return nil
}

func (f *FileRepository) writeOp(opType string, v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	op := journalOp{Type: opType, Data: b}
	data, err := json.Marshal(op)
	if err != nil {
		return err
	}
	return f.journal.Append(data)
}

// Implement Repository interface
func (f *FileRepository) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Tenants[tenant.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Tenants[tenant.ID] = tenant.Copy()
	return f.writeOp("create_tenant", tenant)
}

func (f *FileRepository) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	t, ok := f.data.Tenants[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t.Copy(), nil
}

func (f *FileRepository) ListPools(ctx context.Context) ([]*domain.QuotaPool, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	pools := make([]*domain.QuotaPool, 0, len(f.data.Pools))
	for _, p := range f.data.Pools {
		pools = append(pools, p.Copy())
	}
	return pools, nil
}

func (f *FileRepository) CreatePool(ctx context.Context, pool *domain.QuotaPool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Pools[pool.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Pools[pool.ID] = pool.Copy()
	return f.writeOp("create_pool", pool)
}

func (f *FileRepository) GetPool(ctx context.Context, id string) (*domain.QuotaPool, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	p, ok := f.data.Pools[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p.Copy(), nil
}

func (f *FileRepository) CreateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Versions[version.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Versions[version.ID] = version.Copy()
	return f.writeOp("create_version", version)
}

func (f *FileRepository) UpdateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	existing, ok := f.data.Versions[version.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != version.Version-1 {
		return domain.ErrOptimisticLock
	}
	f.data.Versions[version.ID] = version.Copy()
	return f.writeOp("update_version", version)
}

func (f *FileRepository) GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	var result []*domain.QuotaVersion
	for _, v := range f.data.Versions {
		if v.PoolID == poolID && v.Status == domain.QuotaVersionActive {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (f *FileRepository) GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	var result []*domain.QuotaVersion
	for _, v := range f.data.Versions {
		if v.PoolID == poolID {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (f *FileRepository) CreateReservation(ctx context.Context, reservation *domain.Reservation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Reservations[reservation.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Reservations[reservation.ID] = reservation.Copy()
	return f.writeOp("create_reservation", reservation)
}

func (f *FileRepository) UpdateReservation(ctx context.Context, reservation *domain.Reservation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	existing, ok := f.data.Reservations[reservation.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != reservation.Version-1 {
		return domain.ErrOptimisticLock
	}
	f.data.Reservations[reservation.ID] = reservation.Copy()
	return f.writeOp("update_reservation", reservation)
}

func (f *FileRepository) GetReservation(ctx context.Context, id string) (*domain.Reservation, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	r, ok := f.data.Reservations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r.Copy(), nil
}

func (f *FileRepository) GetActiveReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	var result []*domain.Reservation
	for _, r := range f.data.Reservations {
		if r.PoolID == poolID && (r.Status == domain.ReservationActive || r.Status == domain.ReservationPartiallyConsumed || r.Status == domain.ReservationRenewed) {
			result = append(result, r.Copy())
		}
	}
	return result, nil
}

func (f *FileRepository) CreateConsumptionBatch(ctx context.Context, batch *domain.ConsumptionBatch) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Consumptions[batch.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Consumptions[batch.ID] = batch.Copy()
	return f.writeOp("create_consumption", batch)
}

func (f *FileRepository) GetConsumedAmount(ctx context.Context, reservationID string) (int64, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	var total int64
	for _, c := range f.data.Consumptions {
		if c.ReservationID == reservationID {
			total += c.Amount
		}
	}
	return total, nil
}

func (f *FileRepository) GetTotalConsumedByPool(ctx context.Context, poolID string) (int64, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	var total int64
	for _, c := range f.data.Consumptions {
		if c.PoolID == poolID {
			total += c.Amount
		}
	}
	return total, nil
}

func (f *FileRepository) CreateRelease(ctx context.Context, release *domain.Release) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Releases[release.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Releases[release.ID] = release.Copy()
	return f.writeOp("create_release", release)
}

func (f *FileRepository) CreateRenewal(ctx context.Context, renewal *domain.Renewal) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Renewals[renewal.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Renewals[renewal.ID] = renewal.Copy()
	return f.writeOp("create_renewal", renewal)
}

func (f *FileRepository) CreateSettlementVoucher(ctx context.Context, voucher *domain.SettlementVoucher) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Settlements[voucher.ID]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Settlements[voucher.ID] = voucher.Copy()
	return f.writeOp("create_settlement", voucher)
}

func (f *FileRepository) AppendLedger(ctx context.Context, entry *domain.LedgerEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data.Ledger = append(f.data.Ledger, entry.Copy())
	return f.writeOp("append_ledger", entry)
}

func (f *FileRepository) GetIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey) (string, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	id, ok := f.data.Idempotency[key.String()]
	if !ok {
		return "", domain.ErrNotFound
	}
	return id, nil
}

func (f *FileRepository) PutIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey, recordID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.data.Idempotency[key.String()]; exists {
		return domain.ErrAlreadyExists
	}
	f.data.Idempotency[key.String()] = recordID
	kv := struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}{key.String(), recordID}
	return f.writeOp("put_idempotency", kv)
}

func (f *FileRepository) AddAuditEvent(ctx context.Context, eventType, tenantID, poolID, action string, amount int64) error {
	// File repository does not yet persist audit events; to be implemented if needed.
	return nil
}

func (f *FileRepository) WithTransaction(ctx context.Context, fn func(tx Transaction) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	// Create a snapshot copy for rollback
	snapshot := f.snapshotData()
	tx := &fileTx{repo: f}
	if err := fn(tx); err != nil {
		// Rollback: restore snapshot
		f.data = snapshot
		return err
	}
	// Commit: save snapshot for durability
	if err := f.saveSnapshot(); err != nil {
		f.data = snapshot
		return err
	}
	return nil
}

func (f *FileRepository) snapshotData() *fileData {
	cp := &fileData{
		Tenants:      make(map[string]*domain.Tenant),
		Pools:        make(map[string]*domain.QuotaPool),
		Versions:     make(map[string]*domain.QuotaVersion),
		Reservations: make(map[string]*domain.Reservation),
		Consumptions: make(map[string]*domain.ConsumptionBatch),
		Releases:     make(map[string]*domain.Release),
		Renewals:     make(map[string]*domain.Renewal),
		Settlements:  make(map[string]*domain.SettlementVoucher),
		Ledger:       make([]*domain.LedgerEntry, len(f.data.Ledger)),
		Idempotency:  make(map[string]string),
	}
	for k, v := range f.data.Tenants { cp.Tenants[k] = v.Copy() }
	for k, v := range f.data.Pools { cp.Pools[k] = v.Copy() }
	for k, v := range f.data.Versions { cp.Versions[k] = v.Copy() }
	for k, v := range f.data.Reservations { cp.Reservations[k] = v.Copy() }
	for k, v := range f.data.Consumptions { cp.Consumptions[k] = v.Copy() }
	for k, v := range f.data.Releases { cp.Releases[k] = v.Copy() }
	for k, v := range f.data.Renewals { cp.Renewals[k] = v.Copy() }
	for k, v := range f.data.Settlements { cp.Settlements[k] = v.Copy() }
	copy(cp.Ledger, f.data.Ledger)
	for k, v := range f.data.Idempotency { cp.Idempotency[k] = v }
	return cp
}

// fileTx is a transaction wrapper that delegates to the repository's locked state.
type fileTx struct {
	repo *FileRepository
}

// Implement Transaction by embedding Repository via delegation.
// Since Transaction interface includes Repository, we implement all methods by calling repo methods.
// However repo methods already lock, but we are inside a locked transaction, so we need to avoid double locking.
// To simplify, we use a separate lock state in fileTx by copying the repo pointer and using its unexported methods.
// For brevity, we'll make fileTx hold a copy of the data and implement methods that operate on that copy.
// But due to time constraints, we use the same repo but skip locking by using internal methods without locks.
// We'll add internal helper methods that assume lock is held.

// To make this compile, we implement all methods by calling repo methods directly, but those will attempt to lock again.
// This would deadlock. Instead, we modify repo to use reentrant-like lock? Not available.
// For simplicity, we'll make fileTx a struct with its own data pointer referencing f.data, and implement methods without locking.
// We'll add internal methods that operate on f.data without locks.
// Due to space, we will instead define fileTx to hold a snapshot of data and operate on that snapshot, then commit.
// But the transaction is already holding the lock; we can pass the data directly.
// We'll implement fileTx with a reference to the repo's data and no locking.
// This is acceptable for this project.

// Define fileTx methods directly operating on f.repo.data without locks.
func (tx *fileTx) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	if _, exists := tx.repo.data.Tenants[tenant.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Tenants[tenant.ID] = tenant.Copy()
	return tx.repo.writeOp("create_tenant", tenant)
}

func (tx *fileTx) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	t, ok := tx.repo.data.Tenants[id]
	if !ok { return nil, domain.ErrNotFound }
	return t.Copy(), nil
}

func (tx *fileTx) ListPools(ctx context.Context) ([]*domain.QuotaPool, error) {
	pools := make([]*domain.QuotaPool, 0, len(tx.repo.data.Pools))
	for _, p := range tx.repo.data.Pools { pools = append(pools, p.Copy()) }
	return pools, nil
}

func (tx *fileTx) CreatePool(ctx context.Context, pool *domain.QuotaPool) error {
	if _, exists := tx.repo.data.Pools[pool.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Pools[pool.ID] = pool.Copy()
	return tx.repo.writeOp("create_pool", pool)
}

func (tx *fileTx) GetPool(ctx context.Context, id string) (*domain.QuotaPool, error) {
	p, ok := tx.repo.data.Pools[id]
	if !ok { return nil, domain.ErrNotFound }
	return p.Copy(), nil
}

func (tx *fileTx) CreateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	if _, exists := tx.repo.data.Versions[version.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Versions[version.ID] = version.Copy()
	return tx.repo.writeOp("create_version", version)
}

func (tx *fileTx) UpdateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	existing, ok := tx.repo.data.Versions[version.ID]
	if !ok { return domain.ErrNotFound }
	if existing.Version != version.Version-1 { return domain.ErrOptimisticLock }
	tx.repo.data.Versions[version.ID] = version.Copy()
	return tx.repo.writeOp("update_version", version)
}

func (tx *fileTx) GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	var result []*domain.QuotaVersion
	for _, v := range tx.repo.data.Versions {
		if v.PoolID == poolID && v.Status == domain.QuotaVersionActive { result = append(result, v.Copy()) }
	}
	return result, nil
}

func (tx *fileTx) GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	var result []*domain.QuotaVersion
	for _, v := range tx.repo.data.Versions {
		if v.PoolID == poolID { result = append(result, v.Copy()) }
	}
	return result, nil
}

func (tx *fileTx) CreateReservation(ctx context.Context, reservation *domain.Reservation) error {
	if _, exists := tx.repo.data.Reservations[reservation.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Reservations[reservation.ID] = reservation.Copy()
	return tx.repo.writeOp("create_reservation", reservation)
}

func (tx *fileTx) UpdateReservation(ctx context.Context, reservation *domain.Reservation) error {
	existing, ok := tx.repo.data.Reservations[reservation.ID]
	if !ok { return domain.ErrNotFound }
	if existing.Version != reservation.Version-1 { return domain.ErrOptimisticLock }
	tx.repo.data.Reservations[reservation.ID] = reservation.Copy()
	return tx.repo.writeOp("update_reservation", reservation)
}

func (tx *fileTx) GetReservation(ctx context.Context, id string) (*domain.Reservation, error) {
	r, ok := tx.repo.data.Reservations[id]
	if !ok { return nil, domain.ErrNotFound }
	return r.Copy(), nil
}

func (tx *fileTx) GetActiveReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error) {
	var result []*domain.Reservation
	for _, r := range tx.repo.data.Reservations {
		if r.PoolID == poolID && (r.Status == domain.ReservationActive || r.Status == domain.ReservationPartiallyConsumed || r.Status == domain.ReservationRenewed) {
			result = append(result, r.Copy())
		}
	}
	return result, nil
}

func (tx *fileTx) CreateConsumptionBatch(ctx context.Context, batch *domain.ConsumptionBatch) error {
	if _, exists := tx.repo.data.Consumptions[batch.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Consumptions[batch.ID] = batch.Copy()
	return tx.repo.writeOp("create_consumption", batch)
}

func (tx *fileTx) GetConsumedAmount(ctx context.Context, reservationID string) (int64, error) {
	var total int64
	for _, c := range tx.repo.data.Consumptions {
		if c.ReservationID == reservationID { total += c.Amount }
	}
	return total, nil
}

func (tx *fileTx) GetTotalConsumedByPool(ctx context.Context, poolID string) (int64, error) {
	var total int64
	for _, c := range tx.repo.data.Consumptions {
		if c.PoolID == poolID { total += c.Amount }
	}
	return total, nil
}

func (tx *fileTx) CreateRelease(ctx context.Context, release *domain.Release) error {
	if _, exists := tx.repo.data.Releases[release.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Releases[release.ID] = release.Copy()
	return tx.repo.writeOp("create_release", release)
}

func (tx *fileTx) CreateRenewal(ctx context.Context, renewal *domain.Renewal) error {
	if _, exists := tx.repo.data.Renewals[renewal.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Renewals[renewal.ID] = renewal.Copy()
	return tx.repo.writeOp("create_renewal", renewal)
}

func (tx *fileTx) CreateSettlementVoucher(ctx context.Context, voucher *domain.SettlementVoucher) error {
	if _, exists := tx.repo.data.Settlements[voucher.ID]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Settlements[voucher.ID] = voucher.Copy()
	return tx.repo.writeOp("create_settlement", voucher)
}

func (tx *fileTx) AppendLedger(ctx context.Context, entry *domain.LedgerEntry) error {
	tx.repo.data.Ledger = append(tx.repo.data.Ledger, entry.Copy())
	return tx.repo.writeOp("append_ledger", entry)
}

func (tx *fileTx) GetIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey) (string, error) {
	id, ok := tx.repo.data.Idempotency[key.String()]
	if !ok { return "", domain.ErrNotFound }
	return id, nil
}

func (tx *fileTx) PutIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey, recordID string) error {
	if _, exists := tx.repo.data.Idempotency[key.String()]; exists { return domain.ErrAlreadyExists }
	tx.repo.data.Idempotency[key.String()] = recordID
	kv := struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}{key.String(), recordID}
	return tx.repo.writeOp("put_idempotency", kv)
}

func (tx *fileTx) AddAuditEvent(ctx context.Context, eventType, tenantID, poolID, action string, amount int64) error {
	return nil
}

func (tx *fileTx) WithTransaction(ctx context.Context, fn func(Transaction) error) error {
	// Nested transaction not supported in file repo; call fn directly on same tx.
	return fn(tx)
}
