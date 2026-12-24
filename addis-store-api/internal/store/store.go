package store

import (
	"addis-store-api/internal/domain"
	"context"
	"time"
)

type ProductFilter struct {
	Query       string
	Category    string
	StockStatus string
}

type ProductView struct {
	domain.Product
	OnHand      int    `json:"on_hand"`
	StockStatus string `json:"stock_status"`
}

type CreateSaleInput struct {
	CashierID      string
	CustomerID     *string
	PaymentMethod  domain.PaymentMethod
	DiscountSantim int64
	Items          []domain.SaleItem
}

type RefreshTokenRecord struct {
	TokenHash string
	UserID    string
	ExpiresAt time.Time
	Revoked   bool
}

type ProductStore interface {
	ByID(ctx context.Context, id string) (ProductView, error)
	List(ctx context.Context, f ProductFilter, page, limit int) ([]ProductView, int, error)
	Create(ctx context.Context, p domain.Product) error
	Update(ctx context.Context, p domain.Product, actorID string) error
	SetImage(ctx context.Context, id, imageKey, imageType string) error
}

type SaleStore interface {
	ByID(ctx context.Context, id string) (domain.Sale, error)
	List(ctx context.Context, cashierID string, page, limit int) ([]domain.Sale, int, error)
	CreateWithStockDeduction(ctx context.Context, in CreateSaleInput) (domain.Sale, error)
	VoidWithStockRestore(ctx context.Context, id, voidedBy, reason string) (domain.Sale, error)
}

type InventoryStore interface {
	RecordDelivery(ctx context.Context, d domain.StockDelivery) (domain.StockDelivery, error)
	RecordAdjustment(ctx context.Context, a domain.StockAdjustment) (domain.StockAdjustment, error)
	ListActivityLogs(ctx context.Context) ([]domain.ActivityLog, error)
}

type ReportStore interface {
	GetSummary(ctx context.Context) (domain.SalesReport, error)
}

type AuthStore interface {
	AuthenticateUser(ctx context.Context, phone, password string) (domain.User, error)
	UserByID(ctx context.Context, id string) (domain.User, error)
	SaveRefreshToken(ctx context.Context, rec RefreshTokenRecord) error
	RotateRefreshToken(ctx context.Context, oldHash string, newRec RefreshTokenRecord) (domain.User, error)
}
