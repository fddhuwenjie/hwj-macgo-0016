package repository

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
)

// FileStore 基于文件系统的仓库实现
type FileStore struct {
	mu      sync.RWMutex
	baseDir string
	journal *journal.FileJournal
	data    *storeData
	closed  bool
}

type storeData struct {
	Tenants            map[string]*domain.Tenant
	Pools              map[string]*domain.QuotaPool
	QuotaVersions      map[string]*domain.QuotaVersion
	Allocations        map[string]*domain.Allocation
	Reservations       map[string]*domain.Reservation
	ConsumptionBatches map[string]*domain.ConsumptionBatch
	Releases           map[string]*domain.Release
	Renewals           map[string]*domain.Renewal
	SettlementReceipts map[string]*domain.SettlementReceipt
	LedgerEntries      map[string]*domain.LedgerEntry
	// 索引
	AllocByRequest   map[string]*domain.Allocation
	ResByRequest     map[string]*domain.Reservation
	ConsumeByRequest map[string]*domain.ConsumptionBatch
}

func NewFileStore(baseDir string, journal *journal.FileJournal) (*FileStore, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, err
	}
	fs := &FileStore{
		baseDir: baseDir,
		journal: journal,
		data:    newStoreData(),
	}
	// 尝试加载快照
	if err := fs.loadSnapshot(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	// 重放日志
	if err := fs.replayJournal(); err != nil {
		return nil, err
	}
	return fs, nil
}

func newStoreData() *storeData {
	return &storeData{
		Tenants:            make(map[string]*domain.Tenant),
		Pools:              make(map[string]*domain.QuotaPool),
		QuotaVersions:      make(map[string]*domain.QuotaVersion),
		Allocations:        make(map[string]*domain.Allocation),
		Reservations:       make(map[string]*domain.Reservation),
		ConsumptionBatches: make(map[string]*domain.ConsumptionBatch),
		Releases:           make(map[string]*domain.Release),
		Renewals:           make(map[string]*domain.Renewal),
		SettlementReceipts: make(map[string]*domain.SettlementReceipt),
		LedgerEntries:      make(map[string]*domain.LedgerEntry),
		AllocByRequest:     make(map[string]*domain.Allocation),
		ResByRequest:       make(map[string]*domain.Reservation),
		ConsumeByRequest:   make(map[string]*domain.ConsumptionBatch),
	}
}

func (fs *FileStore) loadSnapshot() error {
	path := filepath.Join(fs.baseDir, "snapshot.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var sd storeData
	if err := json.Unmarshal(data, &sd); err != nil {
		return err
	}
	fs.data = &sd
	fs.ensureMapsInitialized()
	// 幂等索引可从主数据派生；重启后重建，避免快照中的索引与主数据漂移，
	// 亦兼容旧快照中 ConsumeByRequest 仅以 request ID 为键的历史格式。
	fs.rebuildIndexes()
	return nil
}

// ensureMapsInitialized 保证从快照加载后所有数据映射均已初始化，
// 兼容缺少某些字段的旧快照。
func (fs *FileStore) ensureMapsInitialized() {
	d := fs.data
	if d.Tenants == nil {
		d.Tenants = make(map[string]*domain.Tenant)
	}
	if d.Pools == nil {
		d.Pools = make(map[string]*domain.QuotaPool)
	}
	if d.QuotaVersions == nil {
		d.QuotaVersions = make(map[string]*domain.QuotaVersion)
	}
	if d.Allocations == nil {
		d.Allocations = make(map[string]*domain.Allocation)
	}
	if d.Reservations == nil {
		d.Reservations = make(map[string]*domain.Reservation)
	}
	if d.ConsumptionBatches == nil {
		d.ConsumptionBatches = make(map[string]*domain.ConsumptionBatch)
	}
	if d.Releases == nil {
		d.Releases = make(map[string]*domain.Release)
	}
	if d.Renewals == nil {
		d.Renewals = make(map[string]*domain.Renewal)
	}
	if d.SettlementReceipts == nil {
		d.SettlementReceipts = make(map[string]*domain.SettlementReceipt)
	}
	if d.LedgerEntries == nil {
		d.LedgerEntries = make(map[string]*domain.LedgerEntry)
	}
	if d.AllocByRequest == nil {
		d.AllocByRequest = make(map[string]*domain.Allocation)
	}
	if d.ResByRequest == nil {
		d.ResByRequest = make(map[string]*domain.Reservation)
	}
	if d.ConsumeByRequest == nil {
		d.ConsumeByRequest = make(map[string]*domain.ConsumptionBatch)
	}
}

// rebuildIndexes 从主数据重建幂等索引，确保索引与持久化数据一致。
// 索引可由主数据派生；重建后索引与主映射共享同一对象指针，杜绝二者漂移，
// 并使重启后的幂等检查与落盘数据保持一致。
func (fs *FileStore) rebuildIndexes() {
	d := fs.data
	d.AllocByRequest = make(map[string]*domain.Allocation)
	for _, a := range d.Allocations {
		if a.RequestID != "" {
			d.AllocByRequest[a.PoolID+":"+a.RequestID] = a
		}
	}
	d.ResByRequest = make(map[string]*domain.Reservation)
	for _, r := range d.Reservations {
		if r.RequestID != "" {
			d.ResByRequest[r.PoolID+":"+r.RequestID] = r
		}
	}
	d.ConsumeByRequest = make(map[string]*domain.ConsumptionBatch)
	for _, c := range d.ConsumptionBatches {
		if c.RequestID != "" {
			d.ConsumeByRequest[c.ReservationID+":"+c.RequestID] = c
		}
	}
}

func (fs *FileStore) replayJournal() error {
	// 简化：不实现完整日志重放，但接口保留
	return nil
}

func (fs *FileStore) SaveTenant(ctx context.Context, t *domain.Tenant) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Tenants[t.ID] = t
	return fs.persist()
}

