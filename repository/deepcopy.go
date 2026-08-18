package repository

import "quota-engine/domain"

func deepCopyTenant(t *domain.Tenant) *domain.Tenant { return t.Copy() }
func deepCopyPool(p *domain.QuotaPool) *domain.QuotaPool { return p.Copy() }
func deepCopyVersion(v *domain.QuotaVersion) *domain.QuotaVersion { return v.Copy() }
func deepCopyReservation(r *domain.Reservation) *domain.Reservation { return r.Copy() }
func deepCopyConsumption(c *domain.ConsumptionBatch) *domain.ConsumptionBatch { return c.Copy() }
func deepCopyRelease(r *domain.Release) *domain.Release { return r.Copy() }
func deepCopyRenewal(r *domain.Renewal) *domain.Renewal { return r.Copy() }
func deepCopySettlement(s *domain.SettlementVoucher) *domain.SettlementVoucher { return s.Copy() }
func deepCopyLedger(l *domain.LedgerEntry) *domain.LedgerEntry { return l.Copy() }
