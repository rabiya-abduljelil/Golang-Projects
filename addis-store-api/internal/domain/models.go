package domain

import "time"

type Role string

const (
	RoleOwner       Role = "owner"
	RoleCashier     Role = "cashier"
	RoleStockKeeper Role = "stock_keeper"
)

type SaleStatus string

const (
	SaleCompleted SaleStatus = "completed"
	SaleVoided    SaleStatus = "voided"
)

type PaymentMethod string

const (
	PaymentCash        PaymentMethod = "cash"
	PaymentMobileMoney PaymentMethod = "mobile_money"
	PaymentCredit      PaymentMethod = "credit"
)

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Phone        string    `json:"phone"`
	Role         Role      `json:"role"`
	PasswordHash string    `json:"-"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type Product struct {
	ID            string    `json:"id"`
	SKU           string    `json:"sku"`
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	BuyingSantim  int64     `json:"buying_santim,omitempty"`
	SellingSantim int64     `json:"selling_santim"`
	ReorderLevel  int       `json:"reorder_level"`
	IsAvailable   bool      `json:"is_available"`
	ImageKey      string    `json:"image_key,omitempty"`
	ImageType     string    `json:"image_type,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type Batch struct {
	ID          string     `json:"id"`
	ProductID   string     `json:"product_id"`
	BatchNumber string     `json:"batch_number"`
	Quantity    int        `json:"quantity"`
	ExpiryDate  *time.Time `json:"expiry_date,omitempty"`
	ReceivedAt  time.Time  `json:"received_at"`
}

type SaleItem struct {
	SaleID     string `json:"sale_id"`
	ProductID  string `json:"product_id"`
	BatchID    string `json:"batch_id,omitempty"`
	Quantity   int    `json:"quantity"`
	UnitSantim int64  `json:"unit_santim"`
}

type Sale struct {
	ID             string        `json:"id"`
	CashierID      string        `json:"cashier_id"`
	CustomerID     *string       `json:"customer_id,omitempty"`
	Status         SaleStatus    `json:"status"`
	PaymentMethod  PaymentMethod `json:"payment_method"`
	SubtotalSantim int64         `json:"subtotal_santim"`
	DiscountSantim int64         `json:"discount_santim"`
	VatSantim      int64         `json:"vat_santim"`
	TotalSantim    int64         `json:"total_santim"`
	VoidReason     *string       `json:"void_reason,omitempty"`
	VoidedBy       *string       `json:"voided_by,omitempty"`
	VoidedAt       *time.Time    `json:"voided_at,omitempty"`
	Items          []SaleItem    `json:"items"`
	CreatedAt      time.Time     `json:"created_at"`
}

type Customer struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	CreditLimitSantim int64  `json:"credit_limit_santim"`
	BalanceSantim     int64  `json:"balance_santim"`
}

type StockDelivery struct {
	ID          string     `json:"id"`
	GRNNumber   string     `json:"grn_number"`
	ProductID   string     `json:"product_id"`
	Supplier    string     `json:"supplier"`
	Quantity    int        `json:"quantity"`
	BatchNumber *string    `json:"batch_number,omitempty"`
	ExpiryDate  *time.Time `json:"expiry_date,omitempty"`
	ReceivedBy  string     `json:"received_by"`
	CreatedAt   time.Time  `json:"created_at"`
}

type StockAdjustment struct {
	ID         string    `json:"id"`
	ProductID  string    `json:"product_id"`
	BatchID    *string   `json:"batch_id,omitempty"`
	Delta      int       `json:"delta"`
	Reason     string    `json:"reason"`
	AdjustedBy string    `json:"adjusted_by"`
	CreatedAt  time.Time `json:"created_at"`
}

type ActivityLog struct {
	ID         string    `json:"id"`
	ActorID    string    `json:"actor_id"`
	ActorName  string    `json:"actor_name"`
	ActionType string    `json:"action_type"`
	Summary    string    `json:"summary"`
	CreatedAt  time.Time `json:"created_at"`
}

type SalesReport struct {
	TransactionsCount     int   `json:"transactions_count"`
	GrossSalesSantim      int64 `json:"gross_sales_santim"`
	TotalDiscountSantim   int64 `json:"total_discount_santim"`
	TotalVatSantim        int64 `json:"total_vat_santim"`
	NetTotalSalesSantim   int64 `json:"net_total_sales_santim"`
	EstimatedProfitSantim int64 `json:"estimated_profit_santim"`
	CashSalesSantim       int64 `json:"cash_sales_santim"`
	MobileSalesSantim     int64 `json:"mobile_sales_santim"`
	CreditSalesSantim     int64 `json:"credit_sales_santim"`
	LowStockCount         int   `json:"low_stock_count"`
	OutOfStockCount       int   `json:"out_of_stock_count"`
}
