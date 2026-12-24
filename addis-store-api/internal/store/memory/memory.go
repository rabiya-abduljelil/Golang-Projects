package memory

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"addis-store-api/internal/store"
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu            sync.RWMutex
	users         map[string]domain.User
	refreshTokens map[string]store.RefreshTokenRecord
	customers     map[string]domain.Customer
	products      map[string]domain.Product
	batches       map[string][]domain.Batch
	sales         map[string]domain.Sale
	deliveries    []domain.StockDelivery
	adjustments   []domain.StockAdjustment
	logs          []domain.ActivityLog
	saleSeq       int
	grnSeq        int
}

func NewSeededStore() *Store {
	s := &Store{
		users:         make(map[string]domain.User),
		refreshTokens: make(map[string]store.RefreshTokenRecord),
		customers:     make(map[string]domain.Customer),
		products:      make(map[string]domain.Product),
		batches:       make(map[string][]domain.Batch),
		sales:         make(map[string]domain.Sale),
		saleSeq:       1066,
		grnSeq:        313,
	}
	s.seed()
	return s
}

func (s *Store) seed() {
	now := time.Now().UTC()

	// Seed Staff Roles (Demo passwords: "owner123", "cashier123", "stock123")
	s.users["u-tigist"] = domain.User{
		ID: "u-tigist", Name: "Tigist Alemu", Phone: "+251900000201",
		Role: domain.RoleOwner, PasswordHash: auth.HashToken("owner123"), IsActive: true, CreatedAt: now,
	}
	s.users["u-dawit"] = domain.User{
		ID: "u-dawit", Name: "Dawit Bekele", Phone: "+251900000202",
		Role: domain.RoleCashier, PasswordHash: auth.HashToken("cashier123"), IsActive: true, CreatedAt: now,
	}
	s.users["u-marta"] = domain.User{
		ID: "u-marta", Name: "Marta Tadesse", Phone: "+251900000204",
		Role: domain.RoleCashier, PasswordHash: auth.HashToken("cashier123"), IsActive: true, CreatedAt: now,
	}
	s.users["u-hana"] = domain.User{
		ID: "u-hana", Name: "Hana Tesfaye", Phone: "+251900000203",
		Role: domain.RoleStockKeeper, PasswordHash: auth.HashToken("stock123"), IsActive: true, CreatedAt: now,
	}

	s.customers["cust-selam"] = domain.Customer{ID: "cust-selam", Name: "Selam Beauty Salon", CreditLimitSantim: 4000000, BalanceSantim: 1845000}
	s.customers["cust-meron"] = domain.Customer{ID: "cust-meron", Name: "Meron Hair Studio", CreditLimitSantim: 2500000, BalanceSantim: 1278000}
	s.customers["cust-abebe"] = domain.Customer{ID: "cust-abebe", Name: "Abebe Barber Shop", CreditLimitSantim: 2000000, BalanceSantim: 920000}

	expSoon := now.AddDate(0, 0, 12)
	expFuture := now.AddDate(1, 2, 0)

	seedItems := []struct {
		prod  domain.Product
		batch domain.Batch
	}{
		{
			prod:  domain.Product{ID: "COS-018", SKU: "COS-018", Name: "Aftershave lotion 150 ml", Category: "Cosmetics", BuyingSantim: 20000, SellingSantim: 32000, ReorderLevel: 6, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B24-018A", ProductID: "COS-018", BatchNumber: "B24-018A", Quantity: 15, ExpiryDate: &expFuture, ReceivedAt: now},
		},
		{
			prod:  domain.Product{ID: "COS-007", SKU: "COS-007", Name: "Argan hair oil 100 ml", Category: "Cosmetics", BuyingSantim: 29000, SellingSantim: 45000, ReorderLevel: 6, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B24-007A", ProductID: "COS-007", BatchNumber: "B24-007A", Quantity: 3, ExpiryDate: &expSoon, ReceivedAt: now},
		},
		{
			prod:  domain.Product{ID: "COS-002", SKU: "COS-002", Name: "Hair relaxer cream, mild, 250 ml", Category: "Cosmetics", BuyingSantim: 26000, SellingSantim: 38000, ReorderLevel: 8, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B24-002A", ProductID: "COS-002", BatchNumber: "B24-002A", Quantity: 4, ExpiryDate: &expFuture, ReceivedAt: now},
		},
		{
			prod:  domain.Product{ID: "SAL-015", SKU: "SAL-015", Name: "Manicure table", Category: "Salon equipment", BuyingSantim: 560000, SellingSantim: 840000, ReorderLevel: 2, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B-SAL-015", ProductID: "SAL-015", BatchNumber: "DEFAULT", Quantity: 3, ReceivedAt: now},
		},
		{
			prod:  domain.Product{ID: "SAL-010", SKU: "SAL-010", Name: "Hair steamer, standing", Category: "Salon equipment", BuyingSantim: 860000, SellingSantim: 1280000, ReorderLevel: 1, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B-SAL-010", ProductID: "SAL-010", BatchNumber: "DEFAULT", Quantity: 0, ReceivedAt: now},
		},
		{
			prod:  domain.Product{ID: "FUR-004", SKU: "FUR-004", Name: "Ergonomic office chair", Category: "Office furniture", BuyingSantim: 680000, SellingSantim: 990000, ReorderLevel: 4, IsAvailable: true, CreatedAt: now},
			batch: domain.Batch{ID: "B-FUR-004", ProductID: "FUR-004", BatchNumber: "DEFAULT", Quantity: 11, ReceivedAt: now},
		},
	}

	for _, item := range seedItems {
		s.products[item.prod.ID] = item.prod
		s.batches[item.prod.ID] = []domain.Batch{item.batch}
	}
}

func normalizePhone(raw string) string {
	p := strings.ReplaceAll(strings.TrimSpace(raw), " ", "")
	if strings.HasPrefix(p, "09") && len(p) == 10 {
		return "+251" + p[1:]
	}
	return p
}

func (s *Store) AuthenticateUser(_ context.Context, phone, password string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	norm := normalizePhone(phone)
	hashed := auth.HashToken(password)

	for _, u := range s.users {
		if u.Phone == norm && u.IsActive && u.PasswordHash == hashed {
			return u, nil
		}
	}
	return domain.User{}, auth.ErrInvalidToken
}

func (s *Store) UserByID(_ context.Context, id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok || !u.IsActive {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (s *Store) SaveRefreshToken(_ context.Context, rec store.RefreshTokenRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.refreshTokens[rec.TokenHash] = rec
	return nil
}

func (s *Store) RotateRefreshToken(_ context.Context, oldHash string, newRec store.RefreshTokenRecord) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, exists := s.refreshTokens[oldHash]
	if !exists || rec.Revoked || !rec.ExpiresAt.After(time.Now().UTC()) {
		return domain.User{}, auth.ErrInvalidToken
	}

	u, ok := s.users[rec.UserID]
	if !ok || !u.IsActive {
		return domain.User{}, auth.ErrInvalidToken
	}

	rec.Revoked = true
	s.refreshTokens[oldHash] = rec
	s.refreshTokens[newRec.TokenHash] = newRec
	return u, nil
}

func (s *Store) computeProductView(p domain.Product, now time.Time) store.ProductView {
	onHand := 0
	for _, b := range s.batches[p.ID] {
		if b.ExpiryDate != nil && !b.ExpiryDate.After(now) {
			continue
		}
		onHand += b.Quantity
	}

	status := "in_stock"
	if onHand == 0 {
		status = "out"
	} else if onHand <= p.ReorderLevel {
		status = "low"
	}

	return store.ProductView{
		Product:     p,
		OnHand:      onHand,
		StockStatus: status,
	}
}

func (s *Store) ByID(_ context.Context, id string) (store.ProductView, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.products[id]
	if !ok || !p.IsAvailable {
		return store.ProductView{}, domain.ErrNotFound
	}
	return s.computeProductView(p, time.Now().UTC()), nil
}

func (s *Store) List(_ context.Context, f store.ProductFilter, page, limit int) ([]store.ProductView, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now().UTC()
	q := strings.ToLower(strings.TrimSpace(f.Query))
	cat := strings.TrimSpace(f.Category)
	st := strings.TrimSpace(f.StockStatus)

	var filtered []store.ProductView
	for _, p := range s.products {
		if !p.IsAvailable {
			continue
		}
		if cat != "" && !strings.EqualFold(p.Category, cat) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.SKU), q) {
			continue
		}
		view := s.computeProductView(p, now)
		if st != "" && view.StockStatus != st {
			continue
		}
		filtered = append(filtered, view)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Name < filtered[j].Name
	})

	total := len(filtered)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	start := (page - 1) * limit
	if start >= total {
		return []store.ProductView{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (s *Store) Create(_ context.Context, p domain.Product) error {
	if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("%w: id and name are required", domain.ErrValidation)
	}
	if p.BuyingSantim < 0 || p.SellingSantim <= 0 || p.ReorderLevel < 0 {
		return fmt.Errorf("%w: invalid pricing or reorder_level", domain.ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.products[p.ID]; exists {
		return fmt.Errorf("%w: duplicate product id", domain.ErrValidation)
	}
	p.SKU = p.ID
	p.IsAvailable = true
	p.CreatedAt = time.Now().UTC()
	s.products[p.ID] = p
	return nil
}

func (s *Store) Update(_ context.Context, p domain.Product, actorID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.products[p.ID]
	if !exists || !existing.IsAvailable {
		return domain.ErrNotFound
	}

	now := time.Now().UTC()
	if existing.SellingSantim != p.SellingSantim {
		oldETB := float64(existing.SellingSantim) / 100.0
		newETB := float64(p.SellingSantim) / 100.0
		s.appendLogLocked(actorID, "price_change",
			fmt.Sprintf("Changed selling price of %s from ETB %.2f to ETB %.2f", existing.Name, oldETB, newETB), now)
	}

	p.SKU = existing.SKU
	p.ImageKey = existing.ImageKey
	p.ImageType = existing.ImageType
	p.CreatedAt = existing.CreatedAt
	s.products[p.ID] = p
	return nil
}

func (s *Store) SetImage(_ context.Context, id, imageKey, imageType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, exists := s.products[id]
	if !exists {
		return domain.ErrNotFound
	}
	p.ImageKey = imageKey
	p.ImageType = imageType
	s.products[id] = p
	return nil
}

func (s *Store) appendLogLocked(actorID, actionType, summary string, now time.Time) {
	actorName := actorID
	if u, ok := s.users[actorID]; ok {
		actorName = u.Name
	}
	s.logs = append([]domain.ActivityLog{{
		ID:         fmt.Sprintf("LOG-%d", len(s.logs)+1),
		ActorID:    actorID,
		ActorName:  actorName,
		ActionType: actionType,
		Summary:    summary,
		CreatedAt:  now,
	}}, s.logs...)
}
func (s *Store) RecordDelivery(_ context.Context, d domain.StockDelivery) (domain.StockDelivery, error) {
	if d.Quantity <= 0 {
		return domain.StockDelivery{}, fmt.Errorf("%w: quantity must be positive", domain.ErrValidation)
	}
	if strings.TrimSpace(d.Supplier) == "" {
		return domain.StockDelivery{}, fmt.Errorf("%w: supplier is required", domain.ErrValidation)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prod, exists := s.products[d.ProductID]
	if !exists || !prod.IsAvailable {
		return domain.StockDelivery{}, domain.ErrNotFound
	}
	now := time.Now().UTC()
	if strings.EqualFold(prod.Category, "Cosmetics") {
		if d.BatchNumber == nil || strings.TrimSpace(*d.BatchNumber) == "" {
			return domain.StockDelivery{}, fmt.Errorf("%w: batch_number is required for Cosmetics", domain.ErrValidation)
		}
		if d.ExpiryDate == nil || !d.ExpiryDate.After(now) {
			return domain.StockDelivery{}, fmt.Errorf("%w: future expiry_date is required for Cosmetics", domain.ErrValidation)
		}
	}
	s.grnSeq++
	d.ID = fmt.Sprintf("DEL-%04d", s.grnSeq)
	d.GRNNumber = fmt.Sprintf("GRN-%04d", s.grnSeq)
	d.CreatedAt = now
	batchNum := "DEFAULT"
	if d.BatchNumber != nil && strings.TrimSpace(*d.BatchNumber) != "" {
		batchNum = strings.TrimSpace(*d.BatchNumber)
	}
	newBatch := domain.Batch{
		ID:          fmt.Sprintf("B-%s-%d", prod.ID, len(s.batches[prod.ID])+1),
		ProductID:   prod.ID,
		BatchNumber: batchNum,
		Quantity:    d.Quantity,
		ExpiryDate:  d.ExpiryDate,
		ReceivedAt:  now,
	}
	s.batches[prod.ID] = append(s.batches[prod.ID], newBatch)
	s.deliveries = append(s.deliveries, d)
	s.appendLogLocked(d.ReceivedBy, "stock_received",
		fmt.Sprintf("Received %d x %s (%s)", d.Quantity, prod.Name, d.GRNNumber), now)
	return d, nil
}
func (s *Store) RecordAdjustment(_ context.Context, a domain.StockAdjustment) (domain.StockAdjustment, error) {
	if a.Delta == 0 {
		return domain.StockAdjustment{}, fmt.Errorf("%w: delta cannot be zero", domain.ErrValidation)
	}
	switch a.Reason {
	case "damaged", "expired", "counted_difference", "customer_return":
	default:
		return domain.StockAdjustment{}, fmt.Errorf("%w: invalid adjustment reason", domain.ErrValidation)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prod, exists := s.products[a.ProductID]
	if !exists || !prod.IsAvailable {
		return domain.StockAdjustment{}, domain.ErrNotFound
	}
	batches := s.batches[prod.ID]
	totalOnHand := 0
	for _, b := range batches {
		totalOnHand += b.Quantity
	}
	if totalOnHand+a.Delta < 0 {
		return domain.StockAdjustment{}, fmt.Errorf("%w: adjustment would result in negative stock", domain.ErrInsufficientStock)
	}
	now := time.Now().UTC()
	if len(batches) == 0 {
		batches = append(batches, domain.Batch{
			ID:          fmt.Sprintf("B-%s-1", prod.ID),
			ProductID:   prod.ID,
			BatchNumber: "DEFAULT",
			Quantity:    a.Delta,
			ReceivedAt:  now,
		})
	} else if a.Delta > 0 {
		batches[len(batches)-1].Quantity += a.Delta
	} else {
		rem := -a.Delta
		for i := range batches {
			if batches[i].Quantity >= rem {
				batches[i].Quantity -= rem
				break
			}
			rem -= batches[i].Quantity
			batches[i].Quantity = 0
		}
	}
	s.batches[prod.ID] = batches
	a.ID = fmt.Sprintf("ADJ-%d", len(s.adjustments)+1)
	a.CreatedAt = now
	s.adjustments = append(s.adjustments, a)
	verb := "Added"
	qty := a.Delta
	if a.Delta < 0 {
		verb = "Removed"
		qty = -a.Delta
	}
	s.appendLogLocked(a.AdjustedBy, "stock_adjustment",
		fmt.Sprintf("%s %d x %s. Reason: %s", verb, qty, prod.Name, a.Reason), now)
	return a, nil
}
func (s *Store) ListActivityLogs(_ context.Context) ([]domain.ActivityLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.ActivityLog, len(s.logs))
	copy(out, s.logs)
	return out, nil
}
func (s *Store) CreateWithStockDeduction(_ context.Context, in store.CreateSaleInput) (domain.Sale, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	resolvedItems := make([]domain.SaleItem, len(in.Items))
	for i, reqItem := range in.Items {
		prod, ok := s.products[reqItem.ProductID]
		if !ok || !prod.IsAvailable {
			return domain.Sale{}, fmt.Errorf("%w: unknown product %s", domain.ErrValidation, reqItem.ProductID)
		}
		available := 0
		for _, b := range s.batches[prod.ID] {
			if b.ExpiryDate != nil && !b.ExpiryDate.After(now) {
				continue
			}
			available += b.Quantity
		}
		if reqItem.Quantity <= 0 {
			return domain.Sale{}, fmt.Errorf("%w: quantity must be positive", domain.ErrValidation)
		}
		if available < reqItem.Quantity {
			return domain.Sale{}, fmt.Errorf("%w: %s has only %d available", domain.ErrInsufficientStock, prod.Name, available)
		}
		resolvedItems[i] = domain.SaleItem{
			ProductID:  prod.ID,
			Quantity:   reqItem.Quantity,
			UnitSantim: prod.SellingSantim,
		}
	}
	nextID := fmt.Sprintf("S-%06d", s.saleSeq+1)
	sale, err := domain.NewSale(nextID, in.CashierID, in.CustomerID, in.PaymentMethod, in.DiscountSantim, resolvedItems, now)
	if err != nil {
		return domain.Sale{}, err
	}
	if sale.PaymentMethod == domain.PaymentCredit {
		cust, ok := s.customers[*sale.CustomerID]
		if !ok {
			return domain.Sale{}, fmt.Errorf("%w: unknown customer_id", domain.ErrValidation)
		}
		if cust.BalanceSantim+sale.TotalSantim > cust.CreditLimitSantim {
			return domain.Sale{}, domain.ErrCreditExceeded
		}
		cust.BalanceSantim += sale.TotalSantim
		s.customers[cust.ID] = cust
	}
	for idx, item := range sale.Items {
		rem := item.Quantity
		batches := s.batches[item.ProductID]
		for bIdx := range batches {
			if batches[bIdx].ExpiryDate != nil && !batches[bIdx].ExpiryDate.After(now) {
				continue
			}
			if batches[bIdx].Quantity == 0 {
				continue
			}
			if sale.Items[idx].BatchID == "" {
				sale.Items[idx].BatchID = batches[bIdx].ID
			}
			if batches[bIdx].Quantity >= rem {
				batches[bIdx].Quantity -= rem
				break
			}
			rem -= batches[bIdx].Quantity
			batches[bIdx].Quantity = 0
		}
		s.batches[item.ProductID] = batches
	}
	s.saleSeq++
	s.sales[sale.ID] = sale
	return sale, nil
}
func (s *Store) ByIDSale(_ context.Context, id string) (domain.Sale, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sale, ok := s.sales[id]
	if !ok {
		return domain.Sale{}, domain.ErrNotFound
	}
	return sale, nil
}
func (s *Store) ListSales(_ context.Context, cashierID string, page, limit int) ([]domain.Sale, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var filtered []domain.Sale
	for _, sale := range s.sales {
		if cashierID != "" && sale.CashierID != cashierID {
			continue
		}
		filtered = append(filtered, sale)
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ID > filtered[j].ID
	})
	total := len(filtered)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	start := (page - 1) * limit
	if start >= total {
		return []domain.Sale{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}
func (s *Store) VoidWithStockRestore(_ context.Context, id, voidedBy, reason string) (domain.Sale, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sale, ok := s.sales[id]
	if !ok {
		return domain.Sale{}, domain.ErrNotFound
	}
	now := time.Now().UTC()
	if err := sale.Void(voidedBy, reason, now); err != nil {
		return domain.Sale{}, err
	}
	for _, item := range sale.Items {
		batches := s.batches[item.ProductID]
		restored := false
		for i := range batches {
			if batches[i].ID == item.BatchID {
				batches[i].Quantity += item.Quantity
				restored = true
				break
			}
		}
		if !restored && len(batches) > 0 {
			batches[0].Quantity += item.Quantity
		}
		s.batches[item.ProductID] = batches
	}
	if sale.PaymentMethod == domain.PaymentCredit && sale.CustomerID != nil {
		if cust, exists := s.customers[*sale.CustomerID]; exists {
			cust.BalanceSantim -= sale.TotalSantim
			if cust.BalanceSantim < 0 {
				cust.BalanceSantim = 0
			}
			s.customers[cust.ID] = cust
		}
	}
	s.sales[sale.ID] = sale
	s.appendLogLocked(voidedBy, "sale_voided",
		fmt.Sprintf("Voided sale %s. Reason: %s", sale.ID, reason), now)
	return sale, nil
}
func (s *Store) GetSummary(_ context.Context) (domain.SalesReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var rep domain.SalesReport
	now := time.Now().UTC()
	for _, sale := range s.sales {
		if sale.Status != domain.SaleCompleted {
			continue
		}
		rep.TransactionsCount++
		rep.GrossSalesSantim += sale.SubtotalSantim
		rep.TotalDiscountSantim += sale.DiscountSantim
		rep.TotalVatSantim += sale.VatSantim
		rep.NetTotalSalesSantim += sale.TotalSantim
		switch sale.PaymentMethod {
		case domain.PaymentCash:
			rep.CashSalesSantim += sale.TotalSantim
		case domain.PaymentMobileMoney:
			rep.MobileSalesSantim += sale.TotalSantim
		case domain.PaymentCredit:
			rep.CreditSalesSantim += sale.TotalSantim
		}
		var cost int64
		for _, it := range sale.Items {
			if p, ok := s.products[it.ProductID]; ok {
				cost += int64(it.Quantity) * p.BuyingSantim
			}
		}
		rep.EstimatedProfitSantim += (sale.SubtotalSantim - sale.DiscountSantim) - cost
	}
	for _, p := range s.products {
		if !p.IsAvailable {
			continue
		}
		view := s.computeProductView(p, now)
		switch view.StockStatus {
		case "out":
			rep.OutOfStockCount++
		case "low":
			rep.LowStockCount++
		}
	}
	return rep, nil
}
