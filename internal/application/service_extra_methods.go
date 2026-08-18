package application

import "quota-ledger/internal/repository"

// 为测试暴露内部 store
func (s *Service) GetStoreForTest() *repository.FileStore {
	return s.repo
}
