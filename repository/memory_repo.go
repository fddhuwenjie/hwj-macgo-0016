package repository

import (
	"context"
	"sync"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
)

// MemoryRepository is an in-memory implementation of Repository.
type MemoryRepository struct {
	mu            sync.RWMutex
	clock         clockidcodec.Clock
	tenants       map[string]*domain.Tenant
	pools         map[string]*domain.QuotaPool
	quotaVersions map[string]*domain.QuotaVersion
	reservations  map[string]*domain.Reservation
	consumptions  map[string]*domain.ConsumptionBatch
	releases      map[string]*domain.Release
	renewals      map[string]*domain.Renewal
	settlements   map[string]*domain.SettlementVoucher
	ledger        []*domain.LedgerEntry
	idempotency   map[string]string
}

// NewMemoryRepository creates a new in-memory repository.
func NewMemoryRepository(clock clockidcodec.Clock) *MemoryRepository {
	return &MemoryRepository{
		clock:         clock,
		tenants:       make(map[string]*domain.Tenant),
		pools:         make(map[string]*domain.QuotaPool),
		quotaVersions: make(map[string]*domain.QuotaVersion),
		reservations:  make(map[string]*domain.Reservation),
		consumptions:  make(map[string]*domain.ConsumptionBatch),
		releases:      make(map[string]*domain.Release),
		renewals:      make(map[string]*domain.Renewal),
		settlements:   make(map[string]*domain.SettlementVoucher),
		ledger:        make([]*domain.LedgerEntry, 0),
		idempotency:   make(map[string]string),
	}
}

func (m *MemoryRepository) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.tenants[tenant.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.tenants[tenant.ID] = tenant.Copy()
	return nil
}

func (m *MemoryRepository) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tenants[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t.Copy(), nil
}