func (fs *FileStore) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	t, ok := fs.data.Tenants[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t.Clone(), nil
}

func (fs *FileStore) SavePool(ctx context.Context, p *domain.QuotaPool) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Pools[p.ID] = p
	return fs.persist()
}

func (fs *FileStore) GetPool(ctx context.Context, id string) (*domain.QuotaPool, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	p, ok := fs.data.Pools[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p.Clone(), nil
}

func (fs *FileStore) SaveQuotaVersion(ctx context.Context, v *domain.QuotaVersion) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.QuotaVersions[v.ID] = v
	return fs.persist()
}

func (fs *FileStore) GetQuotaVersion(ctx context.Context, id string) (*domain.QuotaVersion, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	v, ok := fs.data.QuotaVersions[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return v.Clone(), nil
}

func (fs *FileStore) GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	var actives []*domain.QuotaVersion
	for _, v := range fs.data.QuotaVersions {
		if v.PoolID == poolID && v.Active {
			actives = append(actives, v.Clone())
		}
	}
	if len(actives) == 0 {
		return nil, domain.ErrNotFound
	}
	// 按版本排序，返回最新
	// 简化：只返回最新？这里返回所有活跃（通常只有一个）
	return actives, nil
}

func (fs *FileStore) SaveAllocation(ctx context.Context, a *domain.Allocation) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Allocations[a.ID] = a
	if a.RequestID != "" {
		fs.data.AllocByRequest[a.PoolID+":"+a.RequestID] = a
	}
	return fs.persist()
}

func (fs *FileStore) GetAllocationByRequestID(ctx context.Context, poolID, requestID string) (*domain.Allocation, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	a, ok := fs.data.AllocByRequest[poolID+":"+requestID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *a
	return &copy, nil
}

func (fs *FileStore) SaveReservation(ctx context.Context, r *domain.Reservation) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Reservations[r.ID] = r
	if r.RequestID != "" {
		fs.data.ResByRequest[r.PoolID+":"+r.RequestID] = r
	}
	return fs.persist()
}

func (fs *FileStore) GetReservation(ctx context.Context, id string) (*domain.Reservation, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	r, ok := fs.data.Reservations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r.Clone(), nil
}

func (fs *FileStore) GetReservationByRequestID(ctx context.Context, poolID, requestID string) (*domain.Reservation, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	r, ok := fs.data.ResByRequest[poolID+":"+requestID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r.Clone(), nil
}

func (fs *FileStore) SaveConsumptionBatch(ctx context.Context, c *domain.ConsumptionBatch) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.ConsumptionBatches[c.ID] = c
	if c.RequestID != "" {
		// 幂等作用域为 reservation+request 联合：不同预留即使复用同一 request ID 也不会互相覆盖
		fs.data.ConsumeByRequest[c.ReservationID+":"+c.RequestID] = c
	}
	return fs.persist()
}

