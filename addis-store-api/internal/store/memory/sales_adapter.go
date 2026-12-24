package memory

import (
	"addis-store-api/internal/domain"
	"addis-store-api/internal/store"
	"context"
)

type SaleStoreAdapter struct {
	s *Store
}

func (s *Store) Sales() store.SaleStore {
	return &SaleStoreAdapter{s: s}
}

func (a *SaleStoreAdapter) ByID(ctx context.Context, id string) (domain.Sale, error) {
	return a.s.ByIDSale(ctx, id)
}

func (a *SaleStoreAdapter) List(ctx context.Context, cashierID string, page, limit int) ([]domain.Sale, int, error) {
	return a.s.ListSales(ctx, cashierID, page, limit)
}

func (a *SaleStoreAdapter) CreateWithStockDeduction(ctx context.Context, in store.CreateSaleInput) (domain.Sale, error) {
	return a.s.CreateWithStockDeduction(ctx, in)
}

func (a *SaleStoreAdapter) VoidWithStockRestore(ctx context.Context, id, voidedBy, reason string) (domain.Sale, error) {
	return a.s.VoidWithStockRestore(ctx, id, voidedBy, reason)
}