func (m *MemoryRepository) UpdateTenant(ctx context.Context, tenant *domain.Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.tenants[tenant.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != tenant.Version-1 {
		return domain.ErrOptimisticLock
	}
	m.tenants[tenant.ID] = tenant.Copy()
	return nil
}

func (m *MemoryRepository) ListPools(ctx context.Context) ([]*domain.QuotaPool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	pools := make([]*domain.QuotaPool, 0, len(m.pools))
	for _, p := range m.pools {
		pools = append(pools, p.Copy())
	}
	return pools, nil
}

func (m *MemoryRepository) CreatePool(ctx context.Context, pool *domain.QuotaPool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.pools[pool.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.pools[pool.ID] = pool.Copy()
	return nil
}

func (m *MemoryRepository) GetPool(ctx context.Context, id string) (*domain.QuotaPool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.pools[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p.Copy(), nil
}

func (m *MemoryRepository) CreateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.quotaVersions[version.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.quotaVersions[version.ID] = version.Copy()
	return nil
}

func (m *MemoryRepository) UpdateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.quotaVersions[version.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != version.Version-1 {
		return domain.ErrOptimisticLock
	}
	m.quotaVersions[version.ID] = version.Copy()
	return nil
}

func (m *MemoryRepository) GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*domain.QuotaVersion
	for _, v := range m.quotaVersions {
		if v.PoolID == poolID && v.Status == domain.QuotaVersionActive {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (m *MemoryRepository) GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*domain.QuotaVersion
	for _, v := range m.quotaVersions {
		if v.PoolID == poolID {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (m *MemoryRepository) CreateReservation(ctx context.Context, reservation *domain.Reservation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.reservations[reservation.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.reservations[reservation.ID] = reservation.Copy()
	return nil
}

func (m *MemoryRepository) UpdateReservation(ctx context.Context, reservation *domain.Reservation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.reservations[reservation.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != reservation.Version-1 {
		return domain.ErrOptimisticLock
	}
	m.reservations[reservation.ID] = reservation.Copy()
	return nil
}

func (m *MemoryRepository) GetReservation(ctx context.Context, id string) (*domain.Reservation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.reservations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r.Copy(), nil
}

func (m *MemoryRepository) GetActiveReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*domain.Reservation
	for _, r := range m.reservations {
		if r.PoolID == poolID && (r.Status == domain.ReservationActive || r.Status == domain.ReservationPartiallyConsumed || r.Status == domain.ReservationRenewed) {
			result = append(result, r.Copy())
		}
	}
	return result, nil
}

func (m *MemoryRepository) CreateConsumptionBatch(ctx context.Context, batch *domain.ConsumptionBatch) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.consumptions[batch.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.consumptions[batch.ID] = batch.Copy()
	return nil
}

func (m *MemoryRepository) GetConsumedAmount(ctx context.Context, reservationID string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var total int64
	for _, c := range m.consumptions {
		if c.ReservationID == reservationID {
			total += c.Amount
		}
	}
	return total, nil
}

func (m *MemoryRepository) GetTotalConsumedByPool(ctx context.Context, poolID string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var total int64
	for _, c := range m.consumptions {
		if c.PoolID == poolID {
			total += c.Amount
		}
	}
	return total, nil
}

func (m *MemoryRepository) CreateRelease(ctx context.Context, release *domain.Release) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.releases[release.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.releases[release.ID] = release.Copy()
	return nil
}

func (m *MemoryRepository) CreateRenewal(ctx context.Context, renewal *domain.Renewal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.renewals[renewal.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.renewals[renewal.ID] = renewal.Copy()
	return nil
}

func (m *MemoryRepository) CreateSettlementVoucher(ctx context.Context, voucher *domain.SettlementVoucher) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.settlements[voucher.ID]; exists {
		return domain.ErrAlreadyExists
	}
	m.settlements[voucher.ID] = voucher.Copy()
	return nil
}

func (m *MemoryRepository) AppendLedger(ctx context.Context, entry *domain.LedgerEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ledger = append(m.ledger, entry.Copy())
	return nil
}

func (m *MemoryRepository) GetIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.idempotency[key.String()]
	if !ok {
		return "", domain.ErrNotFound
	}
	return id, nil
}

func (m *MemoryRepository) PutIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey, recordID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.idempotency[key.String()]; exists {
		return domain.ErrAlreadyExists
	}
	m.idempotency[key.String()] = recordID
	return nil
}

func (m *MemoryRepository) AddAuditEvent(ctx context.Context, eventType, tenantID, poolID, action string, amount int64) error {
	return nil
}

func (m *MemoryRepository) WithTransaction(ctx context.Context, fn func(tx Transaction) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Create a copy of current state for rollback
	snapshot := m.snapshotData()
	tx := &memoryTx{repo: m}
	if err := fn(tx); err != nil {
		m.restoreSnapshot(snapshot)
		return err
	}
	// No durability needed for memory repo
	return nil
}

func (m *MemoryRepository) snapshotData() *memorySnapshot {
	cp := &memorySnapshot{
		tenants:       make(map[string]*domain.Tenant),
		pools:         make(map[string]*domain.QuotaPool),
		quotaVersions: make(map[string]*domain.QuotaVersion),
		reservations:  make(map[string]*domain.Reservation),
		consumptions:  make(map[string]*domain.ConsumptionBatch),
		releases:      make(map[string]*domain.Release),
		renewals:      make(map[string]*domain.Renewal),
		settlements:   make(map[string]*domain.SettlementVoucher),
		ledger:        make([]*domain.LedgerEntry, len(m.ledger)),
		idempotency:   make(map[string]string),
	}
	for k, v := range m.tenants {
		cp.tenants[k] = v.Copy()
	}
	for k, v := range m.pools {
		cp.pools[k] = v.Copy()
	}
	for k, v := range m.quotaVersions {
		cp.quotaVersions[k] = v.Copy()
	}
	for k, v := range m.reservations {
		cp.reservations[k] = v.Copy()
	}
	for k, v := range m.consumptions {
		cp.consumptions[k] = v.Copy()
	}
	for k, v := range m.releases {
		cp.releases[k] = v.Copy()
	}
	for k, v := range m.renewals {
		cp.renewals[k] = v.Copy()
	}
	for k, v := range m.settlements {
		cp.settlements[k] = v.Copy()
	}
	copy(cp.ledger, m.ledger)
	for k, v := range m.idempotency {
		cp.idempotency[k] = v
	}
	return cp
}

func (m *MemoryRepository) restoreSnapshot(s *memorySnapshot) {
	m.tenants = make(map[string]*domain.Tenant)
	m.pools = make(map[string]*domain.QuotaPool)
	m.quotaVersions = make(map[string]*domain.QuotaVersion)
	m.reservations = make(map[string]*domain.Reservation)
	m.consumptions = make(map[string]*domain.ConsumptionBatch)
	m.releases = make(map[string]*domain.Release)
	m.renewals = make(map[string]*domain.Renewal)
	m.settlements = make(map[string]*domain.SettlementVoucher)
	m.ledger = make([]*domain.LedgerEntry, len(s.ledger))
	m.idempotency = make(map[string]string)
	for k, v := range s.tenants {
		m.tenants[k] = v.Copy()
	}
	for k, v := range s.pools {
		m.pools[k] = v.Copy()
	}
	for k, v := range s.quotaVersions {
		m.quotaVersions[k] = v.Copy()
	}
	for k, v := range s.reservations {
		m.reservations[k] = v.Copy()
	}
	for k, v := range s.consumptions {
		m.consumptions[k] = v.Copy()
	}
	for k, v := range s.releases {
		m.releases[k] = v.Copy()
	}
	for k, v := range s.renewals {
		m.renewals[k] = v.Copy()
	}
	for k, v := range s.settlements {
		m.settlements[k] = v.Copy()
	}
	copy(m.ledger, s.ledger)
	for k, v := range s.idempotency {
		m.idempotency[k] = v
	}
}

type memorySnapshot struct {
	tenants       map[string]*domain.Tenant
	pools         map[string]*domain.QuotaPool
	quotaVersions map[string]*domain.QuotaVersion
	reservations  map[string]*domain.Reservation
	consumptions  map[string]*domain.ConsumptionBatch
	releases      map[string]*domain.Release
	renewals      map[string]*domain.Renewal
	settlements   map[string]*domain.SettlementVoucher
	ledger        []*domain.LedgerEntry
	idempotency   map[string]string
}

type memoryTx struct {
	repo *MemoryRepository
}

// Implement Transaction by delegating to repo methods without locking (repo already locked).
func (tx *memoryTx) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	if _, exists := tx.repo.tenants[tenant.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.tenants[tenant.ID] = tenant.Copy()
	return nil
}

func (tx *memoryTx) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	t, ok := tx.repo.tenants[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t.Copy(), nil
}

func (tx *memoryTx) ListPools(ctx context.Context) ([]*domain.QuotaPool, error) {
	pools := make([]*domain.QuotaPool, 0, len(tx.repo.pools))
	for _, p := range tx.repo.pools {
		pools = append(pools, p.Copy())
	}
	return pools, nil
}

func (tx *memoryTx) CreatePool(ctx context.Context, pool *domain.QuotaPool) error {
	if _, exists := tx.repo.pools[pool.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.pools[pool.ID] = pool.Copy()
	return nil
}

func (tx *memoryTx) GetPool(ctx context.Context, id string) (*domain.QuotaPool, error) {
	p, ok := tx.repo.pools[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p.Copy(), nil
}

func (tx *memoryTx) CreateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	if _, exists := tx.repo.quotaVersions[version.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.quotaVersions[version.ID] = version.Copy()
	return nil
}

func (tx *memoryTx) UpdateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error {
	existing, ok := tx.repo.quotaVersions[version.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != version.Version-1 {
		return domain.ErrOptimisticLock
	}
	tx.repo.quotaVersions[version.ID] = version.Copy()
	return nil
}

func (tx *memoryTx) GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	var result []*domain.QuotaVersion
	for _, v := range tx.repo.quotaVersions {
		if v.PoolID == poolID && v.Status == domain.QuotaVersionActive {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (tx *memoryTx) GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	var result []*domain.QuotaVersion
	for _, v := range tx.repo.quotaVersions {
		if v.PoolID == poolID {
			result = append(result, v.Copy())
		}
	}
	return result, nil
}

func (tx *memoryTx) CreateReservation(ctx context.Context, reservation *domain.Reservation) error {
	if _, exists := tx.repo.reservations[reservation.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.reservations[reservation.ID] = reservation.Copy()
	return nil
}

func (tx *memoryTx) UpdateReservation(ctx context.Context, reservation *domain.Reservation) error {
	existing, ok := tx.repo.reservations[reservation.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version != reservation.Version-1 {
		return domain.ErrOptimisticLock
	}
	tx.repo.reservations[reservation.ID] = reservation.Copy()
	return nil
}

func (tx *memoryTx) GetReservation(ctx context.Context, id string) (*domain.Reservation, error) {
	r, ok := tx.repo.reservations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r.Copy(), nil
}

func (tx *memoryTx) GetActiveReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error) {
	var result []*domain.Reservation
	for _, r := range tx.repo.reservations {
		if r.PoolID == poolID && (r.Status == domain.ReservationActive || r.Status == domain.ReservationPartiallyConsumed || r.Status == domain.ReservationRenewed) {
			result = append(result, r.Copy())
		}
	}
	return result, nil
}

func (tx *memoryTx) CreateConsumptionBatch(ctx context.Context, batch *domain.ConsumptionBatch) error {
	if _, exists := tx.repo.consumptions[batch.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.consumptions[batch.ID] = batch.Copy()
	return nil
}

func (tx *memoryTx) GetConsumedAmount(ctx context.Context, reservationID string) (int64, error) {
	var total int64
	for _, c := range tx.repo.consumptions {
		if c.ReservationID == reservationID {
			total += c.Amount
		}
	}
	return total, nil
}

func (tx *memoryTx) GetTotalConsumedByPool(ctx context.Context, poolID string) (int64, error) {
	var total int64
	for _, c := range tx.repo.consumptions {
		if c.PoolID == poolID {
			total += c.Amount
		}
	}
	return total, nil
}

func (tx *memoryTx) CreateRelease(ctx context.Context, release *domain.Release) error {
	if _, exists := tx.repo.releases[release.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.releases[release.ID] = release.Copy()
	return nil
}

func (tx *memoryTx) CreateRenewal(ctx context.Context, renewal *domain.Renewal) error {
	if _, exists := tx.repo.renewals[renewal.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.renewals[renewal.ID] = renewal.Copy()
	return nil
}

func (tx *memoryTx) CreateSettlementVoucher(ctx context.Context, voucher *domain.SettlementVoucher) error {
	if _, exists := tx.repo.settlements[voucher.ID]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.settlements[voucher.ID] = voucher.Copy()
	return nil
}

func (tx *memoryTx) AppendLedger(ctx context.Context, entry *domain.LedgerEntry) error {
	tx.repo.ledger = append(tx.repo.ledger, entry.Copy())
	return nil
}

func (tx *memoryTx) GetIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey) (string, error) {
	id, ok := tx.repo.idempotency[key.String()]
	if !ok {
		return "", domain.ErrNotFound
	}
	return id, nil
}

func (tx *memoryTx) PutIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey, recordID string) error {
	if _, exists := tx.repo.idempotency[key.String()]; exists {
		return domain.ErrAlreadyExists
	}
	tx.repo.idempotency[key.String()] = recordID
	return nil
}

func (tx *memoryTx) AddAuditEvent(ctx context.Context, eventType, tenantID, poolID, action string, amount int64) error {
	return nil
}

func (tx *memoryTx) WithTransaction(ctx context.Context, fn func(Transaction) error) error {
	return fn(tx)
}