func (fs *FileStore) GetConsumptionBatchByRequestID(ctx context.Context, reservationID, requestID string) (*domain.ConsumptionBatch, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	// 幂等作用域为 reservation+request 联合，必须同时匹配预留，避免跨预留误判为重试
	c, ok := fs.data.ConsumeByRequest[reservationID+":"+requestID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *c
	return &copy, nil
}

// ApplyConsumption 原子地应用一次消耗：更新预留、记录消耗批次、写入账本分录，
// 并维护 reservation+request 联合幂等索引。所有内存变更与一次持久化在同一把锁内完成；
// 若持久化失败则回滚内存变更，使内存状态、查询视图与磁盘快照保持一致，不留下部分更新。
func (fs *FileStore) ApplyConsumption(ctx context.Context, res *domain.Reservation, batch *domain.ConsumptionBatch, entry *domain.LedgerEntry) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	d := fs.data

	// 记录将被覆盖的旧值，持久化失败时据此回滚，避免内存与磁盘不一致的部分更新
	prevRes, hadRes := d.Reservations[res.ID]
	prevBatch, hadBatch := d.ConsumptionBatches[batch.ID]
	prevEntry, hadEntry := d.LedgerEntries[entry.ID]

	useResIdx := res.RequestID != ""
	var resIdxKey string
	var prevResIdx *domain.Reservation
	var hadResIdx bool
	if useResIdx {
		resIdxKey = res.PoolID + ":" + res.RequestID
		prevResIdx, hadResIdx = d.ResByRequest[resIdxKey]
	}

	useConsumeIdx := batch.RequestID != ""
	var consumeIdxKey string
	var prevConsumeIdx *domain.ConsumptionBatch
	var hadConsumeIdx bool
	if useConsumeIdx {
		consumeIdxKey = batch.ReservationID + ":" + batch.RequestID
		prevConsumeIdx, hadConsumeIdx = d.ConsumeByRequest[consumeIdxKey]
	}

	// 应用全部内存变更
	d.Reservations[res.ID] = res
	if useResIdx {
		d.ResByRequest[resIdxKey] = res
	}
	d.ConsumptionBatches[batch.ID] = batch
	if useConsumeIdx {
		d.ConsumeByRequest[consumeIdxKey] = batch
	}
	d.LedgerEntries[entry.ID] = entry

	if err := fs.persist(); err != nil {
		// 回滚：恢复内存到持久化前的状态，使其与磁盘快照一致
		if hadRes {
			d.Reservations[res.ID] = prevRes
		} else {
			delete(d.Reservations, res.ID)
		}
		if hadBatch {
			d.ConsumptionBatches[batch.ID] = prevBatch
		} else {
			delete(d.ConsumptionBatches, batch.ID)
		}
		if hadEntry {
			d.LedgerEntries[entry.ID] = prevEntry
		} else {
			delete(d.LedgerEntries, entry.ID)
		}
		if useResIdx {
			if hadResIdx {
				d.ResByRequest[resIdxKey] = prevResIdx
			} else {
				delete(d.ResByRequest, resIdxKey)
			}
		}
		if useConsumeIdx {
			if hadConsumeIdx {
				d.ConsumeByRequest[consumeIdxKey] = prevConsumeIdx
			} else {
				delete(d.ConsumeByRequest, consumeIdxKey)
			}
		}
		return err
	}
	return nil
}

func (fs *FileStore) SaveRelease(ctx context.Context, r *domain.Release) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Releases[r.ID] = r
	return fs.persist()
}

func (fs *FileStore) SaveRenewal(ctx context.Context, r *domain.Renewal) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.Renewals[r.ID] = r
	return fs.persist()
}

func (fs *FileStore) SaveSettlementReceipt(ctx context.Context, s *domain.SettlementReceipt) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.SettlementReceipts[s.ID] = s
	return fs.persist()
}

func (fs *FileStore) SaveLedgerEntry(ctx context.Context, e *domain.LedgerEntry) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return ErrStoreClosed
	}
	fs.data.LedgerEntries[e.ID] = e
	return fs.persist()
}

func (fs *FileStore) GetLedgerEntries(ctx context.Context, poolID string) ([]*domain.LedgerEntry, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	var entries []*domain.LedgerEntry
	for _, e := range fs.data.LedgerEntries {
		if e.PoolID == poolID {
			copy := *e
			entries = append(entries, &copy)
		}
	}
	return entries, nil
}

func (fs *FileStore) GetAllReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	var res []*domain.Reservation
	for _, r := range fs.data.Reservations {
		if poolID == "" || r.PoolID == poolID {
			res = append(res, r.Clone())
		}
	}
	return res, nil
}

func (fs *FileStore) GetAllAllocations(ctx context.Context, poolID string) ([]*domain.Allocation, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	if fs.closed {
		return nil, ErrStoreClosed
	}
	var allocs []*domain.Allocation
	for _, a := range fs.data.Allocations {
		if a.PoolID == poolID {
			copy := *a
			allocs = append(allocs, &copy)
		}
	}
	return allocs, nil
}

func (fs *FileStore) persist() error {
	// 写入快照文件（原子写）
	data, err := json.Marshal(fs.data)
	if err != nil {
		return err
	}
	tmpFile := filepath.Join(fs.baseDir, "snapshot.json.tmp")
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpFile, filepath.Join(fs.baseDir, "snapshot.json")); err != nil {
		return err
	}
	return nil
}

func (fs *FileStore) Close() error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.closed {
		return nil
	}
	fs.closed = true
	return nil
}

// 以下为增加的方法，确保满足接口
var _ Store = (*FileStore)(nil)
